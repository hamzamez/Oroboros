// Command intervals reports what the IR's interval domain proves about a
// program on one target: how many integer operations it proves inside their
// word, and how many loops it proves terminate, per exported definition
// (ir.Decide, docs/spec/ir.md §7). With -v it lists each operation it could not
// prove, by its source application and its interval.
//
// It runs what cmd/gen runs, the evaluator (docs/spec/eval.md) through the
// decision and the representations, and reports each entry point's verdict,
// every instance counted.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hamzamez/Oroboros/core"
	"github.com/hamzamez/Oroboros/emit"
	"github.com/hamzamez/Oroboros/eval"
)

func main() {
	targets := flag.String("targets", "targets", "directory holding target declarations")
	path := flag.String("path", "lib", "search path for imported modules")
	verbose := flag.Bool("v", false, "list every operation that could not be proven")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: intervals [-v] SRC.oro TARGET\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 2 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*targets, flag.Arg(0), flag.Arg(1), *path, *verbose); err != nil {
		fmt.Fprintln(os.Stderr, "intervals:", err)
		os.Exit(1)
	}
}

func run(targetDir, src, target, path string, verbose bool) error {
	layers, err := emit.SearchPath(src, targetDir)
	if err != nil {
		return err
	}
	ds := dirs(src, path)
	tg, err := emit.LoadTargetLayers(target, layers, ds)
	if err != nil {
		return err
	}
	text, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	forms, err := core.ReadCompiled(string(text), src, filepath.SplitList(path))
	if err != nil {
		return err
	}
	r, err := core.LoadResolved(forms, core.SearchPath(ds), tg)
	if err != nil {
		return err
	}
	us, err := eval.Compile(tg, r, "intervals", false, nil)
	if err != nil {
		return err
	}
	total, proven, loops, halts := 0, 0, 0, 0
	for _, u := range us {
		leg := u.Leg
		total += leg.Ops
		proven += leg.Proven
		loops += leg.Loops
		halts += leg.Halts
		if verbose {
			fmt.Printf("  %-24s %3d/%-3d ops  %d/%d loops\n", strings.TrimPrefix(u.Name, "intervals-"), leg.Proven, leg.Ops, leg.Halts, leg.Loops)
			for _, m := range leg.Unproven {
				fmt.Printf("      %s\n", m)
			}
		}
	}
	pct := 0.0
	if total > 0 {
		pct = 100 * float64(proven) / float64(total)
	}
	fmt.Printf("%-24s %3d/%-3d ops (%5.1f%%)  loops %d/%d terminate\n",
		filepath.Base(src), proven, total, pct, halts, loops)
	return nil
}

func dirs(src, path string) []string {
	out := []string{filepath.Dir(src)}
	for _, d := range filepath.SplitList(path) {
		if d != "" {
			out = append(out, d)
		}
	}
	return out
}
