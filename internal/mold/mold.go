// Package mold reads a mold: a folder or a zip file with mold.json, the
// files of the project under files/, shared parts of text under parts/ and
// sample answers under samples/.
package mold

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/betulaydurmuss/moldwright/internal/schema"
	"github.com/betulaydurmuss/moldwright/internal/tmpl"
)

// Names inside a mold.
const (
	DescriptionFile = "mold.json"
	FilesDir        = "files"
	PartsDir        = "parts"
	SamplesDir      = "samples"
	// Suffix marks files that are templates; it is dropped when they are
	// written. All other files are copied byte for byte.
	Suffix = ".mold"
)

// Limits of a mold.
const (
	maxFiles = 2000
	maxFile  = 8 << 20
	maxTotal = 64 << 20
)

// File is a file of the project to be.
type File struct {
	// Source is its path in the mold, below files/.
	Source   string
	Data     []byte
	Template *tmpl.Template // nil for a file that is copied
	Path     *tmpl.Template
	Rules    []*schema.Rule
}

// Sample is a set of answers that is known to make sense.
type Sample struct {
	Name    string         `json:"name"`
	Answers map[string]any `json:"answers"`
}

// Part is a text shared by templates.
type Part struct {
	Name string
	Data []byte
}

// Mold is a mold that has been read.
type Mold struct {
	*schema.Description
	Files    []*File
	Parts    []Part
	Included map[string]*tmpl.Template
	Samples  []Sample
	// Broken lists templates and samples that cannot be read. The mold can
	// be looked at, but not cast.
	Broken []*tmpl.Error
	// Raw holds all files of the mold by path.
	Raw map[string][]byte
	// Hash changes with every byte of the mold.
	Hash string
}

// ErrNoMold says that a folder or zip holds no mold.json.
var ErrNoMold = errors.New("there is no mold.json here")

type loader struct {
	fsys  fs.FS
	files int
	total int
	sum   []byte
	raw   map[string][]byte
}

// Load reads a mold from a file system whose root holds mold.json.
func Load(fsys fs.FS) (*Mold, error) {
	l := &loader{fsys: fsys, raw: map[string][]byte{}}
	b, err := l.read(DescriptionFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNoMold
	}
	if err != nil {
		return nil, err
	}
	d, err := schema.Parse(b)
	if err != nil {
		return nil, fmt.Errorf("mold.json: %w", err)
	}
	m := &Mold{Description: d, Included: map[string]*tmpl.Template{}}
	if err := l.each(FilesDir, func(name string, b []byte) { m.addFile(name, b) }); err != nil {
		return nil, err
	}
	if err := l.each(PartsDir, func(name string, b []byte) {
		m.Parts = append(m.Parts, Part{strings.TrimSuffix(name, Suffix), b})
		m.Included[strings.TrimSuffix(name, Suffix)] = m.parse(PartsDir+"/"+name, string(b))
	}); err != nil {
		return nil, err
	}
	if err := l.each(SamplesDir, func(name string, b []byte) {
		s := Sample{Name: strings.TrimSuffix(name, ".json")}
		if err := json.Unmarshal(b, &s.Answers); err != nil {
			m.Broken = append(m.Broken, &tmpl.Error{File: SamplesDir + "/" + name, Line: 1, Msg: "is not a JSON object of answers"})
			return
		}
		m.Samples = append(m.Samples, s)
	}); err != nil {
		return nil, err
	}
	sum := sha256.Sum256(l.sum)
	m.Raw = l.raw
	m.Hash = hex.EncodeToString(sum[:])
	return m, nil
}

func (m *Mold) parse(file, src string) *tmpl.Template {
	t, err := tmpl.Parse(file, src)
	if err != nil {
		var at *tmpl.Error
		if errors.As(err, &at) {
			m.Broken = append(m.Broken, at)
		}
		return nil
	}
	return t
}

func (m *Mold) addFile(name string, b []byte) {
	f := &File{Source: name, Data: b}
	for i := range m.Description.Files {
		if r := &m.Description.Files[i]; Match(r.Match, name) || Match(r.Match, strings.TrimSuffix(name, Suffix)) {
			f.Rules = append(f.Rules, r)
		}
	}
	place := strings.TrimSuffix(name, Suffix)
	for _, r := range f.Rules {
		if r.As != "" {
			place = r.As
		}
	}
	f.Path = m.parse(FilesDir+"/"+name+" (path)", place)
	if strings.HasSuffix(name, Suffix) {
		if !utf8.Valid(b) {
			m.Broken = append(m.Broken, &tmpl.Error{File: FilesDir + "/" + name, Line: 1, Msg: "is a template and has to be UTF-8 text"})
		} else {
			f.Template = m.parse(FilesDir+"/"+name, string(b))
		}
	}
	m.Files = append(m.Files, f)
}

// IsTemplate tells whether the file is rendered rather than copied.
func (f *File) IsTemplate() bool { return strings.HasSuffix(f.Source, Suffix) }

// Scope maps the loop variable of the rules of a file to the question it
// goes over, for finding out what a template uses.
func (f *File) Scope() map[string]string {
	out := map[string]string{}
	for _, r := range f.Rules {
		if v, x := r.Loop(); v != "" {
			out[v] = tmpl.Origin(x, nil)
		}
	}
	return out
}

func (l *loader) read(name string) ([]byte, error) {
	f, err := l.fsys.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxFile+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxFile {
		return nil, fmt.Errorf("%s is larger than %d MiB", name, maxFile>>20)
	}
	if l.total += len(b); l.total > maxTotal {
		return nil, fmt.Errorf("the mold is larger than %d MiB", maxTotal>>20)
	}
	if l.files++; l.files > maxFiles {
		return nil, fmt.Errorf("the mold has more than %d files", maxFiles)
	}
	l.raw[name] = b
	h := sha256.Sum256(b)
	l.sum = append(append(append(l.sum, name...), 0), h[:]...)
	return b, nil
}

// each reads the files below a folder of the mold in order. Links are not
// followed: they could point anywhere on the machine.
func (l *loader) each(dir string, f func(name string, b []byte)) error {
	err := fs.WalkDir(l.fsys, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s is a link or a device; a mold holds plain files only", p)
		}
		if d.Name() == ".DS_Store" || d.Name() == "Thumbs.db" {
			return nil
		}
		b, err := l.read(p)
		if err != nil {
			return err
		}
		f(strings.TrimPrefix(p, dir+"/"), b)
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// Lines counts the lines of a text; 0 for binary data.
func Lines(b []byte) int {
	if Binary(b) || len(b) == 0 {
		return 0
	}
	n := bytes.Count(b, []byte("\n"))
	if b[len(b)-1] != '\n' {
		n++
	}
	return n
}

// Binary tells whether data is not text.
func Binary(b []byte) bool {
	return !utf8.Valid(b) || slices.Contains(b[:min(len(b), 8000)], 0)
}

// Root finds the folder with mold.json: the root itself or the only folder
// in it, as zip files of repositories have one.
func Root(fsys fs.FS) (fs.FS, error) {
	if _, err := fs.Stat(fsys, DescriptionFile); err == nil {
		return fsys, nil
	}
	found, err := fs.Glob(fsys, path.Join("*", DescriptionFile))
	if err != nil || len(found) != 1 {
		return nil, ErrNoMold
	}
	return fs.Sub(fsys, path.Dir(found[0]))
}
