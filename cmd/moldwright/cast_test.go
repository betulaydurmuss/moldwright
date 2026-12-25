package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/betulaydurmuss/moldwright/internal/builtin"
)

func write(t *testing.T, name, text string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestCastStatusUpdate(t *testing.T) {
	dir := demoDir(t)
	write(t, filepath.Join(dir, "a.json"), `{"project": "Tea Room", "docker": false}`)
	try(t, dir, []use{
		{"cast go-service -answers DIR/a.json -set port=9000 -dry-run", 0, "Dockerfile"},
		{"cast go-service -answers DIR/a.json -set port=9000 -o DIR/tea", 0, "go run ./cmd/tea-room"},
		{"status DIR/tea", 0, "12 files untouched"},
		{"update go-service DIR/tea", 0, "12 files same"},
	})
	write(t, filepath.Join(dir, "tea", "README.md"), "mine")
	write(t, filepath.Join(dir, "go-service", "files", "README.md.mold"), "# {{ project }}, newer\n")
	try(t, dir, []use{
		{"status DIR/tea", 0, "edited  README.md"},
		{"update DIR/go-service DIR/tea -set docker=yes -dry-run", 0, "conflict  README.md"},
		{"update DIR/go-service DIR/tea -set docker=yes", 0, "ending in .mold-new"},
		{"status DIR/tea", 0, "cast from go-service"},
	})
	for name, want := range map[string]string{"README.md": "mine", "README.md.mold-new": "# Tea Room, newer\n"} {
		if b, err := os.ReadFile(filepath.Join(dir, "tea", name)); err != nil || string(b) != want {
			t.Errorf("%s: %q %v", name, b, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "tea", "Dockerfile")); err != nil {
		t.Error(err)
	}
}

func TestCastWrong(t *testing.T) {
	dir := demoDir(t)
	write(t, filepath.Join(dir, "list.json"), "[]")
	try(t, dir, []use{
		{"cast go-service", 1, "say where with -o"},
		{"cast go-service -o DIR/x", 1, "project needs an answer"},
		{"cast go-service -set project", 2, "name=value"},
		{"cast go-service -answers DIR/list.json -o DIR/x", 1, "not a JSON object"},
		{"cast go-service -answers DIR/gone.json -o DIR/x", 1, "gone.json"},
		{"cast go-service -ask -answers - -o DIR/x", 1, "both read"},
		{"cast go-service -set project=x -o DIR/first-draft -set module=UPPER", 1, "does not fit"},
		{"update go-service DIR", 1, "not cast by moldwright"},
		{"status DIR", 1, "not cast by moldwright"},
	})
	if _, err := os.Stat(filepath.Join(dir, "x")); err == nil {
		t.Error("a failed cast left a folder")
	}
}

func TestInterview(t *testing.T) {
	m, err := builtin.Open("go-service")
	if err != nil {
		t.Fatal(err)
	}
	answers := map[string]any{"about": "Tea", "resources": []any{}, "license": "none"}
	var out strings.Builder
	// project (refused, then given), module, port (refused, then default),
	// storage, data, extras, docker, ci; nothing about the holder.
	in := "\n9lives\nTea Room\n\n80\n\nfile\n\n\nno\n\n"
	if err := interview(m, answers, strings.NewReader(in), &out); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if answers["project"] != "Tea Room" || answers["storage"] != "file" || answers["docker"] != false || answers["port"] != nil {
		t.Errorf("%v", answers)
	}
	for _, want := range []string{"that must not be empty", "that does not fit", "Module path [example.com/tea-room]", "Storage (memory, file) [memory]", "Data file [tea-room.json]", "[health, logging]"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no %q in %s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "Copyright") {
		t.Error("asked for a holder without a license")
	}
	if err := interview(m, map[string]any{}, strings.NewReader("x\n"), &out); err == nil || !strings.Contains(err.Error(), "ended before") {
		t.Errorf("%v", err)
	}
}
