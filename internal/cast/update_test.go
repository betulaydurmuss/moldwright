package cast

import (
	"os"
	"path/filepath"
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
