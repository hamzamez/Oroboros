package ir

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"oroboros/core"
	"oroboros/emit"
)

// A PROGRAM AS THE COMPILER THAT SHIPS MAKES IT, READ THROUGH THE IR'S TEXT (ADR 0038; assessment-2026-12-06 §5 item 2). ir's
// tests built their programs by the old reducer and lowering, a path that no longer ships; the evaluator, which does, imports
// ir, so a test of package ir cannot call it. It can run it: cmd/gen writes each entry as staged (ORO_IRA_DIR), as decided
// with its representations chosen (ORO_IRC_DIR), and the program's IR_P (-ir), and ir reads each back. A refusal is the
// compiler's own message.

// compiledProg is one program's three stages, each entry by its name (`t-f` for an export f).
type compiledProg struct {
	Target *emit.Target
	A, C   map[string]*Func // staged; decided, representations chosen, not final
	P      *Program         // IR_P, the printers' input
	Names  []string         // the entries' names, sorted
}

var (
	genOnce sync.Once
	genPath string
	genErr  error
)

// genBinary is cmd/gen built once for this test binary.
func genBinary(t testing.TB) string {
	t.Helper()
	genOnce.Do(func() {
		dir, err := os.MkdirTemp("", "irgen")
		if err != nil {
			genErr = err
			return
		}
		genPath = filepath.Join(dir, "gen.exe")
		cmd := exec.Command("go", "build", "-o", genPath, "oroboros/cmd/gen")
		cmd.Dir = ".."
		if out, err := cmd.CombinedOutput(); err != nil {
			genErr = errors.New(string(out))
		}
	})
	if genErr != nil {
		t.Fatalf("building cmd/gen: %v", genErr)
	}
	return genPath
}

// compiled compiles src for target by cmd/gen and reads its stages back. lib, when given, are the source's own modules,
// written beside it.
func compiled(t testing.TB, target, src string, lib ...map[string]string) (*compiledProg, error) {
	t.Helper()
	gen := genBinary(t)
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
	da, dc := filepath.Join(dir, "a"), filepath.Join(dir, "c")
	for _, d := range []string{da, dc} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	irP := filepath.Join(dir, "p.ir")
	cmd := exec.Command(gen, "-ir", irP, "-name", "t", path, target, filepath.Join(dir, "out"))
	cmd.Dir = ".."
	// the test's planted faults are the compiler's: a fault a test sets in this process is set in the one it runs
	cmd.Env = append(os.Environ(), "ORO_IRA_DIR="+da, "ORO_IRC_DIR="+dc, "ORO_PLANTS="+core.ActivePlants())
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if i := strings.LastIndex(msg, "\ngen: "); i >= 0 {
			msg = msg[i+1:]
		}
		return nil, errors.New(strings.TrimPrefix(msg, "gen: "))
	}
	emit.ResetImports()
	layers, err := emit.SearchPath(path, filepath.Join("..", "targets"))
	if err != nil {
		return nil, err
	}
	tg, err := emit.LoadTargetLayers(target, layers, []string{dir, filepath.Join("..", "lib")})
	if err != nil {
		return nil, err
	}
	c := &compiledProg{Target: tg, A: map[string]*Func{}, C: map[string]*Func{}}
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
	return c, nil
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

// TestTheCompilerIsReadThroughItsText: the helper itself, on a program of two entries, reads each stage back, and gives a
// refused program's reason.
func TestTheCompilerIsReadThroughItsText(t *testing.T) {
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
