package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/hamzamez/oroboros/cmd/build"
)

// argv is how what was built is run.
func (f *flags) argv(out string) []string {
	switch {
	case strings.HasSuffix(out, ".mjs"):
		return []string{"node", out}
	case f.target == "java":
		return []string{"java", "-cp", out, "Main"}
	}
	return []string{out}
}

// runCmd builds a program in a folder of its own and runs it where it was asked: its standard output is the program's alone, and it ends as the program does.
func runCmd(c *command, args []string) error {
	f := newFlags(c.name)
	words, err := f.parse(args)
	if err != nil {
		return err
	}
	if len(words) == 0 {
		return &usageError{"no file is named"}
	}
	src := words[0]
	dir, err := os.MkdirTemp("", "oro-run-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	out := filepath.Join(dir, word(stem(src))+extension(f.target))
	o, err := f.buildOptions(src, out)
	if err != nil {
		return err
	}
	o.ToRun = true
	if !f.verbose {
		o.Notes = io.Discard
		if f.draft {
			o.Notes = draftsAlone{os.Stderr} // what a draft owes is said whoever asks
		}
	}
	if f.said("orders") {
		if f.orders < 1 || f.said("order") {
			return &usageError{"-orders takes how many orders to try, 1 or more, and is given without -order"}
		}
		return tried(f, o, words)
	}
	if err := build.Run(o); err != nil {
		return err
	}
	argv := f.argv(out)
	p := exec.Command(argv[0], append(argv[1:], words[1:]...)...)
	if o.Orders != nil {
		p.Env = append(os.Environ(), fmt.Sprintf("ORO_ORDER=%d", f.order)) // the flag's, whatever this process was given
		if s := o.Orders.Said(); s != "" && !f.verbose {
			fmt.Fprintln(os.Stderr, "note: "+s)
		}
	}
	p.Stdin, p.Stdout, p.Stderr = os.Stdin, os.Stdout, os.Stderr
	err = p.Run()
	var ended *exec.ExitError
	if errors.As(err, &ended) {
		return &exitError{ended.ExitCode()}
	}
	if errors.Is(err, exec.ErrNotFound) {
		return fmt.Errorf("%s is needed to run a program for %s, and is not found", argv[0], f.target)
	}
	return err
}

// draftsAlone writes, of what the compiler remarks, what a draft owes.
type draftsAlone struct{ to io.Writer }

func (d draftsAlone) Write(b []byte) (int, error) {
	for _, l := range strings.SplitAfter(string(b), "\n") {
		if strings.HasPrefix(l, "note: a draft: ") && l != "note: a draft: every claim is proven\n" || strings.HasPrefix(l, "note:   not checked: ") {
			if _, err := io.WriteString(d.to, l); err != nil {
				return 0, err
			}
		}
	}
	return len(b), nil
}
