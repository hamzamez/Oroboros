package llvm_test

import (
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/llvm"
	"github.com/hamzamez/oroboros/planted"
)

// THE LLVM PRINTER ON PROGRAMS THE COMPILER THAT SHIPS COMPILES (step 4b, reducerdel-2026-12-06): until then these tests lowered
// the reducer's residual through the old pipeline (ir.Entry, emit.CheckSignatures); an external file, so that it may import the
// evaluator, which imports the printers.

func loadTarget(t *testing.T) *emit.Target {
	t.Helper()
	tg, err := emit.LoadTargetLayers("windows", []string{filepath.Join("..", "..", "targets")}, []string{filepath.Join("..", "..", "lib")})
	if err != nil {
		t.Fatal(err)
	}
	return tg
}

// compile builds a J source for windows as the drivers do, and prints its entry point.
func compile(t *testing.T, src string) (string, error) {
	t.Helper()
	return compileOn(t, loadTarget(t), src)
}

// compileOn is compile on a given target: the entry point, then the program functions it calls, kept as functions where the
// target prints them (ADR 0113), in their names' order, as `gen` writes the module.
func compileOn(t *testing.T, tg *emit.Target, src string) (string, error) {
	t.Helper()
	us, err := units(t, tg, src)
	if err != nil {
		return "", err
	}
	cs, _, err := llvm.Callees(tg, us[0].Func, nil)
	if err != nil {
		return "", err
	}
	names := make([]string, 0, len(cs))
	for n := range cs {
		names = append(names, n)
	}
	sort.Strings(names)
	out := us[0].Code
	for _, n := range names {
		out += "\n" + cs[n]
	}
	return out, nil
}

// lowerOn is the IR_P function compileOn prints.
func lowerOn(t *testing.T, tg *emit.Target, src string) (*ir.Func, error) {
	t.Helper()
	us, err := units(t, tg, src)
	if err != nil {
		return nil, err
	}
	return us[0].Func, nil
}

func units(t *testing.T, tg *emit.Target, src string) ([]eval.Unit, error) {
	t.Helper()
	forms, err := core.Read(src)
	if err != nil {
		return nil, err
	}
	r, err := core.LoadResolved(forms, core.SearchPath([]string{filepath.Join("..", "..", "lib")}), tg)
	if err != nil {
		return nil, err
	}
	return eval.Compile(tg, r, "t", false, nil)
}

// `<<` IS LLVM's `shl` WHERE THE COUNT IS PROVEN BELOW 64, with the flags the
// IR proved, and the total form elsewhere; a program naming `llvm.shl` owes
// its domain.
func TestAShiftIsTheInstructionWhereItsCountIsProven(t *testing.T) {
	out, err := compile(t, "export fn g(a ∈ 0..1000, k ∈ 0..40) (Int) { a << k }")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "= shl nuw nsw i64") || strings.Contains(out, ", 63") {
		t.Errorf("a count proven below 64 should print the bare instruction with its flags:\n%s", out)
	}
	out, err = compile(t, "export fn g(k ∈ 0..100) (Int) { 0 << k }")
	if err != nil {
		t.Fatal(err)
	}
	// THE TERM, lang.shl: the count compared with 63, LLVM's shl on the arm that
	// proves it below 64, with that arm's flags, and 0 past it.
	// (k ≥ 0 and 63 are both natural, so the comparison takes samesign, φ)
	if !regexp.MustCompile(`icmp (samesign )?sle i64`).MatchString(out) || !strings.Contains(out, "= shl nuw nsw i64 0,") {
		t.Errorf("a count up to 100 should print lang.shl's term:\n%s", out)
	}
	if _, err := compile(t, "use llvm\nexport fn g(k ∈ 0..100) (Int) { llvm.shl(0, k) }"); err == nil {
		t.Errorf("llvm.shl with a count up to 100 was accepted: its domain is 0..63")
	}
	if _, err := compile(t, "use llvm\nexport fn g(k ∈ 0..63) (Int) { llvm.shl(0, k) }"); err != nil {
		t.Errorf("llvm.shl inside its domain was refused: %v", err)
	}
}

// A CALL INTO ∅ NEVER RETURNS (ADR 0090): the branch it ends is typed by its
// other arm, 0 → Y, and the region ends `unreachable`.
func TestACallIntoTheEmptySetNeverReturns(t *testing.T) {
	src := "use llvm\nexport fn g(c ∈ 0..1) (Int) { if c == 1 { llvm.trap() } else { 5 } }"
	out, err := compile(t, src)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "call void @llvm.trap()\n  unreachable") {
		t.Errorf("the trap should end its block:\n%s", out)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantBottomFault = true
	defer func() { emit.PlantBottomFault = false }()
	if _, err := compile(t, src); err == nil {
		t.Errorf("with only abandon never returning, a branch ending in llvm.trap was accepted: the test does not reach the rule")
	}
}

// A C FUNCTION'S CALL IS DERIVED FROM ITS PROTOTYPE ON THE TRIPLE (ADR 0094,
// llvm.md §6a): out ∘ F ∘ in. A DWORD result is zext, an int's sext, each
// narrow argument trunc; the declare is the prototype's image, dllimport on a
// Windows triple; and `stdcall` is x86_stdcallcc on i686 and nothing on x86-64.
func TestACCallIsDerivedFromItsPrototype(t *testing.T) {
	src := "use windows/errhandlingapi as k\nexport fn f() (Int) { k.GetLastError() + k.MulDivProbe(7) }\n"
	at := func(triple string) string {
		t.Helper()
		tg := loadTarget(t)
		tg.Triple = triple
		q := tg.Prims.At("windows/errhandlingapi.GetLastError")
		// A copy of GetLastError with an int's argument and result, to see the
		// signed maps, under a name no file declares.
		q.Name, q.CSym = "windows/errhandlingapi.MulDivProbe", "MulDivProbe"
		q.Args, q.Names, q.Result = []string{"int -2147483648 2147483647"}, []string{"a"}, "int -2147483648 2147483647"
		tg.SetPrim(q.Name, q)
		tg.Names = append(tg.Names, q.Name)
		code, err := compileOn(t, tg, src)
		if err != nil {
			t.Fatal(err)
		}
		return code + "\n" + strings.Join(emitImports(tg), "\n")
	}
	x64 := at("x86_64-pc-windows-msvc")
	for _, want := range []string{
		"declare dllimport i32 @GetLastError()",
		"call i32 @GetLastError()",
		"zext i32",
		"trunc i64 7 to i32",
		"call i32 @MulDivProbe(i32 ",
		"sext i32",
	} {
		if !strings.Contains(x64, want) {
			t.Errorf("x86-64: want %q in:\n%s", want, x64)
		}
	}
	if strings.Contains(x64, "x86_stdcallcc") {
		t.Errorf("x86-64 has one convention, so stdcall is none:\n%s", x64)
	}
	if i686 := at("i686-pc-windows-msvc"); !strings.Contains(i686, "call x86_stdcallcc i32 @GetLastError()") {
		t.Errorf("i686: a WINAPI function is stdcall:\n%s", i686)
	}
}

func emitImports(tg *emit.Target) []string {
	var out []string
	for l := range tg.Printed().LLVMImports {
		out = append(out, l)
	}
	return out
}

// A COMPARISON IS REALIZED AT ITS SORT (llvm.md §3b): N's `<` and `=` at the
// word are `icmp`, at F64 `fcmp` with the ordered predicate. A target whose
// only realization of `<` is the word's refuses `<` on doubles, naming the
// sort, where it had printed `icmp slt double`, an integer reading of a
// double (LLVM refused it; a host without types would not).
func TestAComparisonIsRealizedAtItsSort(t *testing.T) {
	const src = "export fn g(a ∈ F64, b ∈ F64, k ∈ 0..9) (Int) {\n" +
		"    if a < b { 1 } else { if a == b { 2 } else { if k < 3 { 3 } else { 4 } } }\n}\n"
	out, err := compile(t, src)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"fcmp olt double", "fcmp oeq double", `icmp (samesign )?slt i64`} {
		if !regexp.MustCompile(want).MatchString(out) {
			t.Errorf("want %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "icmp slt double") || strings.Contains(out, "icmp eq double") {
		t.Errorf("a double compared as an integer:\n%s", out)
	}

	// AND IT IS IN THE TEXT (ADR 0038): the printer reads a comparison's
	// realization from IR_P's text alone, `(lt via llvm.f-lt …)`, and writes
	// the same function from it.
	f, err := lowerOn(t, loadTarget(t), src) // IR_P, as the compiler that ships hands it to the printer
	if err != nil {
		t.Fatal(err)
	}
	text := ir.Print(&ir.Program{Target: "windows", Stage: ir.StageP, Funcs: []*ir.Func{f}})
	if !strings.Contains(text, "via llvm.f-lt") {
		t.Errorf("the IR's text does not carry the comparison's realization:\n%s", text)
	}
	back, err := ir.Read(text)
	if err != nil {
		t.Fatal(err)
	}
	a, err1 := llvm.Func(loadTarget(t), f)
	b, err2 := llvm.Func(loadTarget(t), back.Funcs[0])
	if err1 != nil || err2 != nil || a != b {
		t.Errorf("the printer does not factor through the text (%v, %v):\n%s\n---\n%s", err1, err2, a, b)
	}

	// F64's realization taken away: refused, naming the sort.
	tg := loadTarget(t)
	tg.Realized["<"] = "llvm.slt"
	if _, err := compileOn(t, tg, src); err == nil || !strings.Contains(err.Error(), "on F64") {
		t.Errorf("< on doubles with only the word's realization: want the sort's refusal, got %v", err)
	}
	// THE PLANTED FAULT: with the first realization's sort not tested, the
	// double is printed as an integer, which is what the refusal prevents.
	ir.PlantSortFault = true
	defer func() { ir.PlantSortFault = false }()
	out, err = compileOn(t, tg, src)
	if err != nil || !strings.Contains(out, "icmp slt double") {
		t.Errorf("with the sort test skipped, want `icmp slt double` printed; got %v", err)
	}
}
