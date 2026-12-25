package tmpl

import (
	"errors"
	"strings"
	"testing"
)

func render(t *testing.T, src string) (string, error) {
	t.Helper()
	tm, err := Parse("t", src)
	if err != nil {
		return "", err
	}
	part, err := Parse("parts/note", "one\n\n{{ project }}\n")
	if err != nil {
		t.Fatal(err)
	}
	self, err := Parse("parts/self", `{{ include "self" }}`)
	if err != nil {
		t.Fatal(err)
	}
	ps, err := Render(tm, NewEnv(answers), map[string]*Template{"note": part, "self": self})
	return Join(ps), err
}

func TestTemplates(t *testing.T) {
	for src, want := range map[string]string{
		"plain":               "plain",
		"a {{ port }} b":      "a 8080 b",
		"{{# note }}x":        "x",
		"a\n  {{# it's }}\nb": "a\nb",
		"a\n{{ if docker }}\nb\n{{ else }}\nc\n{{ end }}\nd\n":                                       "a\nb\nd\n",
		"{{ if port == 1 }}a{{ else if docker }}b{{ else }}c{{ end }}":                               "b",
		"{{ if port == 1 }}a{{ end }}":                                                               "",
		"{{ for h in hosts }}{{ h }}{{ if not loop.last }}, {{ end }}{{ end }}":                      "a.example, b.example",
		"{{ for s in services }}\n{{ loop.index }}/{{ loop.count }} {{ s.name.upper }}\n{{ end }}\n": "1/2 API\n2/2 JOBS\n",
		"{{ for h in none }}x{{ else }}nobody{{ end }}":                                              "nobody",
		"run: ${{ matrix.go }} {{ port }}":                                                           "run: ${{ matrix.go }} 8080",
		`{{ "{{ x }}" }}`:                                                                            "{{ x }}",
		"a\n{{ raw }}\n{{ x }}\n{{ end }}\nb":                                                        "a\n{{ x }}\nb",
		"k:\n  {{ include \"note\" }}\nz":                                                            "k:\n  one\n\n  Order Desk\nz",
		`[{{ include "note" }}]`:                                                                     "[one\n\nOrder Desk\n]",
		"{{ if docker }}\r\nx\r\n{{ end }}\r\n":                                                      "x\r\n",
		"{{ if docker }}  {{ end }}\n":                                                               "  \n",
	} {
		if got, err := render(t, src); err != nil || got != want {
			t.Errorf("%q gave %q (%v), want %q", src, got, err, want)
		}
	}
}

func TestTemplateErrors(t *testing.T) {
	for src, want := range map[string]string{
		"a\nb {{ port":                                       "t:2: a tag starts",
		"a\n\n{{ }}":                                         "t:3: the tag is empty",
		"{{ if docker }}\n":                                  "t:1: {{ if }} is never closed",
		"\n{{ for h in hosts }}\n":                           "t:2: {{ for }} is never closed",
		"\n{{ end }}":                                        "t:2: {{ end }} closes nothing",
		"{{ if docker }}{{ else }}{{ else }}":                "nothing but {{ end }}",
		"{{ if docker }}{{ else port }}{{ end }}":            "stands alone or with an if",
		"{{ if }}{{ end }}":                                  "needs an expression",
		"{{ for x }}{{ end }}":                               "item in items",
		"{{ for h in hosts }}{{ else if docker }}{{ end }}":  "stands alone",
		"{{ include note }}":                                 "in quotes",
		"x\n{{ include \"gone\" }}":                          `t:2: there is no part "gone"`,
		"{{ include \"self\" }}":                             "without end",
		"{{ raw }} x":                                        "never closed",
		"x\n{{ hosts }}":                                     "t:2: a list cannot be printed",
		"{{ services | first }}":                             "a record cannot",
		"{{ for x in port }}{{ end }}":                       "only repeat over a list",
		"{{ if docker }}\n{{ if nope }}\n{{ end }}{{ end }}": `t:2: there is no "nope"`,
		strings.Repeat("{{ if docker }}", 200):               "nested too deep",
	} {
		_, err := render(t, src)
		var at *Error
		if err == nil || !errors.As(err, &at) || !strings.Contains(err.Error(), want) {
			t.Errorf("%.50q: %v, want %q", src, err, want)
		}
	}
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{"{{ if docker }}a{{ else }}b{{ end }}", "${{ x }}{{ raw }}{{ end }}", "{{ include \"note\" }}\n", "{{ hosts | join(\", \") }}"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		out, err := render(t, src)
		if err == nil && !strings.Contains(src, "{{") && out != src {
			t.Fatalf("%q became %q", src, out)
		}
	})
}
