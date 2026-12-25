package tmpl

import (
	"strings"
	"testing"
)

// Every example in the table of filters must give the result beside it.
func TestFilterExamples(t *testing.T) {
	for _, f := range Filters {
		if !strings.Contains(f.Example, f.Name) || f.Help == "" {
			t.Errorf("%s: the example does not use it or the help is missing", f.Name)
		}
		v, _, err := eval(t, f.Example)
		if err != nil {
			t.Errorf("%s: %v", f.Name, err)
			continue
		}
		if s, err := Text(v); err != nil || s != f.Result {
			t.Errorf("%s: %q (%v), want %q", f.Example, s, err, f.Result)
		}
	}
}

func TestFilterRefusals(t *testing.T) {
	for _, src := range []string{
		`port | kebab`, `services | upper`, `project | replace("", "x")`, `project | indent(-1)`, `project | indent("a")`,
		`project | replace(1, 2)`, `project | join(",")`, `services | join(",")`, `services | sort`, `docker | count`, `port | first`, `port | split(",")`,
	} {
		if v, _, err := eval(t, src); err == nil {
			t.Errorf("%s gave %v", src, v)
		}
	}
}

func TestFiltersDoNotExplode(t *testing.T) {
	long := NewEnv(map[string]any{"s": strings.Repeat("a\n", 9000), "l": strings.Repeat("x", 9000)})
	for _, src := range []string{`s | indent(200)`, `s | prefix(l)`, `s | replace("a", l)`, `s | split("a") | join(l)`} {
		x, err := ParseExpr(src)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := long.Eval(x); err == nil || !strings.Contains(err.Error(), "too long") {
			t.Errorf("%s: %v", src, err)
		}
	}
}
