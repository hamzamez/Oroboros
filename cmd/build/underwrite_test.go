package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A FUNCTION A CALL IS GIVEN READS NOTHING THE CALL WRITES (underwrite-2026-12-23): the comparator of a sort of t was judged by what t held before the sort, so an index was
// proven that left its table, and an order was one thing at one call and another at the next. t's length is fixed, and another table may be read. THE PLANTED FAULT:
// PlantReadsWhatIsWritten, with which the first program compiles and stops.
func TestAFunctionReadsNothingItsCallWrites(t *testing.T) {
	planted.Beside(t)
	prog := func(before, key string) string {
		return "use go/slices\nuse go/cmp\nuse io\nfn first(x ∈ Array(Int)) (Int) where 1 <= len(x) { x[0] }\nexport fn main() {\n    var t := array { 0, 1, 2 }\n    ks = array { 9, 3, 4 }\n    " + before +
			"\n    slices.SortFunc(t, fn(a, b) { if " + key + " { cmp.Compare(Int)(ks[a], ks[b]) } else { cmp.Compare(Int)(b, a) } })\n    io.print_int(t[0] * 100 + t[1] * 10 + t[2])\n}\n"
	}
	const want = "SortFunc reads t, which the call is writing"
	bad := prog("", "ks[t[0]] == 9")
	for what, src := range map[string]string{
		"an index by it":       bad,
		"a condition on it":    prog("", "t[0] == 0"),
		"through a definition": prog("", "first(t) == 0"),
		"a part being sorted":  strings.Replace(prog("", "t[0] == 0"), "SortFunc(t,", "SortFunc(t[1:3],", 1),
	} {
		if _, err := runOn(t, src, "go"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: want a refusal saying %q, got %v", what, want, err)
		}
	}
	for what, src := range map[string]string{
		"read before the call": prog("k = t[0]", "k == 0"),
		"its length":           prog("", "len(t) == 3"),
	} {
		if out, err := runOn(t, src, "go"); err != nil || out != "120" {
			t.Errorf("%s: want 120, got %q, %v", what, out, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantReadsWhatIsWritten = true
	defer func() { eval.PlantReadsWhatIsWritten = false }()
	if out, err := runOn(t, prog("", "t[0] == 0"), "go"); err != nil && strings.Contains(err.Error(), want) {
		t.Errorf("with the fault planted it is refused all the same, so this test cannot see the rule: %q, %v", out, err)
	}
}

// A FINISHED MAP IS NOT GIVEN TO A CALL THAT MAY WRITE IT (ADR 0191, of maps): clear(m), declared with nothing said of m, left `len(m)` 0 for every name of m. THE PLANTED
// FAULT: PlantFrozenMapWritten.
func TestAMapACallMayWriteIsNotGivenFinished(t *testing.T) {
	planted.Beside(t)
	const frag = "provides go hx {\n    use go\n    pub fn Zap(m ∈ Map(Int, go.Word)) ()@@ { host stmt \"clear(${m})\" }\n}\n"
	const prog = "use hx\nuse io\nexport fn main() {\n    m = { var b := map(4); b[7] := 1; b }\n    hx.Zap(m)\n    io.print_int(len(m))\n}\n"
	silent := strings.Replace(frag, "@@", "", 1)
	if out, err := runWith(t, silent, prog); err == nil || !strings.Contains(err.Error(), "Zap is a map the call may write") {
		t.Errorf("a finished map: want it refused, got %q, %v", out, err)
	}
	if out, err := runWith(t, strings.Replace(frag, "@@", " ensure m' == m", 1), prog); err != nil {
		t.Errorf("the host's word that it is left as it was should admit it: %q, %v", out, err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantFrozenMapWritten = true
	defer func() { eval.PlantFrozenMapWritten = false }()
	if out, err := runWith(t, silent, prog); err != nil || out != "0" {
		t.Errorf("with the fault planted want the wrong answer 0, got %q, %v", out, err)
	}
}

// A SECOND NAME OF WHAT A CALL TOOK is not read after it (ADR 0205, P3): `u = t`, then a call that may write t's storage, by either name, then u[0], printed what the call
// had left. A store there was refused, and a host's write is one. THE PLANTED FAULTS: PlantHandedStillStands and, of a map, PlantMapReadStale.
func TestASecondNameOfWhatACallTook(t *testing.T) {
	planted.Beside(t)
	const frag = "provides go hx {\n    use go\n    pub fn Zap(m ∈ Map(Int, go.Word)) () { host stmt \"clear(${m})\" }\n    pub fn Zero(t ∈ Array(go.Word)) () { host stmt \"clear(${t})\" }\n}\n"
	prog := func(body string) string { return "use hx\nuse io\nexport fn main() {\n    " + body + "\n}\n" }
	table := prog("var t := array { 7, 8 }\n    u = t\n    hx.Zero(t)\n    io.print_int(u[0])")
	of := prog("var b := map(4)\n    b[7] := 1\n    m = b\n    hx.Zap(m)\n    case m[7] { 'some(x) -> io.print_int(x); 'none -> io.print_int(0) }")
	for what, src := range map[string]string{
		"a table, given by its first name":  table,
		"a table, given by its second name": strings.Replace(table, "Zero(t)", "Zero(u)", 1),
		"a map's value":                     of,
		"how many keys a map has":           prog("var b := map(4)\n    b[7] := 1\n    m = b\n    hx.Zap(b)\n    io.print_int(len(m))"),
	} {
		if out, err := runWith(t, frag, src); err == nil || !strings.Contains(err.Error(), "as they were before the call of hx.Z") {
			t.Errorf("%s: want it refused, got %q, %v", what, out, err)
		}
	}
	kept := prog("var t := array { 7, 8 }\n    k = t[0]\n    hx.Zero(t)\n    io.print_int(k)")
	if out, err := runWith(t, frag, kept); err != nil || out != "7" {
		t.Errorf("what is read before the call: want 7, got %q, %v", out, err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantHandedStillStands = true
	out, err := runWith(t, frag, table)
	eval.PlantHandedStillStands = false
	if err != nil || out != "0" {
		t.Errorf("with a call's writes unread want the wrong answer 0, got %q, %v", out, err)
	}
	eval.PlantMapReadStale = true
	out, err = runWith(t, frag, of)
	eval.PlantMapReadStale = false
	if err != nil || out != "0" {
		t.Errorf("with a map's read unasked want the wrong answer 0, got %q, %v", out, err)
	}
}
