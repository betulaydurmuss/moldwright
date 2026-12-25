package schema

import (
	"strings"
	"testing"
)

func TestResolve(t *testing.T) {
	d := describe(t, `{"name": "project", "type": "text", "required": true},
	 {"name": "module", "type": "text", "default": "example.com/{{ project | kebab }}"},
	 {"name": "docker", "type": "bool", "default": true},
	 {"name": "port", "type": "number", "default": 8080, "when": "docker"},
	 {"name": "image", "type": "text", "computed": "{{ project | kebab }}:{{ port }}"},
	 {"name": "note", "type": "text"}`)
	r := d.Resolve(map[string]any{"project": "Order Desk"})
	if len(r.Problems) != 0 || r.Values["module"] != "example.com/order-desk" || r.Values["image"] != "order-desk:8080" {
		t.Fatalf("%+v", r)
	}
	var sources []string
	for _, s := range r.States {
		sources = append(sources, s.Source)
	}
	if got := strings.Join(sources, " "); got != "answer default default default computed empty" {
		t.Errorf("sources: %s", got)
	}
	// An answer to a question that is not asked is not used.
	r = d.Resolve(map[string]any{"project": "x", "docker": "no", "port": "1"})
	if r.Values["port"] != 0.0 || r.States[3].Source != Skipped || len(r.Problems) != 0 {
		t.Errorf("skipped: %+v", r.States[3])
	}
}

func TestResolveProblems(t *testing.T) {
	d := describe(t, `{"name": "project", "type": "text", "required": true}, {"name": "port", "type": "number", "max": 5, "default": 9},
	 {"name": "early", "type": "text", "default": "{{ later }}"}, {"name": "later", "type": "text"},
	 {"name": "odd", "type": "bool", "when": "project < 1"}, {"name": "sum", "type": "text", "computed": "x"}`)
	r := d.Resolve(map[string]any{"projcet": "x", "sum": "y", "zz": 1.0, "later": nil})
	var all strings.Builder
	for _, p := range r.Problems {
		all.WriteString(p.Error() + "\n")
	}
	for _, want := range []string{
		"project needs an answer", "port has a default that has to be at most 5", `early has a default that cannot be worked out: there is no "later"`, "odd when: only numbers",
		"projcet is not a question of this mold; is it project?", "sum is computed", "zz is not a question of this mold\n",
	} {
		if !strings.Contains(all.String(), want) {
			t.Errorf("missing %q in\n%s", want, all.String())
		}
	}
	if len(r.Problems) != 7 {
		t.Errorf("%d problems", len(r.Problems))
	}
}
