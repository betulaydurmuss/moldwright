package trial

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"go/format"
	"go/parser"
	"go/scanner"
	"go/token"
	"io"
	"path"
	"strings"
)

// Syntax reads a finished file the way its language would and returns the
// line and the reason if it cannot be read. Files of other languages pass.
func Syntax(name string, data []byte) (int, error) {
	switch strings.ToLower(path.Ext(name)) {
	case ".go":
		_, err := parser.ParseFile(token.NewFileSet(), "", data, parser.SkipObjectResolution)
		var list scanner.ErrorList
		if errors.As(err, &list) && len(list) > 0 {
			return list[0].Pos.Line, errors.New(list[0].Msg)
		}
		return 0, err
	case ".json":
		var v any
		err := json.Unmarshal(data, &v)
		var at *json.SyntaxError
		if errors.As(err, &at) {
			return lineAt(data, int(at.Offset)), err
		}
		return 0, err
	case ".xml", ".svg":
		d := xml.NewDecoder(bytes.NewReader(data))
		for {
			if _, err := d.Token(); errors.Is(err, io.EOF) {
				return 0, nil
			} else if err != nil {
				return lineAt(data, int(d.InputOffset())), errors.New(strings.TrimPrefix(err.Error(), "XML syntax error on "))
			}
		}
	case ".yml", ".yaml":
		for i, line := range bytes.Split(data, []byte("\n")) {
			indent := line[:len(line)-len(bytes.TrimLeft(line, " \t"))]
			if bytes.IndexByte(indent, '\t') >= 0 && len(indent) < len(line) {
				return i + 1, errors.New("YAML does not allow tabs as indent")
			}
		}
	}
	return 0, nil
}

func lineAt(b []byte, offset int) int {
	return 1 + bytes.Count(b[:min(max(offset, 0), len(b))], []byte("\n"))
}

// Untidy tells whether gofmt would change a Go file that can be read, and
// where first.
func Untidy(name string, data []byte) error {
	if path.Ext(name) != ".go" {
		return nil
	}
	want, err := format.Source(data)
	if err != nil || bytes.Equal(want, data) {
		return nil
	}
	a, b := strings.Split(string(data), "\n"), strings.Split(string(want), "\n")
	for i := range a {
		if i >= len(b) || a[i] != b[i] {
			return fmt.Errorf("gofmt would change line %d", i+1)
		}
	}
	return errors.New("gofmt would change its end")
}
