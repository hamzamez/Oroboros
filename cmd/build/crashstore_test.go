package build

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A CRASH BESIDE A STORE LEAVES THE BUFFER AS IT IS (ADR 0090, 0119): 0 is initial,
// so k ∘ h = h for h into ∅, at an application's head as at its arguments, and a
// crash is every component of an exit a tuple pattern takes apart. An `expect` in a
// borrowed buffer's code, and an `abandon` arm in a loop writing a local one, both
// refused before. Four targets: the store before the crash is kept, the program
// stops with its reason, and the loop that never crashes runs.
func TestACrashBesideAStoreLeavesTheBufferAsItIs(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs on four targets")
	}
	const put = `use io

fn slot(n ∈ Nat, i ∈ Int) { if i ∈ 0..n-1 { 'some(i) } else { 'none } }

fn put(b ∈ Array(Int) inout, i ∈ Int, v ∈ 0..255) {
    expect 'some(k) = slot(len(b), i) else "put: index out of range"
    b[k] := v
}

export fn main() {
    var b := array { 0, 0, 0 }
    put(b, 1, 7)
    io.print_int(b[1])
    put(b, 4, 9)
    io.print_int(b[2])
}
`
	const loop = `use io

export fn main() {
    var b := array { 0, 0, 0 }
    loop i = 0 {
        i < 3 -> {
            if i ∈ 0..len(b)-1 { b[i] := i * 10 } else { abandon("out of range") }
            again(i + 1)
        }
        else -> ()
    }
    io.print_int(b[1] + b[2])
}
`
	for _, target := range []string{"go", "windows", "js", "java"} {
		run := runOnMayFail
		if target == "js" || target == "java" {
			run = runOn
		}
		got, err := crashOn(t, put, target)
		if err == nil || got != "7" && !strings.HasPrefix(got, "7 ") {
			t.Errorf("%s: put should print 7 and stop with its reason: %q, %v", target, got, err)
		}
		if strings.Contains(got, "9") {
			t.Errorf("%s: the line after the crash ran: %q", target, got)
		}
		if got, err := run(t, loop, target); err != nil || got != "30" {
			t.Errorf("%s: the loop should print 30: %q, %v", target, got, err)
		}
	}
}

// crashOn builds src for target and runs it, returning its output and its exit:
// a program meant to stop with a reason.
func crashOn(t *testing.T, src, target string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "p.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	art := map[string]string{"js": "p.mjs", "java": "classes"}[target]
	if art == "" {
		art = "p.exe"
	}
	art = filepath.Join(dir, art)
	if err := run("../../targets", path, target, art, "../../lib", false, false, ""); err != nil {
		return "", err
	}
	var cmd *exec.Cmd
	switch target {
	case "js":
		cmd = program("node", art)
	case "java":
		cmd = program("java", "-cp", art, "Main")
	default:
		cmd = program(art)
	}
	b, err := cmd.Output()
	return strings.Join(strings.Fields(string(b)), " "), err
}

// WHAT FOLLOWS A LOOP THAT NEVER EXITS IS UNREACHABLE (book finding 128): the loop's
// result is the join of no exits, ⊥, and every operation after it is proven. Read
// as ⊤, windows refused the program and Go computed n + n in ℤ. Both loops below
// only leave by their crash; each program stops with its reason on four targets.
// No fault is planted: ir.PlantNeverIsTop, the rule's, leaves the first of these
// in the word on Go (tried 2026-12-28); it is seen by cmd/gen's
// TestALoopWhoseExitsAreInfeasibleNeverYields.
func TestWhatFollowsALoopThatNeverExitsIsUnreachable(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs on four targets")
	}
	const sum = `use io

export fn main() {
    n = loop i = 0, s = 0 {
        i < 4 && i <= 2 -> again(i + 1, s + i)
        i < 4 -> abandon("past two")
        else -> s
    }
    io.print_int(n + n)
}
`
	const store = `use io

export fn main() {
    var b := array { 0, 0, 0 }
    loop i = 0 {
        i < 4 -> {
            if i ∈ 0..len(b)-1 { b[i] := i * 10 } else { abandon("out of range") }
            again(i + 1)
        }
        else -> ()
    }
    io.print_int(b[1] + b[2])
}
`
	for _, src := range []string{sum, store} {
		for _, target := range []string{"go", "windows", "js", "java"} {
			got, err := crashOn(t, src, target)
			if err == nil || got != "" {
				t.Errorf("%s: the program should stop before printing: %q, %v", target, got, err)
			}
			if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() == 0 {
				t.Errorf("%s: want the crash's exit, got %v", target, err)
			}
		}
	}
	code, err := genGo(t, sum)
	if err != nil || strings.Contains(code, "big.Int") {
		t.Errorf("on Go n + n should be in the word: %v\n%s", err, code)
	}
}

// genGo is gen's Go text for src.
func genGo(t *testing.T, src string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "p.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "p.go")
	c := exec.Command("go", "run", "-tags", "tree", "../oro", "gen", "-root=../..", "-target=go", "-o", out, path)
	c.Env = append(os.Environ(), planted.ReadsBy(t))
	if b, err := c.CombinedOutput(); err != nil {
		return "", fmt.Errorf("%v: %s", err, b)
	}
	b, err := os.ReadFile(out)
	return string(b), err
}

// A LOOP NO EXIT LEAVES IS INTO THE EMPTY SET (ADR 0090; staledead-2026-12-10): its every exit a crash, its bound read at run
// time so staging cannot run it (ADR 0217), it never completes, and the region after it is unreachable. The verifier's W3 read
// only a call into ∅ as never completing, and refused the program, which is correct, saying control may fall out. On every
// target with an `os` it stops with its reason. Under PlantLoopIntoEmptyFalls, W3 refuses it again.
func TestALoopNoExitLeavesIsIntoTheEmptySet(t *testing.T) {
	planted.Beside(t)
	if testing.Short() {
		t.Skip("builds programs on three targets")
	}
	const src = `use io
use os

export fn main() {
    m = len(os.Args())
    n = loop i = 0, s = 0 {
        i < m + 5 -> again(i + 1, s + i)
        else -> abandon("past the bound")
    }
    io.print_int(n * n * n)
}
`
	for _, target := range []string{"go", "windows", "java"} {
		got, err := crashOn(t, src, target)
		if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() == 0 || got != "" {
			t.Errorf("%s: want the crash before printing, got %q, %v", target, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantLoopIntoEmptyFalls = true
	_, err := crashOn(t, src, "go")
	ir.PlantLoopIntoEmptyFalls = false
	if err == nil || !strings.Contains(err.Error(), "W3") {
		t.Errorf("PlantLoopIntoEmptyFalls: %v; want W3's refusal", err)
	}
}
