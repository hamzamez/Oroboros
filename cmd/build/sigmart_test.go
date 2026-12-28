package build

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/llvm"
	"github.com/hamzamez/oroboros/planted"
)

// freeSymbols are what an object compiled from the module ll at the build's
// flags leaves undefined, the imports aside: its part of Σ_RT(t).
func freeSymbols(dir, triple, ll string) ([]string, error) {
	path, obj := filepath.Join(dir, "m.ll"), filepath.Join(dir, "m.obj")
	if err := os.WriteFile(path, []byte(ll), 0o644); err != nil {
		return nil, err
	}
	tool := func(name string) string {
		p := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "LLVM", "bin", name+".exe")
		if _, err := os.Stat(p); err == nil {
			return p
		}
		return name
	}
	if out, err := exec.Command(tool("clang"), "--target="+triple, "-O2", "-Wno-override-module", "-c", "-o", obj, path).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("%v\n%s", err, out)
	}
	out, err := exec.Command(tool("llvm-nm"), "-u", obj).Output()
	if err != nil {
		return nil, err
	}
	var free []string
	for _, l := range strings.Split(string(out), "\n") {
		f := strings.Fields(l)
		if len(f) == 2 && !strings.HasPrefix(f[1], "__imp_") {
			free = append(free, f[1])
		}
	}
	return free, nil
}

// generators are Σ_LLVM's on tg, one function each: every operation the target
// declares whose text is an instruction or an intrinsic, at its own sets.
func generators(tg *emit.Target) map[string]string {
	out := map[string]string{}
	var names []string
	for n := range tg.Prims.All() {
		names = append(names, n)
	}
	sort.Strings(names)
	typ := func(ty string) string { return ir.TypeText(tg.UnfoldType("", ty)) }
	fn := func(args, res []string, body string) string {
		ps, vals, rs, ys := "", "", "", ""
		for i, a := range args {
			ps += fmt.Sprintf(" (%%%d %s)", i, a)
		}
		for i, r := range res {
			vals += fmt.Sprintf("(%%%d %s) ", len(args)+i, r)
			rs += " " + r
			ys += fmt.Sprintf(" %%%d", len(args)+i)
		}
		return "(ir 1 (target " + tg.Name + ") (stage P) (ops call yield)\n (func f (params" + ps + ") (results" + rs +
			")\n  (region (val " + vals + body + ") (yield" + ys + "))))\n"
	}
	for _, n := range names {
		p := tg.Prims.At(n)
		// the full adder's is the printer's own statement, its carry an i8
		// (ir/llvm/carry.go): written below as it writes it
		if n == "llvm/isa.add-carry" || n == "llvm/isa.sub-borrow" {
			continue
		}
		if p.CSym != "" || p.Program || p.Kind != "expr" || p.Form == "" || strings.Contains(n, "#") || len(p.Static) > 0 {
			continue
		}
		var args, res []string
		for _, a := range p.Args {
			args = append(args, typ(a))
		}
		rts := p.Results
		if len(rts) == 0 {
			rts = []string{p.Result}
		}
		for _, r := range rts {
			res = append(res, typ(r))
		}
		refs := ""
		for i := range args {
			refs += fmt.Sprintf(" %%%d", i)
		}
		out[n] = fn(args, res, fmt.Sprintf("(call %q%s)", n, refs))
	}
	return out
}

// printerForms are what the printer writes that no declaration states: the double
// word's operations at i128 (ADR 0103), a division by a constant alone, unsigned or
// by a power of two, and a frame past a page. The last is no instruction's.
func printerForms() map[string]string {
	out := map[string]string{}
	bin := func(name, op, b string) {
		out[name] = "define i128 @f(i128 %a, i128 %b) {\n  %r = " + op + " i128 %a, " + b + "\n  ret i128 %r\n}\n"
	}
	for _, op := range []string{"add", "sub", "mul", "and", "shl", "lshr", "ashr"} {
		bin(op+" at i128", op, "%b")
	}
	for _, d := range []string{"3", "7", "10", "641", "1000000007", "1000000000000000000", "9223372036854775807"} {
		bin("udiv at i128 by "+d, "udiv", d)
		bin("urem at i128 by "+d, "urem", d)
	}
	for _, d := range []string{"2", "4611686018427387904"} {
		bin("sdiv at i128 by "+d, "sdiv", d)
		bin("srem at i128 by "+d, "srem", d)
	}
	out["a frame past a page"] = "declare dllimport void @h(ptr)\ndefine void @f() {\n  %s = alloca [5000 x i8], align 4\n" +
		"  call void @h(ptr %s)\n  ret void\n}\n"
	return out
}

// Σ_RT(t) IS COMPUTED (ADR 0123, 0194): what a triple's code generator leaves
// free is the union, over the generators of Σ_LLVM, of what each leaves free
// alone, since a code generator selects each instruction by itself, and of what
// the printer writes besides. Every such symbol is one the target declares, so
// every program closes. The test is not vacuous: what is found is the division's
// four on i686, the double's marker and the frame's probe on both, and a form the
// printer does not write, a signed division at i128, leaves __divti3 on x86-64,
// which no target declares.
func TestEveryGeneratorIsClosedByItsTriplesRuntime(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"windows", "windows32", "windows-v3"} {
		tg, err := emit.LoadTargetLayers(target, []string{"../../targets"}, []string{"../../lib"})
		if err != nil {
			t.Fatal(err)
		}
		declared, err := tg.RuntimeSymbols()
		if err != nil {
			t.Fatal(err)
		}
		declared["__ImageBase"], declared["___ImageBase"] = true, true // the linker's own, as cmd/check's assemble has it
		found := map[string][]string{}
		printed := 0
		var unprinted []string
		gens := generators(tg)
		var names []string
		for n := range gens {
			names = append(names, n)
		}
		sort.Strings(names)
		funcs := map[string]string{}
		for _, n := range names {
			p, err := ir.Read(gens[n])
			if err != nil {
				unprinted = append(unprinted, n+": "+err.Error())
				continue // a set the IR's text has no spelling of, a host's structure
			}
			text, err := llvm.FromFunc(tg, p.Funcs[0])
			if err != nil {
				unprinted = append(unprinted, n+": "+err.Error())
				continue
			}
			printed++
			funcs[n] = text
		}
		mods := map[string]string{}
		for n, text := range funcs {
			mods[n] = llvm.File(tg, map[string]string{"f": text}, "")
		}
		for _, n := range []string{"llvm/isa.add-carry", "llvm/isa.sub-borrow"} {
			if p, ok := tg.Prims.Get(n); ok {
				printed++
				mods[n] = fmt.Sprintf("%s\ndefine { i8, i64 } @f(i8 %%c, i64 %%x, i64 %%y) {\n  %%r = call { i8, i64 } @%s(i8 %%c, i64 %%x, i64 %%y)\n"+
					"  ret { i8, i64 } %%r\n}\n", p.Import, intrinsic(p.Import))
			}
		}
		for n, ll := range printerForms() {
			printed++
			mods[n] = ll
		}
		// each alone, several at once: a module is a fraction of a second
		var mu sync.Mutex
		var wg sync.WaitGroup
		sem := make(chan struct{}, 4)
		for n, ll := range mods {
			wg.Add(1)
			go func() {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				free, err := freeSymbols(t.TempDir(), tg.Triple, ll)
				mu.Lock()
				defer mu.Unlock()
				if err != nil {
					t.Errorf("%s: %s: %v", target, n, err)
				}
				for _, s := range free {
					found[s] = append(found[s], n)
				}
			}()
		}
		wg.Wait()
		for _, u := range unprinted {
			t.Errorf("%s: a generator this test cannot print alone: %s", target, u)
		}
		t.Logf("%s: %d generators and printer's forms; free %v", target, printed, found)
		for s, by := range found {
			by = slices.DeleteFunc(by, func(n string) bool { return ownLibrary(tg, n, s) })
			if !declared[s] && len(by) > 0 {
				t.Errorf("%s: %v leaves %s free, and the target names no definition of it", target, by, s)
			}
		}
		want := []string{"_fltused", "__chkstk"}
		if target == "windows32" {
			want = []string{"__fltused", "__chkstk", "__alldiv", "__allrem", "__aulldiv", "__aullrem"}
		}
		for _, s := range want {
			if len(found[s]) == 0 {
				t.Errorf("%s: no generator leaves %s free, so this test finds nothing", target, s)
			}
		}
		if target == "windows" {
			free, err := freeSymbols(t.TempDir(), tg.Triple, "define i128 @f(i128 %a) {\n  %r = sdiv i128 %a, 7\n  ret i128 %r\n}\n")
			if err != nil || len(free) != 1 || free[0] != "__divti3" || declared["__divti3"] {
				t.Errorf("a signed division at i128 should leave __divti3 free, which no target declares: %v, %v", free, err)
			}
		}
	}
}

// ownLibrary says n's declaration names the DLL that has s: LLVM's sine is the C library's where the triple has no instruction for it (targets/llvm/floating.oro).
func ownLibrary(tg *emit.Target, n, s string) bool {
	p, ok := tg.Prims.Get(n)
	if strings.HasPrefix(tg.Triple, "i686") { // a C name's own underscore
		s = strings.TrimPrefix(s, "_")
	}
	return ok && p.Lib != "" && regexp.MustCompile(`(?m)^declare dllimport [^@]*@`+s+`\(`).MatchString(p.Import)
}

// intrinsic is the name an LLVM declaration declares.
func intrinsic(decl string) string {
	_, after, _ := strings.Cut(decl, "@")
	name, _, _ := strings.Cut(after, "(")
	return name
}

// A SYMBOL THE CODE GENERATOR NEEDS IS A DLL'S (ADR 0194). A function whose frame
// passes a page calls __chkstk, and an object that computes with doubles names
// _fltused; `ntdll` exports both, so each program's import library names them, and
// on both triples a struct of 5,000 bytes in a frame and Newton's square roots on
// doubles build and run. A program that names neither imports kernel32 alone. THE
// FAULT leaves them out of the libraries, and the linker refuses both programs. A
// symbol has one definition: a second DLL for it is refused at the load.
func TestASymbolTheCodeGeneratorNeedsIsADLLs(t *testing.T) {
	dir, out := t.TempDir(), t.TempDir()
	const decl = `module windows/frame {
    use windows/minwindef
    use windows/basetsd
    pub set BIG = record { a ∈ Array(0..255), z ∈ minwindef.INT }
    repr BIG c(a[5000], z)
    pub fn Fill(n ∈ basetsd.SIZE_T, c ∈ minwindef.INT) (x ∈ BIG, r ∈ minwindef.INT) { host expr call RtlFillMemory(&x, n, c) stdcall lib "kernel32" }
}
`
	const frame = "use win/print\nuse windows/frame\nexport fn main() {\n    (x, r) = frame.Fill(5000, 7)\n    print.print_int(x.a[0] + x.a[4999])\n}\n"
	heron, err := os.ReadFile("../../examples/num/heron.oro")
	if err != nil {
		t.Fatal(err)
	}
	const plain = "use win/print\nexport fn main() { print.print_int(5) }\n"
	// a double known at run time alone: heron's inputs are literals, which clang folds
	const double = `use win/print
use windows/errhandlingapi
export fn main() {
    n = errhandlingapi.GetLastError() % 10 + 10
    loop i = 0, s = 0.5 {
        i < n -> again(i + 1, round(F64, s + 0.25))
        else -> print.print_int(if s > 2.9 { 1 } else { 0 })
    }
}
`
	build := func(src, target string) (string, string, error) {
		p, art := filepath.Join(out, "p.oro"), filepath.Join(out, "p-"+target+".exe")
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		_ = os.Remove(art)
		if err := run(dir+string(os.PathListSeparator)+"../../targets", p, target, art, "../../lib", false, false, ""); err != nil {
			return "", art, err
		}
		b, err := program(art).Output()
		return strings.Join(strings.Fields(string(b)), " "), art, err
	}
	for _, target := range []string{"windows", "windows32"} {
		if err := os.MkdirAll(filepath.Join(dir, target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, target, "frame.oro"), []byte(decl), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, c := range []struct {
			name, src, want string
			imports         bool
		}{
			{"a frame past a page", frame, "14", true},
			{"square roots on doubles", string(heron), "100 49 49", false},
			{"a double known at run time", double, "1", false},
			{"a program that names neither", plain, "5", false},
		} {
			got, art, err := build(c.src, target)
			if err != nil || got != c.want {
				t.Errorf("%s: %s: %q, %v; want %s", target, c.name, got, err, c.want)
				continue
			}
			b, err := os.ReadFile(art)
			if err != nil {
				t.Fatal(err)
			}
			if has := strings.Contains(string(b), "ntdll.dll"); has != c.imports {
				t.Errorf("%s: %s: imports ntdll: %v, want %v", target, c.name, has, c.imports)
			}
		}
	}
	for _, target := range []string{"go", "js", "java"} {
		if got, err := runOn(t, string(heron), target); err != nil || got != "100 49 49" {
			t.Errorf("%s: square roots on doubles: %q, %v; want 100 49 49", target, got, err)
		}
	}
	two := t.TempDir()
	if err := os.MkdirAll(filepath.Join(two, "t"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(two, "t", "t.oro"), []byte("glue win32\ntriple \"x86_64-pc-windows-msvc\"\nruntime \"__chkstk\" lib \"ntdll\"\nruntime \"__chkstk\" lib \"kernel32\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := emit.LoadTargetLayers("t", []string{two, "../../targets"}, []string{"../../lib"}); err == nil || !strings.Contains(err.Error(), "__chkstk is declared as ntdll and as kernel32") {
		t.Errorf("a symbol with two DLLs: want it refused, got %v", err)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantRuntimeDLLUnlinked = true
	defer func() { emit.PlantRuntimeDLLUnlinked = false }()
	for _, target := range []string{"windows", "windows32"} {
		for name, src := range map[string]string{"a frame past a page": frame, "a double known at run time": double} {
			if _, _, err := build(src, target); err == nil {
				t.Errorf("%s: %s: with the symbols out of the libraries the linker should refuse it, the fault seen", target, name)
			}
		}
	}
}
