package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"strings"

	"github.com/betulaydurmuss/moldwright/internal/builtin"
	"github.com/betulaydurmuss/moldwright/internal/mold"
	"github.com/betulaydurmuss/moldwright/internal/report"
)

// openMold reads a mold named on the command line: a folder or zip, or the
// name of a built-in mold.
func openMold(name string) (*mold.Mold, error) {
	if !strings.ContainsAny(name, `./\`) {
		if m, err := builtin.Open(name); m != nil || err != nil {
			return m, err
		}
	}
	m, err := mold.Open(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%s is no folder, no zip file and no built-in mold; see moldwright list", name)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return m, nil
}

// setFlag collects -set name=value.
type setFlag map[string]any

func (s setFlag) String() string { return "" }

func (s setFlag) Set(v string) error {
	name, value, ok := strings.Cut(v, "=")
	if !ok || name == "" {
		return errors.New("write it as name=value")
	}
	s[name] = value
	return nil
}

// answersFrom merges a file of answers with those set one by one, which
// win.
func answersFrom(file string, set setFlag, stdin io.Reader) (map[string]any, error) {
	out := map[string]any{}
	if file != "" {
		var b []byte
		var err error
		if file == "-" {
			b, err = io.ReadAll(io.LimitReader(stdin, 1<<20))
		} else {
			b, err = os.ReadFile(file) //nolint:gosec // reading the file the user named is the point
		}
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(b, &out); err != nil || out == nil {
			return nil, fmt.Errorf("%s: this is not a JSON object of answers", file)
		}
	}
	maps.Copy(out, set)
	return out, nil
}

func formatFlag(fs *flags) *string {
	return fs.String("format", "table", "output: table, json or markdown")
}

// parse reads flags and checks that n files follow.
func parse(fs *flags, args []string, n int) error {
	if err := fs.read(args); err != nil {
		return err
	}
	if len(fs.args) != n {
		fs.Usage()
		return errUsage
	}
	if f := fs.Lookup("format"); f != nil {
		return report.CheckFormat(f.Value.String())
	}
	return nil
}
