package ir

import (
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A FUNCTION'S LAST FACTS ARE ITS FACTS (lastfacts.go): over a corpus, each time a pass is given the facts of the analysis before, the function is analysed again, and every fact is
// the same. The fault gives them whatever the function has become, and some fact differs.
func TestLastFactsAreTheFacts(t *testing.T) {
	var srcs []string
	for _, g := range []string{"native/*.oro", "table/*.oro", "io/*.oro"} {
		all, err := filepath.Glob(filepath.Join("..", "examples", filepath.FromSlash(g)))
		if err != nil {
			t.Fatal(err)
		}
		srcs = append(srcs, all...)
	}
	srcs = sampleOf(t, srcs)
	defer func() { lastFactsGiven = nil }()
	ask := func(srcs []string) (given int, differ []string) {
		for _, src := range srcs {
			for _, target := range []string{"go", "windows"} {
				lastFactsGiven = func(tg *emit.Target, f *Func, fs []fact) {
					given++
					a := newIntervals(tg, f)
					a.region(f.Body)
					for v := range fs {
						if now := fmt.Sprint(a.fs[v]); v < len(a.fs) && fmt.Sprint(fs[v]) != now {
							differ = append(differ, fmt.Sprintf("%s on %s: %s: %%%d was %v, and is %s", src, target, f.Name, v, fs[v], now))
							break
						}
					}
				}
				_ = CompileWhole(src, target)
			}
		}
		return
	}
	given, differ := ask(srcs)
	for _, d := range differ {
		t.Error(d)
	}
	if given == 0 {
		t.Error("no pass was given the facts of the analysis before: the test sees nothing")
	}
	t.Logf("%d programs, %d answers without an analysis", len(srcs), given)
	// and a function changed since is analysed again: a constant written over
	changed := func() string {
		tg, p, err := compilePath(t, filepath.Join("..", "examples", "table", "dot.oro"), "go", Options{})
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range p.Funcs {
			var c *Stmt
			f.Walk(func(r *Region) {
				for i := range r.Stmts {
					if s := &r.Stmts[i]; c == nil && s.Op == OConst && s.Lit.Kind == core.KInt {
						c = s
					}
				}
			})
			if c != nil {
				f.remembers = true
				analyse(tg, f)
				c.Lit = core.Int(123456789)
				return fmt.Sprint(analyse(tg, f)[c.Res[0]].v)
			}
		}
		t.Fatal("no constant in the program")
		return ""
	}
	want := changed()
	if !strings.Contains(want, "123456789") {
		t.Errorf("a constant written over is %s", want)
	}
	if planted.Due(t) {
		PlantLastFactsOfAnother = true
		got := changed()
		PlantLastFactsOfAnother = false
		if got == want {
			t.Error("with the function not compared, its facts should be what they were, so the witness can fail")
		}
	}
}

// EVERY FIELD IS COMPARED, or is one the analysis does not read: a field added to one of these is read in sameBody or sameStmt, or said here.
func TestLastFactsCompareEveryField(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		of       any
		compared int
		not      []string
	}{
		{Region{}, 8, []string{"Binders", "At"}},
		{Pi{}, 5, nil},
		{Stmt{}, 17, []string{"Binder", "Held", "Halts", "HaltsAsked", "heads", "Shown", "Src", "Of", "Node", "Wrote", "Line", "Answers", "ForClaim", "sized", "At", "To", "In"}},
		{Claim{}, 5, []string{"Of", "What", "Say", "False", "Parts", "SayPart", "FalsePart", "Key", "Known", "Instance", "Memory", "Subjects", "Held", "When", "Found", "Copy", "End", "Root"}},
	} {
		ty := reflect.TypeOf(c.of)
		for _, n := range c.not {
			if _, ok := ty.FieldByName(n); !ok {
				t.Errorf("%s has no field %s", ty, n)
			}
		}
		if n := ty.NumField(); n != c.compared+len(c.not) {
			t.Errorf("%s has %d fields, of which lastfacts.go compares %d and leaves %v: read the new one there", ty, n, c.compared, c.not)
		}
	}
}

// A DECISION'S MODES ARE NO CHANGE OF THE FUNCTION: it writes `exact` on each operation it proved, the analysis reads of a mode only whether the operation wraps, and so the pass that asks after it is answered; and an operation made to wrap is a change.
func TestADecisionsModesAreNoChange(t *testing.T) {
	planted.Beside(t)
	asked := func(wrap bool) (given bool) {
		tg, p, err := compilePath(t, filepath.Join("..", "examples", "table", "dot.oro"), "go", Options{})
		if err != nil {
			t.Fatal(err)
		}
		f := p.Funcs[0]
		var ops []*Stmt
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Mode == MExact {
					ops = append(ops, s)
					s.Mode = MNone
				}
			}
		})
		if len(ops) == 0 {
			t.Fatal("no operation is proven in the program")
		}
		f.remembers = true
		analyse(tg, f)
		for _, s := range ops {
			s.Mode = MExact
		}
		if wrap {
			ops[0].Mode = MWrap
		}
		_, given = f.lastFacts(tg)
		return given
	}
	if !asked(false) {
		t.Error("a function whose operations a decision marked is analysed again")
	}
	if asked(true) {
		t.Error("an operation made to wrap is given the facts it had")
	}
	if !planted.Due(t) {
		return
	}
	PlantModeCompared = true
	defer func() { PlantModeCompared = false }()
	if asked(false) {
		t.Error("with the modes compared, the function should be analysed again, so the witness can fail")
	}
}
