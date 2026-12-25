package mold

import (
	"strings"
	"testing"
)

func TestMatch(t *testing.T) {
	for _, x := range []struct {
		glob, path string
		want       bool
	}{
		{"a/b.go", "a/b.go", true}, {"*.go", "b.go", true}, {"*.go", "a/b.go", false}, {"**/*.go", "b.go", true}, {"**/*.go", "a/b/c.go", true},
		{"docs/**", "docs/a/b", true}, {"docs/**", "doc/a", false}, {"a/**/z", "a/z", true}, {"a/**/z", "a/b/c/z", true}, {"a/**/z", "a/b/y", false},
		{"?.md", "a.md", true}, {"?.md", "ab.md", false}, {"*", "", true}, {"{{project.kebab}}.go", "{{project.kebab}}.go", true}, {"Ş*", "Şile", true},
	} {
		if got := Match(x.glob, x.path); got != x.want {
			t.Errorf("Match(%q, %q) = %v", x.glob, x.path, got)
		}
	}
	// A glob made to backtrack must not take long.
	if Match(strings.Repeat("*a", 200)+"b", strings.Repeat("a", 4000)) || Match(strings.Repeat("**/a/", 200)+"b", strings.Repeat("a/", 2000)+"c") {
		t.Error("matched")
	}
}
