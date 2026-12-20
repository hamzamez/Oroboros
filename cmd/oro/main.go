// Command oro prints a program's normal form against a target.
//
// The whole thesis is visible from the command line: a target decides where
// evaluation stops.
//
//	oro -target=blas examples/dot.oro           # stops at blas's own dot
//	oro -target=go   examples/native/dot.oro # evaluates to one loop
//
// A NORMAL FORM IS THE EVALUATOR'S RESIDUAL, READ BACK IN J (ADR 0212): each
// exported definition is staged by the evaluator with its parameters unknowns,
// and what it leaves, the code of what the target does not evaluate, is
// printed as the term of the language it is (ir.Reify).
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/hamzamez/Oroboros/core"
	"github.com/hamzamez/Oroboros/emit"
	"github.com/hamzamez/Oroboros/eval"
)

func main() {
	target := flag.String("target", "go", "target whose primitive set defines the normal form")
	dir := flag.String("targets", "targets", "search path for target declarations; the source's own directory is always the nearest layer")
	path := flag.String("path", "lib", "search path for imported modules")
	steps := flag.Bool("steps", false, "print each definition before its normal form")
	asJ := flag.Bool("j", false, "print terms in J, the surface (spec/j.md §6.1), not as core terms")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: oro [-target=NAME] [-steps] [-j] FILE\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(os.Stdout, *dir, flag.Arg(0), *target, *steps, *path, *asJ); err != nil {
		fmt.Fprintf(os.Stderr, "oro: %v\n", err)
		os.Exit(1)
	}
}

func run(w io.Writer, targetDir, src, target string, steps bool, path string, asJ bool) error {
	text, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	forms, err := core.ReadCompiled(string(text), src, filepath.SplitList(path))
	if err != nil {
		return fmt.Errorf("%s: %w", src, err)
	}
	// THE TARGET IS LOADED FIRST, because it may carry definitions of its own —
	// `D_T`, target-system.md §6.2 — and those are part of the program.
	layers, err := emit.SearchPath(src, targetDir)
	if err != nil {
		return err
	}
	tg, err := emit.LoadTargetLayers(target, layers, libDirs(src, path))
	if err != nil {
		return err
	}
	r, err := core.LoadResolved(forms, core.SearchPath(libDirs(src, path)), tg)
	if err != nil {
		return fmt.Errorf("%s: %w", src, err)
	}
	nfs, err := eval.NormalForms(tg, r, func(s string) { fmt.Fprintf(os.Stderr, "note: %s\n", s) })
	// A term is printed as the core's s-expression, or under -j as J's
	// expression for it, the notation a source file is written in.
	show := func(t *core.Term) string {
		if asJ {
			return core.ShowTerm(t)
		}
		return t.String()
	}
	var own *eval.ExportError
	if err != nil && !errors.As(err, &own) {
		return fmt.Errorf("%s: %w", src, err) // refused on load: no export's
	}
	for i, q := range r.Exports {
		if i > len(nfs) {
			break
		}
		if asJ {
			fmt.Fprintf(w, "%s =\n", core.ShowName(q))
		} else {
			fmt.Fprintf(w, "%s =\n", q)
		}
		if steps {
			fmt.Fprintf(w, "     %s\n  ⟶  ", show(r.Defs[q]))
		}
		if i == len(nfs) { // the export refused: what was printed before it stands
			return fmt.Errorf("%s: %w", src, err)
		}
		fmt.Fprintln(w, show(nfs[i]))
	}
	if err != nil {
		return fmt.Errorf("%s: %w", src, err)
	}
	return nil
}

// libDirs is the search path: the entry file's own directory first, so a
// program can keep its modules beside it, then whatever -path adds.
func libDirs(entry, extra string) []string {
	dirs := []string{filepath.Dir(entry)}
	for _, d := range filepath.SplitList(extra) {
		if d != "" {
			dirs = append(dirs, d)
		}
	}
	return dirs
}
