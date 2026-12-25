package diff

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/betulaydurmuss/moldwright/internal/cast"
)

func ops(ls []Line) string {
	var b strings.Builder
	for _, l := range ls {
		b.WriteString(l.Op + l.Text)
	}
	return b.String()
}

func TestLines(t *testing.T) {
	for _, x := range []struct{ a, b, want string }{
		{"", "", ""}, {"a\n", "a\n", " a"}, {"", "a\nb\n", "+a+b"}, {"a\nb\nc\n", "a\nc\n", " a-b c"},
		{"a\nb\nc\nd\n", "a\nx\nc\ny\nd\n", " a-b+x c+y d"}, {"a\na\n", "a\n", " a-a"},
	} {
		if got := ops(Lines(x.a, x.b)); got != x.want {
			t.Errorf("%q %q: %s, want %s", x.a, x.b, got, x.want)
		}
	}
}

// Whatever the texts, both sides can be read back from the comparison.
func TestLinesKeepBothSides(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	text := func(n int) string {
		var b strings.Builder
		for range r.IntN(n) {
			b.WriteString(string(rune('a'+r.IntN(4))) + "\n")
		}
		return b.String()
	}
	check := func(a, b string) {
		var x, y strings.Builder
		for _, l := range Lines(a, b) {
			if l.Op != "+" {
				x.WriteString(l.Text + "\n")
			}
			if l.Op != "-" {
				y.WriteString(l.Text + "\n")
			}
		}
		if x.String() != a || y.String() != b {
			t.Fatalf("%q %q", a, b)
		}
	}
	for range 300 {
		check(text(20), text(20))
	}
	check(strings.Repeat("a\nb\n", 1500), strings.Repeat("c\n", 3000)) // past the size of the table
}

func TestAround(t *testing.T) {
	a := strings.Repeat("x\n", 10) + "old\n" + strings.Repeat("y\n", 10)
	got := Around(Lines(a, strings.Replace(a, "old", "new", 1)), 1)
	if s := ops(got); s != "~ x-old+new y~" {
		t.Errorf("%s", s)
	}
}

func TestProjects(t *testing.T) {
	p := func(files ...string) *cast.Project {
		out := &cast.Project{}
		for i := 0; i < len(files); i += 2 {
			out.Files = append(out.Files, cast.File{Path: files[i], Data: []byte(files[i+1]), Binary: files[i] == "bin"})
		}
		return out
	}
	got := Projects(p("a", "1\n", "bin", "x", "c", "1\n2\n", "gone", "z\n"), p("a", "1\n", "b", "n\n", "bin", "y", "c", "1\n3\n"))
	var s []string
	for _, f := range got {
		s = append(s, f.Path+" "+f.Status)
	}
	if strings.Join(s, ", ") != "a same, b added, bin changed, c changed, gone removed" || got[3].Added != 1 || got[3].Gone != 1 || got[2].Lines != nil {
		t.Errorf("%+v", got)
	}
}
