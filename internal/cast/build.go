// Package cast fills a mold with answers. Build works out in memory what
// the project would be; Write puts it into a folder, and Update brings a
// project that was cast before up to a newer mold.
package cast

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/betulaydurmuss/moldwright/internal/mold"
	"github.com/betulaydurmuss/moldwright/internal/schema"
	"github.com/betulaydurmuss/moldwright/internal/tmpl"
)

// Kinds of problems.
const (
	BadAnswer = "answer"
	BadRender = "render"
	BadPath   = "path"
	Collision = "collision"
)

// Problem keeps a project from being cast.
type Problem struct {
	Kind    string `json:"kind"`
	File    string `json:"file,omitempty"` // in the mold
	Line    int    `json:"line,omitempty"`
	Message string `json:"message"`
}

func (p Problem) String() string {
	switch {
	case p.Line > 0:
		return fmt.Sprintf("%s:%d: %s", p.File, p.Line, p.Message)
	case p.File != "":
		return p.File + ": " + p.Message
	}
	return p.Message
}

// File is a file of the finished project.
type File struct {
	Path       string       `json:"path"`
	Source     string       `json:"source"`
	Executable bool         `json:"executable,omitempty"`
	Binary     bool         `json:"binary,omitempty"`
	Size       int          `json:"size"`
	Lines      int          `json:"lines"`
	Pieces     []tmpl.Piece `json:"pieces,omitempty"`
	// Why lists the answers that decided that the file is there.
	Why  []string `json:"why,omitempty"`
	Data []byte   `json:"-"`
}

// Skipped is a file of the mold that these answers leave out.
type Skipped struct {
	Path   string   `json:"path"`
	Source string   `json:"source"`
	Reason string   `json:"reason"`
	Why    []string `json:"why,omitempty"`
}

// Project is a mold filled with answers.
type Project struct {
	Files    []File         `json:"files"`
	Skipped  []Skipped      `json:"skipped"`
	Values   map[string]any `json:"values"`
	States   []schema.State `json:"states"`
	Problems []Problem      `json:"problems"`
	// Next is what the mold says to do now.
	Next string `json:"next,omitempty"`
}

// Err sums the problems up, nil if there are none.
func (p *Project) Err() error {
	var errs []error
	for _, x := range p.Problems {
		errs = append(errs, errors.New(x.String()))
	}
	return errors.Join(errs...)
}

type builder struct {
	m    *mold.Mold
	p    *Project
	seen map[string]string // folded path to the source that takes it
	size int
}

// maxProject bounds the size of a whole project.
const maxProject = 128 << 20

// Build fills a mold. Whatever is wrong is in Problems; the files that did
// work are there all the same, so that they can be looked at.
func Build(m *mold.Mold, answers map[string]any) *Project {
	res := m.Resolve(answers)
	p := &Project{Files: []File{}, Skipped: []Skipped{}, Values: res.Values, States: res.States, Problems: []Problem{}}
	b := &builder{m: m, p: p, seen: map[string]string{}}
	for _, x := range res.Problems {
		b.fail(Problem{Kind: BadAnswer, Message: x.Error()})
	}
	for _, x := range m.Broken {
		b.fail(Problem{BadRender, x.File, x.Line, x.Msg})
	}
	env := tmpl.NewEnv(res.Values)
	for _, f := range m.Files {
		b.file(f, env)
	}
	slices.SortFunc(p.Files, func(x, y File) int { return strings.Compare(x.Path, y.Path) })
	b.folders()
	if m.Next != "" {
		t, err := tmpl.Parse("mold.json (next)", m.Next)
		if err == nil {
			var ps []tmpl.Piece
			ps, err = tmpl.Render(t, env, m.Included)
			p.Next = tmpl.Join(ps)
		}
		b.failed(BadRender, "mold.json (next)", err)
	}
	return p
}

func (b *builder) fail(p Problem) { b.p.Problems = append(b.p.Problems, p) }

func (b *builder) failed(kind, file string, err error) bool {
	if err == nil {
		return false
	}
	var at *tmpl.Error
	switch is := errors.As(err, &at); {
	case is && kind == BadPath:
		b.fail(Problem{Kind: kind, File: file, Message: "in its path, " + at.Msg})
	case is:
		b.fail(Problem{kind, at.File, at.Line, at.Msg})
	default:
		b.fail(Problem{Kind: kind, File: file, Message: err.Error()})
	}
	return true
}

func (b *builder) file(f *mold.File, env *tmpl.Env) {
	source := mold.FilesDir + "/" + f.Source
	plain := strings.TrimSuffix(f.Source, mold.Suffix)
	if f.Path == nil || f.IsTemplate() && f.Template == nil {
		return // broken, and already told
	}
	var why []string
	var loop *schema.Rule
	exec := false
	for _, r := range f.Rules {
		exec = exec || r.Executable
		if r.Each != "" {
			loop = r
		}
		if r.Condition() == nil {
			continue
		}
		v, from, err := env.Eval(r.Condition())
		if err != nil {
			b.failed(BadRender, "mold.json", fmt.Errorf("when of %q: %w", r.Match, err))
			return
		}
		why = append(why, from...)
		if !tmpl.Truth(v) {
			b.p.Skipped = append(b.p.Skipped, Skipped{b.guess(f, env, plain), source, r.When, from})
			return
		}
	}
	if loop == nil {
		b.one(f, env, why, exec)
		return
	}
	name, x := loop.Loop()
	v, from, err := env.Eval(x)
	if err != nil {
		b.failed(BadRender, "mold.json", fmt.Errorf("each of %q: %w", loop.Match, err))
		return
	}
	xs, ok := v.([]any)
	if !ok {
		b.fail(Problem{Kind: BadRender, File: "mold.json", Message: fmt.Sprintf("each of %q: can only go over a list, not over %s", loop.Match, tmpl.Kind(v))})
		return
	}
	if len(xs) == 0 {
		b.p.Skipped = append(b.p.Skipped, Skipped{plain, source, loop.Each + ", and there are none", from})
	}
	for _, item := range xs {
		b.one(f, env.With(name, item, from), append(slices.Clip(why), from...), exec)
	}
}

// guess tells where a skipped file would have gone, if that can be known.
func (b *builder) guess(f *mold.File, env *tmpl.Env, plain string) string {
	if ps, err := tmpl.Render(f.Path, env, nil); err == nil && CheckPath(tmpl.Join(ps)) == nil {
		return tmpl.Join(ps)
	}
	return plain
}

func (b *builder) one(f *mold.File, env *tmpl.Env, why []string, exec bool) {
	source := mold.FilesDir + "/" + f.Source
	ps, err := tmpl.Render(f.Path, env, nil)
	if b.failed(BadPath, source, err) {
		return
	}
	out := File{Path: tmpl.Join(ps), Source: source, Executable: exec, Why: why, Data: f.Data}
	if err := CheckPath(out.Path); err != nil {
		b.fail(Problem{Kind: BadPath, File: source, Message: err.Error()})
		return
	}
	key := strings.ToLower(out.Path)
	if other, taken := b.seen[key]; taken {
		b.fail(Problem{Kind: Collision, File: source, Message: fmt.Sprintf("writes %s, and so does %s", out.Path, other)})
		return
	}
	b.seen[key] = source
	if f.Template != nil {
		if out.Pieces, err = tmpl.Render(f.Template, env, b.m.Included); b.failed(BadRender, source, err) {
			return
		}
		out.Data = []byte(tmpl.Join(out.Pieces))
	} else if out.Binary = mold.Binary(f.Data); !out.Binary && len(f.Data) > 0 {
		out.Pieces = []tmpl.Piece{{Text: string(f.Data), File: source, Line: 1}}
	}
	if b.size += len(out.Data); b.size > maxProject {
		b.fail(Problem{Kind: BadRender, File: source, Message: "the project grows past 128 MiB"})
		return
	}
	out.Size, out.Lines = len(out.Data), mold.Lines(out.Data)
	b.p.Files = append(b.p.Files, out)
}

// folders finds paths that are a file in one place and a folder in
// another.
func (b *builder) folders() {
	for _, f := range b.p.Files {
		low := strings.ToLower(f.Path)
		for i := range low {
			if low[i] != '/' {
				continue
			}
			if other, taken := b.seen[low[:i]]; taken {
				b.fail(Problem{Kind: Collision, File: f.Source, Message: fmt.Sprintf("needs the folder %s, which %s writes as a file", f.Path[:i], other)})
				return
			}
		}
	}
}
