package cast

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/betulaydurmuss/moldwright/internal/mold"
	"github.com/betulaydurmuss/moldwright/internal/schema"
)

// LockFile remembers in a project how it was cast.
const LockFile = ".moldwright.json"

// Lock is what is needed to cast a project again with a newer mold: the
// answers, and a sum of each file to tell which were edited since.
type Lock struct {
	Mold    string            `json:"mold"`
	Version string            `json:"version"`
	Answers map[string]any    `json:"answers"`
	Files   map[string]string `json:"files"`
}

// NewLock describes a project. Only answers that were given are kept, so
// that a new default of the mold reaches the project with an update.
func NewLock(m *mold.Mold, p *Project) *Lock {
	l := &Lock{Mold: m.Name, Version: m.Version, Answers: map[string]any{}, Files: map[string]string{}}
	for _, s := range p.States {
		if s.Source == schema.Answered {
			l.Answers[s.Name] = s.Value
		}
	}
	for _, f := range p.Files {
		l.Files[f.Path] = sum(f.Data)
	}
	return l
}

func sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func (l *Lock) write(root *os.Root) error {
	b, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	return put(root, LockFile, append(b, '\n'), false)
}

func readLock(root *os.Root) (*Lock, error) {
	b, err := root.ReadFile(LockFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("there is no %s here: this project was not cast by moldwright", LockFile)
	}
	if err != nil {
		return nil, err
	}
	var l Lock
	if err := json.Unmarshal(b, &l); err != nil {
		return nil, fmt.Errorf("%s: %w", LockFile, err)
	}
	for p := range l.Files {
		if err := CheckPath(p); err != nil {
			return nil, fmt.Errorf("%s: %w", LockFile, err)
		}
	}
	return &l, nil
}

// ReadLock reads the lock file of a project.
func ReadLock(dir string) (*Lock, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return readLock(root)
}
