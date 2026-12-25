package cast

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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
	if err := Write(dir, p, NewLock(m, p), false); !errors.Is(err, ErrExists) || !strings.Contains(err.Error(), "update") {
		t.Errorf("twice: %v", err)
	}
}

func TestWriteDoesNotOverwrite(t *testing.T) {
	m := shop(t, "1.0.0")
	p := Build(m, answers())
	dir := t.TempDir()
	write(t, dir, "README", "mine")
	write(t, dir, "run.sh", "echo\n") // the same text is not in the way
	if err := Write(dir, p, NewLock(m, p), false); !errors.Is(err, ErrExists) || !strings.HasSuffix(err.Error(), ": README") {
		t.Fatalf("%v", err)
	}
	if read(t, dir, "README") != "mine" || !strings.HasPrefix(read(t, dir, "pixel.png"), "(") {
		t.Error("something was written")
	}
	if err := Write(dir, p, NewLock(m, p), true); err != nil || read(t, dir, "README") != "# Order Desk\n" {
		t.Errorf("force: %v", err)
	}
	bad := Build(m, nil)
	if err := Write(dir, bad, NewLock(m, bad), true); err == nil {
		t.Error("wrote a project with problems")
	}
}

// A link in the target must not lead a write out of it.
func TestWriteStaysInside(t *testing.T) {
	outside, dir := t.TempDir(), t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, "svc")); err != nil {
		t.Skip("no links here:", err)
	}
	m := shop(t, "1.0.0")
	p := Build(m, answers())
	if err := Write(dir, p, NewLock(m, p), true); err == nil {
		t.Error("wrote through a link")
	}
	if left, _ := os.ReadDir(outside); len(left) > 0 {
		t.Errorf("outside: %v", left)
	}
}

func TestZip(t *testing.T) {
	m := shop(t, "1.0.0")
	p := Build(m, answers())
	var buf bytes.Buffer
	if err := Zip(&buf, "desk", p, NewLock(m, p)); err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil || len(z.File) != 7 || z.File[0].Name != "desk/README" || z.File[6].Name != "desk/.moldwright.json" {
		t.Fatalf("%v", err)
	}
	if z.File[3].Mode()&0o100 == 0 {
		t.Error("run.sh is not executable")
	}
	if Zip(&buf, "x", Build(m, nil), nil) == nil {
		t.Error("zipped a project with problems")
	}
}
