package server

import (
	"strings"
	"testing"

	"github.com/betulaydurmuss/moldwright/internal/mold"
	"github.com/betulaydurmuss/moldwright/internal/store"
)

func TestView(t *testing.T) {
	s := newServer(t, nil)
	var v struct {
		Info    store.Info
		Files   []SourceFile
		Samples []mold.Sample
		Trials  struct{ Cases []any }
	}
	into(t, do(s, "GET", "/api/molds/m1", ""), &v)
	if v.Info.Name != "go-service" || len(v.Samples) != 2 || len(v.Trials.Cases) < 5 {
		t.Fatalf("%+v", v.Info)
	}
	byPath := map[string]SourceFile{}
	for _, f := range v.Files {
		byPath[f.Path] = f
	}
	if f := byPath["files/internal/api/resource.go.mold"]; f.Each != "r in resources" || !f.Template || f.Refs[0].Name != "resources" {
		t.Errorf("%+v", f.Refs)
	}
	if f := byPath["parts/handler.mold"]; len(f.Refs) == 0 || byPath["files/Dockerfile.mold"].When[0] != "docker" || byPath["files/.dockerignore"].Refs[0].Name != "docker" {
		t.Errorf("%+v", f)
	}
	if w := do(s, "GET", "/api/molds/m9", ""); w.Code != 404 {
		t.Errorf("missing: %d", w.Code)
	}
}

func TestReportAndPack(t *testing.T) {
	s := newServer(t, nil)
	w := do(s, "GET", "/api/molds/m2/report", "")
	if !strings.Contains(w.Body.String(), "# first-draft") || !strings.Contains(w.Header().Get("Content-Disposition"), "first-draft-findings.md") {
		t.Errorf("%v", w.Header())
	}
	if do(s, "GET", "/api/molds/m2/report?format=xml", "").Code != 400 || do(s, "GET", "/api/molds/m2/report?format=json", "").Code != 200 {
		t.Error("formats")
	}
	m, err := mold.Zip(do(s, "GET", "/api/molds/m1/pack", "").Body.Bytes())
	if err != nil || m.Name != "go-service" {
		t.Errorf("pack: %v", err)
	}
}
