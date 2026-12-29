package emit_test

import (
	"strings"
	"testing"
)

// ADR 0084'S RULES, EACH WITH ITS PLANTED FAULT: a program the rule must refuse,
// refused with its reason, beside the program it must accept. examples/pe is
// the program that demanded them; gauntlet/differential/cases/codecs.oro runs
// them on every target.

// compileGo compiles src on go by the compiler that ships (staged_ir_test.go's compileOn, the target with its library
// layers, as cmd/build has it), every refusal returned as a result: what it is asked is only whether the program is accepted.
func compileGo(t *testing.T, src string) (string, error) {
	t.Helper()
	_, err := compileOn(t, "go", src)
	return "", err
}

func accepts(t *testing.T, what, src string) {
	t.Helper()
	if _, err := compileGo(t, src); err != nil {
		t.Errorf("%s: want it accepted, got %v", what, err)
	}
}

func refuses(t *testing.T, what, src, reason string) {
	t.Helper()
	_, err := compileGo(t, src)
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("%s: want it refused with %q, got %v", what, reason, err)
	}
}

// A SEPARATION IS ITS SET AND ITS FORMULA: a parameter's φ an obligation at
// each call, a result's a claim at the definition; a set definition unfolds.
func TestASeparationIsItsSetAndItsFormula(t *testing.T) {
	head := "set Small = set { x ∈ 0..100 : x <= 9 }\nfn f(y ∈ Small) (r ∈ set { z ∈ Int : z >= 1 }) { y + 1 }\n"
	accepts(t, "f(3)", head+"export fn g() (Int) { f(3) }")
	// A separation of ℤ by bounds is its range (numbers.md §2): 0..100 ∩ ↓9 is 0..9.
	refuses(t, "f(12)", head+"export fn g() (Int) { f(12) }", "declared in 0..9, and a call passes 12")
	refuses(t, "a result outside its separation",
		"fn h(y ∈ 0..5) (r ∈ set { z ∈ Int : z >= 10 }) { y }\nexport fn g() (Int) { h(3) }",
		"does not establish")
	// A separation by any other formula is still a formula: inside a former it is lifted (ADR 0228; cmd/gen's
	// TestASeparationInsideAFormer), and as a value it is refused.
	accepts(t, "a separation inside a former",
		"fn h(t ∈ Array(set { z ∈ Int : z * z >= 10 })) (Int) { len(t) }\nexport fn g() (Int) { 1 }")
	refuses(t, "a separation in a computation",
		"export fn g() (Int) { x = set { z ∈ Int : z * z >= 10 }; 1 }", "set { x ∈ S : φ }")
	accepts(t, "replacement", "set S = set { x * 2 : x ∈ 0..9 }\nexport fn g() (Int) { 1 }") // ADR 0229
}

// A RULE KEEPS ITS DOMAIN: ((table n f) i) is (f i) for i ∈ [0, n) only. The
// fault that shipped: a rule's index past its end read f outside the table.
func TestARuleKeepsItsDomain(t *testing.T) {
	head := "fn at(j ∈ 0..5) (Int) { t = array { i + 1 : i ∈ 0..4 }; t[j] }\n"
	refuses(t, "an index past a rule's end", head+"export fn g(j ∈ 0..5) (Int) { at(j) }",
		"a table[j] is an indexing, and j < 5 does not follow")
	accepts(t, "an index inside it", "export fn g(j ∈ 0..4) (Int) { t = array { i + 1 : i ∈ 0..4 }; t[j] }")
}

// A SEGMENT IS ITS TABLE RESTRICTED: b[lo:hi] is k ↦ b[lo + k] on [0, hi − lo),
// formed where 0 ≤ lo ≤ hi ≤ len b, and it fuses.
func TestASegmentIsItsTableRestricted(t *testing.T) {
	head := "fn sum(s ∈ Array(0..255), m ∈ 0..9) (Int) { if m < len(s) { s[m] } else { 0 } }\n"
	accepts(t, "a read inside the segment", head+
		"export fn g(m ∈ 0..9) (Int) { b = array { 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12 }; sum(b[2:6], m) }")
	refuses(t, "a read past the segment's end, inside its table",
		"fn rd(s ∈ Array(0..255)) (Int) { s[4] }\n"+
			"export fn g() (Int) { b = array { 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12 }; rd(b[2:6]) }",
		"s[4] is an indexing, and its index is outside it")
	refuses(t, "a segment whose ends cross",
		"fn rd(s ∈ Array(0..255)) (Int) { len(s) }\n"+
			"export fn g() (Int) { b = array { 1, 2, 3, 4, 5, 6 }; rd(b[4:2]) }",
		"is a segment, a part of its table, and its ends are outside it")
}

// A RANGE IS A STATIC SET (ADR 0213): inf and sup read its ends at compile time, a range staging knows is erased wherever
// it is, a loop's unchanging variable included, and one that would reach run time is refused (Law S): a run-time end, a
// run-time choice of ranges. The evaluator's own test of the rule and its faults is eval's TestARangeIsAStaticSet.
func TestARangeHasNoRunTimeValue(t *testing.T) {
	accepts(t, "sup of a range", "export fn g() (Int) { sup(3..9) - inf(3..9) }")
	accepts(t, "a range carried by a loop, unchanged",
		"export fn g() (Int) { r = loop i = 0, s = 1..2 { i < 2 -> again(i + 1, s); else -> s }; sup(r) }")
	refuses(t, "a range whose end is known at run time",
		"export fn g(n ∈ 1..9) (Int) { r = 0..n; sup(r) }", "sup takes a range with literal ends")
	refuses(t, "a run-time choice of ranges",
		"export fn g(n ∈ 1..9) (Int) { r = if n > 4 { 0..3 } else { 0..7 }; sup(r) }", "which set a choice gives")
}

// A RESULT THAT IS ITS CALLER'S OWN IS A CLAIM (ADR 0268), `ensure r ↦ _`: a table the definition made is; one it was given is not, and with nothing said it is a
// value, copied where the `var` that takes it is written (cmd/build's TestAResultThatIsItsParameterIsACopy runs the aliasing program).
func TestAResultOfItsOwnIsAClaim(t *testing.T) {
	const own = "(r ∈ Array(0..255)) ensure r ↦ _ "
	use := "export fn g() (Int) { var b := h(array { 1, 2 }); b[0] := 3; b[0] }"
	accepts(t, "a table it was given, nothing said", "fn h(s ∈ Array(0..255)) (r ∈ Array(0..255)) { s }\n"+use)
	refuses(t, "a table it was given, said to be its own", "fn h(s ∈ Array(0..255)) "+own+"{ s }\n"+use, "r ↦ _")
	accepts(t, "a table it made", "fn h(s ∈ Array(0..255)) "+own+"{ var r := array { 0 : _ ∈ 0..1 }; r }\n"+use)
}

// AN OUT TABLE IS S'S LONGEST ELEMENT, so S must bound its length.
func TestAnOutTableNeedsALongestElement(t *testing.T) {
	refuses(t, "an out set with no greatest length",
		"use os\nexport fn g() (Int) { (b, r) = os.ReadAt(\"x\", 0, out set { t ∈ Array(0..255) : len(t) >= 4 }); 0 }",
		"formula bounds no length")
}

// A PARTIAL CODEC IS CHECKED: get takes a total codec only.
func TestAPartialCodecIsChecked(t *testing.T) {
	head := "use bytes\nd9 = bytes.codec(0..9, bytes.'le)\nu16 = bytes.codec(0..2^16-1, bytes.'le)\n"
	refuses(t, "get on a partial codec",
		head+"export fn g() (Int) { b = array { 1, 2 }; bytes.get(b, 0, d9) }", "bytes.get")
	accepts(t, "get on a total codec", head+"export fn g() (Int) { b = array { 1, 2 }; bytes.get(b, 0, u16) }")
	accepts(t, "check on a partial codec",
		head+"export fn g() (Int) { b = array { 1, 2 }; case bytes.check(b, 0, d9) { 'some(v) -> v; 'none -> -1 } }")
}

// A BUFFER A HOST FILLS IS NOT ITS ZERO FILL: the elements a host stores in
// place are its parameter's declared set. The fault that shipped: os.ReadAt's
// buffer read as all zeros, so the claim below was proven, and JavaScript's
// 32-bit `|` was chosen for a value past 2³² (examples/pe printed 0x40000000
// for an image base of 0x140000000). With the rule removed this program is
// accepted (checked when the rule was written).
func TestABufferAHostFillsIsNotItsZeroFill(t *testing.T) {
	refuses(t, "a byte a host wrote, claimed zero",
		"use os\nuse result\nexport fn g() (Int) {\n"+
			"    (b, read) = os.ReadAt(\"x\", 0, out set { t ∈ Array(0..255) : len(t) <= 8 })\n"+
			"    (n, r) = read\n"+
			"    case r { result.'err(k) -> 0; result.'ok(u) -> { h = b[0:n]; if len(h) > 0 { x ∈ 0..0 = h[0]; x } else { 0 } } }\n}",
		"the claim x ∈ 0..0 is not proven")
}

// A UNION OF RANGES: string_of's domain, a byte read from a table holds it.
func TestAByteIsAScalar(t *testing.T) {
	accepts(t, "string_of of a byte", "export fn g(b ∈ Array(0..255)) (String) { if len(b) > 0 { string_of(b[0]) } else { \"\" } }")
}
