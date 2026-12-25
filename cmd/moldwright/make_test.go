package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewMoldIsClean(t *testing.T) {
	try(t, t.TempDir(), []use{
		{"new DIR/my-mold", 0, "moldwright serve"},
		{"check DIR/my-mold -fail-on info", 0, "nothing to improve"},
		{"new DIR/my-mold", 1, "is not empty"},
		{"new DIR/My_Mold", 1, "cannot name a mold"},
		{"pack DIR/my-mold -o DIR/m.zip", 0, "wrote"},
		{"pack DIR/my-mold -o DIR/m.zip", 1, "exist"},
		{"pack DIR/my-mold", 1, "say where"},
		{"test DIR/m.zip", 0, "0 failed"},
		{"pack DIR -o DIR/n.zip", 1, "no mold.json"},
	})
}

func TestCapture(t *testing.T) {
	dir := t.TempDir()
	try(t, dir, []use{
		{"cast static-site -set title=Harbour -o DIR/site", 0, "files in"},
		{"capture DIR/site -set title=Harbour -set nobody=Nowhere -o DIR/again", 0, `"Nowhere" was not found`},
		{"cast DIR/again -set title=Garden -set nobody=x -o DIR/garden", 0, "files in"},
		{"capture DIR/site -o DIR/x", 1, "what varies"},
		{"capture DIR/site -set title=Harbour -o DIR/again", 1, "not empty"},
		{"capture DIR/gone -set title=Harbour -o DIR/y", 1, "gone"},
	})
	b, err := os.ReadFile(filepath.Join(dir, "garden", "robots.txt"))
	if err != nil || string(b) != "User-agent: *\nAllow: /\nSitemap: https://garden.example/sitemap.xml\n" {
		t.Errorf("%q %v", b, err)
	}
}
