package tmpl

import (
	"slices"
	"strings"
	"testing"
)

func TestPiecesKnowTheirOrigin(t *testing.T) {
	tm, err := Parse("f", "x\n{{ if docker }}\n{{ for s in services }}\n{{ s.name }}\n{{ end }}\n{{ end }}\n{{ include \"note\" }}\n")
	if err != nil {
		t.Fatal(err)
	}
	part, _ := Parse("parts/note", "p\n{{ project.kebab }}")
	ps, err := Render(tm, NewEnv(answers), map[string]*Template{"note": part})
	if err != nil {
		t.Fatal(err)
	}
	find := func(text string) Piece {
		i := slices.IndexFunc(ps, func(p Piece) bool { return p.Text == text })
		if i < 0 {
			t.Fatalf("no piece %q in %+v", text, ps)
		}
		return ps[i]
	}
	if p := find("jobs"); p.Line != 4 || !slices.Equal(p.From, []string{"services"}) || !slices.Equal(p.Why, []string{"docker", "services"}) {
		t.Errorf("a value in a loop: %+v", p)
	}
	if p := find("order-desk"); p.File != "parts/note" || p.Line != 2 || len(p.Why) != 0 {
		t.Errorf("a value in a part: %+v", p)
	}
	if p := find("x\n"); p.Line != 1 || p.From != nil || p.Why != nil {
		t.Errorf("fixed text: %+v", p)
	}
}

// An else is there because of the conditions that did not hold.
func TestElseNamesItsConditions(t *testing.T) {
	tm, _ := Parse("f", `{{ if port == 1 }}a{{ else if none }}b{{ else }}c{{ end }}`)
	ps, err := Render(tm, NewEnv(answers), nil)
	if err != nil || len(ps) != 1 || !slices.Equal(ps[0].Why, []string{"port", "none"}) {
		t.Fatalf("%+v %v", ps, err)
	}
}

func TestRenderingEnds(t *testing.T) {
	many := make([]any, 1000)
	for i := range many {
		many[i] = strings.Repeat("x", 100)
	}
	env := NewEnv(map[string]any{"m": many})
	for _, src := range []string{
		"{{ for a in m }}{{ for b in m }}{{ for c in m }}{{ end }}{{ end }}{{ end }}",
		"{{ for a in m }}{{ for b in m }}{{ b }}{{ end }}{{ end }}",
	} {
		tm, err := Parse("f", src)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Render(tm, env, nil); err == nil {
			t.Errorf("%s ran to its end", src)
		}
	}
}
