package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func call(args ...string) (code int, stdout, stderr string) {
	var o, e bytes.Buffer
	code = run(args, &o, &e)
	return code, o.String(), e.String()
}

// demoDir writes the built-in molds and returns the folder.
func demoDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if code, _, stderr := call("demo", "-dir", dir); code != 0 {
		t.Fatal(stderr)
	}
	return dir
}

type use struct {
	args string
	code int
	want string
}

// try runs commands. DIR in the arguments stands for dir.
func try(t *testing.T, dir string, uses []use) {
	t.Helper()
	for _, c := range uses {
		args := strings.Fields(strings.ReplaceAll(c.args, "DIR", dir))
		if code, out, stderr := call(args...); code != c.code || !strings.Contains(out+stderr, c.want) {
			t.Errorf("%s: exit %d, no %q in %.400s%s", c.args, code, c.want, out, stderr)
		}
	}
}

func TestUsage(t *testing.T) {
	try(t, "", []use{
		{"version", 0, "moldwright dev"},
		{"", 2, "usage: moldwright <command>"},
		{"help", 2, "commands:"},
		{"nope", 2, `unknown command "nope"`},
		{"version -h", 0, "moldwright"},
	})
}

func TestDemoWritesOnce(t *testing.T) {
	dir := demoDir(t)
	if code, _, stderr := call("demo", "-dir", dir); code != 1 || !strings.Contains(stderr, "not empty") {
		t.Error(code, stderr)
	}
	if code, out, _ := call("check", filepath.Join(dir, "go-service")); code != 0 || !strings.Contains(out, "nothing to improve") {
		t.Error("the copy on disk differs")
	}
}
