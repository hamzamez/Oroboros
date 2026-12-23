package build

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// examples/lines/tail.oro GIVES ONE CELL OF GO'S TWO NAMES, flag.IntVar's, and a level that reads itself from a text, flag.TextVar's (targets/go/flag.oro,
// golib3-misc-2026-12-23). Each case is what the program prints and its status: the shorthand and the name, the last of the two on the command line, a queue not yet
// full, full once and round again, and a level that is none. What it logs is asked for by the level alone.
func TestTailsTwoNamesAreOneCell(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the path")
	}
	exe := filepath.Join(t.TempDir(), "tail.exe")
	if err := run("../../targets", "../../examples/lines/tail.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	var in strings.Builder
	for i := 1; i <= 30; i++ {
		in.WriteString(strings.Repeat("x", i) + "\n")
	}
	lines := strings.SplitAfter(in.String(), "\n")[:30]
	last := func(n int) string { return strings.Join(lines[30-n:], "") }
	for _, c := range []struct {
		name        string
		args        []string
		out, stderr string
		status      int
	}{
		{"the default", nil, last(10), "", 0},
		{"-n", []string{"-n", "3"}, last(3), "", 0},
		{"-lines", []string{"-lines=4"}, last(4), "", 0},
		{"both, -n last", []string{"-lines", "4", "-n", "7"}, last(7), "", 0},
		{"both, -lines last", []string{"-n", "7", "-lines", "4"}, last(4), "", 0},
		{"the whole", []string{"-n", "30"}, last(30), "", 0},
		{"past the input", []string{"-n", "31"}, last(30), "", 0},
		{"none", []string{"-n", "0"}, "", "", 0},
		{"a level", []string{"-n", "2", "-log", "debug"}, last(2), "level=DEBUG msg=read lines=2 asked=2", 0},
		{"no level", []string{"-log", "loud"}, "", `invalid value "loud" for flag -log`, 2},
		{"below the bound", []string{"-n", "-1"}, "", "-n is 0 to 65536", 1},
	} {
		cmd := program(exe, c.args...)
		cmd.Stdin = strings.NewReader(in.String())
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		got := 0
		if ee, ok := err.(*exec.ExitError); ok {
			got = ee.ExitCode()
		} else if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got != c.status || stdout.String() != c.out || !strings.Contains(stderr.String(), c.stderr) || (c.stderr == "" && stderr.Len() > 0) {
			t.Errorf("%s: status %d and %q, want %d and %q (stderr %q)", c.name, got, stdout.String(), c.status, c.out, stderr.String())
		}
	}
}
