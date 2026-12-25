// Package capture turns a project that exists into a mold: every way of
// writing a name in it becomes a tag.
package capture

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/betulaydurmuss/moldwright/internal/cast"
	"github.com/betulaydurmuss/moldwright/internal/mold"
	"github.com/betulaydurmuss/moldwright/internal/schema"
	"github.com/betulaydurmuss/moldwright/internal/tmpl"
	"github.com/betulaydurmuss/moldwright/internal/words"
)

// Name is a question of the mold to be and the text it has in the project.
type Name struct {
	Question string
	Text     string
}

// Captured is the mold that was made.
type Captured struct {
	// Files are all files of the mold by path.
	Files map[string][]byte
	// Tags counts the tags put in for each question, Templates the files
	// that got any.
	Tags      map[string]int
	Templates int
	Copied    int
	// LeftOut lists files that were not taken because they may hold secrets
	// or belong to a tool.
	LeftOut []string
}

const (
	maxFiles = 2000
	maxFile  = 8 << 20
)

// spelling is one way a name is written, and the tag that writes it.
type spelling struct {
	question string
	filter   string // empty for the name as it is
	text     string
}

// spellings lists the ways to write the names, longest first. Where two
// give the same text, the likelier one is kept: in prose the name as it is
// or as a title, in code the spellings of code.
func spellings(names []Name, prose bool) []spelling {
	code := []string{"kebab", "snake", "camel", "pascal", "constant"}
	text := []string{"", "title", "lower", "upper"}
	order := append(slices.Clone(code), text...)
	if prose {
		order = append(slices.Clone(text), code...)
	}
	write := map[string]func(string) string{
		"": func(s string) string { return s }, "kebab": words.Kebab, "snake": words.Snake, "camel": words.Camel, "pascal": words.Pascal,
		"constant": words.Constant, "title": words.Title, "lower": strings.ToLower, "upper": strings.ToUpper,
	}
	var out []spelling
	seen := map[string]bool{}
	for _, n := range names {
		for _, f := range order {
			if t := write[f](n.Text); len(t) > 1 && !seen[t] {
				seen[t] = true
				out = append(out, spelling{n.Question, f, t})
			}
		}
	}
	slices.SortStableFunc(out, func(a, b spelling) int { return len(b.text) - len(a.text) })
	return out
}

// Run reads a project and makes a mold called name of it. It ends by
// casting the mold with the same names and refuses a result that is not
// the project, byte for byte.
func Run(fsys fs.FS, name string, names []Name) (*Captured, error) {
	if len(names) == 0 {
		return nil, errors.New("name at least one text to turn into a question")
	}
	seen := map[string]bool{}
	for _, n := range names {
		if !tmpl.IsName(n.Question) || seen[n.Question] {
			return nil, fmt.Errorf("%q cannot name a question, or does so twice", n.Question)
		}
		seen[n.Question] = true
		if len(n.Text) < 3 {
			return nil, fmt.Errorf("%q is too short: it would be found everywhere", n.Text)
		}
	}
	c := &Captured{Files: map[string][]byte{}, Tags: map[string]int{}, LeftOut: []string{}}
	want := map[string][]byte{}
	var scripts []string
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "node_modules" {
				c.LeftOut = append(c.LeftOut, p+"/")
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || leaveOut(d.Name()) {
			c.LeftOut = append(c.LeftOut, p)
			return nil
		}
		b, err := read(fsys, p)
		if err != nil {
			return err
		}
		if len(want) == maxFiles {
			return fmt.Errorf("the project has more than %d files", maxFiles)
		}
		want[p] = b
		source, err := c.take(p, b, names)
		if err != nil {
			return err
		}
		if info, err := d.Info(); err == nil && (info.Mode()&0o111 != 0 || path.Ext(p) == ".sh" && bytes.HasPrefix(b, []byte("#!"))) {
			scripts = append(scripts, source)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := c.describe(name, names, scripts); err != nil {
		return nil, err
	}
	return c, c.verify(want, names)
}

func read(fsys fs.FS, p string) ([]byte, error) {
	f, err := fsys.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxFile+1))
	if err == nil && len(b) > maxFile {
		err = fmt.Errorf("%s is larger than %d MiB", p, maxFile>>20)
	}
	return b, err
}

// leaveOut tells files that do not belong into a mold: keys and settings
// of one machine, and what other tools leave behind.
func leaveOut(name string) bool {
	low := strings.ToLower(name)
	switch path.Ext(low) {
	case ".pem", ".key", ".p12", ".pfx":
		return true
	}
	return low == ".env" || strings.HasPrefix(low, ".env.") && low != ".env.example" || strings.HasPrefix(low, "id_rsa") ||
		strings.HasPrefix(low, "id_ed25519") || low == ".ds_store" || low == "thumbs.db" || low == cast.LockFile
}

func prose(p string) bool {
	switch strings.ToLower(path.Ext(p)) {
	case ".md", ".txt", ".html", ".rst", "":
		return true
	}
	return false
}

// take puts one file into the mold and returns its path below files/.
func (c *Captured) take(p string, b []byte, names []Name) (string, error) {
	if strings.Contains(p, "{{") {
		return "", fmt.Errorf("%s: a file name with {{ in it cannot be captured", p)
	}
	source := c.path(p, spellings(names, false))
	data := b
	template := strings.HasSuffix(p, mold.Suffix)
	if !mold.Binary(b) {
		if s, n := c.text(string(b), spellings(names, prose(p))); n > 0 || template {
			data, template = []byte(s), true
		}
	} else if template {
		return "", fmt.Errorf("%s: a binary file cannot end in %s", p, mold.Suffix)
	}
	if template {
		c.Templates++
		source += mold.Suffix
	} else {
		c.Copied++
	}
	c.Files[mold.FilesDir+"/"+source] = data
	return source, nil
}

// find looks for a spelling at s[i:] that is a word of its own: "api" is
// not found in "capital".
func find(s string, i int, sp []spelling) *spelling {
	for k := range sp {
		t := sp[k].text
		if !strings.HasPrefix(s[i:], t) {
			continue
		}
		before, _ := utf8.DecodeLastRuneInString(s[:i])
		first, _ := utf8.DecodeRuneInString(t)
		last, _ := utf8.DecodeLastRuneInString(t)
		after, _ := utf8.DecodeRuneInString(s[i+len(t):])
		if (i == 0 || edge(before, first)) && (i+len(t) == len(s) || edge(last, after)) {
			return &sp[k]
		}
	}
	return nil
}

// edge tells whether a word can end after a and another begin with b.
func edge(a, b rune) bool {
	in := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	return !in(a) || !in(b) || !unicode.IsUpper(a) && unicode.IsUpper(b)
}

func (c *Captured) path(p string, sp []spelling) string {
	var b strings.Builder
	for i := 0; i < len(p); {
		if f := find(p, i, sp); f != nil && (i == 0 || p[i-1] != '{' && p[i-1] != '$') {
			tag := f.question
			if f.filter != "" {
				tag += "." + f.filter
			}
			b.WriteString("{{" + tag + "}}")
			c.Tags[f.question]++
			i += len(f.text)
			continue
		}
		b.WriteByte(p[i])
		i++
	}
	return b.String()
}

// text replaces names by tags and takes care of braces that are in the way
// already.
func (c *Captured) text(s string, sp []spelling) (string, int) {
	out := make([]byte, 0, len(s)+len(s)/8)
	n := 0
	for i := 0; i < len(s); {
		// What CI files put into ${{ }} is no text of ours.
		if strings.HasPrefix(s[i:], "${{") {
			if end := strings.Index(s[i:], "}}"); end > 0 && !strings.ContainsAny(s[i:i+end], `"'`) {
				out = append(out, s[i:i+end+2]...)
				i += end + 2
				continue
			}
			out = tag(out, `"${{"`)
			i += 3
			continue
		}
		if strings.HasPrefix(s[i:], "{{") {
			out = tag(out, `"{{"`)
			i += 2
			continue
		}
		f := find(s, i, sp)
		if f == nil {
			out = append(out, s[i])
			i++
			continue
		}
		x := f.question
		if f.filter != "" {
			x += " | " + f.filter
		}
		out = tag(out, x)
		c.Tags[f.question]++
		n++
		i += len(f.text)
	}
	return string(out), n
}

// tag adds a tag. A brace or dollar right before it would be read as part
// of it, so the tag prints those as well.
func tag(out []byte, x string) []byte {
	cut := len(out)
	for cut > 0 && (out[cut-1] == '{' || out[cut-1] == '$') {
		cut--
	}
	if cut < len(out) {
		x = `"` + string(out[cut:]) + `" + ` + x
		out = out[:cut]
	}
	return append(out, "{{ "+x+" }}"...)
}

func (c *Captured) describe(name string, names []Name, scripts []string) error {
	d := schema.Description{Name: name, Version: "0.1.0", Title: words.Title(name)}
	sample := map[string]any{}
	for _, n := range names {
		d.Questions = append(d.Questions, schema.Question{Name: n.Question, Type: schema.Text, Title: words.Title(n.Question), Required: true})
		sample[n.Question] = n.Text
	}
	for _, s := range scripts {
		d.Files = append(d.Files, schema.Rule{Match: s, Executable: true})
	}
	for file, v := range map[string]any{mold.DescriptionFile: d, mold.SamplesDir + "/original.json": sample} {
		var b bytes.Buffer
		e := json.NewEncoder(&b)
		e.SetEscapeHTML(false)
		e.SetIndent("", "  ")
		if err := e.Encode(v); err != nil {
			return err
		}
		c.Files[file] = b.Bytes()
	}
	return nil
}

// verify casts the new mold and compares.
func (c *Captured) verify(want map[string][]byte, names []Name) error {
	var zip bytes.Buffer
	if err := mold.ZipFiles(&zip, c.Files); err != nil {
		return err
	}
	m, err := mold.Zip(zip.Bytes())
	if err != nil {
		return err
	}
	answers := map[string]any{}
	for _, n := range names {
		answers[n.Question] = n.Text
	}
	p := cast.Build(m, answers)
	if err := p.Err(); err != nil {
		return err
	}
	left := maps.Clone(want)
	for _, f := range p.Files {
		if !bytes.Equal(want[f.Path], f.Data) {
			return fmt.Errorf("%s does not come out of the mold as it went in", f.Path)
		}
		delete(left, f.Path)
	}
	if len(left) > 0 {
		return fmt.Errorf("%d files do not come out of the mold", len(left))
	}
	return nil
}
