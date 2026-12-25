package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/betulaydurmuss/moldwright/internal/builtin"
)

func init() {
	register(command{"demo", "write the built-in molds to a folder", demoCmd})
}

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
