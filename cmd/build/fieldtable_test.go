package build

import (
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

const fieldTableC = `typedef struct { const float *p; int n; } Floats;
typedef struct { int n; const double *p; } Doubles;
typedef struct { const int *p; int n; } Ints;
typedef struct { const short *p; int n; } Shorts;
typedef struct { int id; Ints in; } Around;
typedef struct { float y, x; } V2;
typedef struct { const V2 *p; int n; } Path;
#define OUT __declspec(dllexport)
int _fltused;
OUT float floats(const Floats *s) { float r = 0; for (int i = 0; i < s->n; i++) r += (float)(i + 1) * s->p[i]; return r; }
OUT double doubles(const Doubles *s) { double r = 0; for (int i = 0; i < s->n; i++) r += (i + 1) * s->p[i]; return r; }
OUT int ints(const Ints *s) { int r = 0; for (int i = 0; i < s->n; i++) r += (i + 1) * s->p[i]; return r; }
OUT int shorts(const Shorts *s) { int r = 0; for (int i = 0; i < s->n; i++) r += (i + 1) * s->p[i]; return r; }
OUT float path(const Path *s) { float r = 0; for (int i = 0; i < s->n; i++) r += (float)(i + 1) * (100 * s->p[i].x + s->p[i].y); return r; }
OUT void squares(Ints *s) { for (int i = 0; i < s->n; i++) ((int *)s->p)[i] = i * i; }
OUT int around(const Around *s) { return 1000 * s->id + ints(&s->in); }
`

const fieldTableHeld = `provides TARGET held {
    use llvm
    set I = -2^31..2^31-1
    pub set Floats = record { p ∈ Array(llvm.float), n ∈ I }
    repr Floats c(p, n)
    pub set Doubles = record { p ∈ Array(llvm.double), n ∈ I }
    repr Doubles c(n, p)
    pub set Ints = record { p ∈ Array(I), n ∈ I }
    repr Ints c(p, n)
    pub set Shorts = record { p ∈ Array(-2^15..2^15-1), n ∈ I }
    repr Shorts c(p, n)
    pub set Around = record { id ∈ I, in ∈ Ints }
    repr Around c(id, in)
    pub set V2 = record { x ∈ llvm.float, y ∈ llvm.float }
    repr V2 c(y, x)
    pub set Path = record { p ∈ Array(V2), n ∈ I }
    repr Path c(p, n)
    pub fn path(s ∈ Path) (llvm.float) where s.n <= len(s.p) { host expr call path(&s) lib "cfloat" }
    pub fn squares(s ∈ Ints inout) () where s.n <= len(s.p) { host stmt call squares(&s) lib "cfloat" }
    pub fn floats(s ∈ Floats) (llvm.float) where s.n <= len(s.p) { host expr call floats(&s) lib "cfloat" }
    pub fn doubles(s ∈ Doubles) (llvm.double) where s.n <= len(s.p) { host expr call doubles(&s) lib "cfloat" }
    pub fn ints(s ∈ Ints) (I) where s.n <= len(s.p) { host expr call ints(&s) lib "cfloat" }
    pub fn shorts(s ∈ Shorts) (I) where s.n <= len(s.p) { host expr call shorts(&s) lib "cfloat" }
    pub fn around(s ∈ Around) (I) where s.in.n <= len(s.in.p) { host expr call around(&s) lib "cfloat" }
}
`

func fieldTableRun(t *testing.T, target, body string) string {
	t.Helper()
	return besideC(t, target, fieldTableC, fieldTableHeld, "use held\nuse io\nuse os\nuse double\nuse num\n"+
		"fn show(x) () { case num.of_double(x) { 'some(y) -> io.print_line(double.decimal(y)); 'none -> io.print_line(\"none\") } }\n"+
		"export fn main() {\nk = len(os.Args()) mod 10\n"+body+"\n}\n")
}

// A TABLE IN A RECORD GIVEN TO C IS C's ARRAY OF ITS ELEMENTS, as one given by itself is (ADR 0136 item 1, 0323): the field holds the address of its first, whatever a C type's width. Until 2027-01-01 that was so of bytes alone,
// and C read the length of any other table as its first elements. PlantFieldTableAtItsLength.
func TestATableInARecordIsCsArray(t *testing.T) {
	planted.Beside(t)
	// 1·½ + 2·1 + 3·1½ + 4·2 = 15 of halves; 1·(−1) + 2·0 + 3·1 + 4·2 = 10 of whole numbers
	const floats = "show(held.floats(record { p : array { round(num.F32, (i + k) ÷ 2) : i ∈ 0..3 }, n : 4 }))"
	// Σ (i+1)(100x + y) of x = (i+1)/2, y = i is 1500 + 20, and the struct has its y first
	const path = "show(held.path(record { p : array { record { x : round(num.F32, (i + k) ÷ 2), y : i } : i ∈ 0..3 }, n : 4 }))"
	const rest = "\n" + path + "\nshow(held.doubles(record { p : array { round(F64, (i + k) ÷ 2) : i ∈ 0..3 }, n : 4 }))\n" +
		"io.print_int(held.ints(record { p : array { i - k : i ∈ 0..3 }, n : 4 }))\nio.print(\" \")\n" +
		"io.print_int(held.shorts(record { p : array { i - k : i ∈ 0..3 }, n : 4 }))\nio.print(\" \")\n" +
		"io.print_int(held.around(record { id : 7, in : record { p : array { i - k : i ∈ 0..3 }, n : 4 } }))\n" +
		// whole numbers given for floats, 1 + 4 + 9; a part of a table, 1·1 + 2·2 + 3·3; and what C wrote in its copy, 4 + 9
		"show(held.floats(record { p : array { 1, 2, 3 }, n : 3 }))\nt = array { i - k : i ∈ 0..9 }\nio.print_int(held.ints(record { p : t[2:5], n : 3 }))\n" +
		"var s := record { p : array { i - k : i ∈ 0..3 }, n : 4 }\nheld.squares(s)\nio.print_int(s.p[3] + s.p[2])"
	for _, target := range []string{"windows", "windows32"} {
		if got := fieldTableRun(t, target, floats+rest); got != "15\n1520\n15\n10\n 10\n 7010\n14\n14\n13" {
			t.Errorf("%s: it prints\n%s", target, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantFieldTableAtItsLength = true
	if got := fieldTableRun(t, "windows", floats); got == "15" {
		t.Error("PlantFieldTableAtItsLength: C reads the floats all the same, so this test cannot see the rule")
	}
	emit.PlantFieldTableAtItsLength = false
	eval.PlantFieldRowsAsHeld = true
	if got := fieldTableRun(t, "windows", path); got == "1520" {
		t.Error("PlantFieldRowsAsHeld: C reads the points all the same, so this test cannot see the rule")
	}
	eval.PlantFieldRowsAsHeld = false
}
