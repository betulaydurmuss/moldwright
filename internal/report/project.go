package report

import (
	"fmt"
	"io"
	"strings"

	"github.com/betulaydurmuss/moldwright/internal/cast"
	"github.com/betulaydurmuss/moldwright/internal/diff"
)

// Project writes which files a casting makes and which it leaves out.
func Project(w io.Writer, format string, p *cast.Project) error {
	if format == JSON {
		return writeJSON(w, p)
	}
	var b strings.Builder
	heading(&b, format, 1, plural(len(p.Files), "file")+", "+fmt.Sprint(len(p.Skipped))+" left out")
	var rows [][]string
	for _, f := range p.Files {
		rows = append(rows, []string{f.Path, fmt.Sprint(f.Lines), orDash(strings.Join(f.Why, ", "))})
	}
	table(&b, format, []string{"path", "lines", "because of"}, rows)
	if len(p.Skipped) > 0 {
		b.WriteString("\n")
		rows = nil
		for _, s := range p.Skipped {
			rows = append(rows, []string{s.Path, s.Reason})
		}
		table(&b, format, []string{"left out", "written when"}, rows)
	}
	return finish(w, &b)
}

// Compare writes the difference between two projects, with the lines if
// they are asked for.
func Compare(w io.Writer, format string, fs []diff.File, lines bool) error {
	if format == JSON {
		return writeJSON(w, fs)
	}
	var b strings.Builder
	var rows [][]string
	same := 0
	for _, f := range fs {
		if f.Status == "same" {
			same++
			continue
		}
		rows = append(rows, []string{f.Status, f.Path, fmt.Sprintf("+%d", f.Added), fmt.Sprintf("-%d", f.Gone)})
	}
	heading(&b, format, 1, fmt.Sprintf("%s differ, %d are the same", plural(len(rows), "file"), same))
	if len(rows) > 0 {
		table(&b, format, []string{"what", "path", "more", "less"}, rows)
	}
	for _, f := range fs {
		if !lines || len(f.Lines) == 0 {
			continue
		}
		heading(&b, format, 2, f.Path)
		if format == Markdown {
			b.WriteString("~~~~diff\n")
		}
		for _, l := range f.Lines {
			if l.Op == "~" {
				b.WriteString("  ...\n")
				continue
			}
			b.WriteString(l.Op + strings.ReplaceAll(plain(strings.ReplaceAll(l.Text, "\t", "\x00")), "\x00", "\t") + "\n")
		}
		if format == Markdown {
			b.WriteString("~~~~\n")
		}
	}
	return finish(w, &b)
}

// Changes writes the plan of an update or the state of a project.
func Changes(w io.Writer, format, title string, v any, cs []cast.Change, quiet string) error {
	if format == JSON {
		return writeJSON(w, v)
	}
	var b strings.Builder
	heading(&b, format, 1, title)
	var rows [][]string
	n := 0
	for _, c := range cs {
		if c.Action == quiet {
			n++
			continue
		}
		rows = append(rows, []string{c.Action, c.Path})
	}
	if len(rows) > 0 {
		table(&b, format, []string{"what", "path"}, rows)
	}
	b.WriteString(plural(n, "file") + " " + quiet + "\n")
	return finish(w, &b)
}
