package trial

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/betulaydurmuss/moldwright/internal/mold"
)

func load(t *testing.T, questions string, files ...string) *mold.Mold {
	t.Helper()
	m := fstest.MapFS{"mold.json": {Data: []byte(`{"name": "m", "version": "1.0.0", "questions": [` + questions + `]}`)}}
	for i := 0; i < len(files); i += 2 {
		m[files[i]] = &fstest.MapFile{Data: []byte(files[i+1])}
	}
	out, err := mold.Load(m)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

const two = `{"name": "project", "type": "text", "required": true}, {"name": "a", "type": "bool"}, {"name": "b", "type": "bool"}`

func TestRunFindsAPair(t *testing.T) {
	// Only a and b together leave a comma too many.
	m := load(t, two, "files/x.json.mold", "[\n{{ if a }}\n1\n{{ end }}\n{{ if a and b }}\n,\n{{ end }}\n]\n", "samples/one.json", `{"project": "One"}`)
	r := Run(m)
	if len(r.Cases) != 6 || r.Failed != 1 || r.Combinations != 4 || r.Cut || r.Written["files/x.json.mold"] != 6 {
		t.Fatalf("%+v", r)
	}
	for _, c := range r.Cases {
		if both := c.Answers["a"] == true && c.Answers["b"] == true; c.OK == both {
			t.Errorf("%s: %+v", c.Name, c)
		}
		if !c.OK && (c.Problems[0].Kind != BadSyntax || c.Problems[0].Path != "x.json" || c.Problems[0].Line != 8) {
			t.Errorf("problem: %+v", c.Problems[0])
		}
	}
}

func TestRunMakesAnswersUp(t *testing.T) {
	r := Run(load(t, two+`, {"name": "mail", "type": "text", "required": true, "pattern": "[^ @]+@[^ @]+"}, {"name": "l", "type": "choice", "required": true, "options": ["mit"]}`))
	if r.Failed != 0 || r.Cases[0].Answers["project"] != "Sample Project" || r.Cases[0].Answers["mail"] != "a@example.com" || r.Cases[0].Answers["l"] != "mit" {
		t.Errorf("%+v", r.Cases)
	}
	r = Run(load(t, `{"name": "code", "type": "text", "required": true, "pattern": "Q[0-9]{7}"}`))
	if r.Failed != 1 || !strings.Contains(r.Cases[0].Problems[0].Message, "add a sample") {
		t.Errorf("%+v", r.Cases)
	}
}

// Remarks on layout do not fail a case.
func TestUntidyPasses(t *testing.T) {
	r := Run(load(t, two, "files/a.go.mold", "package a\nvar  x = 1\n"))
	if r.Failed != 0 || r.Cases[0].Problems[0].Kind != NotTidy {
		t.Errorf("%+v", r.Cases[0])
	}
}
