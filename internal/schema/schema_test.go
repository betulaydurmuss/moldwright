package schema

import (
	"strings"
	"testing"
)

func describe(t *testing.T, questions string) *Description {
	t.Helper()
	d, err := Parse([]byte(`{"name": "m", "version": "1.0.0", "questions": [` + questions + `]}`))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestParse(t *testing.T) {
	d, err := Parse([]byte(`{"name": "web-shop", "version": "1.2.0-rc.1", "questions": [
	  {"name": "license", "type": "choice", "title": "License", "options": ["mit", {"value": "isc", "title": "ISC License"}]}],
	  "files": [{"match": "LICENSE.mold", "when": "license != \"none\""}, {"match": "s/*", "each": "l in license"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	q := d.Question("license")
	if q == nil || q.Label() != "License" || !q.Offers("isc") || q.Offers("bsd") || q.Options[1].Title != "ISC License" {
		t.Fatalf("question: %+v", q)
	}
	if v, x := d.Files[1].Loop(); v != "l" || x == nil || d.Files[0].Condition() == nil || d.Question("x") != nil {
		t.Fatalf("rules: %+v", d.Files)
	}
}

func TestParseErrors(t *testing.T) {
	q := func(s string) string { return `{"name": "m", "version": "1.0.0", "questions": [` + s + `]}` }
	for in, want := range map[string]string{
		"{\n\"name\": }":                                                  "line 2",
		`{"name": "m", "colour": 1}`:                                      `unknown field "colour"`,
		`{"name": "My Mold", "version": "1.0.0"}`:                         "small letters",
		`{"name": "m", "version": "one"}`:                                 "1.2.3",
		q("") + "x":                                                       "follows after",
		q(`{"name": "a-b", "type": "text"}`):                              "letters, digits and _",
		q(`{"name": "for", "type": "text"}`):                              "no word of the template",
		q(`{"name": "a", "type": "string"}`):                              `type "string"`,
		q(`{"name": "a", "type": "text"}, {"name": "a", "type": "text"}`): "asked twice",
		q(`{"name": "a", "type": "choice"}`):                              "needs options",
		q(`{"name": "a", "type": "choice", "options": ["x", "x"]}`):       "there twice",
		q(`{"name": "a", "type": "choice", "options": [{"valeu": "x"}]}`): "valeu",
		q(`{"name": "a", "type": "text", "options": ["x"]}`):              "only choice",
		q(`{"name": "a", "type": "records"}`):                             "need fields",
		q(`{"name": "a", "type": "text", "fields": [{}]}`):                "only records",
		q(`{"name": "a", "type": "records", "fields": [{"name": "b", "type": "records", "fields": [{"name": "c", "type": "text"}]}]}`): "a.b: records cannot hold",
		q(`{"name": "a", "type": "records", "fields": [{"name": "b", "type": "text", "when": "true"}]}`):                               "no when",
		q(`{"name": "a", "type": "number", "min": 3, "max": 1}`):                                                                       "min is larger",
		q(`{"name": "a", "type": "number", "pattern": "x"}`):                                                                           "pattern is for",
		q(`{"name": "a", "type": "text", "pattern": "("}`):                                                                             "pattern:",
		q(`{"name": "a", "type": "text", "when": "b |"}`):                                                                              "when:",
		q(`{"name": "a", "type": "bool", "computed": "x"}`):                                                                            "only text can be computed",
		q(`{"name": "a", "type": "text", "computed": "{{ x"}`):                                                                         "never ends",
		q(`{"name": "a", "type": "text", "default": "{{ if }}"}`):                                                                      "default:1",
		`{"name": "m", "version": "1.0.0", "files": [{"when": "true"}]}`:                                                               "match is missing",
		`{"name": "m", "version": "1.0.0", "files": [{"match": "a", "when": "("}]}`:                                                    "when:",
		`{"name": "m", "version": "1.0.0", "files": [{"match": "a", "each": "b"}]}`:                                                    "each:",
	} {
		if _, err := Parse([]byte(in)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", in, err, want)
		}
	}
	// Everything wrong is told at once.
	_, err := Parse([]byte(`{"name": "M", "version": "x", "questions": [{"name": "1", "type": "text"}]}`))
	if err == nil || strings.Count(err.Error(), "\n") != 2 {
		t.Errorf("want three messages: %v", err)
	}
}
