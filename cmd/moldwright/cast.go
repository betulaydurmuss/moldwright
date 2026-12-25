package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/betulaydurmuss/moldwright/internal/cast"
	"github.com/betulaydurmuss/moldwright/internal/mold"
	"github.com/betulaydurmuss/moldwright/internal/report"
	"github.com/betulaydurmuss/moldwright/internal/schema"
	"github.com/betulaydurmuss/moldwright/internal/tmpl"
)

func init() {
	register(command{"cast", "make a project from a mold", castCmd})
	register(command{"status", "tell which files of a project were edited since", statusCmd})
	register(command{"update", "bring a project up to a newer mold", updateCmd})
}

func answerFlags(fs *flags) (*string, setFlag) {
	set := setFlag{}
	fs.Var(set, "set", "an answer as name=value; may be given many times")
	return fs.String("answers", "", "JSON file with answers (- for standard input)"), set
}

func castCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("cast", stderr, "<mold>")
	out := fs.String("o", "", "folder to write to")
	file, set := answerFlags(fs)
	ask := fs.Bool("ask", false, "ask on the terminal for what is not answered yet")
	dry := fs.Bool("dry-run", false, "only show which files there would be")
	force := fs.Bool("force", false, "overwrite files that are in the way")
	format := formatFlag(fs)
	if err := parse(fs, args, 1); err != nil {
		return err
	}
	if *out == "" && !*dry {
		return errors.New("say where with -o, or look first with -dry-run")
	}
	if *ask && *file == "-" {
		return errors.New("-ask and -answers - both read standard input")
	}
	m, err := openMold(fs.Arg(0))
	if err != nil {
		return err
	}
	answers, err := answersFrom(*file, set, os.Stdin)
	if err != nil {
		return err
	}
	if *ask {
		if err := interview(m, answers, os.Stdin, stderr); err != nil {
			return err
		}
	}
	p := cast.Build(m, answers)
	if *dry {
		if err := report.Project(stdout, *format, p); err != nil {
			return err
		}
		return p.Err()
	}
	if err := cast.Write(*out, p, cast.NewLock(m, p), *force); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(stdout, "%d files in %s, %d left out\n", len(p.Files), *out, len(p.Skipped)); err != nil {
		return err
	}
	if p.Next != "" {
		_, err = fmt.Fprintf(stdout, "\n%s\n", strings.TrimSuffix(p.Next, "\n"))
	}
	return err
}

// interview goes through the questions that apply and have no answer yet.
// An empty line takes the default.
func interview(m *mold.Mold, answers map[string]any, in io.Reader, out io.Writer) error {
	lines := bufio.NewScanner(in)
	lines.Buffer(nil, 1<<20)
	for i := range m.Questions {
		q := &m.Questions[i]
		if _, there := answers[q.Name]; there || q.Computed != "" {
			continue
		}
		state := m.Resolve(answers).States[i]
		if state.Source == schema.Skipped {
			continue
		}
		fmt.Fprintf(out, "%s%s: ", q.Label(), choices(q, state))
		for {
			if !lines.Scan() {
				return errors.Join(lines.Err(), fmt.Errorf("the input ended before %s was answered", q.Name))
			}
			s := strings.TrimSpace(lines.Text())
			if s == "" && (state.Source == schema.Default || !q.Required) {
				break
			}
			v, err := q.Coerce(s)
			if err == nil {
				answers[q.Name] = v
				break
			}
			fmt.Fprintf(out, "  that %s\n%s: ", err, q.Label())
		}
	}
	return nil
}

func choices(q *schema.Question, s schema.State) string {
	hint := ""
	if len(q.Options) > 0 {
		var vs []string
		for _, o := range q.Options {
			vs = append(vs, o.Value)
		}
		hint = " (" + strings.Join(vs, ", ") + ")"
	}
	if s.Source != schema.Default {
		return hint
	}
	if xs, ok := s.Value.([]any); ok {
		var vs []string
		for _, x := range xs {
			t, err := tmpl.Text(x)
			if err != nil {
				return fmt.Sprintf("%s [%d records]", hint, len(xs))
			}
			vs = append(vs, t)
		}
		return hint + " [" + strings.Join(vs, ", ") + "]"
	}
	t, _ := tmpl.Text(s.Value)
	return hint + " [" + t + "]"
}

func statusCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("status", stderr, "<project>")
	format := formatFlag(fs)
	if err := parse(fs, args, 1); err != nil {
		return err
	}
	l, cs, err := cast.Status(fs.Arg(0))
	if err != nil {
		return err
	}
	return report.Changes(stdout, *format, "cast from "+l.Mold+" "+l.Version, cs, cs, cast.Untouched)
}

func updateCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("update", stderr, "<mold> <project>")
	file, set := answerFlags(fs)
	dry := fs.Bool("dry-run", false, "only show what would happen")
	format := formatFlag(fs)
	if err := parse(fs, args, 2); err != nil {
		return err
	}
	m, err := openMold(fs.Arg(0))
	if err != nil {
		return err
	}
	answers, err := answersFrom(*file, set, os.Stdin)
	if err != nil {
		return err
	}
	plan, err := cast.PlanUpdate(fs.Arg(1), m, answers)
	if err != nil {
		return err
	}
	title := fmt.Sprintf("%s %s to %s", plan.Mold, plan.From, plan.To)
	if err := report.Changes(stdout, *format, title, plan, plan.Changes, cast.Same); err != nil {
		return err
	}
	if len(plan.Dropped) > 0 {
		fmt.Fprintf(stderr, "no longer asked for: %s\n", strings.Join(plan.Dropped, ", "))
	}
	if *dry {
		return nil
	}
	if n := plan.Count(cast.Conflict); n > 0 {
		fmt.Fprintf(stderr, "%d files were changed here and in the mold; the mold's version is beside them, ending in %s\n", n, cast.NewSuffix)
	}
	return plan.Apply(fs.Arg(1))
}
