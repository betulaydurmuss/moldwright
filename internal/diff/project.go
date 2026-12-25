package diff

import (
	"bytes"
	"slices"
	"strings"

	"github.com/betulaydurmuss/moldwright/internal/cast"
)

// File is the difference of one file between two projects.
type File struct {
	Path   string `json:"path"`
	Status string `json:"status"` // same, added, removed or changed
	Added  int    `json:"added"`
	Gone   int    `json:"gone"`
	Binary bool   `json:"binary,omitempty"`
	Lines  []Line `json:"lines,omitempty"`
}

// Projects compares two projects by path. Files that are the same are
// listed without their lines.
func Projects(a, b *cast.Project) []File {
	out := []File{}
	before := map[string]cast.File{}
	for _, f := range a.Files {
		before[f.Path] = f
	}
	for _, f := range b.Files {
		old, there := before[f.Path]
		delete(before, f.Path)
		status := "changed"
		if !there {
			status = "added"
		} else if bytes.Equal(old.Data, f.Data) {
			status = "same"
		}
		out = append(out, compare(f.Path, status, old, f))
	}
	for _, f := range before {
		out = append(out, compare(f.Path, "removed", f, cast.File{}))
	}
	slices.SortFunc(out, func(x, y File) int { return strings.Compare(x.Path, y.Path) })
	return out
}

func compare(path, status string, a, b cast.File) File {
	d := File{Path: path, Status: status, Binary: a.Binary || b.Binary}
	if status == "same" || d.Binary {
		return d
	}
	ls := Lines(string(a.Data), string(b.Data))
	for _, l := range ls {
		switch l.Op {
		case "+":
			d.Added++
		case "-":
			d.Gone++
		}
	}
	d.Lines = Around(ls, 3)
	return d
}
