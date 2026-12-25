package cast

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func castTo(t *testing.T, dir string) {
	t.Helper()
	m := shop(t, "1.0.0", "files/gone", "x", "files/gone2", "x", "files/both", "1\n", "files/mine", "1\n", "files/dropped", "1\n")
	p := Build(m, answers())
	if err := Write(dir, p, NewLock(m, p), false); err != nil {
		t.Fatal(err)
	}
}

func TestUpdate(t *testing.T) {
	dir := t.TempDir()
	castTo(t, dir)
	write(t, dir, "gone2", "edited")
	write(t, dir, "both", "edited")
	write(t, dir, "mine", "edited")
	if err := os.Remove(filepath.Join(dir, "dropped")); err != nil {
		t.Fatal(err)
	}
	newer := shop(t, "1.1.0", "files/both", "2\n", "files/mine", "1\n", "files/dropped", "2\n", "files/README.mold", "# {{ project | upper }}\n", "files/fresh", "x")
	plan, err := PlanUpdate(dir, newer, map[string]any{"docker": true})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range plan.Changes {
		if c.Action != Same {
			got = append(got, c.Action+" "+c.Path)
		}
	}
	want := "add Dockerfile, replace README, conflict both, deleted dropped, add fresh, remove gone, orphan gone2, keep mine"
	if s := strings.Join(got, ", "); s != want {
		t.Fatalf("plan: %s\nwant: %s", s, want)
	}
	if plan.From != "1.0.0" || plan.To != "1.1.0" || plan.Count(Add) != 2 {
		t.Errorf("plan: %+v", plan)
	}
	if err := plan.Apply(dir); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"README": "# ORDER DESK\n", "both": "edited", "both.mold-new": "2\n", "mine": "edited", "gone2": "edited", "fresh": "x"} {
		if got := read(t, dir, name); got != want {
			t.Errorf("%s: %q", name, got)
		}
	}
	if !strings.HasPrefix(read(t, dir, "gone"), "(") || !strings.HasPrefix(read(t, dir, "dropped"), "(") {
		t.Error("a file came back or was not removed")
	}
	// A second update has nothing left to do.
	plan, err = PlanUpdate(dir, newer, nil)
	if err != nil || plan.Count(Add)+plan.Count(Replace)+plan.Count(Remove)+plan.Count(Conflict) != 0 {
		t.Errorf("again: %+v %v", plan.Changes, err)
	}
}

func TestUpdateRefuses(t *testing.T) {
	dir := t.TempDir()
	if _, err := PlanUpdate(dir, shop(t, "1.0.0"), nil); err == nil || !strings.Contains(err.Error(), "not cast by moldwright") {
		t.Errorf("no lock: %v", err)
	}
	castTo(t, dir)
	other := shop(t, "1.0.0")
	other.Name = "blog"
	if _, err := PlanUpdate(dir, other, nil); err == nil || !strings.Contains(err.Error(), "cast from shop") {
		t.Errorf("other mold: %v", err)
	}
	write(t, dir, LockFile, `{"mold": "shop", "files": {"../../x": "1"}}`)
	if _, err := PlanUpdate(dir, shop(t, "1.0.0"), nil); err == nil || !strings.Contains(err.Error(), "leaves its folder") {
		t.Errorf("lock with a path outside: %v", err)
	}
	write(t, dir, LockFile, `{`)
	if _, _, err := Status(dir); err == nil {
		t.Error("read a broken lock")
	}
}

// Answers the mold no longer asks for are dropped and named.
func TestUpdateDropsAnswers(t *testing.T) {
	dir := t.TempDir()
	castTo(t, dir)
	b := read(t, dir, LockFile)
	write(t, dir, LockFile, strings.Replace(b, `"answers": {`, `"answers": {"colour": "red",`, 1))
	plan, err := PlanUpdate(dir, shop(t, "2.0.0"), nil)
	if err != nil || len(plan.Dropped) != 1 || plan.Dropped[0] != "colour" {
		t.Fatalf("%+v %v", plan, err)
	}
}

func TestStatus(t *testing.T) {
	dir := t.TempDir()
	castTo(t, dir)
	write(t, dir, "mine", "edited")
	if err := os.Remove(filepath.Join(dir, "both")); err != nil {
		t.Fatal(err)
	}
	l, cs, err := Status(dir)
	if err != nil || l.Mold != "shop" {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, c := range cs {
		got[c.Path] = c.Action
	}
	if got["mine"] != Edited || got["both"] != Missing || got["README"] != Untouched {
		t.Errorf("%v", got)
	}
}
