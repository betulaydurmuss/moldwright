// Package builtin holds the molds that come with moldwright.
package builtin

import (
	"embed"
	"io/fs"
	"slices"

	"github.com/betulaydurmuss/moldwright/internal/mold"
)

//go:embed all:molds
var files embed.FS

// Draft is the mold with mistakes in it, kept out of the list of molds to
// use.
const Draft = "first-draft"

// Names lists the molds in the order they are shown.
var Names = []string{"go-service", "static-site"}

// FS returns the files of a mold, nil if there is none of that name.
func FS(name string) fs.FS {
	if name != Draft && !slices.Contains(Names, name) {
		return nil
	}
	sub, err := fs.Sub(files, "molds/"+name)
	if err != nil {
		return nil
	}
	return sub
}

// Files returns the files of a mold by path.
func Files(name string) (map[string][]byte, error) {
	f := FS(name)
	if f == nil {
		return nil, fs.ErrNotExist
	}
	out := map[string][]byte{}
	return out, fs.WalkDir(f, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		out[p], err = fs.ReadFile(f, p)
		return err
	})
}

// Open reads a mold, nil if there is none of that name.
func Open(name string) (*mold.Mold, error) {
	f := FS(name)
	if f == nil {
		return nil, nil
	}
	return mold.Load(f)
}
