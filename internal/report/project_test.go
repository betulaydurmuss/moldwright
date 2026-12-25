package report

import (
	"strings"
	"testing"

	"github.com/betulaydurmuss/moldwright/internal/cast"
	"github.com/betulaydurmuss/moldwright/internal/diff"
)

func TestProjectAndCompare(t *testing.T) {
	m := open(t, "go-service")
	a := cast.Build(m, m.Samples[0].Answers)
	c := cast.Build(m, m.Samples[1].Answers)
	var b strings.Builder
	_ = Project(&b, Table, a)
	has(t, b.String(), "15 files, 2 left out", "internal/api/menu_entry.go")
	b.Reset()
	_ = Project(&b, Table, c)
	has(t, b.String(), "7 left out", "LEFT OUT", "and there are none")
	b.Reset()
	_ = Compare(&b, Table, diff.Projects(a, c), true)
	has(t, b.String(), "removed  LICENSE", "+module example.com/tiny", "are the same", "  ...")
	b.Reset()
	_ = Compare(&b, Markdown, diff.Projects(a, a), true)
	has(t, b.String(), "# 0 files differ")
	b.Reset()
	_ = Compare(&b, JSON, diff.Projects(a, c), true)
	isJSON(t, b.String())
	b.Reset()
	_ = Project(&b, JSON, a)
	isJSON(t, b.String())
}

func TestChanges(t *testing.T) {
	cs := []cast.Change{{Path: "a", Action: cast.Same}, {Path: "b", Action: cast.Conflict}}
	var b strings.Builder
	_ = Changes(&b, Table, "shop 1.0.0 to 1.1.0", cs, cs, cast.Same)
	has(t, b.String(), "shop 1.0.0 to 1.1.0\n", "conflict  b", "1 file same")
	b.Reset()
	_ = Changes(&b, JSON, "", cs, cs, cast.Same)
	isJSON(t, b.String())
}
