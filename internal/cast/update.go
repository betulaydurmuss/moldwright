package cast

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"slices"

	"github.com/betulaydurmuss/moldwright/internal/mold"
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

// Plan is an update before it is carried out.
type Plan struct {
	Mold    string   `json:"mold"`
	From    string   `json:"from"`
	To      string   `json:"to"`
	Dropped []string `json:"dropped"` // answers the mold no longer asks for
	Changes []Change `json:"changes"`

	project *Project
	lock    *Lock
	old     *Lock
}

// Count tells how many files get an action.
func (p *Plan) Count(action string) int {
	n := 0
	for _, c := range p.Changes {
		if c.Action == action {
			n++
		}
	}
	return n
}

// PlanUpdate compares a project with what the mold makes of the same
// answers now. Answers in extra are added or replace old ones.
func PlanUpdate(dir string, m *mold.Mold, extra map[string]any) (*Plan, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	old, err := readLock(root)
	if err != nil {
		return nil, err
	}
	if old.Mold != m.Name {
		return nil, errors.New("this project was cast from " + old.Mold + ", not from " + m.Name)
	}
	plan := &Plan{Mold: m.Name, From: old.Version, To: m.Version, Dropped: []string{}, Changes: []Change{}, old: old}
	answers := map[string]any{}
	for _, k := range slices.Sorted(maps.Keys(old.Answers)) {
		if q := m.Question(k); q == nil || q.Computed != "" {
			plan.Dropped = append(plan.Dropped, k)
			continue
		}
		answers[k] = old.Answers[k]
	}
	maps.Copy(answers, extra)
	plan.project = Build(m, answers)
	if err := plan.project.Err(); err != nil {
		return nil, err
	}
	plan.lock = NewLock(m, plan.project)
	paths := map[string]bool{}
	for p := range old.Files {
		paths[p] = true
	}
	for p := range plan.lock.Files {
		paths[p] = true
	}
	for _, p := range slices.Sorted(maps.Keys(paths)) {
		disk := ""
		if b, err := root.ReadFile(p); err == nil {
			disk = sum(b)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		if a := action(old.Files[p], plan.lock.Files[p], disk); a != "" {
			plan.Changes = append(plan.Changes, Change{p, a})
		}
	}
	return plan, nil
}

// action decides from three sums, each empty where the file is not there:
// as it was cast, as the mold has it now, and as it is on disk.
func action(old, now, disk string) string {
	switch {
	case now == "" && disk == "":
		return ""
	case now == "" && disk == old:
		return Remove
	case now == "":
		return Orphan
	case disk == now:
		return Same
	case old == "" && disk == "":
		return Add
	case disk == "":
		return Deleted
	case disk == old:
		return Replace
	case now == old:
		return Keep
	}
	return Conflict
}

// Apply carries an update out. Edited files are never touched: where the
// mold changed one too, its version is written beside it.
func (p *Plan) Apply(dir string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	files := map[string]File{}
	for _, f := range p.project.Files {
		files[f.Path] = f
	}
	for _, c := range p.Changes {
		f := files[c.Path]
		switch c.Action {
		case Add, Replace:
			err = put(root, f.Path, f.Data, f.Executable)
		case Conflict:
			err = put(root, f.Path+NewSuffix, f.Data, f.Executable)
		case Remove:
			err = root.Remove(c.Path)
		}
		if err != nil {
			return err
		}
	}
	return p.lock.write(root)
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
