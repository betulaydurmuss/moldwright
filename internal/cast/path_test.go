package cast

import (
	"strings"
	"testing"
)

func TestCheckPath(t *testing.T) {
	for _, p := range []string{"a", "cmd/shop/main.go", ".github/workflows/ci.yml", ".gitignore", "a b/c", "console.go", "[slug].tsx", "ş/ü.md"} {
		if err := CheckPath(p); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
	for _, p := range []string{
		"", "/etc/passwd", "../up", "a/../../b", "a//b", "a/", "./a", `a\b`, "c:/x", "a\nb", ".git/hooks/pre-commit", "sub/.GIT/config", "GIT~1/x",
		"nul", "a/COM1.txt", "aux .c", "a./b", "a /b", " a", "x\u202ey", "\xff", ".moldwright.json", ".MOLDWRIGHT.json", strings.Repeat("a", 241), "what?",
	} {
		if CheckPath(p) == nil {
			t.Errorf("%q was let through", p)
		}
	}
}
