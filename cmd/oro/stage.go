package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
)

// stage prints what is left of each export of src when all that is known is computed: the evaluator's residual, read back as the language it is (ADR 0212, ir.Reify). The thesis is visible in it, a target deciding where evaluation stops:
// `oro stage -target=blas` stops at blas's own dot product, and `-target=go` at one loop.
// As `oro check` does, it loads the part of the target the program mentions, and the whole where that is refused.
func stage(w io.Writer, targetDir, src, target string, steps bool, path string, asJ bool) error {
	var said, notes bytes.Buffer
	part, err := stageOn(false, &said, &notes, targetDir, src, target, steps, path, asJ)
	if err != nil && part {
		said.Reset()
		notes.Reset()
		_, err = stageOn(true, &said, &notes, targetDir, src, target, steps, path, asJ)
	}
	_, _ = notes.WriteTo(os.Stderr)
	if _, werr := said.WriteTo(w); err == nil {
		err = werr
	}
	return err
}

func stageOn(whole bool, w, notes io.Writer, targetDir, src, target string, steps bool, path string, asJ bool) (bool, error) {
	text, err := os.ReadFile(src)
	if err != nil {
		return false, err
	}
	forms, err := core.ReadCompiled(string(text), src, filepath.SplitList(path))
	if err != nil {
		return false, fmt.Errorf("%s: %w", src, err)
	}
	// THE TARGET IS LOADED FIRST, because it may carry definitions of its own —
	// `D_T`, target-system.md §6.2 — and those are part of the program.
	layers, err := emit.SearchPath(src, targetDir)
	if err != nil {
		return false, err
	}
	tg, part, err := emit.LoadTargetFor(whole, src, target, layers, libDirs(src, path))
	if err != nil {
		return part, err
	}
	r, err := core.LoadResolved(forms, core.SearchPathOf(src, libDirs(src, path)), tg)
	if err != nil {
		return part, fmt.Errorf("%s: %w", src, err)
	}
	nfs, err := eval.NormalForms(tg, r, func(s string) { fmt.Fprintf(notes, "note: %s\n", s) })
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
		return part, fmt.Errorf("%s: %w", src, err) // refused on load: no export's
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
			return part, fmt.Errorf("%s: %w", src, err)
		}
		fmt.Fprintln(w, show(nfs[i]))
	}
	if err != nil {
		return part, fmt.Errorf("%s: %w", src, err)
	}
	return part, nil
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
