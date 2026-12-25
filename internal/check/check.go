package check

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/betulaydurmuss/moldwright/internal/cast"
	"github.com/betulaydurmuss/moldwright/internal/mold"
	"github.com/betulaydurmuss/moldwright/internal/schema"
	"github.com/betulaydurmuss/moldwright/internal/tmpl"
	"github.com/betulaydurmuss/moldwright/internal/trial"
)

// Finding is something to look at in a mold.
type Finding struct {
	Check
	File    string `json:"file"`
	Line    int    `json:"line,omitempty"`
	Message string `json:"message"`
	// Case is the first trial that shows it, and Cases how many do.
	Case  string `json:"case,omitempty"`
	Cases int    `json:"cases,omitempty"`
}

type checker struct {
	m     *mold.Mold
	out   []Finding
	used  map[string]bool // questions
	parts map[string]bool
}

// Run looks a mold over. The trials have to be those of the same mold.
func Run(m *mold.Mold, tr *trial.Result) []Finding {
	c := &checker{m: m, out: []Finding{}, used: map[string]bool{}, parts: map[string]bool{}}
	for _, e := range m.Broken {
		c.add("template-error", e.File, e.Line, "%s", e.Msg)
	}
	c.questions()
	c.templates()
	c.unused()
	c.files(tr)
	c.trials(tr)
	slices.SortStableFunc(c.out, func(a, b Finding) int {
		return cmp.Or(rank(a.Level)-rank(b.Level), strings.Compare(a.File, b.File), a.Line-b.Line)
	})
	return c.out
}

// Worst returns the worst level among findings, "" for none.
func Worst(fs []Finding) string {
	out := ""
	for _, f := range fs {
		if out == "" || rank(f.Level) < rank(out) {
			out = f.Level
		}
	}
	return out
}

func rank(level string) int { return slices.Index([]string{Bad, Warn, Info}, level) }

func (c *checker) add(code, file string, line int, format string, args ...any) *Finding {
	c.out = append(c.out, Finding{Check: ByCode(code), File: file, Line: line, Message: fmt.Sprintf(format, args...)})
	return &c.out[len(c.out)-1]
}

var secretName = regexp.MustCompile(`(?i)password|passwd|secret|token|api_?key|private_?key|credential`)

func (c *checker) questions() {
	for i := range c.m.Questions {
		q := &c.m.Questions[i]
		for _, u := range q.Uses() {
			for _, r := range u.Refs {
				if at := slices.IndexFunc(c.m.Questions, func(o schema.Question) bool { return o.Name == r.Name }); at >= i {
					c.used[r.Name] = true
					c.add("asked-later", mold.DescriptionFile, 0, "%s refers to %s, which is settled later", q.Name, r.Name)
				}
			}
			c.uses(mold.DescriptionFile, "question "+q.Name+": ", u)
		}
		if secretName.MatchString(q.Name) {
			c.add("secret-question", mold.DescriptionFile, 0, "%s: its answer would be kept in %s", q.Name, cast.LockFile)
		}
		if q.Title == "" && q.Help == "" && q.Computed == "" {
			c.add("no-help", mold.DescriptionFile, 0, "%s has neither", q.Name)
		}
	}
	if len(c.m.Samples) == 0 {
		c.add("no-samples", mold.SamplesDir, 0, "there is no sample")
	}
}

// inPath opens messages about the name of a file.
const inPath = "in its path, "

// uses checks the names a template or expression refers to.
func (c *checker) uses(file, where string, u tmpl.Uses) {
	line := func(n int) int {
		if file == mold.DescriptionFile || where == inPath {
			return 0
		}
		return n
	}
	for _, r := range u.Refs {
		q := c.m.Question(r.Name)
		if q == nil {
			c.add("unknown-name", file, line(r.Line), "%sthere is no question %q", where, r.Name)
			continue
		}
		c.used[r.Name] = true
		if r.Field != "" && q.Type == schema.Records && !slices.ContainsFunc(q.Fields, func(f schema.Question) bool { return f.Name == r.Field }) {
			c.add("unknown-name", file, line(r.Line), "%sthe records of %s have no field %q", where, r.Name, r.Field)
		}
	}
	for _, m := range u.Matches {
		if q := c.m.Question(m.Name); q != nil && len(q.Options) > 0 && !q.Offers(m.Text) {
			c.add("unknown-option", file, line(m.Line), "%s%s has no option %q", where, m.Name, m.Text)
		}
	}
	for _, i := range u.Includes {
		c.parts[i.Part] = true
		if _, ok := c.m.Included[i.Part]; !ok {
			c.add("unknown-part", file, line(i.Line), "%sthere is no part %q", where, i.Part)
		}
	}
}

func (c *checker) templates() {
	for i := range c.m.Description.Files {
		r := &c.m.Description.Files[i]
		where := fmt.Sprintf("rule %q: ", r.Match)
		if x := r.Condition(); x != nil {
			c.uses(mold.DescriptionFile, where, tmpl.UsesOf(x, nil))
		}
		if v, x := r.Loop(); v != "" {
			c.uses(mold.DescriptionFile, where, tmpl.UsesOf(x, nil))
		}
		if !slices.ContainsFunc(c.m.Files, func(f *mold.File) bool { return slices.Contains(f.Rules, r) }) {
			c.add("idle-rule", mold.DescriptionFile, 0, "nothing below files/ matches %q", r.Match)
		}
	}
	// What a part may name depends on who includes it, so loop variables of
	// any file are let through there.
	loops := map[string]string{}
	for _, f := range c.m.Files {
		scope := f.Scope()
		for k, v := range scope {
			loops[k] = v
		}
		if f.Path != nil {
			c.uses(mold.FilesDir+"/"+f.Source, inPath, f.Path.Uses(scope))
		}
		if f.Template != nil {
			c.uses(mold.FilesDir+"/"+f.Source, "", f.Template.Uses(scope))
		}
	}
	for _, p := range c.m.Parts {
		if t := c.m.Included[p.Name]; t != nil {
			c.uses(t.File, "", t.Uses(loops))
		}
	}
	if t, err := tmpl.Parse(mold.DescriptionFile, c.m.Next); err != nil {
		c.add("template-error", mold.DescriptionFile, 0, "next: %v", err)
	} else {
		c.uses(mold.DescriptionFile, "next: ", t.Uses(nil))
	}
}

func (c *checker) unused() {
	for _, q := range c.m.Questions {
		if !c.used[q.Name] {
			c.add("unused-question", mold.DescriptionFile, 0, "%s is asked for and never used", q.Name)
		}
	}
	for _, p := range c.m.Parts {
		if !c.parts[p.Name] {
			c.add("unused-part", mold.PartsDir+"/"+p.Name, 0, "no template includes it")
		}
	}
}

var tagLike = regexp.MustCompile(`(^|[^$])\{\{\s*(?:if |for )?([A-Za-z_][A-Za-z0-9_]*)`)

func (c *checker) files(tr *trial.Result) {
	for _, f := range c.m.Files {
		name := mold.FilesDir + "/" + f.Source
		if tr.Written[name] == 0 && tr.Failed == 0 {
			c.add("never-written", name, 0, "none of %d trials wrote it", len(tr.Cases))
		}
		if !f.IsTemplate() && !mold.Binary(f.Data) {
			for i, line := range strings.Split(string(f.Data), "\n") {
				if m := tagLike.FindStringSubmatch(line); m != nil && c.m.Question(m[2]) != nil {
					c.add("unrendered-tag", name, i+1, "{{ %s }} is copied as it is", m[2])
					break
				}
			}
		}
		if strings.HasSuffix(strings.TrimSuffix(f.Source, mold.Suffix), ".sh") && strings.HasPrefix(string(f.Data), "#!") &&
			!slices.ContainsFunc(f.Rules, func(r *schema.Rule) bool { return r.Executable }) {
			c.add("plain-script", name, 0, "it starts with #! but no rule makes it executable")
		}
	}
}

var codeOf = map[string]string{
	cast.BadAnswer: "bad-answers", cast.BadPath: "bad-path", cast.Collision: "name-clash", cast.BadRender: "render-error",
	trial.BadSyntax: "broken-output", trial.NotTidy: "untidy-go",
}

// trials reports each problem once, with the first case that shows it.
// Places already reported for a reason above are left out: the trial only
// ran into the same thing.
func (c *checker) trials(tr *trial.Result) {
	known := map[string]bool{}
	for _, f := range c.out {
		if f.Level == Bad {
			known[fmt.Sprintf("%s:%d", f.File, f.Line)] = true
			if f.Code == "asked-later" {
				known["answer"] = true
			}
		}
	}
	at := map[string]int{}
	for _, k := range tr.Cases {
		for _, p := range k.Problems {
			file := p.File
			if p.Kind == cast.BadAnswer {
				if known["answer"] {
					continue
				}
				file = mold.DescriptionFile
				if k.Kind == trial.Sample {
					file = mold.SamplesDir + "/" + k.Name + ".json"
				}
			}
			if (p.Kind == cast.BadRender || p.Kind == cast.BadPath) && known[fmt.Sprintf("%s:%d", strings.TrimSuffix(file, " (next)"), p.Line)] {
				continue
			}
			key := p.Kind + "\x00" + file + "\x00" + fmt.Sprint(p.Line)
			if p.Kind == cast.BadAnswer {
				key = p.Message
			}
			if i, seen := at[key]; seen {
				if c.out[i].Case != k.Name {
					c.out[i].Cases++
				}
				continue
			}
			msg := p.Message
			if p.Path != "" {
				msg = p.Path + ": " + msg
			}
			f := c.add(codeOf[p.Kind], file, p.Line, "%s", msg)
			f.Case, f.Cases = k.Name, 1
			at[key] = len(c.out) - 1
		}
	}
}
