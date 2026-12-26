package ir

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A PROGRAM AS THE COMPILER THAT SHIPS MAKES IT, READ THROUGH THE IR'S TEXT (ADR 0038; assessment-2026-12-06 §5 item 2). ir's
// tests built their programs by the old reducer and lowering, a path that no longer ships; the evaluator, which does, imports
// ir, so a test of package ir cannot call it. It can run it: cmd/gen writes each entry as staged (ORO_IRA_DIR), as decided
// with its representations chosen (ORO_IRC_DIR), and the program's IR_P (-ir), and ir reads each back. A refusal is the
// compiler's own message.

// compiledProg is one program's three stages, each entry by its name (`t-f` for an export f).
type compiledProg struct {
	Target *emit.Target
	A, C   map[string]*Func  // staged; decided, representations chosen, not final
	B      map[string]*Func  // decided, before the rung above the word is chosen (an entry that holds a value there)
	P      *Program          // IR_P, the printers' input
	Names  []string          // the entries' names, sorted
	Counts map[string]counts // what the decision proved of each entry, as the compiler notes it
}

// counts is one entry's line of the compiler's note: operations proven of those counted, loops proven to halt of those.
type counts struct{ Proven, Ops, Halts, Loops int }

var countsNote = regexp.MustCompile(`note: (\S+): (\d+) of (\d+) integer operations bounded; (\d+) of (\d+) loop`)

var (
	genOnce sync.Once
	genPath string
	genErr  error
)

// genBinary is the tree's cmd/oro built once for this test binary.
func genBinary(t testing.TB) string {
	t.Helper()
	genOnce.Do(func() {
		dir, err := os.MkdirTemp("", "irgen")
		if err != nil {
			genErr = err
			return
		}
		genPath = filepath.Join(dir, "gen.exe")
		cmd := exec.Command("go", "build", "-tags", "tree", "-o", genPath, "github.com/hamzamez/oroboros/cmd/oro")
		cmd.Dir = ".."
		if out, err := cmd.CombinedOutput(); err != nil {
			genErr = errors.New(string(out))
		}
	})
	if genErr != nil {
		t.Fatalf("building cmd/oro: %v", genErr)
	}
	return genPath
}

// compiled compiles src for target by cmd/gen and reads its stages back. lib, when given, are the source's own modules,
// written beside it. A refused program is nil and the compiler's reason.
func compiled(t testing.TB, target, src string, lib ...map[string]string) (*compiledProg, error) {
	t.Helper()
	c, err := compiledSrc(t, target, src, lib...)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// compiledSrc is compiled keeping, with a refusal, the stages written before it (an entry staged, then refused).
func compiledSrc(t testing.TB, target, src string, lib ...map[string]string) (*compiledProg, error) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "t.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, m := range lib {
		for name, text := range m {
			p := filepath.Join(dir, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	return compiledAt(t, target, path)
}

// compiledWith is compiledSrc with cmd/gen's flags (`-checked`).
func compiledWith(t testing.TB, target, src string, flags ...string) (*compiledProg, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "t.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return compiledAt(t, target, path, flags...)
}

// compiledAt compiles the program at path, its own directory its library's (cmd/gen's), and reads back what was written.
func compiledAt(t testing.TB, target, path string, flags ...string) (*compiledProg, error) {
	t.Helper()
	return compiledIn(t, nil, target, path, flags...)
}

// compiledIn is compiledAt with more in the compiler's environment.
func compiledIn(t testing.TB, env []string, target, path string, flags ...string) (*compiledProg, error) {
	t.Helper()
	gen := genBinary(t)
	if abs, err := filepath.Abs(path); err == nil {
		path = abs // gen runs at the repository's root
	}
	dir := t.TempDir()
	da, db, dc := filepath.Join(dir, "a"), filepath.Join(dir, "b"), filepath.Join(dir, "c")
	for _, d := range []string{da, db, dc} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	irP := filepath.Join(dir, "p.ir")
	if WordsOnly { // a flag of gen's, which a test sets as the variable
		flags = append(flags, "-words")
	}
	args := append(append([]string{"gen", "-root=.", "-ir", irP, "-name", "t"}, flags...), "-target="+target, "-o="+filepath.Join(dir, "out"), path)
	cmd := exec.Command(gen, args...)
	cmd.Dir = ".."
	// the test's planted faults are the compiler's: a fault a test sets in this process is set in the one it runs
	cmd.Env = append(os.Environ(), "ORO_IRA_DIR="+da, "ORO_IRB_DIR="+db, "ORO_IRC_DIR="+dc, "ORO_PLANTS="+core.ActivePlants(), planted.ReadsBy(t))
	cmd.Env = append(cmd.Env, env...)
	if !ClosedLoopsRun { // a test's loops over constants kept as code, in the compiler it runs too (ADR 0250)
		cmd.Env = append(cmd.Env, "ORO_CLOSED_LOOPS=0")
	}
	out, genErr := cmd.CombinedOutput()
	var refused error
	if genErr != nil {
		msg := strings.TrimSpace(string(out))
		if i := strings.LastIndex(msg, "\ngen: "); i >= 0 {
			msg = msg[i+1:]
		}
		refused = errors.New(strings.TrimPrefix(msg, "oro: "))
	}
	layers, err := emit.SearchPath(path, filepath.Join("..", "targets"))
	if err != nil {
		return nil, err
	}
	tg, err := emit.LoadTargetOf(path, target, layers, []string{filepath.Dir(path), filepath.Join("..", "lib")})
	if err != nil {
		return nil, err
	}
	c := &compiledProg{Target: tg, A: map[string]*Func{}, B: map[string]*Func{}, C: map[string]*Func{}, Counts: map[string]counts{}}
	for _, m := range countsNote.FindAllStringSubmatch(string(out), -1) {
		n := func(i int) int { k, _ := strconv.Atoi(m[i]); return k }
		c.Counts[m[1]] = counts{n(2), n(3), n(4), n(5)}
	}
	read := func(d string, into map[string]*Func) error {
		es, err := os.ReadDir(d)
		if err != nil {
			return err
		}
		for _, e := range es {
			b, err := os.ReadFile(filepath.Join(d, e.Name()))
			if err != nil {
				return err
			}
			p, err := Read(string(b))
			if err != nil {
				return err
			}
			for _, f := range p.Funcs {
				into[f.Name] = f
			}
		}
		return nil
	}
	if err := read(da, c.A); err != nil {
		return nil, err
	}
	if err := read(db, c.B); err != nil {
		return nil, err
	}
	if err := read(dc, c.C); err != nil {
		return nil, err
	}
	if b, err := os.ReadFile(irP); err == nil {
		if c.P, err = Read(string(b)); err != nil {
			return nil, err
		}
	}
	for n := range c.A {
		c.Names = append(c.Names, n)
	}
	sort.Strings(c.Names)
	return c, refused
}

// decided is the entry named name, decided with its representations chosen (the old Entry's result), or the only one.
func (c *compiledProg) decided(name string) *Func {
	if f, ok := c.C[name]; ok {
		return f
	}
	if len(c.C) == 1 {
		for _, f := range c.C {
			return f
		}
	}
	return nil
}

// entry is the program's one export at a stage (A, C), or a test failure where there is not exactly one.
func (c *compiledProg) entry(t testing.TB, stage map[string]*Func) *Func {
	t.Helper()
	var f *Func
	for n, g := range stage {
		if strings.HasPrefix(n, "t-") {
			if f != nil {
				t.Fatalf("two exports, %s and %s, where the test takes one", f.Name, n)
			}
			f = g
		}
	}
	if f == nil {
		t.Fatalf("no export among %v", c.Names)
	}
	return f
}

// final is the program's one export as IR_P has it, the printers' input.
func (c *compiledProg) final(t testing.TB) *Func {
	t.Helper()
	name := c.entry(t, c.A).Name
	for _, f := range c.P.Funcs {
		if f.Name == name {
			return f
		}
	}
	t.Fatalf("%s not in IR_P", name)
	return nil
}

// TestTheCompilerIsReadThroughItsText: the helper itself, on a program of two entries, reads each stage back, and gives a
// refused program's reason.
func TestTheCompilerIsReadThroughItsText(t *testing.T) {
	t.Parallel()
	c, err := compiled(t, "go", "export fn f(x ∈ 0..9) (Int) { x + 1 }\nexport fn g(y ∈ 0..9) (Int) { y * 2 }\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Names) != 2 || c.decided("t-f") == nil || c.decided("t-g") == nil || c.P == nil || len(c.P.Funcs) != 2 {
		t.Fatalf("two entries in three stages: names %v, P %v", c.Names, c.P != nil)
	}
	if _, err := compiled(t, "go", "export fn f(x ∈ 0..9) (0..5) { x }\n"); err == nil || !strings.Contains(err.Error(), "result") {
		t.Errorf("a false claim should be refused with its reason: %v", err)
	}
}

// A ROUNDING IS READ BACK WHOLE (print.go, read.go): IR_A's rounding r_S,m carries its set, its mode and its scope's mark
// in the text, so a test reading the stage back selects the numbers as the compiler did. PLANTED: the rounding printed as
// its operands alone, read back onto no set, which SelectNumbers refuses.
func TestARoundingIsReadBackWhole(t *testing.T) {
	src := "export fn g(x ∈ D(3, -2..2)) (D(1, -2..2)) { round(D(1, -2..2), x, 'nearest) }\n"
	f := &Func{}
	if c, err := compiled(t, "go", src); err != nil {
		t.Fatal(err)
	} else if f = c.entry(t, c.A); true {
		var r *Stmt
		f.Walk(func(g *Region) {
			for i := range g.Stmts {
				if g.Stmts[i].Op == ORound {
					r = &g.Stmts[i]
				}
			}
		})
		if r == nil || r.Type == "" || r.Name != "nearest" {
			t.Fatalf("the rounding read back: %+v", r)
		}
		if _, err := SelectNumbers(c.Target, f); err != nil {
			t.Errorf("the staged rounding, read back, selected: %v", err)
		}
	}
	PlantRoundUnprinted = true
	defer func() { PlantRoundUnprinted = false }()
	c, err := compiled(t, "go", src)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SelectNumbers(c.Target, c.entry(t, c.A)); err == nil || !strings.Contains(err.Error(), "round onto") {
		t.Errorf("with the rounding printed as its operands, it should be read back onto no set: %v", err)
	}
}

// A DOUBLE'S RANGE IS READ BACK (types.go): `f64 LO HI`, its ends decimals, is a type's text the reader reads as written,
// as IR_A has it at a table of F64 parameter.
func TestADoublesRangeIsReadBack(t *testing.T) {
	t.Parallel()
	lo, _ := core.ParseNum("-1e100")
	hi, _ := core.ParseNum("2.5")
	ty := core.F64Type(lo, hi)
	for _, want := range []string{ty, "array " + ty} {
		forms, err := core.ReadRaw(TypeText(want))
		if err != nil || len(forms) != 1 {
			t.Fatal(err)
		}
		if got, err := typeOf(forms[0]); err != nil || got != want {
			t.Errorf("%s read back as %q, %v", want, got, err)
		}
	}
}

// A CLAIM IS READ BACK WHOLE (claimtext.go): IR_A's claims are statements (ADR 0203), their formulas and what they say in
// the text, so the stage's text is a fixed point of Read ∘ Print. PLANTED: a claim printed as its operands alone, read back
// as a require of nothing.
func TestAClaimIsReadBackWhole(t *testing.T) {
	path := filepath.Join("..", "examples", "errors", "expect.oro")
	claims := func() (int, string) {
		c, err := compiledAt(t, "go", path)
		if err != nil {
			t.Fatal(err)
		}
		n, p := 0, &Program{Target: "go", Stage: StageA}
		for _, name := range c.Names {
			f := c.A[name]
			f.Walk(func(r *Region) {
				for _, s := range r.Stmts {
					if s.Op == ORequire && s.Claim != nil {
						n++
					}
				}
			})
			p.Funcs = append(p.Funcs, f)
		}
		return n, Print(p)
	}
	n, text := claims()
	if n == 0 {
		t.Fatal("no claim read back from expect.oro's staged entries, so the test cannot see the text")
	}
	if p, err := Read(text); err != nil {
		t.Fatal(err)
	} else if again := Print(p); again != text {
		t.Errorf("the staged text is no fixed point of Read ∘ Print:\n%s\n---\n%s", text, again)
	}
	PlantClaimUnprinted = true
	defer func() { PlantClaimUnprinted = false }()
	if m, _ := claims(); m != 0 {
		t.Errorf("with claims printed as their operands, %d claims were read back: the witness cannot fail", m)
	}
}

// allocatorCall classifies a call by what it does to storage: "alloc", "free" or "zero" (a region reused, its zero fill
// written), or "". On the compiler that ships the allocator's definitions (targets/llvm/lang.oro) are kept as functions,
// `lang.release~…`, where the old route inlined their terms down to the host's HeapFree; either is counted.
func allocatorCall(s *Stmt) string {
	if s.Op != OCall {
		return ""
	}
	name := s.Name
	if i := strings.IndexByte(name, '~'); i >= 0 {
		name = name[:i]
	}
	name = strings.ReplaceAll(strings.TrimPrefix(name, termPrefix), "_", "-")
	switch {
	case name == "lang.allocate", name == "lang.allocate-raw", strings.HasSuffix(name, "HeapAlloc"), strings.HasSuffix(name, "VirtualAlloc"):
		return "alloc"
	case name == "lang.release", strings.HasSuffix(name, "HeapFree"), strings.HasSuffix(name, "VirtualFree"):
		return "free"
	case name == "lang.reuse", name == "lang.reuse-fit", strings.HasSuffix(name, "RtlZeroMemory"):
		return "zero"
	}
	return ""
}
