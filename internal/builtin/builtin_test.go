package builtin

import (
	"os"
	"os/exec"
	"slices"
	"testing"

	"github.com/betulaydurmuss/moldwright/internal/cast"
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

func TestDraftShowsMistakes(t *testing.T) {
	m, err := Open(Draft)
	if err != nil {
		t.Fatal(err)
	}
	tr := trial.Run(m)
	var got []string
	for _, f := range check.Run(m, tr) {
		if !slices.Contains(got, f.Code) {
			got = append(got, f.Code)
		}
	}
	for _, want := range []string{
		"unknown-name", "asked-later", "unknown-option", "name-clash", "render-error", "broken-output", "unused-question", "unused-part",
		"idle-rule", "unrendered-tag", "secret-question", "plain-script", "no-samples", "no-help",
	} {
		if !slices.Contains(got, want) {
			t.Errorf("no %s in %v", want, got)
		}
	}
	if tr.Failed == 0 {
		t.Error("no trial failed")
	}
}

// What go-service makes has to build and pass its own tests.
func TestGoServiceBuilds(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the go command")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go command")
	}
	m, err := Open("go-service")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range m.Samples {
		t.Run(s.Name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			p := cast.Build(m, s.Answers)
			if err := cast.Write(dir, p, cast.NewLock(m, p), false); err != nil {
				t.Fatal(err)
			}
			for _, args := range [][]string{{"vet", "./..."}, {"test", "./..."}} {
				cmd := exec.Command(goTool, args...)
				cmd.Dir = dir
				cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOWORK=off")
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("go %v: %v\n%s", args, err, out)
				}
			}
		})
	}
}
