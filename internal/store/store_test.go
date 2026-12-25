package store

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/betulaydurmuss/moldwright/internal/mold"
)

func load(t *testing.T, version string) *mold.Mold {
	t.Helper()
	m, err := mold.Load(fstest.MapFS{
		"mold.json": {Data: []byte(`{"name": "m", "version": "` + version + `", "questions": [{"name": "a", "type": "bool"}]}`)}, "files/x.mold": {Data: []byte("{{ b }}")}})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestAdd(t *testing.T) {
	s := NewSet()
	changes, cancel := s.Subscribe()
	info, err := s.Add(load(t, "1.0.0"), "upload", nil)
	if err != nil || info.ID != "m1" || info.Title != "m" || info.Bad != 1 || info.Warn != 1 || info.Info != 2 || info.Failed != info.Trials {
		t.Fatalf("%+v %v", info, err)
	}
	select {
	case <-changes:
	default:
		t.Error("nobody was told")
	}
	cancel()
	if e := s.Get("m1"); e == nil || e.Mold.Name != "m" || s.Get("m2") != nil || len(s.Infos()) != 1 {
		t.Error("get")
	}
	for range MaxMolds - 1 {
		if _, err := s.Add(load(t, "1.0.0"), "", nil); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Add(load(t, "1.0.0"), "", nil); !errors.Is(err, ErrFull) {
		t.Errorf("full: %v", err)
	}
}

func TestRefresh(t *testing.T) {
	s := NewSet()
	now, broken := load(t, "1.0.0"), error(nil)
	if _, err := s.Add(now, "folder", func() (*mold.Mold, error) { return now, broken }); err != nil {
		t.Fatal(err)
	}
	changes, cancel := s.Subscribe()
	defer cancel()
	told := func() bool {
		select {
		case <-changes:
			return true
		default:
			return false
		}
	}
	if s.Refresh(); told() {
		t.Error("told about nothing")
	}
	now = load(t, "1.1.0")
	if s.Refresh(); !told() || s.Get("m1").Info.Version != "1.1.0" || s.Get("m1").Info.Revision != 2 {
		t.Errorf("changed: %+v", s.Infos())
	}
	broken = errors.New("mold.json: line 3")
	if s.Refresh(); !told() || s.Get("m1").Info.Version != "1.1.0" || !strings.Contains(s.Get("m1").Info.Error, "line 3") {
		t.Errorf("broken: %+v", s.Infos())
	}
	if s.Refresh(); told() {
		t.Error("told twice about the same mistake")
	}
	broken = nil
	if s.Refresh(); !told() || s.Get("m1").Info.Error != "" {
		t.Errorf("mended: %+v", s.Infos())
	}
}
