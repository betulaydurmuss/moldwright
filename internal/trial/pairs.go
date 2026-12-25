// Package trial casts a mold many times with different answers and looks
// at what comes out. Trying every combination is out of reach soon, so it
// tries every pair of answers at least once: most mistakes need no more
// than two answers to show.
package trial

import (
	"github.com/betulaydurmuss/moldwright/internal/schema"
)

// Value is one of the answers a question is tried with.
type Value struct {
	Label string `json:"label"`
	Value any    `json:"value"`
}

// Dimension is a question that is tried with several answers.
type Dimension struct {
	Question string  `json:"question"`
	Values   []Value `json:"values"`
}

// Limits of a trial run.
const (
	maxValues = 90
	maxCases  = 250
)

// dimensions finds the questions with a known set of answers, and lists
// that can be full or empty. base holds answers that work.
func dimensions(d *schema.Description, base map[string]any) (dims []Dimension, cut bool) {
	total := 0
	for i := range d.Questions {
		q := &d.Questions[i]
		var vs []Value
		switch {
		case q.Computed != "":
		case q.Type == schema.Bool:
			vs = []Value{{"yes", true}, {"no", false}}
		case q.Type == schema.Choice:
			for _, o := range q.Options {
				vs = append(vs, Value{o.Value, o.Value})
			}
		case q.Type == schema.Choices:
			vs = choices(q)
		case q.Type == schema.List || q.Type == schema.Records:
			full := base[q.Name]
			if full == nil {
				full = q.Default
			}
			if xs, ok := full.([]any); ok && len(xs) > 0 && !q.Required {
				vs = []Value{{"filled", full}, {"empty", []any{}}}
			}
		}
		if len(vs) < 2 {
			continue
		}
		if total+len(vs) > maxValues {
			cut = true
			continue
		}
		total += len(vs)
		dims = append(dims, Dimension{q.Name, vs})
	}
	return dims, cut
}

// choices tries all options, none, and each alone.
func choices(q *schema.Question) []Value {
	all := []any{}
	var each []Value
	for _, o := range q.Options {
		all = append(all, o.Value)
		each = append(each, Value{"only " + o.Value, []any{o.Value}})
	}
	vs := []Value{{"all", all}}
	if !q.Required {
		vs = append(vs, Value{"none", []any{}})
	}
	if len(each) > 1 {
		vs = append(vs, each...)
	}
	return vs
}

type pair struct{ a, av, b, bv int }

// pairwise returns rows of value numbers, one per dimension, in which every
// two values of different dimensions meet. Each row starts from a pair that
// is still missing and is filled so that it covers as many others as
// possible.
func pairwise(sizes []int, limit int) (rows [][]int, cut bool) {
	missing := map[pair]bool{}
	var order []pair
	for a := range sizes {
		for b := a + 1; b < len(sizes); b++ {
			for av := range sizes[a] {
				for bv := range sizes[b] {
					p := pair{a, av, b, bv}
					missing[p] = true
					order = append(order, p)
				}
			}
		}
	}
	if len(sizes) == 1 { // nothing to pair with
		for v := range sizes[0] {
			rows = append(rows, []int{v})
		}
		return rows, false
	}
	for _, p := range order {
		if !missing[p] {
			continue
		}
		if len(rows) == limit {
			return rows, true
		}
		row := make([]int, len(sizes))
		for i := range row {
			row[i] = -1
		}
		row[p.a], row[p.b] = p.av, p.bv
		for d := range row {
			if row[d] < 0 {
				row[d] = best(row, d, sizes[d], missing)
			}
		}
		for a := range row {
			for b := a + 1; b < len(row); b++ {
				delete(missing, pair{a, row[a], b, row[b]})
			}
		}
		rows = append(rows, row)
	}
	return rows, false
}

// best picks the value of dimension d that covers most missing pairs with
// what the row holds already.
func best(row []int, d, size int, missing map[pair]bool) int {
	pick, most := 0, -1
	for v := range size {
		n := 0
		for o, ov := range row {
			if ov < 0 || o == d {
				continue
			}
			p := pair{o, ov, d, v}
			if d < o {
				p = pair{d, v, o, ov}
			}
			if missing[p] {
				n++
			}
		}
		if n > most {
			pick, most = v, n
		}
	}
	return pick
}
