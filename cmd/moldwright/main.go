// Command moldwright makes projects from molds: folders of templates with a
// description of the questions they ask. It also tries molds out, finds
// mistakes in them and brings projects up to a newer mold.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

type command struct {
	name    string
	summary string
	run     func(args []string, stdout, stderr io.Writer) error
}

var commands = map[string]command{}

func register(c command) { commands[c.name] = c }

var errUsage = errors.New("usage")

// errFailed makes a command exit 1 without printing anything more: its
// report has already said why.
var errFailed = errors.New("failed")

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		usage(stderr)
		return 2
	}
	c, ok := commands[args[0]]
	if !ok {
		fmt.Fprintf(stderr, "moldwright: unknown command %q\n\n", args[0])
		usage(stderr)
		return 2
	}
	if err := c.run(args[1:], stdout, stderr); err != nil {
		if errors.Is(err, errUsage) {
			return 2
		}
		if errors.Is(err, errFailed) {
			return 1
		}
		fmt.Fprintf(stderr, "moldwright %s: %v\n", c.name, err)
		return 1
	}
	return 0
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "moldwright - cast projects from molds: templates with a schema of the questions they ask")
	fmt.Fprintln(w, "\nusage: moldwright <command> [flags]")
	fmt.Fprintln(w, "\ncommands:")
	names := make([]string, 0, len(commands))
	for n := range commands {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Fprintf(w, "  %-12s %s\n", n, commands[n].summary)
	}
	fmt.Fprintln(w, "\nA mold is a folder or a zip file, or the name of a built-in one. Molds never run commands and nothing is fetched.\nThe panel listens on loopback unless -listen-any is given.")
}

// flags are those of one command. Unlike the flag package they may stand
// after the arguments, too.
type flags struct {
	*flag.FlagSet
	args []string
}

// Arg returns an argument that is no flag.
func (f *flags) Arg(i int) string { return f.args[i] }

func (f *flags) read(args []string) error {
	for {
		// The flag package tells itself what is wrong.
		if f.Parse(args) != nil {
			return errUsage
		}
		if f.NArg() == 0 {
			return nil
		}
		f.args = append(f.args, f.FlagSet.Arg(0))
		args = f.Args()[1:]
	}
}

func newFlags(name string, stderr io.Writer, args string) *flags {
	fs := &flags{FlagSet: flag.NewFlagSet(name, flag.ContinueOnError)}
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "usage: moldwright %s [flags] %s\n\nflags:\n", name, args)
		fs.PrintDefaults()
	}
	return fs
}

func init() {
	register(command{"version", "print the version", func(_ []string, stdout, _ io.Writer) error {
		_, err := fmt.Fprintln(stdout, "moldwright", version)
		return err
	}})
}
