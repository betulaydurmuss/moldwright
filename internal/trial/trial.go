package trial

import (
	"errors"
	"fmt"
	"maps"

	"github.com/betulaydurmuss/moldwright/internal/cast"
	"github.com/betulaydurmuss/moldwright/internal/mold"
	"github.com/betulaydurmuss/moldwright/internal/schema"
)

// Kinds of cases.
const (
	Defaults = "defaults"
	Sample   = "sample"
	Pairs    = "pairs"
)

// Kinds of problems a trial finds beyond those of casting.
const (
	BadSyntax = "syntax"
	NotTidy   = "untidy" // a remark; the case still passes
)

// Problem is a problem in a finished file or on the way there.
type Problem struct {
	cast.Problem
	// Path is the file of the project, when there is one.
	Path string `json:"path,omitempty"`
}

// Case is one casting.
type Case struct {
	Name    string         `json:"name"`
	Kind    string         `json:"kind"`
	Answers map[string]any `json:"answers"`
	// Set holds the number of the value of each dimension; empty except for
	// cases of kind pairs.
	Set      []int     `json:"set,omitempty"`
	Files    int       `json:"files"`
	OK       bool      `json:"ok"`
	Problems []Problem `json:"problems"`
}

// Result is a run of trials.
type Result struct {
	Dimensions []Dimension `json:"dimensions"`
	Cases      []Case      `json:"cases"`
	Failed     int         `json:"failed"`
	// Combinations is how many cases trying everything would take.
	Combinations float64 `json:"combinations"`
	// Cut says that limits left some pairs out.
	Cut bool `json:"cut"`
	// Written counts for each file of the mold in how many cases it was
	// written.
	Written map[string]int `json:"-"`
}

// Run tries the defaults, every sample and every pair of answers.
func Run(m *mold.Mold) *Result {
	r := &Result{Dimensions: []Dimension{}, Cases: []Case{}, Written: map[string]int{}, Combinations: 1}
	base := map[string]any{}
	if len(m.Samples) > 0 {
		maps.Copy(base, m.Samples[0].Answers)
	}
	filler, err := fill(m.Description, base)
	if err != nil {
		r.add(Case{Name: "defaults", Kind: Defaults, Answers: filler, Problems: []Problem{{Problem: cast.Problem{Kind: cast.BadAnswer, Message: err.Error()}}}})
	} else {
		r.try(m, Case{Name: "defaults", Kind: Defaults, Answers: filler})
	}
	for _, s := range m.Samples {
		r.try(m, Case{Name: s.Name, Kind: Sample, Answers: s.Answers})
	}
	if err != nil {
		return r
	}
	for k, v := range filler {
		if _, there := base[k]; !there {
			base[k] = v
		}
	}
	dims, cut := dimensions(m.Description, base)
	if len(dims) == 0 {
		return r
	}
	r.Dimensions = dims
	sizes := make([]int, len(dims))
	for i, d := range dims {
		sizes[i] = len(d.Values)
		r.Combinations *= float64(len(d.Values))
	}
	rows, cutRows := pairwise(sizes, maxCases)
	r.Cut = cut || cutRows
	for i, row := range rows {
		answers := maps.Clone(base)
		for d, v := range row {
			answers[dims[d].Question] = dims[d].Values[v].Value
		}
		r.try(m, Case{Name: fmt.Sprintf("pairs %d", i+1), Kind: Pairs, Answers: answers, Set: row})
	}
	return r
}

// fill makes answers up for questions that need one and have no default.
// Those of the first sample are used where there are any.
func fill(d *schema.Description, sample map[string]any) (map[string]any, error) {
	out := map[string]any{}
	var errs []error
	for i := range d.Questions {
		q := &d.Questions[i]
		if !q.Required || q.Default != nil || q.Computed != "" {
			continue
		}
		if v, ok := sample[q.Name]; ok {
			out[q.Name] = v
			continue
		}
		found := false
		for _, try := range []any{"Sample Project", "sample-project", "sample", "example.com/sample", "a@example.com", "1.0.0", "1", "true", offered(q)} {
			if v, err := q.Coerce(try); err == nil {
				out[q.Name], found = v, true
				break
			}
		}
		if !found {
			errs = append(errs, fmt.Errorf("cannot make up an answer for %s; add a sample that has one", q.Name))
		}
	}
	return out, errors.Join(errs...)
}

func offered(q *schema.Question) any {
	if len(q.Options) > 0 {
		return q.Options[0].Value
	}
	return ""
}

func (r *Result) try(m *mold.Mold, c Case) {
	p := cast.Build(m, c.Answers)
	c.Files, c.Problems = len(p.Files), []Problem{}
	for _, x := range p.Problems {
		c.Problems = append(c.Problems, Problem{Problem: x})
	}
	for _, f := range p.Files {
		r.Written[f.Source]++
		if line, err := Syntax(f.Path, f.Data); err != nil {
			file, at := origin(f, line)
			c.Problems = append(c.Problems, Problem{cast.Problem{Kind: BadSyntax, File: file, Line: at, Message: err.Error()}, f.Path})
		} else if err := Untidy(f.Path, f.Data); err != nil {
			c.Problems = append(c.Problems, Problem{cast.Problem{Kind: NotTidy, File: f.Source, Message: err.Error()}, f.Path})
		}
	}
	r.add(c)
}

func (r *Result) add(c Case) {
	c.OK = true
	for _, p := range c.Problems {
		if p.Kind != NotTidy {
			c.OK = false
		}
	}
	if !c.OK {
		r.Failed++
	}
	r.Cases = append(r.Cases, c)
}

// origin finds the line of the mold a line of the output came from.
func origin(f cast.File, line int) (string, int) {
	at := 1
	for _, p := range f.Pieces {
		n := 0
		for i := range len(p.Text) {
			if at == line {
				if len(p.From) > 0 { // a value stands on the line of its tag
					n = 0
				}
				return p.File, p.Line + n
			}
			if p.Text[i] == '\n' {
				at++
				n++
			}
		}
	}
	return f.Source, 0
}
