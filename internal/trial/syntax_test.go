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
		{"a.svg", "<svg><g/></svg>", 0, ""}, {"a.xml", "<a>\n<b></a>", 2, "element"}, {"a.yml", "a:\n  - b\n\n", 0, ""}, {"a.yaml", "a:\n\t- b\n", 2, "tabs"},
		{"notes.txt", "{{{", 0, ""},
	} {
		line, err := Syntax(x.name, []byte(x.data))
		if (err != nil) != (x.want != "") || line != x.line || err != nil && !strings.Contains(err.Error(), x.want) {
			t.Errorf("%s %q: %d %v", x.name, x.data, line, err)
		}
	}
}

func TestUntidy(t *testing.T) {
	if err := Untidy("a.go", []byte("package a\n\nvar  x = 1\n")); err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Errorf("%v", err)
	}
	if Untidy("a.go", []byte("package a\n\nvar x = 1\n")) != nil || Untidy("a.go", []byte("{")) != nil || Untidy("a.c", []byte("  x")) != nil {
		t.Error("complained")
	}
}
