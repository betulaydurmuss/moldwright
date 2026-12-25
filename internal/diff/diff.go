// Package diff compares two texts line by line, and two projects file by
// file.
package diff

import "strings"

// Line is a line of a comparison. A and B are its numbers on either side,
// 0 where it is not there.
type Line struct {
	Op   string `json:"op"` // " ", "-" or "+"
	Text string `json:"text"`
	A    int    `json:"a,omitempty"`
	B    int    `json:"b,omitempty"`
}

// maxCells bounds the table of the comparison; larger differences are shown
// as one block out and one in.
const maxCells = 4 << 20

// Lines compares two texts.
func Lines(a, b string) []Line {
	x, y := split(a), split(b)
	n := min(len(x), len(y))
	head, tail := 0, 0
	for head < n && x[head] == y[head] {
		head++
	}
	for tail < n-head && x[len(x)-1-tail] == y[len(y)-1-tail] {
		tail++
	}
	var out []Line
	for i := range head {
		out = append(out, Line{" ", x[i], i + 1, i + 1})
	}
	out = append(out, middle(x[head:len(x)-tail], y[head:len(y)-tail], head)...)
	for i := range tail {
		p, q := len(x)-tail+i, len(y)-tail+i
		out = append(out, Line{" ", x[p], p + 1, q + 1})
	}
	return out
}

func split(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

// middle finds the longest common subsequence of what differs.
func middle(x, y []string, skip int) []Line {
	var out []Line
	w := len(y) + 1
	var table []int32
	if (len(x)+1)*w <= maxCells {
		table = make([]int32, (len(x)+1)*w)
		for i := len(x) - 1; i >= 0; i-- {
			for j := len(y) - 1; j >= 0; j-- {
				if x[i] == y[j] {
					table[i*w+j] = table[(i+1)*w+j+1] + 1
				} else {
					table[i*w+j] = max(table[(i+1)*w+j], table[i*w+j+1])
				}
			}
		}
	}
	i, j := 0, 0
	for i < len(x) || j < len(y) {
		switch {
		case table != nil && i < len(x) && j < len(y) && x[i] == y[j]:
			out = append(out, Line{" ", x[i], skip + i + 1, skip + j + 1})
			i++
			j++
		case i < len(x) && (j == len(y) || table == nil || table[(i+1)*w+j] >= table[i*w+j+1]):
			out = append(out, Line{"-", x[i], skip + i + 1, 0})
			i++
		default:
			out = append(out, Line{"+", y[j], 0, skip + j + 1})
			j++
		}
	}
	return out
}

// Around keeps changed lines and n lines of context; a Line with Op "~"
// stands for what was left out.
func Around(ls []Line, n int) []Line {
	keep := make([]bool, len(ls))
	for i, l := range ls {
		if l.Op != " " {
			for j := max(0, i-n); j <= min(len(ls)-1, i+n); j++ {
				keep[j] = true
			}
		}
	}
	out := []Line{}
	for i, l := range ls {
		if keep[i] {
			out = append(out, l)
		} else if i == 0 || keep[i-1] {
			out = append(out, Line{Op: "~"})
		}
	}
	return out
}
