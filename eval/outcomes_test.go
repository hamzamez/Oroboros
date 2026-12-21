package eval_test

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

type outcome struct {
	src, target  string
	emitted      bool
	ops, proven  int
	loops, halts int
	text         []string
}

var counted = regexp.MustCompile(`(\d+) of (\d+) integer operations bounded; (\d+) of (\d+) loop`)

func (o *outcome) count(line string) {
	if m := counted.FindStringSubmatch(line); m != nil {
		var a, b, c, d int
		fmt.Sscan(m[1], &a)
		fmt.Sscan(m[2], &b)
		fmt.Sscan(m[3], &c)
		fmt.Sscan(m[4], &d)
		o.proven, o.ops, o.halts, o.loops = o.proven+a, o.ops+b, o.halts+c, o.loops+d
	}
}

// Every outcome of the compiler the evaluator replaces: what it accepts is accepted, what it refuses is refused, and nothing it proves
// is left unproven (ADR 0207).
func TestOutcomes(t *testing.T) {
	target := os.Getenv("ORO_OUTCOMES")
	if target == "" {
		t.Skip("ORO_OUTCOMES")
	}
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
	lost, gained, less, n := 0, 0, 0, 0
	var sum, was outcome
	for _, o := range all {
		if o.target != target || os.Getenv("ORO_ONLY") != "" && !strings.Contains(o.src, os.Getenv("ORO_ONLY")) {
			continue
		}
		n++
		src := "../" + o.src
		head, _ := os.ReadFile(src)
		first, _, _ := strings.Cut(string(head), "\n")
		checked := strings.Contains(first, "BUILT WITH `-checked`") || strings.HasPrefix(o.src, "gauntlet/")
		var got outcome
		ir.ProveOpen = nil
		err := guard(func() error {
			return compileNoting(target, filepath.ToSlash(src), checked, got.count)
		})
		open := len(ir.ProveOpen)
		switch {
		case err != nil && o.emitted:
			lost++
			t.Logf("LOST %s: %s", o.src, cut(err.Error(), 260))
		case err == nil && !o.emitted:
			gained++
			t.Logf("GAINED %s: was %s", o.src, cut(strings.Join(o.text, " "), 260))
		case err == nil:
			sum.ops, sum.proven, sum.loops, sum.halts = sum.ops+got.ops, sum.proven+got.proven, sum.loops+got.loops, sum.halts+got.halts
			was.ops, was.proven, was.loops, was.halts = was.ops+o.ops, was.proven+o.proven, was.loops+o.loops, was.halts+o.halts
			if got.ops-got.proven > o.ops-o.proven || got.loops-got.halts > o.loops-o.halts {
				less++
				t.Logf("LESS %s: %d of %d, %d of %d; was %d of %d, %d of %d", o.src, got.proven, got.ops, got.halts, got.loops, o.proven, o.ops, o.halts, o.loops)
			}
			if open > 0 {
				for _, q := range ir.ProveOpen {
					t.Logf("OPEN %s: %s", o.src, q)
				}
			}
		}
	}
	t.Logf("%d: %d lost, %d gained, %d less; %d of %d ops, %d of %d loops, was %d of %d, %d of %d", n, lost, gained, less, sum.proven, sum.ops, sum.halts, sum.loops, was.proven, was.ops, was.halts, was.loops)
	claims(t)
}

func cut(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > n {
		s = s[:n]
	}
	return s
}
