package builtin

import (
	"testing"

	"github.com/betulaydurmuss/moldwright/internal/check"
	"github.com/betulaydurmuss/moldwright/internal/trial"
)

// The molds to use have to pass every check moldwright knows.
func TestMoldsAreClean(t *testing.T) {
	for _, name := range Names {
		m, err := Open(name)
		if err != nil || m.Name != name {
			t.Fatalf("%s: %v", name, err)
		}
		tr := trial.Run(m)
		for _, f := range check.Run(m, tr) {
			t.Errorf("%s: %s %s:%d %s (%s)", name, f.Code, f.File, f.Line, f.Message, f.Case)
		}
		if tr.Failed > 0 || len(tr.Cases) < 5 {
			t.Errorf("%s: %d of %d trials failed", name, tr.Failed, len(tr.Cases))
		}
	}
	if m, err := Open("nothing"); m != nil || err != nil {
		t.Error("opened a mold that is not there")
	}
}
