package mold

import "strings"

// Match tells whether a path fits a glob: * and ? stay inside a folder, **
// spans any number of them.
func Match(glob, path string) bool {
	return segments(strings.Split(glob, "/"), strings.Split(path, "/"))
}

// segments keeps a row of which prefixes of the path fit, so that no glob
// takes more than its length times that of the path.
func segments(gs, ps []string) bool {
	return fits(len(gs), len(ps), func(i int) bool { return gs[i] == "**" }, func(i, j int) bool { return segment(gs[i], ps[j]) })
}

func segment(g, p string) bool {
	a, b := []rune(g), []rune(p)
	return fits(len(a), len(b), func(i int) bool { return a[i] == '*' }, func(i, j int) bool { return a[i] == '?' || a[i] == b[j] })
}

// fits matches n pattern items against m others; wild items stand for any
// number of them.
func fits(n, m int, wild func(int) bool, one func(int, int) bool) bool {
	row := make([]bool, m+1)
	row[0] = true
	for i := range n {
		if wild(i) {
			for j := 1; j <= m; j++ {
				row[j] = row[j] || row[j-1]
			}
			continue
		}
		for j := m; j > 0; j-- {
			row[j] = row[j-1] && one(i, j-1)
		}
		row[0] = false
	}
	return row[m]
}
