package report

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/betulaydurmuss/moldwright/internal/builtin"
	"github.com/betulaydurmuss/moldwright/internal/check"
	"github.com/betulaydurmuss/moldwright/internal/mold"
	"github.com/betulaydurmuss/moldwright/internal/trial"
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

func TestFindingsAndTrials(t *testing.T) {
	m := open(t, builtin.Draft)
	tr := trial.Run(m)
	fs := check.Run(m, tr)
	var b strings.Builder
	_ = Findings(&b, Table, m.Name, fs)
	has(t, b.String(), "first-draft: ", " bad, ", "unknown-option", "mold.json", "more)")
	b.Reset()
	_ = Findings(&b, Markdown, m.Name, nil)
	has(t, b.String(), "# first-draft: nothing to improve")
	b.Reset()
	_ = Trials(&b, Table, tr, false)
	has(t, b.String(), "every pair of answers out of", "failed", "types=")
	b.Reset()
	good := open(t, "static-site")
	_ = Trials(&b, Table, trial.Run(good), true)
	has(t, b.String(), "0 failed", "harbour", "look=night")
	for _, f := range []func() error{
		func() error { return Trials(&b, JSON, tr, true) }, func() error { return Findings(&b, JSON, "", fs) },
		func() error { return Checks(&b, JSON) }, func() error { return Filters(&b, JSON) }, func() error { return List(&b, JSON, []Line{}) },
	} {
		b.Reset()
		if err := f(); err != nil {
			t.Error(err)
		}
		isJSON(t, b.String())
	}
	b.Reset()
	_ = Checks(&b, Table)
	_ = Filters(&b, Table)
	has(t, b.String(), "never-written", `"a.b.c" | replace(".", "/")`)
}
