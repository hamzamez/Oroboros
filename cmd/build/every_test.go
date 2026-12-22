package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// examples/os/every.oro RUNS A COMMAND AT AN INTERVAL (targets/go/os/signal.oro, golib-files-2026-12-22): the command this test builds says how many
// times it has run, kept in a file, and fails at every even one. What is checked is the count, the output handed through, the wait between two
// runs and the three statuses. WHAT IS NOT: an interrupt, which a test would have to send to a process.
func TestEveryRunsACommandAtAnInterval(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the path")
	}
	dir := t.TempDir()
	exe, tool, src, kept := filepath.Join(dir, "every.exe"), filepath.Join(dir, "tool.exe"), filepath.Join(dir, "tool.go"), filepath.Join(dir, "kept")
	if err := os.WriteFile(src, []byte(`package main

import (
	"fmt"
	"os"
)

func main() {
	b, _ := os.ReadFile(os.Args[1])
	b = append(b, 'x')
	os.WriteFile(os.Args[1], b, 0o600)
	fmt.Println("run", len(b))
	if len(b)%2 == 0 {
		os.Exit(1)
	}
}
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("go", "build", "-o", tool, src).CombinedOutput(); err != nil {
		t.Fatalf("the command: %v\n%s", err, out)
	}
	if err := run("../../targets", "../../examples/os/every.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	check := func(want string, status int, args ...string) {
		t.Helper()
		out, err := program(exe, args...).Output()
		got := 0
		if ee, ok := err.(*exec.ExitError); ok {
			got = ee.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if string(out) != want || got != status {
			t.Errorf("%q: status %d and %q; want %d and %q", args, got, out, status, want)
		}
	}
	began := time.Now()
	check("run 1\nrun 2\nrun 3\n3 runs, 1 failed\n", 1, "-n", "3", "100ms", tool, kept)
	if d := time.Since(began); d < 200*time.Millisecond {
		t.Errorf("three runs 100ms apart took %v", d)
	}
	check("run 4\n1 runs, 1 failed\n", 1, "-n", "1", "1h", tool, kept)
	check("run 5\n1 runs, 0 failed\n", 0, "-n", "1", "0s", tool, kept)
	check("0 runs, 0 failed\n", 2, "-n", "2", "1s", filepath.Join(dir, "nothing.exe"))
	check("", 2, "1s")
	check("", 2, "a while", tool)
	check("", 2, "-1s", tool)
}
