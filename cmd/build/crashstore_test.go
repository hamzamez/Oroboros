package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
)

// A CRASH BESIDE A STORE LEAVES THE BUFFER AS IT IS (ADR 0090, 0119): 0 is initial,
// so k ∘ h = h for h into ∅, at an application's head as at its arguments, and a
// crash is every component of an exit a tuple pattern takes apart. An `expect` in a
// borrowed buffer's code, and an `abandon` arm in a loop writing a local one, both
// refused before. Four targets: the store before the crash is kept, the program
// stops with its reason, and the loop that never crashes runs.
func TestACrashBesideAStoreLeavesTheBufferAsItIs(t *testing.T) {
	if testing.Short() {
		t.Skip("builds programs on four targets")
	}
	const put = `use io

fn slot(n ∈ Nat, i ∈ Int) { if i ∈ 0..n-1 { 'some(i) } else { 'none } }

fn put(b ∈ Array(Int) linear, i ∈ Int, v ∈ 0..255) {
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
	core.PlantCrashAtHeadStuck = true
	_, err := runOnMayFail(t, put, "go")
	core.PlantCrashAtHeadStuck = false
	if err == nil || !strings.Contains(err.Error(), "frozen table") {
		t.Errorf("with a crash at the head left stuck, put should be refused again: %v", err)
	}
	emit.PlantCrashExitHasNoComponents = true
	_, err = runOnMayFail(t, loop, "go")
	emit.PlantCrashExitHasNoComponents = false
	if err == nil || !strings.Contains(err.Error(), "tuple pattern") {
		t.Errorf("with a crash exit given no components, the loop should be refused again: %v", err)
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
