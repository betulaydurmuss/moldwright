package check

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/betulaydurmuss/moldwright/internal/mold"
	"github.com/betulaydurmuss/moldwright/internal/trial"
)

const project = `{"name": "project", "type": "text", "title": "Name", "required": true}`

func look(t *testing.T, questions, rules string, files ...string) []Finding {
	t.Helper()
	m := fstest.MapFS{
		"mold.json":          {Data: []byte(`{"name": "m", "version": "1.0.0", "questions": [` + questions + `], "files": [` + rules + `]}`)},
		"files/README.mold":  {Data: []byte("{{ project }}\n")},
		"samples/first.json": {Data: []byte(`{"project": "One"}`)},
	}
	for i := 0; i < len(files); i += 2 {
		if files[i+1] == "-" {
			delete(m, files[i])
			continue
		}
		m[files[i]] = &fstest.MapFile{Data: []byte(files[i+1])}
	}
	out, err := mold.Load(m)
	if err != nil {
		t.Fatal(err)
	}
	return Run(out, trial.Run(out))
}

func TestCleanMold(t *testing.T) {
	if fs := look(t, project, ""); len(fs) != 0 || Worst(fs) != "" {
		t.Fatalf("%+v", fs)
	}
}

// Each mold here has one mistake and must get exactly that finding.
func TestFindings(t *testing.T) {
	const docker = `, {"name": "docker", "type": "bool", "title": "Docker"}`
	const license = `, {"name": "license", "type": "choice", "title": "License", "options": ["mit", "isc"]}`
	for _, x := range []struct {
		code, questions, rules string
		files                  []string
		place                  string
	}{
		{"template-error", project, "", []string{"files/a.mold", "x\n{{ if }}"}, "files/a.mold:2"},
		{"unknown-name", project, "", []string{"files/a.mold", "\n{{ projct }}"}, "files/a.mold:2"},
		{"unknown-name", project, "", []string{"files/{{projct}}.mold", ""}, "files/{{projct}}.mold:0"},
		{"unknown-name", project + `, {"name": "svc", "type": "records", "title": "S", "fields": [{"name": "id", "type": "text"}]}`, "",
			[]string{"files/a.mold", "{{ for s in svc }}{{ s.name }}{{ end }}"}, "files/a.mold:1"},
		{"asked-later", `{"name": "early", "type": "text", "title": "E", "default": "{{ project }}"}, ` + project, "", []string{"files/a.mold", "{{ early }}"}, "mold.json:0"},
		{"unknown-part", project, "", []string{"files/a.mold", `{{ include "x" }}`}, "files/a.mold:1"},
		{"unknown-option", project + license, "", []string{"files/a.mold", `{{ if license == "bsd" }}{{ end }}`}, "files/a.mold:1"},
		{"bad-answers", project + `, {"name": "port", "type": "number", "title": "P", "default": 9, "max": 5}`, "", []string{"files/a.mold", "{{ port }}"}, "mold.json:0"},
		{"bad-answers", project, "", []string{"samples/second.json", `{"project": 5}`}, "samples/second.json:0"},
		{"bad-path", project + docker, "", []string{"files/{{docker.quote}}.mold", ""}, "files/{{docker.quote}}.mold:0"},
		{"name-clash", project, "", []string{"files/readme", ""}, "files/readme:0"},
		{"render-error", project + `, {"name": "l", "type": "list", "title": "L", "default": ["a"]}`, "", []string{"files/a.mold", "{{ l | first }}"}, "files/a.mold:1"},
		{"broken-output", project + docker, "", []string{"files/a.json.mold", "[1\n{{ if docker }}\n, 2,\n{{ end }}\n]"}, "files/a.json.mold:5"},
		{"unused-question", project + docker, "", nil, "mold.json:0"},
		{"unused-part", project, "", []string{"parts/x", "y"}, "parts/x:0"},
		{"idle-rule", project, `{"match": "gone/**", "executable": true}`, nil, "mold.json:0"},
		{"never-written", project, `{"match": "a", "when": "project == \"no\""}`, []string{"files/a", ""}, "files/a:0"},
		{"unrendered-tag", project, "", []string{"files/a", "x\n${{ project }}\n{{ project }}"}, "files/a:3"},
		{"secret-question", project + `, {"name": "db_password", "type": "text", "title": "P"}`, "", []string{"files/a.mold", "{{ db_password }}"}, "mold.json:0"},
		{"plain-script", project, "", []string{"files/run.sh", "#!/bin/sh\n"}, "files/run.sh:0"},
		{"untidy-go", project, "", []string{"files/a.go", "package a\nvar  x int\n"}, "files/a.go:0"},
		{"no-samples", project, "", []string{"samples/first.json", "-"}, "samples:0"},
		{"no-help", project + `, {"name": "docker", "type": "bool"}`, "", []string{"files/a.mold", "{{ docker }}"}, "mold.json:0"},
	} {
		fs := look(t, x.questions, x.rules, x.files...)
		if len(fs) != 1 || fs[0].Code != x.code {
			t.Errorf("%s: %+v", x.code, fs)
			continue
		}
		file, line, _ := strings.Cut(x.place, ":")
		if fs[0].File != file || line != string(rune('0'+fs[0].Line)) || fs[0].Message == "" {
			t.Errorf("%s is at %s:%d, want %s", x.code, fs[0].File, fs[0].Line, x.place)
		}
	}
}

func TestCatalog(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range Checks {
		if seen[c.Code] || c.Title == "" || c.Why == "" || c.Fix == "" || !slices.Contains([]string{Bad, Warn, Info}, c.Level) {
			t.Errorf("%+v", c)
		}
		seen[c.Code] = true
	}
	for kind, code := range codeOf {
		if !seen[code] {
			t.Errorf("%s has no entry %s", kind, code)
		}
	}
	if Worst([]Finding{{Check: ByCode("no-help")}, {Check: ByCode("idle-rule")}}) != Warn {
		t.Error("worst")
	}
}
