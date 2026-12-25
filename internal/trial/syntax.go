package trial

import (
	"bytes"
	"encoding/json"
	"errors"
	"go/parser"
	"go/scanner"
	"go/token"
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
	}
	return 0, nil
}

func lineAt(b []byte, offset int) int {
	return 1 + bytes.Count(b[:min(max(offset, 0), len(b))], []byte("\n"))
}
