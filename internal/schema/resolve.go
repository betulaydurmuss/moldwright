package schema

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/betulaydurmuss/moldwright/internal/tmpl"
)

// Where the value of a question came from.
const (
	Answered = "answer"
	Default  = "default"
	Computed = "computed"
	Empty    = "empty"
	Skipped  = "skipped" // its when does not hold
)

// Problem is an answer that cannot be used.
type Problem struct {
	Question string `json:"question"`
	Message  string `json:"message"`
}

func (p Problem) Error() string { return p.Question + " " + p.Message }

// State is a question after all answers are in.
type State struct {
	Name   string `json:"name"`
	Source string `json:"source"`
	Value  any    `json:"value"`
}

// Resolved are the values for the templates.
type Resolved struct {
	Values   map[string]any `json:"values"`
	States   []State        `json:"states"`
	Problems []Problem      `json:"problems"`
}

// Resolve goes through the questions in order and settles each: computed,
// skipped, answered, by default or empty. A question can only look back at
// earlier ones, so there is nothing to go round in circles.
func (d *Description) Resolve(answers map[string]any) *Resolved {
	r := &Resolved{Values: map[string]any{}, Problems: []Problem{}}
	for i := range d.Questions {
		q := &d.Questions[i]
		v, source, err := q.settle(answers, r.Values)
		if err != nil {
			r.Problems = append(r.Problems, Problem{q.Name, err.Error()})
			v = q.zero()
		}
		r.Values[q.Name] = v
		r.States = append(r.States, State{q.Name, source, v})
	}
	for _, k := range slices.Sorted(maps.Keys(answers)) {
		if q := d.Question(k); q == nil {
			msg := "is not a question of this mold"
			r.Problems = append(r.Problems, Problem{k, msg})
		} else if q.Computed != "" {
			r.Problems = append(r.Problems, Problem{k, "is computed and cannot be answered"})
		}
	}
	return r
}

func (q *Question) settle(answers, sofar map[string]any) (any, string, error) {
	env := tmpl.NewEnv(sofar)
	if q.when != nil {
		on, _, err := env.Eval(q.when)
		if err != nil {
			return nil, Skipped, fmt.Errorf("when: %w", err)
		}
		if !tmpl.Truth(on) {
			return q.zero(), Skipped, nil
		}
	}
	if q.computed != nil {
		v, err := q.render(q.computed, env)
		return v, Computed, err
	}
	if raw, ok := answers[q.Name]; ok && raw != nil {
		v, err := q.Coerce(raw)
		return v, Answered, err
	}
	raw := q.Default
	if q.preset != nil {
		ps, err := tmpl.Render(q.preset, env, nil)
		if err != nil {
			return nil, Default, fmt.Errorf("has a default that cannot be worked out: %w", reason(err))
		}
		raw = tmpl.Join(ps)
	}
	if raw != nil && raw != "" {
		v, err := q.Coerce(raw)
		if err != nil {
			err = fmt.Errorf("has a default that %w", err)
		}
		return v, Default, err
	}
	if q.Required {
		return nil, Empty, fmt.Errorf("needs an answer")
	}
	return q.zero(), Empty, nil
}

func (q *Question) render(t *tmpl.Template, env *tmpl.Env) (any, error) {
	ps, err := tmpl.Render(t, env, nil)
	if err != nil {
		return nil, fmt.Errorf("cannot be computed: %w", reason(err))
	}
	return q.Coerce(tmpl.Join(ps))
}

// reason drops the place from an error of a template that is one line of
// mold.json.
func reason(err error) error {
	var at *tmpl.Error
	if errors.As(err, &at) {
		return errors.New(at.Msg)
	}
	return err
}
