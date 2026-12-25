package cast

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
)

// ErrExists says that files would have been overwritten.
var ErrExists = errors.New("files are in the way")

// Write puts a project into a folder, which is made if it is not there,
// and leaves a lock file beside it. Nothing is written when a file that
// differs is in the way, unless force is set.
func Write(dir string, p *Project, lock *Lock, force bool) error {
	if err := p.Err(); err != nil {
		return err
	}
	root, err := openDir(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	if !force {
		if _, err := root.Lstat(LockFile); err == nil {
			return fmt.Errorf("%w: %s was cast before; use moldwright update", ErrExists, dir)
		}
		var taken []string
		for _, f := range p.Files {
			if b, err := root.ReadFile(f.Path); !errors.Is(err, fs.ErrNotExist) && (err != nil || !bytes.Equal(b, f.Data)) {
				taken = append(taken, f.Path)
			}
		}
		if len(taken) > 0 {
			return fmt.Errorf("%w: %s", ErrExists, strings.Join(taken, ", "))
		}
	}
	for _, f := range p.Files {
		if err := put(root, f.Path, f.Data, f.Executable); err != nil {
			return err
		}
	}
	return lock.write(root)
}

// openDir opens the project as a root, so that no path and no link in it
// can lead a write outside.
func openDir(dir string) (*os.Root, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, err
	}
	return os.OpenRoot(dir)
}

// put writes a file beside its place and moves it there, so that a crash
// never leaves half a file.
func put(root *os.Root, name string, data []byte, exec bool) error {
	if d := path.Dir(name); d != "." {
		if err := root.MkdirAll(d, 0o750); err != nil {
			return err
		}
	}
	mode := fs.FileMode(0o644)
	if exec {
		mode = 0o755
	}
	tmp := name + ".moldwright-tmp"
	if err := root.WriteFile(tmp, data, mode); err != nil {
		return err
	}
	if err := root.Rename(tmp, name); err != nil {
		return errors.Join(err, root.Remove(tmp))
	}
	return nil
}
