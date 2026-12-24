package core

import (
	"strings"
	"testing"
)

// A CELL IS A MODE, NOT A SET (ADR 0135): a set ranges over values, and a cell
// or a buffer is a place, so a binder writes the value's set and the mode,
// `x ∈ T inout` and `b ∈ Array(V) linear`. The core's formers written at a
// binder are refused, naming the mode; the same declaration with the mode
// reads, so each refusal's premise is the former. The fault: the formers read
// again, as before.
func TestACellIsAModeNotASet(t *testing.T) {
	for _, c := range []struct{ bad, good, reason string }{
		{"fn f(s ∈ cell(0..9)) (Int) { s }\n", "fn f(s ∈ 0..9 inout) (Int) { s }\n", "`x ∈ T inout`, not `cell(T)`"},
		{"fn f(b ∈ buffer(0..255)) (Int) { 0 }\n", "fn f(b ∈ Array(0..255) inout) (Int) { 0 }\n", "`b ∈ Array(V) inout`, not `buffer(V)`"},
	} {
		if _, err := Read(c.bad); err == nil || !strings.Contains(err.Error(), c.reason) {
			t.Errorf("%q: want it refused naming %q, got %v", c.bad, c.reason, err)
		}
		if _, err := Read(c.good); err != nil {
			t.Errorf("%q: the mode's spelling should read, got %v", c.good, err)
		}
		PlantCoreFormerAccepted = true
		_, err := Read(c.bad)
		PlantCoreFormerAccepted = false
		if err != nil {
			t.Errorf("with the formers accepted %q should read, so the case reaches the rule; got %v", c.bad, err)
		}
	}
}

// A LENT BUFFER HANDED BACK IS A PRIMED RESULT (ADR 0140): `(b' ∈ Array(V)
// linear)`, b an `inout` parameter, reads as the core's (buffer V) result, the
// term `(buffer(V))` gave; `buffer(V)` at a result is refused naming the primed
// form; a prime naming no linear parameter is refused; an unprimed linear
// result is still ADR 0084's moved-out region.
func TestALentBufferHandedBackIsAPrimedResult(t *testing.T) {
	primed, err := Read("fn f(b ∈ Array(0..9) inout) (b' ∈ Array(0..9)) { b }\n")
	if err != nil {
		t.Fatalf("the primed result should read: %v", err)
	}
	PlantCoreFormerAccepted = true
	old, err := Read("fn f(b ∈ Array(0..9) inout) (buffer(0..9)) { b }\n")
	PlantCoreFormerAccepted = false
	if err != nil {
		t.Fatalf("the old spelling, with the formers accepted: %v", err)
	}
	if a, b := primed[0].Sig.Result, old[0].Sig.Result; a != b {
		t.Errorf("the primed result is %q and the old one %q: they should be one term", a, b)
	}
	if _, err := Read("fn f(b ∈ Array(0..9) inout) (buffer(0..9)) { b }\n"); err == nil || !strings.Contains(err.Error(), "ADR 0140") {
		t.Errorf("buffer(V) at a result should be refused naming the primed form, got %v", err)
	}
	if _, err := Read("fn f(b ∈ Array(0..9) inout) (c' ∈ Array(0..9)) { b }\n"); err == nil || !strings.Contains(err.Error(), "no `inout` parameter") {
		t.Errorf("a prime naming no linear parameter should be refused, got %v", err)
	}
	if _, err := Read("fn f(n ∈ 0..9) (r ∈ Array(0..9) inout) { var r := array { 0 : _ ∈ 0..n }; r }\n"); err == nil || !strings.Contains(err.Error(), "ensure r ↦ _") {
		t.Errorf("a result that is no parameter handed back is a value, and has no mode: want its claim named, got %v", err)
	}
}

// THE WORDS THAT ARE GONE (ADR 0268) are refused where their old form is written, each naming what says it now, and are names like any other elsewhere.
func TestTheWordsThatAreGoneAreRefused(t *testing.T) {
	for _, c := range [][2]string{
		{"spec odds(n ∈ Nat) (Int) { if n == 0 { 0 } else { odds(n - 1) + 2 } }\n", "is `fn f(x ∈ S) (R) { e }`"},
		{"lemma one(n ∈ Nat) ensure n + 1 > n { }\n", "is `fn L(x ∈ S) () where φ ensure ψ { steps }`"},
		{"fn f(b ∈ Array(Int) linear) { b[0] := 1 }\n", "`x ∈ S inout`"},
		{"fn f(n ∈ 1..9) (r ∈ Array(Int) linear) { array { 0 : _ ∈ 0..n } }\n", "`(r ∈ S) ensure r ↦ _`"},
		{"fn f(b ∈ Array(Int) inout) (b' ∈ Array(Int) linear) { b }\n", "`x ∈ S inout`"},
		{"fn f(b ∈ Array(Int) inout) (b' ∈ Array(Int) inout) { b }\n", "a result takes no mode, and the prime says it is the parameter b"},
		{"fn f(n ∈ 1..9) (r ∈ Array(Int) inout) { array { 0 : _ ∈ 0..n } }\n", "is a value and no place lent"},
		{"fn f(n) { b linear = array { 0 }; b[0] }\n", "a place is `var b := …` (ADR 0047, 0268)"},
	} {
		if _, err := Read(c[0]); err == nil || !strings.Contains(err.Error(), c[1]) || !strings.Contains(err.Error(), "0268") {
			t.Errorf("%q: want it refused naming %q, got %v", c[0], c[1], err)
		}
	}
	for _, c := range [][2]string{
		{"module go/x {\n    pub spec size(h ∈ Int) (Int)\n}\n", "a host's symbol is a header with no body"},
		{"module go/x {\n    pub fn F(f ∈ fn(x ∈ Int) () kept) () { host stmt \"x.F(${f})\" }\n}\n", "`ensure f' ↦ _`"},
		{"module go/x {\n    pub fn F(b ∈ Array(Int) linear) () { host stmt \"x.F(${b})\" }\n}\n", "`x ∈ S inout`"},
		{"module go/x {\n    pub fn F(b ∈ Array(Int) inout) (b' ∈ Array(Int) inout) { host expr \"x.F(${b})\" }\n}\n", "a result takes no mode"},
		{"module go/x {\n    include `go/y/Y`\n}\n", "`axiom T ⊆ I`"},
		{"module go/x {\n    fact max_len (a ∈ Array(A)) len(a) <= 5\n}\n", "`axiom ∀ a ∈ Array(A) : len(a) <= N`"},
	} {
		if _, err := ReadTargetFormsIn(nil, c[0], "../x.oro", "go"); err == nil || !strings.Contains(err.Error(), c[1]) {
			t.Errorf("%q: want it refused naming %q, got %v", c[0], c[1], err)
		}
	}
	if _, err := Read("fn f(spec, lemma, kept, linear) { fact = spec + lemma; include = kept + linear; fact + include }\n"); err != nil {
		t.Errorf("each is a name like another where it is no old form: %v", err)
	}
}
