package report

import (
	"fmt"
	"io"
	"strings"

	"github.com/betulaydurmuss/moldwright/internal/check"
	"github.com/betulaydurmuss/moldwright/internal/mold"
	"github.com/betulaydurmuss/moldwright/internal/schema"
	"github.com/betulaydurmuss/moldwright/internal/tmpl"
	"github.com/betulaydurmuss/moldwright/internal/trial"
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

// Findings writes what the checks found.
func Findings(w io.Writer, format, name string, fs []check.Finding) error {
	if format == JSON {
		return writeJSON(w, fs)
	}
	var b strings.Builder
	n := map[string]int{}
	for _, f := range fs {
		n[f.Level]++
	}
	if len(fs) == 0 {
		heading(&b, format, 1, name+": nothing to improve")
		return finish(w, &b)
	}
	heading(&b, format, 1, fmt.Sprintf("%s: %d bad, %d warn, %d info", name, n[check.Bad], n[check.Warn], n[check.Info]))
	var rows [][]string
	for _, f := range fs {
		msg := f.Message
		if f.Case != "" {
			msg += " (" + f.Case + more(f.Cases-1) + ")"
		}
		rows = append(rows, []string{f.Level, f.Code, place(f.File, f.Line), msg})
	}
	table(&b, format, []string{"level", "check", "where", "what"}, rows)
	return finish(w, &b)
}

func more(n int) string {
	if n <= 0 {
		return ""
	}
	return fmt.Sprintf(" and %d more", n)
}

// Checks writes the catalog.
func Checks(w io.Writer, format string) error {
	if format == JSON {
		return writeJSON(w, check.Checks)
	}
	var b strings.Builder
	var rows [][]string
	for _, c := range check.Checks {
		rows = append(rows, []string{c.Code, c.Level, c.Title, c.Fix})
	}
	table(&b, format, []string{"check", "level", "what", "remedy"}, rows)
	return finish(w, &b)
}

// Filters writes the filters of the template language.
func Filters(w io.Writer, format string) error {
	if format == JSON {
		return writeJSON(w, tmpl.Filters)
	}
	var b strings.Builder
	var rows [][]string
	for _, f := range tmpl.Filters {
		rows = append(rows, []string{f.Name, f.Example, strings.ReplaceAll(f.Result, "\n", `\n`), f.Help})
	}
	table(&b, format, []string{"filter", "example", "gives", "for"}, rows)
	return finish(w, &b)
}

// Trials writes the cases that failed, and all of them if asked to.
func Trials(w io.Writer, format string, r *trial.Result, all bool) error {
	if format == JSON {
		return writeJSON(w, r)
	}
	var b strings.Builder
	title := fmt.Sprintf("%s, %d failed", plural(len(r.Cases), "trial"), r.Failed)
	if r.Combinations > 1 {
		title += fmt.Sprintf("; every pair of answers out of %.0f combinations", r.Combinations)
	}
	if r.Cut {
		title += ", as far as the limits allow"
	}
	heading(&b, format, 1, title)
	var rows [][]string
	for _, c := range r.Cases {
		if c.OK && !all {
			continue
		}
		result := "ok"
		what := setting(r, c)
		if !c.OK {
			result = "failed"
			p := c.Problems[0]
			for _, x := range c.Problems {
				if x.Kind != trial.NotTidy {
					p = x
					break
				}
			}
			if what != "" {
				what += ": "
			}
			what += p.String() + more(len(c.Problems)-1)
		}
		rows = append(rows, []string{c.Name, result, fmt.Sprint(c.Files), what})
	}
	if len(rows) > 0 {
		table(&b, format, []string{"case", "result", "files", "what"}, rows)
	}
	return finish(w, &b)
}

func setting(r *trial.Result, c trial.Case) string {
	var out []string
	for d, v := range c.Set {
		out = append(out, r.Dimensions[d].Question+"="+r.Dimensions[d].Values[v].Label)
	}
	return strings.Join(out, " ")
}
