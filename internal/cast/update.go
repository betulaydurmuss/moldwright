package cast

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"slices"
)

// What an update does with a file.
const (
	Same     = "same"     // nothing to do
	Add      = "add"      // new in the mold
	Replace  = "replace"  // changed in the mold, untouched here
	Remove   = "remove"   // gone from the mold, untouched here
	Keep     = "keep"     // edited here, unchanged in the mold
	Deleted  = "deleted"  // removed here, and stays so
	Orphan   = "orphan"   // gone from the mold, but edited here
	Conflict = "conflict" // changed on both sides; the mold's goes beside it
)

// NewSuffix is added to the name of the mold's version of a file in
// conflict.
const NewSuffix = ".mold-new"

// Change is what an update does with one file.
type Change struct {
	Path   string `json:"path"`
	Action string `json:"action"`
}

// States of a file in a project.
const (
	Untouched = "untouched"
	Edited    = "edited"
	Missing   = "missing"
)

// Status compares a project with its lock file.
func Status(dir string) (*Lock, []Change, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, nil, err
	}
	defer root.Close()
	l, err := readLock(root)
	if err != nil {
		return nil, nil, err
	}
	out := []Change{}
	for _, p := range slices.Sorted(maps.Keys(l.Files)) {
		b, err := root.ReadFile(p)
		state := Untouched
		switch {
		case errors.Is(err, fs.ErrNotExist):
			state = Missing
		case err != nil:
			return nil, nil, err
		case sum(b) != l.Files[p]:
			state = Edited
		}
		out = append(out, Change{p, state})
	}
	return l, out, nil
}
