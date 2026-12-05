package eval_test

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"oroboros/emit"
	"oroboros/ir"
)

// THE GATE WHILE THE COMPILER IS REWRITTEN (ADR 0207): the evaluator against the accepted baseline (the old compiler's until the
// switch, 2026-12-05, the evaluator's own since), by answers and proofs, and what it proves run and found true. Every program of the
// outcomes and every example of the book is compiled for a target (ORO_GATE); each difference from the baseline's outcome is one of
// gauntlet/check/eval.txt's, with its reason, or the gate fails;
// a listed difference that is gone fails it too, so the list says what is. Every function whose claims are proven is run, and a proven
// claim found false fails it.
func TestGate(t *testing.T) {
	target := os.Getenv("ORO_GATE")
	if target == "" {
		t.Skip("ORO_GATE")
	}
	known := map[string]string{}
	if text, err := os.ReadFile("../gauntlet/check/eval.txt"); err == nil {
		for _, l := range strings.Split(string(text), "\n") {
			w := strings.SplitN(l, "\t", 4)
			if len(w) == 4 && !strings.HasPrefix(l, "#") && w[1] == target {
				known[w[0]+" "+w[2]] = w[3]
			}
		}
	}
	var diffs []string
	diff := func(kind, src, why string) {
		k := kind + " " + src
		if _, ok := known[k]; ok {
			delete(known, k)
			return
		}
		diffs = append(diffs, fmt.Sprintf("%s\t%s\t%s\t%s", kind, target, src, cut(why, 200)))
	}
	// what is proven is run
	r := rand.New(rand.NewSource(7))
	var src string
	var falses []string
	ir.ProveHook = func(tg *emit.Target, f *ir.Func) {
		for k := 0; k < 60; k++ {
			n, end, bad := runOnce(tg, f, r)
			if bad != "" {
				falses = append(falses, fmt.Sprintf("%s: %s: %s", src, f.Name, bad))
				break
			}
			if n == 0 && end != "" && k > 8 {
				break
			}
		}
	}
	defer func() { ir.ProveHook = nil }()
	// the outcomes
	for _, o := range readOutcomes(t, target) {
		src = o.src
		path := "../" + o.src
		head, _ := os.ReadFile(path)
		first, _, _ := strings.Cut(string(head), "\n")
		checked := strings.Contains(first, "BUILT WITH `-checked`") || strings.HasPrefix(o.src, "gauntlet/")
		var got outcome
		err := guard(func() error { return compileNoting(target, filepath.ToSlash(path), checked, got.count) })
		switch {
		case err != nil && o.emitted:
			diff("LOST", o.src, err.Error())
		case err == nil && !o.emitted:
			diff("GAINED", o.src, strings.Join(o.text, " "))
		case err == nil && (got.ops-got.proven > o.ops-o.proven || got.loops-got.halts > o.loops-o.halts):
			diff("LESS", o.src, fmt.Sprintf("%d of %d, %d of %d; was %d of %d, %d of %d", got.proven, got.ops, got.halts, got.loops, o.proven, o.ops, o.halts, o.loops))
		}
	}
	// the book
	if f, err := os.Open("../gauntlet/check/book-outcomes.txt"); err == nil {
		sc := bufio.NewScanner(f)
		sc.Buffer(nil, 1<<20)
		for sc.Scan() {
			w := strings.SplitN(sc.Text(), "\t", 4)
			if len(w) < 3 || w[0] != target {
				continue
			}
			src = w[1]
			err := guard(func() error { return compileNoting(target, "../"+w[1], false, func(string) {}) })
			switch {
			case err != nil && w[2] == "0":
				diff("LOST", w[1], err.Error())
			case err == nil && w[2] != "0":
				diff("GAINED", w[1], strings.Join(w[3:], " "))
			}
		}
		f.Close()
	}
	sort.Strings(diffs)
	for _, d := range diffs {
		t.Errorf("not in gauntlet/check/eval.txt: %s", d)
	}
	var gone []string
	for k := range known {
		gone = append(gone, k)
	}
	sort.Strings(gone)
	for _, k := range gone {
		t.Errorf("in gauntlet/check/eval.txt and no longer so: %s %s", target, k)
	}
	for _, b := range falses {
		t.Errorf("proven, and false: %s", b)
	}
}

func readOutcomes(t *testing.T, target string) []*outcome {
	f, err := os.Open("../gauntlet/check/outcomes.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var all []*outcome
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<22)
	for sc.Scan() {
		l := sc.Text()
		if strings.HasPrefix(l, "== ") {
			w := strings.Fields(l)
			all = append(all, &outcome{src: w[1], target: w[2], emitted: w[3] == "emitted"})
		} else if n := len(all); n > 0 {
			all[n-1].text = append(all[n-1].text, l)
			all[n-1].count(l)
		}
	}
	var out []*outcome
	for _, o := range all {
		if o.target == target {
			out = append(out, o)
		}
	}
	return out
}
