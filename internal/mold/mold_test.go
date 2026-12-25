package mold

import (
	"strings"
	"testing"
	"testing/fstest"
)

const desc = `{"name": "shop", "version": "1.0.0", "questions": [{"name": "project", "type": "text"}, {"name": "services", "type": "list"}],
 "files": [{"match": "svc.go", "each": "s in services", "as": "svc/{{ s | kebab }}.go"}, {"match": "**/*.sh", "executable": true}]}`

func files(extra ...string) fstest.MapFS {
	m := fstest.MapFS{
		"mold.json": {Data: []byte(desc)}, "files/a.txt.mold": {Data: []byte("{{ project }}\n")}, "files/svc.go.mold": {Data: []byte("package {{ s }}")},
		"files/bin/run.sh": {Data: []byte("echo {{ no }}\n")}, "files/logo.png": {Data: []byte{0x89, 0, 1}}, "files/.git/config": {Data: []byte("x")},
		"parts/note.mold": {Data: []byte("hi")}, "samples/small.json": {Data: []byte(`{"project": "x"}`)}, "README.md": {Data: []byte("about")},
	}
	for i := 0; i < len(extra); i += 2 {
		m[extra[i]] = &fstest.MapFile{Data: []byte(extra[i+1])}
	}
	return m
}

func TestLoad(t *testing.T) {
	m, err := Load(files())
	if err != nil || len(m.Broken) != 0 {
		t.Fatal(err, m.Broken)
	}
	var names []string
	for _, f := range m.Files {
		names = append(names, f.Source)
	}
	if got := strings.Join(names, " "); got != "a.txt.mold bin/run.sh logo.png svc.go.mold" {
		t.Errorf("files: %s", got)
	}
	if m.Files[0].Template == nil || m.Files[1].Template != nil || !m.Files[1].Rules[0].Executable || m.Files[3].Scope()["s"] != "services" {
		t.Error("templates or rules are wrong")
	}
	if m.Included["note"] == nil || len(m.Samples) != 1 || m.Samples[0].Name != "small" || m.Samples[0].Answers["project"] != "x" {
		t.Errorf("parts and samples: %+v", m.Samples)
	}
	again, _ := Load(files())
	other, _ := Load(files("files/new", ""))
	if again.Hash != m.Hash || other.Hash == m.Hash {
		t.Error("the hash does not follow the content")
	}
	if Lines(m.Files[0].Data) != 1 || Lines(m.Files[2].Data) != 0 || Lines([]byte("a\nb")) != 2 {
		t.Error("lines")
	}
}

// A mold with broken templates can still be looked at.
func TestLoadKeepsBrokenTemplates(t *testing.T) {
	m, err := Load(files("files/bad.mold", "a\n{{ if }}", "files/latin.mold", "\xff", "samples/odd.json", "[1]", "files/{{ x.mold", ""))
	if err != nil || len(m.Broken) != 4 {
		t.Fatalf("%v %v", err, m)
	}
}
