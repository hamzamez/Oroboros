package core

import (
	"strings"
	"testing"
)

// Every case here is a worked example from the specification. If the spec and
// the implementation disagree, one of them is wrong and the test says which
// pair to look at.
//
//	core-0 §5.1  β
//	core-0 §5.2  δ
//	core-0 §5.3  the same term, two normal forms
//	core-0 §5.4  a residual λ
//	q5   §3      fusion by δ+β, the delayed vector representation
//	q5b  §3      filter by δ+β, the push representation

// testEnv builds a reduction environment from a bare list of primitive names.
// Real programs get theirs from a target file; tests do not need one.
//
// Primitives are PURE here, the opposite of the target-file default, because
// almost every test primitive is arithmetic and the alternative is writing the
// word forty times. A name prefixed with `!` is impure, which is how the
// effect tests declare one.
func testEnv(p *Program, prims ...string) *Env {
	e := &Env{
		Defs: p.Defs,
		Prim: map[string]bool{},
		Pure: map[string]bool{},
		Rec:  map[string]bool{},
		// JavaScript's word, the narrowest a target declares, so a test that
		// folds at all folds on every target (ADR 0026).
		Word: testJS,
	}
	for _, n := range prims {
		pure := !strings.HasPrefix(n, "!")
		n = strings.TrimPrefix(n, "!")
		e.Prim[n] = true
		e.Pure[n] = pure
	}
	e.Prim["let"] = true
	e.Pure["let"] = true
	e.MarkRecursive()
	return e
}

// splitPrims lifts (prim …) and (target …) lines out of a test program, since
// programs may no longer declare either — primitives come from a target file.
// Tests do not need a target file, only a set of names.
func splitPrims(src, target string) (string, []string) {
	var body, prims []string
	for _, line := range strings.Split(src, "\n") {
		tr := strings.TrimSpace(line)
		isPrim := strings.HasPrefix(tr, "(prim ")
		isTarget := strings.HasPrefix(tr, "(target ")
		if !isPrim && !isTarget {
			body = append(body, line)
			continue
		}
		words := strings.FieldsFunc(tr, isPunct)
		// A test may declare several targets; take only the one being reduced.
		if isTarget && len(words) > 1 && words[1] != target {
			continue
		}
		for _, w := range words {
			switch w {
			case "prim", "target", target:
			default:
				prims = append(prims, w)
			}
		}
	}
	return strings.Join(body, "\n"), prims
}

func isPunct(r rune) bool { return r == '(' || r == ')' || r == ' ' || r == '\t' }

// ---------------------------------------------------------------- core-0 §5.1

// ---------------------------------------------------------------- core-0 §5.2

// ---------------------------------------------------------------- core-0 §5.3
//
// The thesis, executable: one word of target declaration separates a BLAS call
// from a loop.

const dotProgram = `(target go   (prim add mul alen aindex fold-range))
(target blas (prim add mul alen aindex fold-range dot))
fn vec(n, f) { fn(sel) { sel(n, f) } }
fn vlen(v) { v(fn(n, f) { n }) }
fn vindex(v, i) { v(fn(n, f) { f })(i) }
fn of_array(a) { vec(alen(a), fn(i) { aindex(a, i) }) }

fn zip(g, a, b) { vec(vlen(a), fn(i) { g(vindex(a, i), vindex(b, i)) }) }
fn sum(v) { fold_range(0.0, vlen(v), fn(acc, i) { add(acc, vindex(v, i)) }) }
fn dot(a, b) { sum(zip(mul, of_array(a), of_array(b))) }

t = dot(p, q)
`

// ---------------------------------------------------------------- core-0 §5.4

// ---------------------------------------------------------------- q5b §3
//
// filter, via the push representation: a collection is its own fold.
//
// This test spent two days encoding the WRONG answer on purpose. β substituted
// unconditionally, so (aindex a i) appeared twice, and concerns.md §1.1 recorded
// that the spec and the implementation disagreed. Call-by-need closed it: the
// element is now bound once, exactly as q5b §3 derived on paper.

// ---------------------------------------------------------------- termination

// ---------------------------------------------------------------- capture

// ---------------------------------------------------------------- normal form

// ---------------------------------------------------------------- reader

func TestReaderRejectsBidiControl(t *testing.T) {
	if _, err := Read("t = add(1, \u202e2)"); err == nil || !strings.Contains(err.Error(), "bidirectional") {
		t.Fatal("expected a bidirectional control to be rejected")
	}
}

// UAX #31 admits letters, not mathematical symbols, so `＋` and `≤` are not
// identifiers. That is the standard's answer and it may not be the one we want
// — see docs/spec/concerns.md, open question on the identifier profile.
func TestReaderRejectsMathSymbolAsIdentifier(t *testing.T) {
	if _, err := ReadTerm("＋"); err == nil {
		t.Fatal("expected U+FF0B to be rejected as an identifier")
	}
}

func TestFloatsRoundTrip(t *testing.T) {
	// ADR 0009: a value must not change by being written down.
	for _, src := range []string{"1.0", "0.1", "0.30000000000000004", "1e+21", "-0.0"} {
		tm, err := ReadTerm(src)
		if err != nil {
			t.Fatalf("read %s: %v", src, err)
		}
		back, err := ReadTerm(tm.String())
		if err != nil {
			t.Fatalf("reread %s -> %s: %v", src, tm, err)
		}
		if !back.Equal(tm) {
			t.Errorf("%s did not round-trip: %v vs %v", src, tm, back)
		}
	}
}

// ---------------------------------------------------------------- fix

// ---------------------------------------------------------------- let
//
// `let` has two roles and one spelling, and the difference between them is the
// whole of the option-1/option-2 question:
//
//   in SOURCE   it is sugar for an application, so it reduces like anything else
//   in RESIDUAL it is the primitive β produced when it declined to substitute
//
// A `let` in a residual can only have come from the reducer, because the reader
// desugars every source-level one — so the two roles never collide.

// ------------------------------------------------------- docs/spec/effects.md
//
// The three denials of §4, one test each, plus the two rules that make them
// enough. `!name` declares an impure primitive; everything else is pure.

// ------------------------------------------------------- docs/spec/modules.md
//
// The claim these test is that modules add NOTHING to the reducer. Every case
// below is checked on the normal form, which is what the reducer produced from
// a fully qualified namespace it cannot tell was ever modular.

// §3 — `.` is the qualifier separator and may not begin, end, or double.
func TestDotIsReserved(t *testing.T) {
	for _, bad := range []string{".x", "x.", "f(x.)"} {
		if _, err := ReadTerm(bad); err == nil {
			t.Errorf("%s should not read as a name", bad)
		}
	}
	// A float is still a float, and a module path, whose `/` is J's division,
	// is a quoted name, one segment (ADR 0067).
	if _, err := ReadTerm("f(1.5, `go/strings`.x)"); err != nil {
		t.Errorf("1.5 and `go/strings` must still read: %v", err)
	}
}

// §5, §6 — the four cells, across a module boundary. This is the case
// namespacing could have silently broken: `num/vec.dot` is both defined by the
// library and provided natively by the target, so δ must be inhibited and the
// native must win. If resolution and declaration keyed different namespaces the
// intersection would be empty and the fallback would be emitted instead.
const moduleProgram = `(target go   (prim add mul alen aindex fold-range))
(target blas (prim add mul alen aindex fold-range num/vec.dot))
module num/vec {
    fn vec(n, f) { fn(sel) { sel(n, f) } }
    fn vlen(v) { v(fn(n, f) { n }) }
    fn vindex(v, i) { v(fn(n, f) { f })(i) }
    fn of_array(a) { vec(alen(a), fn(i) { aindex(a, i) }) }
    fn zip(g, a, b) { vec(vlen(a), fn(i) { g(vindex(a, i), vindex(b, i)) }) }
    fn sum(v) { fold_range(0.0, vlen(v), fn(acc, i) { add(acc, vindex(v, i)) }) }
    pub fn dot(a, b) { sum(zip(mul, of_array(a), of_array(b))) }
}

module main {
    use num/vec
    t = vec.dot(p, q)
}
`
