package report

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/betulaydurmuss/moldwright/internal/builtin"
	"github.com/betulaydurmuss/moldwright/internal/mold"
)

func open(t *testing.T, name string) *mold.Mold {
	t.Helper()
	m, err := builtin.Open(name)
	if err != nil || m == nil {
		t.Fatal(name, err)
	}
	return m
}

func has(t *testing.T, text string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(text, w) {
			t.Errorf("no %q in\n%s", w, text)
		}
	}
}

func isJSON(t *testing.T, text string) {
	t.Helper()
	if !json.Valid([]byte(text)) {
		t.Errorf("not JSON: %.200s", text)
	}
}

func TestShow(t *testing.T) {
	m := open(t, "go-service")
	var b strings.Builder
	if err := Show(&b, Table, m); err != nil {
		t.Fatal(err)
	}
	has(t, b.String(), "go-service 1.3.0", "14 questions", "needs an answer", "choice (memory, file)", "records (name, readonly)", "1 record", "computed:", "r in resources", "copied", `storage == "file"`)
	b.Reset()
	if err := Show(&b, JSON, m); err != nil {
		t.Fatal(err)
	}
	isJSON(t, b.String())
	b.Reset()
	_ = List(&b, Markdown, []Line{{"a_b", "1.0.0", "x"}})
	has(t, b.String(), `| a\_b | 1.0.0 | x |`)
}
