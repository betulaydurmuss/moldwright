package cast

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func write(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return "(" + err.Error() + ")"
	}
	return string(b)
}

func TestWrite(t *testing.T) {
	m := shop(t, "1.0.0")
	p := Build(m, answers())
	dir := filepath.Join(t.TempDir(), "new", "desk")
	if err := Write(dir, p, NewLock(m, p), false); err != nil {
		t.Fatal(err)
	}
	if got := read(t, dir, "svc/web-api.go"); got != "package web_api\n" {
		t.Errorf("svc: %q", got)
	}
	if info, err := os.Stat(filepath.Join(dir, "run.sh")); err != nil || runtime.GOOS != "windows" && info.Mode()&0o100 == 0 {
		t.Errorf("run.sh is not executable: %v", err)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "*-tmp")); len(left) > 0 {
		t.Errorf("left over: %v", left)
	}
	l, err := ReadLock(dir)
	if err != nil || l.Mold != "shop" || l.Version != "1.0.0" || l.Answers["project"] != "Order Desk" || len(l.Files) != 6 {
		t.Errorf("lock: %+v %v", l, err)
	}
	if _, there := l.Answers["docker"]; there {
		t.Error("the lock holds an answer nobody gave")
	}
}
