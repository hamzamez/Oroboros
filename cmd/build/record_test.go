package main

import (
	"crypto/md5"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// copyTree copies the directory from into to.
func copyTree(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.Walk(from, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, p)
		dst := filepath.Join(to, rel)
		if info.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// A RELEASE FREES BY THE REGION'S RECORD (ADR 0242, record-2026-12-16): the word before a table says whose block it is, and
// the frame's is given back by the return, the OS layer's by the request that made it. The digits of π at 6,000 hold their
// division's divisor and dividend in its frame (ADR 0241), released by `release`. THE PLANTED FAULT reads no allocator from
// the record, every block the OS layer's: a frame's region goes to HeapFree, which refuses it, and a refused release stops
// the run. Written into a copy of the targets, data as the rule is.
func TestAReleaseFreesByItsRecord(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs the digits of π twice")
	}
	src, err := os.ReadFile(filepath.Join("..", "..", "examples", "big", "pidigits.oro"))
	if err != nil {
		t.Fatal(err)
	}
	prog := filepath.Join(t.TempDir(), "pi.oro")
	if err := os.WriteFile(prog, []byte(strings.Replace(string(src), "digits(1000)", "digits(6000)", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	digits := func(targets string) (string, error) {
		exe := filepath.Join(t.TempDir(), "pi.exe")
		if err := run(targets, prog, "windows", exe, "../../lib", false, false, ""); err != nil {
			return "", err
		}
		out, err := program(exe).Output()
		return fmt.Sprintf("%x", md5.Sum(out)), err
	}
	const want = "aacf3f6d8bd7cc1ed4e49c4aaa67e9dc" // Go by hand's, gauntlet/pidigits/hand.go
	if got, err := digits("../../targets"); err != nil || got != want {
		t.Fatalf("π at 6,000 digits on windows: %s, %v; want %s", got, err, want)
	}
	planted := filepath.Join(t.TempDir(), "targets")
	copyTree(t, filepath.Join("..", "..", "targets"), planted)
	lang := filepath.Join(planted, "llvm", "lang.oro")
	b, err := os.ReadFile(lang)
	if err != nil {
		t.Fatal(err)
	}
	const rule = "if r - b * 4 == 2 { true } else if os.release(llvm.before(t), b) { true } else { llvm.trap() }"
	if !strings.Contains(string(b), rule) {
		t.Fatalf("lang.oro no longer states the release's rule as this test plants against: %q", rule)
	}
	b = []byte(strings.Replace(string(b), rule, "if os.release(llvm.before(t), b) { true } else { llvm.trap() }", 1))
	if err := os.WriteFile(lang, b, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ORO_NOCACHE", "1")
	if got, err := digits(planted); err == nil && got == want {
		t.Errorf("with the frame's record unread its regions go to the heap and the run should stop, so the test reaches the rule")
	}
}
