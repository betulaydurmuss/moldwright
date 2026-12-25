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
		"a\n{{ if docker }}\nb\n{{ else }}\nc\n{{ end }}\nd\n":         "a\nb\nd\n",
		"{{ if port == 1 }}a{{ else if docker }}b{{ else }}c{{ end }}": "b",
		"{{ if port == 1 }}a{{ end }}":                                 "",
		`{{ "{{ x }}" }}`:                                              "{{ x }}",
		"{{ if docker }}\r\nx\r\n{{ end }}\r\n":                        "x\r\n",
		"{{ if docker }}  {{ end }}\n":                                 "  \n",
	} {
		if got, err := render(t, src); err != nil || got != want {
			t.Errorf("%q gave %q (%v), want %q", src, got, err, want)
		}
	}
}

func TestTemplateErrors(t *testing.T) {
	for src, want := range map[string]string{
		"a\nb {{ port":                            "t:2: a tag starts",
		"a\n\n{{ }}":                              "t:3: the tag is empty",
		"{{ if docker }}\n":                       "t:1: {{ if }} is never closed",
		"\n{{ end }}":                             "t:2: {{ end }} closes nothing",
		"{{ if docker }}{{ else }}{{ else }}":     "nothing but {{ end }}",
		"{{ if docker }}{{ else port }}{{ end }}": "stands alone or with an if",
		"{{ if }}{{ end }}":                       "needs an expression",
		"x\n{{ hosts }}":                          "t:2: a list cannot be printed",
		"{{ services | first }}":                  "a record cannot",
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
