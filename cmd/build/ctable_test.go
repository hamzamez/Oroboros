package build

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/cmd/gen"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/llvm"
	"github.com/hamzamez/oroboros/planted"
)

// ctableC reads tables of each C type as a C compiler lays them out, and writes two.
const ctableC = `typedef struct { float x, y; } V2;
typedef struct { unsigned char r, g, b, a; } Color;
#define OUT __declspec(dllexport)
int _fltused;
OUT float weigh(const float *t, int n) { float s = 0; for (int i = 0; i < n; i++) s += (float)(i + 1) * t[i]; return s; }
OUT float along(const V2 *t, int n) { float s = 0; for (int i = 0; i < n; i++) s += (float)(i + 1) * (100 * t[i].x + t[i].y); return s; }
OUT int many(const V2 *t, long long n) { return (int)n; }
OUT double sumd(const double *t, int n) { double s = 0; for (int i = 0; i < n; i++) s += (i + 1) * t[i]; return s; }
static float last;
OUT void draw(const V2 *t, int n) { last = along(t, n); }
OUT float drawn(void) { return last; }
OUT int ints(const int *t, int n) { int s = 0; for (int i = 0; i < n; i++) s += (i + 1) * t[i]; return s; }
OUT int shorts(const short *t, int n) { int s = 0; for (int i = 0; i < n; i++) s += (i + 1) * t[i]; return s; }
OUT int reds(const Color *t, int n) { int s = 0; for (int i = 0; i < n; i++) s += t[i].r + 2 * t[i].g + 4 * t[i].b + 8 * t[i].a; return s; }
OUT void thirds(float *t, int n) { for (int i = 0; i < n; i++) t[i] = i == 9 ? (t[i] - t[i]) / (t[i] - t[i]) : (float)(i - 1) * 0.25f; }
OUT void doubles(double *t, int n) { for (int i = 0; i < n; i++) t[i] = i; }
OUT void squares(int *t, int n) { for (int i = 0; i < n; i++) t[i] = i * i; }
`

const ctableHeld = `provides TARGET held {
    use llvm
    pub set V2 = record { x ∈ llvm.float, y ∈ llvm.float }
    repr V2 c(x, y)
    pub set Color = record { r ∈ 0..255, g ∈ 0..255, b ∈ 0..255, a ∈ 0..255 }
    repr Color c(r, g, b, a)
    pub set Mixed = record { n ∈ -2^31..2^31-1, at ∈ llvm.float }
    repr Mixed c(n, at)
    pub fn weigh(t ∈ Array(llvm.float), n ∈ -2^31..2^31-1) (llvm.float) where n <= len(t) ensure t' == t && t' ↦ _ { host expr call weigh(t, n) lib "cfloat" }
    pub fn along(t ∈ Array(V2), n ∈ -2^31..2^31-1) (llvm.float) where n <= len(t) ensure t' == t && t' ↦ _ { host expr call along(t, n) lib "cfloat" }
    pub fn ints(t ∈ Array(-2^31..2^31-1), n ∈ -2^31..2^31-1) (-2^31..2^31-1) where n <= len(t) ensure t' == t && t' ↦ _ { host expr call ints(t, n) lib "cfloat" }
    pub fn shorts(t ∈ Array(-2^15..2^15-1), n ∈ -2^31..2^31-1) (-2^31..2^31-1) where n <= len(t) ensure t' == t && t' ↦ _ { host expr call shorts(t, n) lib "cfloat" }
    pub fn reds(t ∈ Array(Color), n ∈ -2^31..2^31-1) (-2^31..2^31-1) where n <= len(t) ensure t' == t && t' ↦ _ { host expr call reds(t, n) lib "cfloat" }
    pub fn thirds(t ∈ Array(llvm.float) inout, n ∈ -2^31..2^31-1) () where n <= len(t) { host stmt call thirds(t, n) lib "cfloat" }
    pub fn doubles(t ∈ Array(llvm.double) inout, n ∈ -2^31..2^31-1) () where n <= len(t) { host stmt call doubles(t, n) lib "cfloat" }
    pub fn squares(t ∈ Array(-2^31..2^31-1) inout, n ∈ -2^31..2^31-1) () where n <= len(t) { host stmt call squares(t, n) lib "cfloat" }
MORE}
`

// ctableRun runs a body whose k is 1 and not known while compiling, beside ctableC.
func ctableRun(t *testing.T, target, more, body string) string {
	t.Helper()
	return ctableOf(t, target, more, "", body)
}

// ctableWith is ctableRun on windows with functions of the program's own.
func ctableWith(t *testing.T, fns, body string) string {
	t.Helper()
	return ctableOf(t, "windows", "", fns, body)
}

func ctableOf(t *testing.T, target, more, fns, body string) string {
	t.Helper()
	return besideC(t, target, ctableC, strings.Replace(ctableHeld, "MORE", more, 1), "use held\nuse io\nuse os\nuse double\nuse num\nuse llvm\n"+
		"fn show(x) () { case num.of_double(x) { 'some(y) -> io.print_line(double.decimal(y)); 'none -> io.print_line(\"none\") } }\n"+
		"fn blank(n ∈ 0..100) (Array(llvm.float)) { array { 0.0 : _ ∈ 0..n - 1 } }\n"+
		"fn weight(t ∈ Array(num.F32)) (llvm.float) where len(t) <= 100 { held.weigh(t, len(t)) }\n"+
		"fn points(k ∈ 0..9) (Array(record { x ∈ num.F32, y ∈ num.F32 })) { array { record { x : round(num.F32, (i + k) ÷ 2), y : i } : i ∈ 0..3 } }\n"+
		fns+"export fn main() {\nk = len(os.Args()) mod 10\n"+body+"\n}\n")
}

// A TABLE OF A C TYPE'S ELEMENTS IS C's ARRAY OF THEM (ADR 0323): four bytes a float and an int, two a short, nothing copied, a part of one its place in it.
func TestATableIsCsArray(t *testing.T) {
	planted.Beside(t)
	// Σ (i+1)(i+k)/2 over 0..3 is 1·½ + 2·1 + 3·1½ + 4·2 = 15
	const floats = "a = array { round(num.F32, (i + k) ÷ 2) : i ∈ 0..3 }\nshow(weight(a))\nshow(held.weigh(a[1:3], 2))"
	// 1·(−1) + 2·0 + 3·1 + 4·2 = 10, and each once more of a short's; C's squares 0 1 4 9 are 0 + 2 + 12 + 36 = 50
	const ints = "a = array { i - k : i ∈ 0..3 }\nio.print_int(held.ints(a, 4))\nio.print(\" \")\nb = array { i - k : i ∈ 0..3 }\nio.print_int(held.shorts(b, 4))\n" +
		"var c := array { k : _ ∈ 0..3 }\nheld.squares(c, 4)\nio.print(\" \")\nio.print_int(held.ints(alloc(c), 4))"
	for _, target := range []string{"windows", "windows32"} {
		if got := ctableRun(t, target, "", floats); got != "15\n4" {
			t.Errorf("%s: a table of floats: want 15 and 4, got\n%s", target, got)
		}
		if got := ctableRun(t, target, "", ints); strings.Join(strings.Fields(got), " ") != "10 10 50" {
			t.Errorf("%s: tables of integers: want 10 10 50, got\n%s", target, got)
		}
	}
	refused := func(body, why string) {
		t.Helper()
		if got := ctableRun(t, "windows", "", body); !strings.HasPrefix(got, "refused") || !strings.Contains(got, why) {
			t.Errorf("%s\nwant a refusal saying %q, got\n%s", body, why, got)
		}
	}
	const both = "a = alloc(array { i - k : i ∈ 0..3 })\nio.print_int(held.ints(a, 4))\nio.print_int(held.shorts(a, 4))"
	refused(both, "one table is held in two ways")
	refused("a = array { round(F64, (i + k) ÷ 10) : i ∈ 0..3 }\nshow(held.weigh(a, 4))", "one table is held in one way")
	if !planted.Due(t) {
		return
	}
	emit.PlantTableOfBytesAlone = true
	if got := ctableRun(t, "windows", "", floats); !strings.HasPrefix(got, "refused") {
		t.Errorf("PlantTableOfBytesAlone: a table of floats is no C type, and it prints\n%s", got)
	}
	emit.PlantTableOfBytesAlone = false
	emit.PlantHostFloatWide = true
	if got := ctableRun(t, "windows", "", "var a := blank(4)\nheld.thirds(a, 4)\nshow(a[3])"); got == "0.5" {
		t.Error("PlantHostFloatWide: C's floats held in eight bytes each are read right")
	}
	emit.PlantHostFloatWide = false
	ir.PlantPointerWidthUnasked = true
	if got := ctableRun(t, "windows", "", both); strings.HasPrefix(got, "refused") && strings.Contains(got, "one table is held in two ways") {
		t.Errorf("PlantPointerWidthUnasked: nothing asks the two widths, and it is\n%s", got)
	}
	ir.PlantPointerWidthUnasked = false
	// asked of the emitter alone: a build compiles once more, giving nothing back, and says that one's reason
	dir := t.TempDir()
	src := filepath.Join(dir, "p.oro")
	for name, text := range map[string]string{src: "use held\nuse io\nuse os\nexport fn main() {\nk = len(os.Args()) mod 10\n" + both + "\n}\n",
		filepath.Join(dir, "held", "windows.oro"): strings.NewReplacer("TARGET", "windows", "MORE", "").Replace(ctableHeld)} {
		if err := errors.Join(os.MkdirAll(filepath.Dir(name), 0o755), os.WriteFile(name, []byte(text), 0o644)); err != nil {
			t.Fatal(err)
		}
	}
	emitted := func() string {
		return fmt.Sprint(gen.Run(gen.Options{Target: "windows", Name: "t", Package: "main", Out: filepath.Join(dir, "t.ll"), Targets: "../../targets", Path: "../../lib", Src: src}))
	}
	if got := emitted(); !strings.Contains(got, "one table is held in two ways") {
		t.Errorf("a table of two widths, emitted: %s", got)
	}
	ir.PlantWidthsUnsaid = true
	if got := emitted(); !strings.Contains(got, "W11") {
		t.Errorf("PlantWidthsUnsaid: what is given back is asked first, and says no reason of the program's, and here\n%s", got)
	}
	ir.PlantWidthsUnsaid = false
}

// A TABLE OF RECORDS IS GIVEN TO C AS ITS ARRAY OF STRUCTS, in the struct's order of fields and not the record's (ADR 0323).
func TestATableOfRecordsIsCsArrayOfStructs(t *testing.T) {
	planted.Beside(t)
	// Σ (i+1)(100·(i+1)/2 + i): 50 + 2·101 + 3·152 + 4·203 = 1520, and of the last two 152 + 2·203 = 558
	const points = "p = points(k)\nshow(held.along(p, len(p)))\nshow(held.along(p[2:4], 2))"
	// r + 2g + 4b + 8a of (0,10,20,1) and (1,10,20,1): 108 + 109
	const colors = "io.print_int(held.reds(array { record { r : i, g : 10 * k, b : 20, a : 1 } : i ∈ 0..1 }, 2))"
	for _, target := range []string{"windows", "windows32"} {
		if got := ctableRun(t, target, "", points); got != "1520\n558" {
			t.Errorf("%s: a table of points: want 1520 and 558, got\n%s", target, got)
		}
		if got := ctableRun(t, target, "", colors); got != "217" {
			t.Errorf("%s: a table of colours: want 217, got\n%s", target, got)
		}
	}
	for _, c := range []struct{ more, why, body string }{
		{"    pub fn mixed(t ∈ Array(Mixed)) () where len(t) <= 2^31-1 { host stmt call ints(t, len(t)) lib \"cfloat\" }\n", "of one C type", points},
		{"    pub fn sly(t ∈ Array(V2)) () where len(t) <= 2^31-1 { host stmt call along(t, len(t)) lib \"cfloat\" }\n", "is a table the call may write", "p = alloc(points(k))\nheld.sly(p)\nshow(held.along(p, len(p)))"},
	} {
		if got := ctableRun(t, "windows", c.more, c.body); !strings.HasPrefix(got, "refused") || !strings.Contains(got, c.why) {
			t.Errorf("want a refusal saying %q, got\n%s", c.why, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantRowsAsHeld = true
	if got := ctableRun(t, "windows", "", colors); got == "217" {
		t.Error("PlantRowsAsHeld: the fields in the record's order are read right")
	}
	emit.PlantRowsAsHeld = false
	ir.PlantFormatsJoinedWide = true
	if got := ctableRun(t, "windows", "", points); !strings.Contains(got, "one table is held in one way") {
		t.Errorf("PlantFormatsJoinedWide: integers beside floats are no floats, and here\n%s", got)
	}
	ir.PlantFormatsJoinedWide = false
	const counted = "    pub fn counted(t ∈ Array(V2)) (-2^31..2^31-1) where len(t) <= 2^63-1 ensure t' == t && t' ↦ _ { host expr call many(t, len(t)) lib \"cfloat\" }\n"
	if got := ctableRun(t, "windows", counted, "io.print_int(held.counted(points(k)))"); got != "4" {
		t.Errorf("a table of points and its length: want 4, got\n%s", got)
	}
	llvm.PlantRowsLengthOfFields = true
	if got := ctableRun(t, "windows", counted, "io.print_int(held.counted(points(k)))"); got != "8" {
		t.Errorf("PlantRowsLengthOfFields: a point is counted once a field, 8, and here\n%s", got)
	}
	llvm.PlantRowsLengthOfFields = false
}

// C WRITES NO TABLE OF NUMBERS (ADR 0322): what it writes may be NaN, so it is written into a table of its own set, which one door makes numbers.
func TestCWritesNoTableOfNumbers(t *testing.T) {
	planted.Beside(t)
	const wrote = "var a := array { round(F64, (i + k) ÷ 2) : i ∈ 0..3 }\nheld.doubles(a, 4)\nif a[3] > 2 { io.print_int(1) } else { io.print_int(2) }"
	// in an arm that ends a loop's turn, which nothing asked
	const inLoop = "var a := array { round(F64, (i + k) ÷ 2) : i ∈ 0..3 }\nloop j = 0 { j >= 2 -> (); else -> { if a[3] > 2 { io.print_int(1) } else { io.print_int(2) }; held.doubles(a, 4); again(j + 1) } }"
	for _, body := range []string{wrote, inLoop} {
		// the table is C's from its birth (ir/hostwrites.go), and what is read of it is no number
		if got := ctableRun(t, "windows", "", body); !strings.HasPrefix(got, "refused") || !strings.Contains(got, "is no number until it is read as one") {
			t.Errorf("%s\nwant a refusal, got\n%s", body, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantHostWritesNumbers = true
	if got := ctableRun(t, "windows", "", wrote); strings.Contains(got, "the table given there is of numbers") {
		t.Errorf("PlantHostWritesNumbers: %s", got)
	}
	ir.PlantHostWritesNumbers = false
}

// A TABLE OF C's FLOATS COMES IN BY ONE DOOR (ADR 0322): num.numbers reads each once, and what it answers is a table of numbers wherever it is given, one NaN among them 'none.
func TestATableOfFloatsComesInByOneDoor(t *testing.T) {
	planted.Beside(t)
	// −¼ 0 ¼ ½ weigh −¼ + 0 + ¾ + 2 = 2½; the tenth is NaN
	const door = "var a := blank(4)\nheld.thirds(a, 4)\ncase num.numbers(num.F32, a) { 'some(t) -> show(weight(t)); 'none -> io.print_line(\"none\") }\n" +
		"var b := blank(10)\nheld.thirds(b, 10)\ncase num.numbers(num.F32, b) { 'some(t) -> show(weight(t)); 'none -> io.print_line(\"none\") }"
	for _, target := range []string{"windows", "windows32"} {
		if got := ctableRun(t, target, "", door); got != "2.5\nnone" {
			t.Errorf("%s: want 2.5 and none, got\n%s", target, got)
		}
	}
	const unread = "var a := blank(4)\nheld.thirds(a, 4)\nshow(weight(a))"
	if got := ctableRun(t, "windows", "", unread); !strings.HasPrefix(got, "refused") || !strings.Contains(got, "is Array(llvm.float), but Array(float(2, 24, -126, 127)) is required here") {
		t.Errorf("a table C wrote given as numbers: %s", got)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantFloatsNumberAny = true
	if got := ctableRun(t, "windows", "", door); !strings.Contains(got, "may overflow float(2, 24, -126, 127)") {
		t.Errorf("PlantFloatsNumberAny: a float is any double, and here\n%s", got)
	}
	ir.PlantFloatsNumberAny = false
	ir.PlantAbsentAnyDouble = true
	if got := ctableRun(t, "windows", "", door); !strings.HasPrefix(got, "refused") {
		t.Errorf("PlantAbsentAnyDouble: the table that is not there holds any double, and here\n%s", got)
	}
	ir.PlantAbsentAnyDouble = false
}

// TestWholeNumbersInATableAreFloatsToC: a table is a function, and one of whole numbers given where C wants floats is that function followed by their inclusion, as one whole number given there is: at a
// rule, at its index alone, in a record's field, and where the program reads the table too, whose numbers stay whole. A table made already is of integers, and refused; so is a number that is no float.
// A function without an answer gives the table back, of what it held where the declaration says so (PlantGivenTableForgotten).
func TestWholeNumbersInATableAreFloatsToC(t *testing.T) {
	planted.Beside(t)
	const more = "    pub fn sumd(t ∈ Array(llvm.double), n ∈ -2^31..2^31-1) (llvm.double) where n <= len(t) ensure t' == t && t' ↦ _ { host expr call sumd(t, n) lib \"cfloat\" }\n" +
		"    pub fn draw(t ∈ Array(V2)) () where len(t) <= 2^31-1 ensure t' == t && t' ↦ _ { host stmt call draw(t, len(t)) lib \"cfloat\" }\n" +
		"    pub fn drawn() (llvm.float) { host expr call drawn() lib \"cfloat\" }\n"
	const index = "show(held.sumd(array { i : i ∈ 0..3 }, 4))"
	// k is 1: Σ (i+1)i = 20, Σ (i+1)(10i+1) = 210, and of the points 100·210 + 7·10
	const all = index + "\nshow(held.weigh(array { i : i ∈ 0..3 }, 4))\na = array { 10 * i + k : i ∈ 0..3 }\nshow(held.weigh(a, 4))\nio.print_int(a[k mod 3])\n" +
		"show(held.along(array { record { x : 10 * i + k, y : 7 } : i ∈ 0..3 }, 4))"
	const drawn = "held.draw(array { record { x : 10 * i + k, y : 7 } : i ∈ 0..3 })\nshow(held.drawn())"
	for _, target := range []string{"windows", "windows32"} {
		if got := ctableRun(t, target, more, all); got != "20\n20\n210\n11\n21070" {
			t.Errorf("%s: want 20, 20, 210, 11 and 21070, got\n%s", target, got)
		}
		if got := ctableRun(t, target, more, drawn); got != "21070" {
			t.Errorf("%s: what a call without an answer was given: want 21070, got\n%s", target, got)
		}
	}
	for _, c := range []struct{ body, why string }{
		{"a = alloc(array { 10 * i + k : i ∈ 0..3 })\nshow(held.weigh(a, 4))\nio.print_int(a[1])", "a is Array(Int), but Array(llvm.float) is required here"},
		{"show(held.weigh(array { 2^24 * i + k : i ∈ 0..3 }, 4))", "a number not proven to be one"},
	} {
		if got := ctableRun(t, "windows", more, c.body); !strings.HasPrefix(got, "refused") || !strings.Contains(got, c.why) {
			t.Errorf("%s: want a refusal saying %q, got\n%s", c.body, c.why, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantGivenTableForgotten = true
	if got := ctableRun(t, "windows", more, drawn); !strings.Contains(got, "a number not proven to be one") {
		t.Errorf("PlantGivenTableForgotten: what is in the table after is known to nobody, and here\n%s", got)
	}
	ir.PlantGivenTableForgotten = false
	eval.PlantRuleNotIncluded = true
	if got := ctableRun(t, "windows", more, index); !strings.Contains(got, "W5") {
		t.Errorf("PlantRuleNotIncluded: integers in a table of doubles pass the verifier, and here\n%s", got)
	}
	ir.PlantRulesEntryUnchecked = true
	if got := ctableRun(t, "windows", more, index); strings.Contains(got, "W5") || !strings.HasPrefix(got, "refused") {
		t.Errorf("PlantRulesEntryUnchecked: want what LLVM says of an integer stored as a double, got\n%s", got)
	}
	ir.PlantRulesEntryUnchecked = false
	eval.PlantRuleNotIncluded = false
}
