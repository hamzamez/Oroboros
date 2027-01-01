package build

import (
	"strings"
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
typedef struct { int b, a; } Pair;
typedef struct { const Pair *p; int n; Pair at[2]; } Pairs;
typedef struct { char k; float m[6]; short s[3]; double d[2]; V2 at[2]; int ms[2]; } Grid;
#define OUT __declspec(dllexport)
int _fltused;
OUT float floats(const Floats *s) { float r = 0; for (int i = 0; i < s->n; i++) r += (float)(i + 1) * s->p[i]; return r; }
OUT double doubles(const Doubles *s) { double r = 0; for (int i = 0; i < s->n; i++) r += (i + 1) * s->p[i]; return r; }
OUT int ints(const Ints *s) { int r = 0; for (int i = 0; i < s->n; i++) r += (i + 1) * s->p[i]; return r; }
OUT int shorts(const Shorts *s) { int r = 0; for (int i = 0; i < s->n; i++) r += (i + 1) * s->p[i]; return r; }
OUT float path(const Path *s) { float r = 0; for (int i = 0; i < s->n; i++) r += (float)(i + 1) * (100 * s->p[i].x + s->p[i].y); return r; }
OUT double grid(const Grid *g) { double r = g->k; for (int i = 0; i < 6; i++) r += g->m[i]; for (int i = 0; i < 3; i++) r += 100 * g->s[i]; return r + 1000 * (g->d[0] + 2 * g->d[1]) + 10000 * (g->at[0].x + 2 * g->at[1].x) + 100000 * (g->at[0].y + 2 * g->at[1].y) + 1000000 * (g->ms[0] + 2 * g->ms[1]); }
OUT void fill(Grid *g) { g->k = 1; for (int i = 0; i < 6; i++) g->m[i] = i + 0.5f; for (int i = 0; i < 3; i++) g->s[i] = -i; g->d[0] = 7; g->d[1] = 8; for (int i = 0; i < 2; i++) { g->at[i].x = i + 1; g->at[i].y = i + 3; g->ms[i] = 50 + i; } }
OUT int pairs(const Pairs *s) { int r = 0; for (int i = 0; i < s->n; i++) r += (i + 1) * (10 * s->p[i].a + s->p[i].b); return 1000 * r + 10 * s->at[1].a + s->at[1].b; }
OUT void shift(Path *s) { for (int i = 0; i < s->n; i++) ((V2 *)s->p)[i].y += 10; }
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
    pub set Pair = record { a ∈ I, b ∈ I }
    repr Pair c(b, a)
    pub set Pairs = record { p ∈ Array(Pair), n ∈ I, at ∈ Array(Pair) }
    repr Pairs c(p, n, at[2])
    pub fn pairs(s ∈ Pairs) (I) where s.n <= len(s.p) { host expr call pairs(&s) lib "cfloat" }
    pub set Grid = record { k ∈ -128..127, m ∈ Array(llvm.float), s ∈ Array(-2^15..2^15-1), d ∈ Array(llvm.double), at ∈ Array(V2), ms ∈ Array(I) }
    repr Grid c(k, m[6], s[3], d[2], at[2], ms[2])
    pub fn grid(g ∈ Grid) (llvm.double) { host expr call grid(&g) lib "cfloat" }
    pub fn fill() (g ∈ Grid) { host stmt call fill(&g) lib "cfloat" }
    pub fn shift(s ∈ Path inout) () where s.n <= len(s.p) { host stmt call shift(&s) lib "cfloat" }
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

// AN INLINE ARRAY IS OF ANY C TYPE'S ELEMENTS (ADR 0136 item 3), each as wide as C's and where C has it, read, and written and read back; and of a table of C's structs in a struct the call writes, what C wrote.
func TestAnInlineArrayIsOfAnyCType(t *testing.T) {
	planted.Beside(t)
	const grid = "show(held.grid(record { k : k, m : array { round(num.F32, (i + k) ÷ 2) : i ∈ 0..5 }, s : array { i + k : i ∈ 0..2 }, d : array { k, 3 }, at : array { record { x : k, y : 2 }, record { x : 3, y : 4 } }, ms : array { k, 5 } }))"
	const back = "\ng = held.fill()\nshow(held.grid(g))\nshow(g.m[5])\nio.print_int(g.s[2])\nshow(g.at[1].x)\nshow(g.at[1].y)\nio.print_int(len(g.at) * 100 + len(g.m))"
	const wrote = "\nvar s := record { p : array { record { x : round(num.F32, (i + k) ÷ 2), y : i } : i ∈ 0..3 }, n : 4 }\nheld.shift(s)\nshow(held.path(record { p : s.p, n : 4 }))\nshow(s.p[3].y)"
	// small whole numbers, which a width chosen by what they are would hold in a byte: 1·(10·1 + 0) + 2·(20 + 1) + 3·(30 + 2) = 148
	const pairs = "\nio.print_int(held.pairs(record { p : array { record { a : i + k, b : i } : i ∈ 0..2 }, n : 3, at : array { record { a : 1, b : 2 }, record { a : 3, b : 4 } } }))"
	for _, target := range []string{"windows", "windows32"} {
		if got := fieldTableRun(t, target, grid+back+wrote+pairs); got != "12077611.5\n153172719\n5.5\n-2\n2\n4\n206\n1620\n13\n148034" {
			t.Errorf("%s: it prints\n%s", target, got)
		}
	}
	// and its length is the declarator's, as of bytes
	if got := fieldTableRun(t, "windows", strings.Replace(grid, "0..5", "0..4", 1)); !strings.Contains(got, "refused") || !strings.Contains(got, "len(m)") {
		t.Errorf("five numbers for m[6]: %s", got)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantInlineAsBytes = true
	if got := fieldTableRun(t, "windows", grid); got == "12077611.5" {
		t.Error("PlantInlineAsBytes: C reads the arrays all the same, so this test cannot see the rule")
	}
	emit.PlantInlineAsBytes = false
	emit.PlantLeafTableAsRecords = true
	if got := fieldTableRun(t, "windows", strings.TrimSpace(pairs)); got == "148034" {
		t.Error("PlantLeafTableAsRecords: C reads the pairs all the same, so this test cannot see the rule")
	}
	emit.PlantLeafTableAsRecords = false
}
