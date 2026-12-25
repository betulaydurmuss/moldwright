package trial

import (
	"strings"
	"testing"
)

func TestSyntax(t *testing.T) {
	for _, x := range []struct {
		name, data string
		line       int
		want       string
	}{
		{"a.go", "package a\n", 0, ""}, {"a.go", "package a\nfunc {\n", 2, "expected"}, {"a.json", `{"a": 1}`, 0, ""}, {"a.json", "{\n\"a\": 1,\n}", 3, "invalid character"},
		{"notes.txt", "{{{", 0, ""},
	} {
		line, err := Syntax(x.name, []byte(x.data))
		if (err != nil) != (x.want != "") || line != x.line || err != nil && !strings.Contains(err.Error(), x.want) {
			t.Errorf("%s %q: %d %v", x.name, x.data, line, err)
		}
	}
}
