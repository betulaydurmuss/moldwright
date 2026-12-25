package trial

import (
	"testing"
)

func TestPairwiseCoversEveryPair(t *testing.T) {
	for _, x := range []struct {
		sizes []int
		most  int
	}{{[]int{2, 2, 2, 2, 2, 2, 2, 2}, 10}, {[]int{4, 3, 2, 2}, 14}, {[]int{5, 5}, 25}, {[]int{3}, 3}} {
		rows, cut := pairwise(x.sizes, 100)
		if cut || len(rows) > x.most {
			t.Errorf("%v took %d rows", x.sizes, len(rows))
		}
		seen := map[pair]bool{}
		for _, r := range rows {
			for a := range r {
				if r[a] < 0 || r[a] >= x.sizes[a] {
					t.Fatalf("%v: row %v", x.sizes, r)
				}
				for b := a + 1; b < len(r); b++ {
					seen[pair{a, r[a], b, r[b]}] = true
				}
			}
		}
		want := 0
		for a := range x.sizes {
			for b := a + 1; b < len(x.sizes); b++ {
				want += x.sizes[a] * x.sizes[b]
			}
		}
		if len(seen) != want {
			t.Errorf("%v: %d of %d pairs", x.sizes, len(seen), want)
		}
	}
	if rows, cut := pairwise([]int{9, 9}, 5); !cut || len(rows) != 5 {
		t.Errorf("limit: %d %v", len(rows), cut)
	}
}
