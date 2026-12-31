package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

// everyTarget is what `-target=all` asks of: the platforms the language is for.
var everyTarget = []string{"go", "browser", "java", "windows"}

// checkCmd says whether a program is accepted on one target, and what of it is proven, or on several, and so where it is portable: legality is of a program and a target, and portability is it asked of more than one (ADR 0026).
func checkCmd(c *command, args []string) error {
	f := newFlags(c.name)
	words, err := f.parse(args)
	if err != nil {
		return err
	}
	src, err := one(words)
	if err != nil {
		return err
	}
	targets, path, err := f.folders()
	if err != nil {
		return err
	}
	asked := split(f.target)
	every := f.target == "all"
	if every {
		asked = everyTarget
	}
	switch len(asked) {
	case 0:
		return &usageError{"-target names none"}
	case 1:
		return proven(targets, src, asked[0], path, f.verbose, f.draft)
	}
	accepted, err := portable(src, asked, targets, func(target, out string) []string {
		again := []string{"gen", "-name=", "-target=" + target, "-o", out}
		if f.draft {
			again = append(again, "-draft")
		}
		if f.root != "" {
			again = append(again, "-root="+f.root)
		}
		if f.lib != "" {
			again = append(again, "-lib="+f.lib)
		}
		if f.layers != "" {
			again = append(again, "-layers="+f.layers)
		}
		return append(again, src)
	})
	if err != nil {
		return err
	}
	if len(accepted) == 0 || !every && len(accepted) < len(asked) {
		return &exitError{1}
	}
	return nil
}

// proven says what the IR's interval domain proves of a program on one target: how many integer operations it proves inside their word, and how many loops it proves to end, per exported definition (ir.Decide, docs/spec/ir.md §7), and
// when asked each operation it could not prove, by its source application and its interval. It runs what `oro gen` runs, the evaluator through the decision and the representations, every instance counted.
// The part of the target the program mentions is loaded, and where that is refused the whole, whose refusal is the program's (emit/loadpart.go).
func proven(targetDir, src, target, path string, verbose, draft bool) error {
	part, err := provenOn(false, targetDir, src, target, path, verbose, draft)
	if err != nil && part {
		_, err = provenOn(true, targetDir, src, target, path, verbose, draft)
	}
	return err
}

func provenOn(whole bool, targetDir, src, target, path string, verbose, draft bool) (bool, error) {
	layers, err := emit.SearchPath(src, targetDir)
	if err != nil {
		return false, err
	}
	ds := libDirs(src, path)
	tg, part, err := emit.LoadTargetFor(whole, src, target, layers, ds)
	if err != nil {
		return part, err
	}
	text, err := os.ReadFile(src)
	if err != nil {
		return part, err
	}
	forms, err := core.ReadCompiled(string(text), src, filepath.SplitList(path))
	if err != nil {
		return part, fmt.Errorf("%s: %w", src, err)
	}
	r, err := core.LoadResolved(forms, core.SearchPathOf(src, ds), tg)
	if err != nil {
		return part, err
	}
	var note func(string)
	if draft {
		r.Draft = &core.Draft{}
		note = func(s string) { fmt.Fprintln(os.Stderr, "note:", s) }
	}
	us, err := eval.Compile(tg, r, "intervals", draft, note)
	if err != nil {
		return part, eval.Told(tg, r, "intervals", draft, err)
	}
	total, held, loops, halts := 0, 0, 0, 0
	var order, endless []string
	var all []eval.Unit
	for _, u := range us {
		all = append(append(all, u), u.Started...)
	}
	for _, u := range all {
		leg := u.Leg
		total += leg.Ops
		held += leg.Proven
		loops += leg.Loops
		halts += leg.Halts
		for _, at := range leg.Endless {
			if l := "  " + u.Local + ", " + at + ": this loop is not proven to end"; !slices.Contains(endless, l) {
				endless = append(endless, l)
			}
		}
		if o := ir.OrderOf(tg, u.Func); o != nil {
			order = append(order, o.Text()...)
		}
		if verbose {
			fmt.Printf("  %-24s %3d/%-3d ops  %d/%d loops\n", u.Local, leg.Proven, leg.Ops, leg.Halts, leg.Loops)
			for _, m := range leg.Unproven {
				fmt.Printf("      %s\n", m)
			}
			for _, m := range ir.KeptForGood(tg, u.Func) {
				fmt.Printf("      %s\n", m)
			}
		}
	}
	pct := 0.0
	if total > 0 {
		pct = 100 * float64(held) / float64(total)
	}
	fmt.Printf("%-24s %3d/%-3d ops (%5.1f%%)  loops %d/%d terminate\n",
		filepath.Base(src), held, total, pct, halts, loops)
	for _, l := range slices.Concat(endless, order, eval.Unasked(tg, r)) {
		fmt.Println(l)
	}
	return part, nil
}

func split(s string) []string {
	var out []string
	for _, f := range strings.Split(s, ",") {
		if f = strings.TrimSpace(f); f != "" {
			out = append(out, f)
		}
	}
	return out
}

type verdict struct {
	target   string
	accepted bool
	detail   string // the integer note when accepted, the refusal's first line when not
}

// portable says where src is accepted. Portability is a property the compiler COMPUTES, not one the language guarantees (ADR 0001): for a program P and the targets T it is compiled for,
//
//	A(P) = { T : T accepts P }          P is portable to S  ⟺  S ⊆ A(P)
//
// and the integer window survives only as a DERIVED number, the meet of the accepting targets' words, W(A(P)) = ⋂ word_T. A refused target is listed with the first line of its refusal. Each is compiled in a process of its own, at once.
func portable(src string, targets []string, dir string, again func(target, out string) []string) (accepted []string, err error) {
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	work, err := os.MkdirTemp("", "oro-check-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)
	vs := make([]verdict, len(targets))
	var wg sync.WaitGroup
	for i, t := range targets {
		wg.Add(1)
		go func(i int, t string) {
			defer wg.Done()
			b, err := exec.Command(self, again(t, filepath.Join(work, "out."+t))...).CombinedOutput()
			vs[i] = verdict{target: t, accepted: err == nil, detail: summarize(string(b), err == nil)}
		}(i, t)
	}
	wg.Wait()

	fmt.Println(src)
	var refused []string
	for _, v := range vs {
		state := "refused "
		if v.accepted {
			state = "accepted"
			accepted = append(accepted, v.target)
		} else {
			refused = append(refused, v.target)
		}
		fmt.Printf("  %-8s %s  %s\n", v.target, state, v.detail)
	}
	switch {
	case len(accepted) == 0:
		fmt.Println("portable to no target")
	case len(refused) == 0:
		fmt.Printf("portable to %s\n", strings.Join(accepted, ", "))
	default:
		fmt.Printf("portable to %s — not %s\n", strings.Join(accepted, ", "), strings.Join(refused, ", "))
	}
	if len(accepted) > 0 {
		w, err := meet(dir, accepted)
		if err != nil {
			return nil, err
		}
		fmt.Printf("W(%s) = %s   (the meet of their words: derived, not assumed — ADR 0026)\n",
			strings.Join(accepted, ", "), w)
	}
	return accepted, nil
}

// meet is ⋂ word_T, the interval every accepting target computes natively.
func meet(dir string, targets []string) (core.Word, error) {
	var w core.Word
	for i, t := range targets {
		tg, err := emit.LoadTargetLayers(t, []string{dir})
		if err != nil {
			return core.Word{}, err
		}
		if i == 0 || tg.Word.Lo > w.Lo {
			w.Lo = tg.Word.Lo
		}
		if i == 0 || tg.Word.Hi < w.Hi {
			w.Hi = tg.Word.Hi
		}
	}
	return w, nil
}

// summarize keeps the line a person needs: gen's integer note for an accepted
// program, and the refusal's first line for a refused one.
func summarize(out string, accepted bool) string {
	lines := strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n")
	if accepted {
		// THE SAME INTEGER, NOT THE SAME COST: a declared range above one
		// target's word is arbitrary precision there and a machine word
		// elsewhere, so the representation a target chose is part of the report.
		var keep []string
		for _, l := range lines {
			if strings.Contains(l, "integer operations bounded") || strings.Contains(l, "in arbitrary precision") {
				keep = append(keep, strings.TrimPrefix(l, "note: ")) // a function by the name the program gives it (eval.Compile)
			}
		}
		return strings.Join(keep, "; ")
	}
	for _, l := range lines {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "note:") && l != "exit status 1" {
			return strings.TrimPrefix(l, "oro: ")
		}
	}
	return "refused"
}
