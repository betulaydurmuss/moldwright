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
