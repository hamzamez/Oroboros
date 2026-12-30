package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

const answersFragment = `provides go hx {
    use go
    use result
    pub fn two(f ∈ fn(x ∈ 0..9) (Int, Bool) calls 1) (Int) { host expr "func(f func(uint8) (int, bool)) int { a, b := f(4); if b { return a }; return -a }(${f})" }
    pub fn narrow(f ∈ fn(x ∈ 0..9) (b ∈ 0..255, ok ∈ Bool) calls 1) (Int) { host expr "func(f func(uint8) (uint8, bool)) int { a, b := f(4); if b { return int(a) }; return -int(a) }(${f})" }
    pub fn res(f ∈ fn(x ∈ 0..9) (r ∈ result.Result(Int, error)) calls 1) (Int) { host expr "func(f func(uint8) (int, error)) int { a, e := f(4); if e != nil { return -1 - a }; return a }(${f})" }
    pub fn act(f ∈ fn(x ∈ 0..9) (r ∈ result.Result((), error)) calls 1) (Int) { host expr "func(f func(uint8) error) int { e := f(4); if e != nil { return -1 }; return 1 }(${f})" }
    pub fn split(f ∈ fn(x ∈ 0..9) (r ∈ result.Result((Int, Array(0..255)), error)) calls 1) (Int) { host expr "func(f func(uint8) (int, []byte, error)) int { a, b, e := f(4); if e != nil { return -1 }; return a + len(b) }(${f})" }
    pub fn found(f ∈ fn(x ∈ 0..9) (Int, Option(error)) calls 1) (Int) { host expr "func(f func(uint8) (int, error)) int { a, e := f(4); if e != nil { return -a }; return a }(${f})" }
    pub fn one(f ∈ fn(x ∈ 0..9) (r ∈ 0..255) calls 1 ordered) (0..255) ensure f' ↦ _ { host expr "func(f func(uint8) uint8) int { return int(f(4)) }(${f})" }
}
`

func answering(e string) string {
	return "use hx\nuse go\nuse go/errors\nuse io\nuse result\nexport fn main() { ignore(errors.New(\"\")); io.print_int(" + e + ") }\n"
}

// A FUNCTION GIVEN TO A HOST ANSWERS WHAT ITS CLAIM SAYS, SEVERAL VALUES AND A Result AMONG THEM (callbackanswers-2026-12-23): the host is given s ∘ f ∘ r, s on
// the answer's structure. Each answer is of its part's set, which a table's elements are asked of here and a number's range on the IR.
func TestAFunctionGivenToAHostAnswersSeveral(t *testing.T) {
	for _, c := range []struct{ e, want string }{
		{"hx.two(fn(x) { (x + 1, x < 9) })", "5"},
		{"hx.narrow(fn(x) { (x + 200, x < 3) })", "-204"},
		{"hx.res(fn(x) { if x > 3 { result.'err(errors.New(\"big\")) } else { result.'ok(x + 1) } })", "-1"},
		{"hx.res(fn(x) { if x > 4 { result.'err(errors.New(\"big\")) } else { result.'ok(x + 1) } })", "5"},
		{"hx.act(fn(x) { if x > 4 { result.'err(errors.New(\"big\")) } else { result.'ok(()) } })", "1"},
		{"hx.act(fn(x) { if x > 3 { result.'err(errors.New(\"big\")) } else { result.'ok(()) } })", "-1"},
		{"hx.split(fn(x) { result.'ok((x, array { 1, 2 })) })", "6"},
		{"hx.found(fn(x) { (x, if x > 3 { 'some(errors.New(\"big\")) } else { 'none }) })", "-4"},
	} {
		if out, err := runWith(t, answersFragment, answering(c.e)); err != nil || out != c.want {
			t.Errorf("%s: want %s, got %q, %v", c.e, c.want, out, err)
		}
	}
	bad := []struct{ e, want string }{
		{"hx.two(fn(x) { (x, 3) })", "an integer literal is Int, but Bool is required here"},
		{"hx.two(fn(x) { x })", "x is Int, but Int × Bool is required here"},
		{"hx.res(fn(x) { result.'ok(\"a\") })", "a string literal is String, but Int is required here"},
		{"hx.res(fn(x) { result.'err(3) })", "an integer literal is Int, but error is required here"},
		{"hx.narrow(fn(x) { (x + 300, true) })", "answers [300, 309], which is not proven inside 0..255"},
		{"hx.split(fn(x) { result.'ok((x, array { 7, 700 })) })", "the function given to hx.split answers in Array(0..255), and is given a value outside it: the entry at index 1 is 700"},
	}
	for _, c := range bad {
		if _, err := runWith(t, answersFragment, answering(c.e)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: want a refusal saying %q, got %v", c.e, c.want, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantAnswerTableUnowed = true
	defer func() { eval.PlantAnswerTableUnowed = false }()
	last := bad[len(bad)-1]
	if _, err := runWith(t, answersFragment, answering(last.e)); err == nil || strings.Contains(err.Error(), last.want) {
		t.Errorf("with the fault planted the table is Go's to refuse: %v", err)
	}
}

// WHAT A λ LENT A BUFFER ANSWERS IS DECIDED, as another's is: 304 said to be in 0..255 reached the host as 48 where the λ wrote a buffer of its caller's.
// ir.PlantLentAnswerUndecided.
func TestALentFunctionsAnswerIsDecided(t *testing.T) {
	src := func(add string) string {
		return "use hx\nuse io\nexport fn main() { var b := array { 0, 0, 0 }; n = hx.one(fn(x) { b[1] := x; x + " + add + " }); io.print_int(n + b[1]) }\n"
	}
	if out, err := runWith(t, answersFragment, src("200")); err != nil || out != "208" {
		t.Errorf("want 208, got %q, %v", out, err)
	}
	if _, err := runWith(t, answersFragment, src("300")); err == nil || !strings.Contains(err.Error(), "hx.`one~f` answers [300, 309], which is not proven inside 0..255") {
		t.Errorf("want its answer refused, got %v", err)
	}
	if !planted.Due(t) {
		return
	}
	eval.ToldUnderPlants = true
	ir.PlantLentAnswerUndecided = true
	defer func() { ir.PlantLentAnswerUndecided, eval.ToldUnderPlants = false, false }()
	if _, err := runWith(t, answersFragment, src("300")); err == nil || !strings.Contains(err.Error(), "a claim was asked of nobody") || !strings.Contains(err.Error(), "of the function given it") {
		t.Errorf("with the fault planted the claim is asked of nobody, and is told (ADR 0294): %v", err)
	}
	eval.ToldUnderPlants = false
	if out, err := runWith(t, answersFragment, src("300")); err != nil || out != "52" {
		t.Errorf("with the fault planted the host is given 48, and 52 is printed: %q, %v", out, err)
	}
}

// A TEXT HOLDS NOTHING, so a call that takes one and any value puts nothing in it (TestWhatASharedObjectHoldsIsShared's rule). emit.PlantTextHolds.
func TestATextHoldsNothing(t *testing.T) {
	const frag = "provides go hx {\n    use go\n    pub fn boxed(s ∈ go.bytestring) (go.Value) { host expr \"any(${s})\" }\n" +
		"    pub fn both(s ∈ go.bytestring, v ∈ go.Value) (Int) { host expr \"func(s string, v any) int { return len(s) }(${s}, ${v})\" }\n}\n"
	const src = "use hx\nuse io\nuse go/bytes\nexport fn main() { io.print_int(hx.both(\"abc\", bytes.NewBufferString(\"x\"))) }\n"
	if out, err := runWith(t, frag, src); err != nil || out != "3" {
		t.Errorf("want 3, got %q, %v", out, err)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantTextHolds = true
	defer func() { emit.PlantTextHolds = false }()
	if _, err := runWith(t, frag, src); err == nil {
		t.Error("with the fault planted it compiles, so this test cannot see the rule")
	}
}
