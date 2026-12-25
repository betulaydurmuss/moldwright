package mold

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPackAndOpen(t *testing.T) {
	var buf bytes.Buffer
	if err := Pack(&buf, files()); err != nil {
		t.Fatal(err)
	}
	want, _ := Load(files())
	m, err := Zip(buf.Bytes())
	if err != nil || m.Hash != want.Hash {
		t.Fatalf("read back: %v", err)
	}
	dir := t.TempDir()
	name := filepath.Join(dir, "m.zip")
	if err := os.WriteFile(name, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if m, err := Open(name); err != nil || m.Name != "shop" {
		t.Errorf("open zip: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, DescriptionFile), []byte(desc), 0o600); err != nil {
		t.Fatal(err)
	}
	if m, err := Open(dir); err != nil || m.Name != "shop" {
		t.Errorf("open folder: %v", err)
	}
	if _, err := Open(filepath.Join(dir, "gone")); err == nil {
		t.Error("opened nothing")
	}
}

// Zip files of a repository hold everything in one folder.
func TestZipWithAFolder(t *testing.T) {
	make := func(names ...string) []byte {
		var buf bytes.Buffer
		z := zip.NewWriter(&buf)
		for _, n := range names {
			w, _ := z.Create(n)
			_, _ = w.Write([]byte(desc))
		}
		_ = z.Close()
		return buf.Bytes()
	}
	if m, err := Zip(make("shop-main/mold.json")); err != nil || m.Name != "shop" {
		t.Errorf("one folder: %v", err)
	}
	for _, b := range [][]byte{make("a/mold.json", "b/mold.json"), make("a/b/mold.json")} {
		if _, err := Zip(b); !errors.Is(err, ErrNoMold) {
			t.Errorf("%v", err)
		}
	}
	if _, err := Zip([]byte("hello")); err == nil {
		t.Error("read a zip that is none")
	}
}
