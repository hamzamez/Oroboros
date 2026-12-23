package build

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// examples/lines/head.oro READS ITS FLAG AFTER PARSE (targets/go/flag.oro; golibflag-2026-12-17): flag.Int answers the host's
// cell, Parse writes it, and IntValue, impure, reads it where the program does, after. Each case is the flag's grammar against
// what the program prints and its status: the default, `-n N`, `-n=N`, `--n N`, the fold stopping at `--`, an unknown flag and a
// value that does not parse (the package's status 2), -h (0), and the program's own bound.
func TestHeadReadsItsFlagAfterParse(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the path")
	}
	exe := filepath.Join(t.TempDir(), "head.exe")
	if err := run("../../targets", "../../examples/lines/head.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	var in strings.Builder
	for i := 1; i <= 30; i++ {
		in.WriteString(strings.Repeat("x", i) + "\n")
	}
	first := func(n int) string {
		lines := strings.SplitAfter(in.String(), "\n")
		return strings.Join(lines[:n], "")
	}
	for _, c := range []struct {
		name   string
		args   []string
		out    string
		status int
	}{
		{"the default", nil, first(10), 0},
		{"-n N", []string{"-n", "3"}, first(3), 0},
		{"-n=N", []string{"-n=0"}, "", 0},
		{"--n N", []string{"--n", "30"}, first(30), 0},
		{"past the input", []string{"-n", "100"}, first(30), 0},
		{"after --, no flag", []string{"--", "-n", "3"}, first(10), 0},
		{"an unknown flag", []string{"-x"}, "", 2},
		{"a value that does not parse", []string{"-n", "three"}, "", 2},
		{"-h", []string{"-h"}, "", 0},
		{"below the program's bound", []string{"-n", "-1"}, "", 1},
		{"past it", []string{"-n", "16777217"}, "", 1},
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
		if got != c.status || stdout.String() != c.out {
			t.Errorf("%s: status %d and %q, want %d and %q (stderr %q)", c.name, got, stdout.String(), c.status, c.out, stderr.String())
		}
	}
}
