package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/betulaydurmuss/moldwright/internal/builtin"
	"github.com/betulaydurmuss/moldwright/internal/capture"
	"github.com/betulaydurmuss/moldwright/internal/mold"
)

func init() {
	register(command{"new", "start a mold of your own", newCmd})
	register(command{"capture", "turn a project that exists into a mold", captureCmd})
	register(command{"pack", "put a mold into a zip file", packCmd})
	register(command{"demo", "write the built-in molds to a folder", demoCmd})
}

// starter are the files of a new mold.
var starter = map[string]string{
	"mold.json": `{
  "name": "NAME",
  "version": "0.1.0",
  "title": "NAME",
  "about": "Say in one sentence what comes out.",
  "questions": [
    {"name": "project", "type": "text", "title": "Project", "help": "Write it as people say it.", "required": true},
    {"name": "tests", "type": "bool", "title": "Tests", "default": true}
  ],
  "files": [
    {"match": "tests/**", "when": "tests"}
  ],
  "next": "cd {{ project | kebab }}"
}
`,
	"files/README.md.mold":                        "# {{ project }}\n{{ if tests }}\n\nThe tests are in `tests`.\n{{ end }}\n",
	"files/tests/{{project.snake}}_test.txt.mold": "Tests of {{ project }} go here.\n",
	"samples/first.json":                          "{\n  \"project\": \"Order Desk\"\n}\n",
}

var moldName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// writeNew writes files below a folder that must not hold anything yet.
func writeNew(dir string, files map[string][]byte) error {
	if left, err := os.ReadDir(dir); err == nil && len(left) > 0 {
		return fmt.Errorf("%s is not empty", dir)
	}
	for name, b := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			return err
		}
		if err := os.WriteFile(p, b, 0o600); err != nil {
			return err
		}
	}
	return nil
}

func newCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("new", stderr, "<folder>")
	if err := parse(fs, args, 1); err != nil {
		return err
	}
	dir := fs.Arg(0)
	name := filepath.Base(filepath.Clean(dir))
	if !moldName.MatchString(name) {
		return fmt.Errorf("%q cannot name a mold: use small letters, digits and dashes", name)
	}
	files := map[string][]byte{}
	for p, s := range starter {
		files[p] = []byte(strings.ReplaceAll(s, "NAME", name))
	}
	if err := writeNew(dir, files); err != nil {
		return err
	}
	_, err := fmt.Fprintf(stdout, "a mold is in %s; see it live with: moldwright serve %s\n", dir, dir)
	return err
}

func captureCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("capture", stderr, "<project>")
	out := fs.String("o", "", "folder for the mold; its name becomes that of the mold")
	set := setFlag{}
	fs.Var(set, "set", `a question and its text in the project, as project="Order Desk"; may be given many times`)
	if err := parse(fs, args, 1); err != nil {
		return err
	}
	if *out == "" || len(set) == 0 {
		return errors.New("say where with -o and what varies with -set")
	}
	name := filepath.Base(filepath.Clean(*out))
	if !moldName.MatchString(name) {
		return fmt.Errorf("%q cannot name a mold: use small letters, digits and dashes", name)
	}
	var names []capture.Name
	for q, text := range set {
		names = append(names, capture.Name{Question: q, Text: fmt.Sprint(text)})
	}
	slices.SortFunc(names, func(a, b capture.Name) int { return strings.Compare(a.Question, b.Question) })
	root, err := os.OpenRoot(fs.Arg(0))
	if err != nil {
		return err
	}
	defer root.Close()
	c, err := capture.Run(root.FS(), name, names)
	if err != nil {
		return err
	}
	if err := writeNew(*out, c.Files); err != nil {
		return err
	}
	if len(c.LeftOut) > 0 {
		fmt.Fprintf(stderr, "left out: %s\n", strings.Join(c.LeftOut, ", "))
	}
	for _, n := range names {
		if c.Tags[n.Question] == 0 {
			fmt.Fprintf(stderr, "%q was not found anywhere\n", n.Text)
		}
	}
	_, err = fmt.Fprintf(stdout, "%d templates and %d plain files in %s; casting it gives the same project back\n", c.Templates, c.Copied, *out)
	return err
}

func packCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("pack", stderr, "<mold folder>")
	out := fs.String("o", "", "zip file to write")
	if err := parse(fs, args, 1); err != nil {
		return err
	}
	if *out == "" {
		return errors.New("say where with -o")
	}
	root, err := os.OpenRoot(fs.Arg(0))
	if err != nil {
		return err
	}
	defer root.Close()
	f, err := os.OpenFile(*out, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if err := errors.Join(mold.Pack(f, root.FS()), f.Close()); err != nil {
		return errors.Join(err, os.Remove(*out))
	}
	_, err = fmt.Fprintln(stdout, "wrote", *out)
	return err
}

func demoCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("demo", stderr, "")
	dir := fs.String("dir", ".", "folder to write to")
	if err := parse(fs, args, 0); err != nil {
		return err
	}
	for _, name := range append(slices.Clone(builtin.Names), builtin.Draft) {
		to := filepath.Join(*dir, name)
		files, err := builtin.Files(name)
		if err != nil {
			return err
		}
		if err := writeNew(to, files); err != nil {
			return err
		}
		if _, err := fmt.Fprintln(stdout, "wrote", to); err != nil {
			return err
		}
	}
	return nil
}
