package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/betulaydurmuss/moldwright/internal/builtin"
	"github.com/betulaydurmuss/moldwright/internal/cast"
	"github.com/betulaydurmuss/moldwright/internal/check"
	"github.com/betulaydurmuss/moldwright/internal/diff"
	"github.com/betulaydurmuss/moldwright/internal/report"
	"github.com/betulaydurmuss/moldwright/internal/trial"
)

func init() {
	register(command{"list", "list the built-in molds", listCmd})
	register(command{"show", "show what a mold asks and what it holds", showCmd})
	register(command{"check", "look for mistakes in a mold", checkCmd})
	register(command{"test", "cast a mold with every pair of answers", testCmd})
	register(command{"compare", "show what other answers or another mold change", compareCmd})
	register(command{"checks", "list what check looks for", tableCmd("checks", report.Checks)})
	register(command{"filters", "list the filters of the template language", tableCmd("filters", report.Filters)})
}

func tableCmd(name string, write func(io.Writer, string) error) func([]string, io.Writer, io.Writer) error {
	return func(args []string, stdout, stderr io.Writer) error {
		fs := newFlags(name, stderr, "")
		format := formatFlag(fs)
		if err := parse(fs, args, 0); err != nil {
			return err
		}
		return write(stdout, *format)
	}
}

func listCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("list", stderr, "")
	format := formatFlag(fs)
	if err := parse(fs, args, 0); err != nil {
		return err
	}
	var ls []report.Line
	for _, name := range builtin.Names {
		m, err := builtin.Open(name)
		if err != nil {
			return err
		}
		ls = append(ls, report.Line{Name: m.Name, Version: m.Version, About: m.About})
	}
	return report.List(stdout, *format, ls)
}

func showCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("show", stderr, "<mold>")
	format := formatFlag(fs)
	if err := parse(fs, args, 1); err != nil {
		return err
	}
	m, err := openMold(fs.Arg(0))
	if err != nil {
		return err
	}
	return report.Show(stdout, *format, m)
}

func checkCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("check", stderr, "<mold>")
	format := formatFlag(fs)
	failOn := fs.String("fail-on", check.Bad, "exit 1 at findings of this level or worse: bad, warn, info or never")
	if err := parse(fs, args, 1); err != nil {
		return err
	}
	fails := map[string][]string{check.Bad: {check.Bad}, check.Warn: {check.Bad, check.Warn}, check.Info: {check.Bad, check.Warn, check.Info}, "never": {}}
	levels, ok := fails[*failOn]
	if !ok {
		return fmt.Errorf("-fail-on %q: want bad, warn, info or never", *failOn)
	}
	m, err := openMold(fs.Arg(0))
	if err != nil {
		return err
	}
	found := check.Run(m, trial.Run(m))
	if err := report.Findings(stdout, *format, m.Name, found); err != nil {
		return err
	}
	for _, l := range levels {
		if check.Worst(found) == l {
			return errFailed
		}
	}
	return nil
}

func testCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("test", stderr, "<mold>")
	format := formatFlag(fs)
	all := fs.Bool("all", false, "list the trials that passed, too")
	if err := parse(fs, args, 1); err != nil {
		return err
	}
	m, err := openMold(fs.Arg(0))
	if err != nil {
		return err
	}
	r := trial.Run(m)
	if err := report.Trials(stdout, *format, r, *all); err != nil {
		return err
	}
	if r.Failed > 0 {
		return errFailed
	}
	return nil
}

func compareCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("compare", stderr, "<mold>")
	file, set := answerFlags(fs)
	change := setFlag{}
	fs.Var(change, "to", "an answer of the other side as name=value; may be given many times")
	with := fs.String("with", "", "another mold for the other side, such as a newer version")
	names := fs.Bool("names", false, "only list the files, not their lines")
	format := formatFlag(fs)
	if err := parse(fs, args, 1); err != nil {
		return err
	}
	if len(change) == 0 && *with == "" {
		return errors.New("say what is different: other answers with -to, or another mold with -with")
	}
	a, err := openMold(fs.Arg(0))
	if err != nil {
		return err
	}
	b := a
	if *with != "" {
		if b, err = openMold(*with); err != nil {
			return err
		}
	}
	answers, err := answersFrom(*file, set, os.Stdin)
	if err != nil {
		return err
	}
	if len(answers) == 0 && len(a.Samples) > 0 {
		answers = a.Samples[0].Answers
	}
	before := cast.Build(a, answers)
	other, _ := answersFrom("", change, nil)
	for k, v := range answers {
		if _, there := other[k]; !there {
			other[k] = v
		}
	}
	after := cast.Build(b, other)
	if err := errors.Join(before.Err(), after.Err()); err != nil {
		return err
	}
	return report.Compare(stdout, *format, diff.Projects(before, after), !*names)
}
