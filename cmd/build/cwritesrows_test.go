package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

const crowsC = `typedef struct { float y, x; } V2;
typedef struct { unsigned char r, g, b, a; } Color;
typedef struct { int x, y; } Point;
#define OUT __declspec(dllexport)
int _fltused;
OUT void tint(Color *t, int n, int by) { for (int i = 0; i < n; i++) { t[i].g = (unsigned char)(t[i].r + by); t[i].a = 255; } }
OUT int turned(Point *t, int n) { int s = 0; for (int i = 0; i < n; i++) { int x = t[i].x; t[i].x = -t[i].y; t[i].y = x; s += t[i].x; } return s; }
OUT int swapped(Point *t, Point *u, int n) { for (int i = 0; i < n; i++) { Point p = t[i]; t[i] = u[i]; u[i] = p; } return n; }
OUT void halved(V2 *t, int n) { for (int i = 0; i < n; i++) { t[i].x = t[i].x / 2; t[i].y = i == 2 ? (t[i].y - t[i].y) / (t[i].y - t[i].y) : 1; } }
OUT void none(float *t, int n) { }
`

const crowsHeld = `provides TARGET held {
    use llvm
    pub set Color = record { r ∈ 0..255, g ∈ 0..255, b ∈ 0..255, a ∈ 0..255 }
    repr Color c(r, g, b, a)
    pub set Point = record { x ∈ -2^31..2^31-1, y ∈ -2^31..2^31-1 }
    repr Point c(x, y)
    pub set V2 = record { x ∈ llvm.float, y ∈ llvm.float }
    repr V2 c(y, x)
    pub fn tint(t ∈ Array(Color) inout, n ∈ -2^31..2^31-1, by ∈ -2^31..2^31-1) () where n <= len(t) ensure t' ↦ _ { host stmt call tint(t, n, by) lib "cfloat" }
    pub fn turned(t ∈ Array(Point) inout, n ∈ -2^31..2^31-1) (-2^31..2^31-1) where n <= len(t) ensure t' ↦ _ { host expr call turned(t, n) lib "cfloat" }
    pub fn swapped(t ∈ Array(Point) inout, u ∈ Array(Point) inout, n ∈ -2^31..2^31-1) (-2^31..2^31-1) where n <= len(t) && n <= len(u) ensure t' ↦ _ && u' ↦ _ { host expr call swapped(t, u, n) lib "cfloat" }
    pub fn halved(t ∈ Array(V2) inout, n ∈ -2^31..2^31-1) () where n <= len(t) ensure t' ↦ _ { host stmt call halved(t, n) lib "cfloat" }
    pub fn none(t ∈ Array(llvm.float) inout, n ∈ -2^31..2^31-1) () where n <= len(t) ensure t' ↦ _ { host stmt call none(t, n) lib "cfloat" }
}
`

// crowsRun runs a body whose k is 1 and not known while compiling, beside crowsC.
func crowsRun(t *testing.T, target, body string) string {
	t.Helper()
	return strings.Join(strings.Fields(besideC(t, target, crowsC, crowsHeld, "use held\nuse io\nuse os\nuse num\nuse double\nuse llvm\n"+
		"fn say(x ∈ Int) () { io.print_line(decimal(x)) }\n"+
		"fn show(x) () { case num.of_double(x) { 'some(y) -> io.print_line(double.decimal(y)); 'none -> io.print_line(\"none\") } }\n"+
		"fn twice(t ∈ Array(record { r ∈ 0..255, g ∈ 0..255, b ∈ 0..255, a ∈ 0..255 }) inout) () where len(t) <= 100 { held.tint(t, len(t), 1); held.tint(t[1:len(t)], len(t) - 1, 5) }\n"+
		"export fn main() {\nk = len(os.Args()) mod 10\n"+body+"\n}\n")), " ")
}

// A TABLE OF STRUCTS THAT C WRITES IS LAID SIDE BY SIDE, LENT, AND READ BACK (ADR 0323): what C leaves as it was is as it was, a part is its part, and two are each their own.
func TestATableOfStructsCWritesIsReadBack(t *testing.T) {
	planted.Beside(t)
	const colors = "var t := array { record { r : 10 * i + k, g : 2, b : 3, a : 4 } : i ∈ 0..2 }\n"
	// r 1, 11, 21: every g is r + 1, and then of the last two r + 5
	const tinted = colors + "twice(t)\nsay(t[0].g)\nsay(t[1].g)\nsay(t[2].g)\nsay(t[2].r)\nsay(t[1].b)\nsay(t[0].a)"
	const one = colors + "held.tint(t, 2, 7)\nsay(t[1].g)\nsay(t[2].g)\nsay(t[2].a)"
	// (1, 5), (2, 5), (3, 5) turned: x is -5 and y what x was
	const points = "var p := array { record { x : i + k, y : 5 } : i ∈ 0..2 }\n"
	const turned = points + "s = held.turned(p, 3)\nsay(s)\nsay(p[2].x)\nsay(p[2].y)"
	const two = points + "var q := array { record { x : 7, y : i } : i ∈ 0..1 + k }\nvar old := p\nn = held.swapped(p, q, 2)\nsay(p[1].x)\nsay(p[1].y)\nsay(q[1].x)\nsay(p[2].y)\nsay(old[1].x)"
	// C's fields the other way round, and NaN in one of them
	const floats = "var v := array { record { x : round(num.F32, i + k), y : 0.0 } : i ∈ 0..2 }\nheld.halved(v, 3)\nshow(v[2].x)\nshow(v[1].y)\nshow(v[2].y)"
	const empty = "z = len(os.Args()) mod 1\nvar t := array { record { r : 1, g : 2, b : 3, a : 4 } : _ ∈ 0..z - 1 }\nheld.tint(t, 0, 7)\nsay(len(t))"
	for _, target := range []string{"windows", "windows32"} {
		for _, c := range [][2]string{{tinted, "2 16 26 21 3 255"}, {one, "18 2 4"}, {turned, "-15 -5 3"}, {two, "7 1 2 5 2"}, {floats, "1.5 1 none"}, {empty, "0"}} {
			if got := crowsRun(t, target, c[0]); got != c[1] {
				t.Errorf("%s: %s\nwant %s, got\n%s", target, c[0], c[1], got)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantRowsNotReadBack = true
	if got := crowsRun(t, "windows", one); got != "2 2 4" {
		t.Errorf("PlantRowsNotReadBack: what C wrote is in the copy alone, 2 2 4, and here\n%s", got)
	}
	eval.PlantRowsNotReadBack = false
	ir.PlantRowsDeclaredWhole = true
	if got := crowsRun(t, "windows", turned); !strings.Contains(got, "only a value in the signed word widens") {
		t.Errorf("PlantRowsDeclaredWhole: nothing is known of what C wrote, and here\n%s", got)
	}
	ir.PlantRowsDeclaredWhole = false
}

// A NUMBER THE PROGRAM PUTS BESIDE C's FLOATS IS ONE (ADR 0322): a table C writes in is held as C's floats whole, and a tenth stored there was read back as the nearest float, where no rounding was written.
func TestANumberBesideTheHostsIsOne(t *testing.T) {
	planted.Beside(t)
	const ask = "\nheld.none(v, 2)\ncase num.of_double(v[0]) { 'some(x) -> io.print_line(if x == round(F64, 0.1) { \"same\" } else { \"other\" }); 'none -> io.print_line(\"none\") }"
	const stored = "var v := array { 0.0 : _ ∈ 0..1 + k }\nv[0] := round(F64, 0.1)" + ask
	const made = "var v := array { round(F64, 0.1) : _ ∈ 0..1 + k }" + ask
	for _, body := range []string{stored, made} {
		if got := crowsRun(t, "windows", body); !strings.HasPrefix(got, "refused") || !strings.Contains(got, "a number put in it is not proven to be one") {
			t.Errorf("%s\nwant a refusal, got\n%s", body, got)
		}
		near := strings.Replace(body, "round(F64, 0.1)", "round(num.F32, 0.1)", 1) // what the refusal says to write
		if got := crowsRun(t, "windows", near); got != "other" {
			t.Errorf("the nearest float, written so, is no tenth: want other, got\n%s", got)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantStoredInCUnasked = true
	if got := crowsRun(t, "windows", stored); got != "other" {
		t.Errorf("PlantStoredInCUnasked: a tenth stored is read back as another number, and here\n%s", got)
	}
	ir.PlantStoredInCUnasked = false
}
