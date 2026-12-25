package tmpl

import (
	"slices"
	"testing"
)

// An else is there because of the conditions that did not hold.
func TestElseNamesItsConditions(t *testing.T) {
	tm, _ := Parse("f", `{{ if port == 1 }}a{{ else if none }}b{{ else }}c{{ end }}`)
	ps, err := Render(tm, NewEnv(answers), nil)
	if err != nil || len(ps) != 1 || !slices.Equal(ps[0].Why, []string{"port", "none"}) {
		t.Fatalf("%+v %v", ps, err)
	}
}
