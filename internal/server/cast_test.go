package server

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"

	"github.com/betulaydurmuss/moldwright/internal/cast"
	"github.com/betulaydurmuss/moldwright/internal/diff"
)

func TestCast(t *testing.T) {
	s := newServer(t, nil)
	var p cast.Project
	into(t, do(s, "POST", "/api/molds/m1/cast", `{"project": "Tea Room", "docker": false}`), &p)
	if len(p.Problems) != 0 || p.Values["module"] != "example.com/tea-room" || len(p.Files) < 10 || len(p.Files[0].Pieces) == 0 {
		t.Errorf("%+v", p.Problems)
	}
	into(t, do(s, "POST", "/api/molds/m1/cast", `{}`), &p)
	if len(p.Problems) == 0 {
		t.Error("no problem without a name")
	}
	if w := do(s, "POST", "/api/molds/m1/cast", `[1]`); w.Code != 400 {
		t.Errorf("no object: %d", w.Code)
	}
	if w := do(s, "POST", "/api/molds/m9/cast", `{}`); w.Code != 404 {
		t.Errorf("no mold: %d", w.Code)
	}
}

func TestZip(t *testing.T) {
	s := newServer(t, nil)
	w := do(s, "POST", "/api/molds/m1/zip", `{"project": "Tea Room"}`)
	z, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if err != nil || !strings.HasPrefix(z.File[0].Name, "tea-room/") || !strings.Contains(w.Header().Get("Content-Disposition"), `"tea-room.zip"`) {
		t.Fatalf("%v %v", err, w.Header())
	}
	if w := do(s, "POST", "/api/molds/m1/zip", `{}`); w.Code != 422 || !strings.Contains(w.Body.String(), "needs an answer") {
		t.Errorf("%d", w.Code)
	}
}

func TestCompare(t *testing.T) {
	s := newServer(t, nil)
	var c struct {
		Files     []diff.File
		ProblemsB []cast.Problem
	}
	into(t, do(s, "POST", "/api/compare", `{"a": {"mold": "m1", "answers": {"project": "x"}}, "b": {"mold": "m1", "answers": {"project": "x", "ci": false}}}`), &c)
	n := 0
	for _, f := range c.Files {
		if f.Status == "removed" && f.Path == ".github/workflows/ci.yml" {
			n++
		}
	}
	if n != 1 || len(c.ProblemsB) != 0 {
		t.Errorf("%+v", c)
	}
	if w := do(s, "POST", "/api/compare", `{"a": {"mold": "m1"}, "b": {"mold": "m9"}}`); w.Code != 404 {
		t.Errorf("%d", w.Code)
	}
}
