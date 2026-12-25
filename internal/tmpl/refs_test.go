package tmpl

import (
	"reflect"
	"testing"
)

func TestUses(t *testing.T) {
	tm, err := Parse("f", `{{ project.kebab }}
{{ for s in services }}{{ s.name }}{{ s }}{{ loop.index }}{{ end }}
{{ if license in ["mit", "isc"] or "a" == license }}{{ include "note" }}{{ end }}
{{ for x in hosts | sort }}{{ x }}{{ end }}{{ x | default(port) }}`)
	if err != nil {
		t.Fatal(err)
	}
	u := tm.Uses(nil)
	want := Uses{
		Refs: []Ref{{"project", "", 1}, {"services", "", 2}, {"services", "name", 2}, {"services", "", 2},
			{"license", "", 3}, {"license", "", 3}, {"hosts", "", 4}, {"x", "", 4}, {"port", "", 4}},
		Matches:  []Match{{"license", "mit", 3}, {"license", "isc", 3}, {"license", "a", 3}},
		Includes: []Include{{"note", 3}},
	}
	if !reflect.DeepEqual(u, want) {
		t.Fatalf("got  %+v\nwant %+v", u, want)
	}
	if got := u.Names(); len(got) != 6 {
		t.Fatalf("names: %v", got)
	}
}
