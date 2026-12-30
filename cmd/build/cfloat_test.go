package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/llvm"
	"github.com/hamzamez/oroboros/planted"
)

// cfloatC is a C library in raylib's manner: every size of struct answered both ways, a float in each place a C prototype has one.
const cfloatC = `typedef struct { float x, y; } V2;
typedef struct { float x, y, z; } V3;
typedef struct { float x, y, w, h; } Rect;
typedef struct { unsigned char r, g, b, a; } Color;
typedef struct { float zoom; int turns; double at; } Mixed;
#define OUT __declspec(dllexport)
int _fltused;
OUT float half(float x) { return x * 0.5f; }
OUT V2 moved(V2 p, float by) { V2 r = { p.x + by, p.y - by }; return r; }
OUT V3 scaled(V3 p, float by) { V3 r = { p.x * by, p.y * by, p.z * by }; return r; }
OUT Rect around(const V2 *p, float by) { Rect r = { p->x - by, p->y - by, 2 * by, 2 * by }; return r; }
OUT Color faded(Color c, float alpha) { c.a = (unsigned char)(c.a * alpha); return c; }
OUT Mixed mixed(Mixed m) { m.zoom *= 2; m.turns += 1; m.at *= 4; return m; }
OUT void split(float x, float *whole, float *rest) { *whole = (float)(int)x; *rest = x - *whole; }
OUT void bump(float *x) { *x += 0.1f; }
OUT float applied(float (*f)(float, void *), void *ctx, float x) { return f(x, ctx) + f(x + 1, ctx); }
`

const cfloatHeld = `provides TARGET held {
    use llvm
    pub set V2 = record { x ∈ llvm.float, y ∈ llvm.float }
    repr V2 c(x, y)
    pub set V3 = record { x ∈ llvm.float, y ∈ llvm.float, z ∈ llvm.float }
    repr V3 c(x, y, z)
    pub set Rect = record { x ∈ llvm.float, y ∈ llvm.float, w ∈ llvm.float, h ∈ llvm.float }
    repr Rect c(x, y, w, h)
    pub set Color = record { r ∈ 0..255, g ∈ 0..255, b ∈ 0..255, a ∈ 0..255 }
    repr Color c(r, g, b, a)
    pub set Mixed = record { zoom ∈ llvm.float, turns ∈ -2^31..2^31-1, at ∈ llvm.double }
    repr Mixed c(zoom, turns, at)
    pub set Curve = fn(x ∈ llvm.float) (r ∈ llvm.float) ordered
    repr Curve c(x, ctx)
    pub fn half(x ∈ llvm.float) (llvm.float) pure { host expr call half(x) lib "cfloat" }
    pub fn moved(p ∈ V2, by ∈ llvm.float) (V2) pure { host expr call moved(p, by) lib "cfloat" }
    pub fn scaled(p ∈ V3, by ∈ llvm.float) (V3) { host expr call scaled(p, by) lib "cfloat" }
    pub fn around(p ∈ V2, by ∈ llvm.float) (Rect) pure { host expr call around(&p, by) lib "cfloat" }
    pub fn faded(c ∈ Color, alpha ∈ llvm.float) (Color) { host expr call faded(c, alpha) lib "cfloat" }
    pub fn mixed(m ∈ Mixed) (Mixed) { host expr call mixed(m) lib "cfloat" }
    pub fn split(x ∈ llvm.float) (whole ∈ llvm.float, rest ∈ llvm.float) pure { host stmt call split(x, &whole, &rest) lib "cfloat" }
    pub fn bump(x ∈ llvm.float inout) () { host stmt call bump(&x) lib "cfloat" }
    pub fn applied(f ∈ Curve, x ∈ llvm.float) (r ∈ llvm.float) ensure f' ↦ _ { host expr call applied(f, ctx(f), x) lib "cfloat" }
}
`

// cfloatRun runs a program's body beside that library.
func cfloatRun(t *testing.T, target, body string) string {
	t.Helper()
	return besideC(t, target, cfloatC, cfloatHeld, "use held\nuse io\nuse double\nuse num\nuse llvm\nset F32 = float(2, 24, -126, 127)\n"+
		"fn show(x) (String) { case num.of_double(x) { 'some(y) -> double.decimal(y) ++ \" \"; 'none -> \"none \" } }\nexport fn main() {\n"+body+"\n}\n")
}

// besideC builds a C library for the target, the program that calls it as `held` declares it beside it, and runs it: what it prints, or why it is refused.
func besideC(t *testing.T, target, c, held, program string) string {
	t.Helper()
	dir := t.TempDir()
	write := func(name, text string) string {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	triple := map[string]string{"windows": "x86_64-pc-windows-msvc", "windows32": "i686-pc-windows-msvc"}[target]
	write("cfloat.c", c)
	for _, c := range [][]string{
		{"clang", "--target=" + triple, "-O2", "-ffreestanding", "-c", "cfloat.c", "-o", "cfloat.obj"},
		{"lld-link", "/dll", "/noentry", "/nodefaultlib", "/out:cfloat.dll", "cfloat.obj"},
	} {
		cmd := exec.Command(filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "LLVM", "bin", c[0]+".exe"), c[1:]...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", c, err, out)
		}
	}
	write("held/"+target+".oro", strings.Replace(held, "TARGET", target, 1))
	src := write("p.oro", program)
	// the program is built where its library lies, and not at the memoized place of another's
	exe := filepath.Join(dir, "p.exe")
	if err := run("../../targets", src, target, exe, "../../lib", false, false, ""); err != nil {
		return "refused: " + err.Error()
	}
	cmd := exec.Command(exe)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "stopped: " + err.Error()
	}
	return strings.ReplaceAll(strings.TrimSpace(string(out)), "\r", "")
}

// A C FUNCTION TAKES AND ANSWERS A FLOAT, C's binary32 (ADR 0291), in each place a prototype has one: an argument, an answer, a struct's field, a place it writes, a function it is given.
func TestACFunctionTakesAFloat(t *testing.T) {
	const body = `  io.print_line(show(held.half(3)) ++ show(held.half(round(F32, 0.1))))
  (w, r) = held.split(2.75)
  io.print_line(show(w) ++ show(r))
  var x := round(F32, 0.1)
  held.bump(x)
  io.print_line(show(x))
  io.print_line(show(held.applied(fn(y) { held.half(y) }, 5)))
  io.print_int(0)`
	const want = "1.5 0.05000000074505806 \n2 0.75 \n0.20000000298023224 \n5.5"
	for _, target := range []string{"windows", "windows32"} {
		if got := cfloatRun(t, target, body); got != want+" \n0" {
			t.Errorf("%s: it prints\n%s\nwant\n%s", target, got, want)
		}
	}
	refused := func(e, why string) {
		t.Helper()
		if got := cfloatRun(t, "windows", "  io.print_line(show("+e+"))\n  io.print_int(0)"); !strings.Contains(got, why) {
			t.Errorf("%s: want a refusal saying %q, got\n%s", e, why, got)
		}
	}
	refused("held.half(0.1)", "is declared in float(2, 24, -126, 127)")
	refused("held.moved(record { x : 0.1, y : 1 }, 1).x", "is declared in float(2, 24, -126, 127)")
	refused("held.moved(record { x : 16777217, y : 1 }, 1).x", "value inside its set: not proven")
	if !planted.Due(t) {
		return
	}
	emit.PlantFloatUnowed = true
	if got := cfloatRun(t, "windows", "  io.print_line(show(held.half(round(F64, 0.1))))\n  io.print_int(0)"); strings.HasPrefix(got, "refused") {
		t.Errorf("PlantFloatUnowed: a double given for a float is rounded and nothing says so, and here\n%s", got)
	}
	emit.PlantFloatUnowed = false
	emit.PlantCellOfADoubleUntyped = true
	if got := cfloatRun(t, "windows", body); !strings.HasPrefix(got, "refused") {
		t.Errorf("PlantCellOfADoubleUntyped: a cell with no type is no place for a float, and it prints\n%s", got)
	}
	emit.PlantCellOfADoubleUntyped = false
}

// A C FUNCTION ANSWERS A STRUCT by its value (ADR 0291): in a register where it is of 1, 2, 4 or 8 bytes, and through a hidden first argument where it is not, on both triples.
func TestACFunctionAnswersAStruct(t *testing.T) {
	const body = `  p = held.moved(record { x : 1, y : 2 }, 0.5)
  io.print_line(show(p.x) ++ show(p.y))
  q = held.scaled(record { x : 1, y : 2, z : 3 }, 1.5)
  io.print_line(show(q.x) ++ show(q.y) ++ show(q.z))
  r = held.around(p, 2)
  io.print_line(show(r.x) ++ show(r.y) ++ show(r.w) ++ show(r.h))
  m = held.mixed(record { zoom : 1.25, turns : 41, at : round(F64, 0.1) })
  io.print_line(show(m.zoom) ++ show(m.at))
  io.print_int(m.turns)
  c = held.faded(record { r : 1, g : 2, b : 3, a : 200 }, 0.5)
  io.print_int(c.r * 1000000 + c.g * 10000 + c.b * 1000 + c.a)`
	const want = "1.5 1.5 \n1.5 3 4.5 \n-0.5 -0.5 4 4 \n2.5 0.4 \n42\n1023100"
	for _, target := range []string{"windows", "windows32"} {
		if got := cfloatRun(t, target, body); got != want {
			t.Errorf("%s: it prints\n%s\nwant\n%s", target, got, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantStructAnsweredUnwritten = true
	if got := cfloatRun(t, "windows", body); !strings.HasPrefix(got, "refused") {
		t.Errorf("PlantStructAnsweredUnwritten: no instruction holds a struct, and it prints\n%s", got)
	}
	emit.PlantStructAnsweredUnwritten = false
	llvm.PlantStructAnsweredByAddress = true
	if got := cfloatRun(t, "windows", body); got == want {
		t.Error("PlantStructAnsweredByAddress: a struct in a register was read through an address, and it prints the same")
	}
	llvm.PlantStructAnsweredByAddress = false
}

// A PURE CALL WRITES THE CELLS IT ANSWERS THROUGH (the book's finding 377): a C function that answers a struct, or writes its answers at places it is given, was left out where it was declared pure, and the struct was the zeros of its cell.
func TestAPureCallWritesItsCells(t *testing.T) {
	const body = `  p = held.moved(record { x : 1, y : 2 }, 0.5)
  r = held.around(p, 2)
  (w, _) = held.split(2.75)
  io.print_line(show(p.x) ++ show(p.y) ++ show(r.x) ++ show(r.h) ++ show(w))
  s = loop i = 0, s = 0 { i < 3 -> { (_, part) = held.split(round(F32, i + 0.25)); again(i + 1, if num.of_double(part) == 'some(0.25) { s + 1 } else { s }) }; else -> s }
  io.print_int(s)`
	const want = "1.5 1.5 -0.5 4 2 \n3"
	for _, target := range []string{"windows", "windows32"} {
		if got := cfloatRun(t, target, body); got != want {
			t.Errorf("%s: it prints\n%s\nwant\n%s", target, got, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantPureWritesNoCell = true
	if got := cfloatRun(t, "windows", body); got == want {
		t.Error("PlantPureWritesNoCell: the calls were left out, and it prints the same")
	}
	ir.PlantPureWritesNoCell = false
}
