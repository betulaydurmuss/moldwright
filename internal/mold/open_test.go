package mold

import (
	"archive/zip"
	"bytes"
	"errors"
	"testing"
)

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
