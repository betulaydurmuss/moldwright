package mold

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"slices"
)

// Open reads a mold from a folder or a zip file on disk.
func Open(name string) (*Mold, error) {
	info, err := os.Stat(name)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		if info.Size() > maxTotal {
			return nil, fmt.Errorf("%s is larger than %d MiB", name, maxTotal>>20)
		}
		b, err := os.ReadFile(name) //nolint:gosec // reading the mold the user named is the point
		if err != nil {
			return nil, err
		}
		return Zip(b)
	}
	// A root keeps links inside the mold from leading out of it.
	root, err := os.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return Load(root.FS())
}

// Zip reads a mold from the bytes of a zip file.
func Zip(b []byte) (*Mold, error) {
	r, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, errors.New("this is not a zip file")
	}
	if len(r.File) > 2*maxFiles {
		return nil, fmt.Errorf("the zip has more than %d entries", 2*maxFiles)
	}
	root, err := Root(r)
	if err != nil {
		return nil, err
	}
	return Load(root)
}

// Pack writes the files of a mold into a zip, and only those: mold.json
// and what is below files, parts and samples.
func Pack(w io.Writer, fsys fs.FS) error {
	m, err := Load(fsys)
	if err != nil {
		return err
	}
	return ZipFiles(w, m.Raw)
}

// ZipFiles writes files by path into a zip, in order.
func ZipFiles(w io.Writer, files map[string][]byte) error {
	z := zip.NewWriter(w)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		f, err := z.Create(name)
		if err != nil {
			return err
		}
		if _, err := f.Write(files[name]); err != nil {
			return err
		}
	}
	return z.Close()
}
