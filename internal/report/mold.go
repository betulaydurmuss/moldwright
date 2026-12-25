package report

import (
	"fmt"
	"io"
	"strings"

	"github.com/betulaydurmuss/moldwright/internal/mold"
	"github.com/betulaydurmuss/moldwright/internal/schema"
	"github.com/betulaydurmuss/moldwright/internal/tmpl"
)

// Line is a mold in a list.
type Line struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	About   string `json:"about"`
}

// List writes the names of molds.
func List(w io.Writer, format string, ls []Line) error {
	if format == JSON {
		return writeJSON(w, ls)
	}
	var b strings.Builder
	var rows [][]string
	for _, l := range ls {
		rows = append(rows, []string{l.Name, l.Version, l.About})
	}
	table(&b, format, []string{"name", "version", "about"}, rows)
	return finish(w, &b)
}

// Show writes what a mold asks and what it holds.
func Show(w io.Writer, format string, m *mold.Mold) error {
	if format == JSON {
		type file struct {
			Path     string `json:"path"`
			Template bool   `json:"template"`
			Size     int    `json:"size"`
		}
		fs := []file{}
		for _, f := range m.Files {
			fs = append(fs, file{f.Source, f.IsTemplate(), len(f.Data)})
		}
		return writeJSON(w, struct {
			*schema.Description
			Contents []file `json:"contents"`
			Hash     string `json:"hash"`
		}{m.Description, fs, m.Hash})
	}
	var b strings.Builder
	heading(&b, format, 1, m.Name+" "+m.Version)
	if m.About != "" {
		b.WriteString(plain(m.About) + "\n")
	}
	heading(&b, format, 2, plural(len(m.Questions), "question"))
	var rows [][]string
	for i := range m.Questions {
		q := &m.Questions[i]
		rows = append(rows, []string{q.Name, kind(q), given(q), orDash(q.When), q.Label()})
	}
	table(&b, format, []string{"name", "type", "default", "asked when", "title"}, rows)
	heading(&b, format, 2, plural(len(m.Files), "file"))
	rows = nil
	for _, f := range m.Files {
		how := "copied"
		if f.IsTemplate() {
			how = "rendered"
		}
		when, each := []string{}, "-"
		for _, r := range f.Rules {
			if r.When != "" {
				when = append(when, r.When)
			}
			if r.Each != "" {
				each = r.Each
			}
		}
		rows = append(rows, []string{f.Source, how, orDash(strings.Join(when, " and ")), each})
	}
	table(&b, format, []string{"path", "how", "when", "each"}, rows)
	return finish(w, &b)
}

func kind(q *schema.Question) string {
	var parts []string
	for _, o := range q.Options {
		parts = append(parts, o.Value)
	}
	for _, f := range q.Fields {
		parts = append(parts, f.Name)
	}
	if len(parts) == 0 {
		return q.Type
	}
	return q.Type + " (" + strings.Join(parts, ", ") + ")"
}

func given(q *schema.Question) string {
	switch {
	case q.Computed != "":
		return "computed: " + q.Computed
	case q.Default == nil && q.Required:
		return "needs an answer"
	case q.Default == nil:
		return "-"
	case q.Type == schema.Records:
		if xs, ok := q.Default.([]any); ok {
			return plural(len(xs), "record")
		}
	}
	if xs, ok := q.Default.([]any); ok {
		var out []string
		for _, x := range xs {
			out = append(out, fmt.Sprint(x))
		}
		return orDash(strings.Join(out, ", "))
	}
	if s, err := tmpl.Text(q.Default); err == nil {
		return orDash(s)
	}
	return "?"
}

func more(n int) string {
	if n <= 0 {
		return ""
	}
	return fmt.Sprintf(" and %d more", n)
}
