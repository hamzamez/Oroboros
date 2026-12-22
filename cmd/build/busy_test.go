//go:build windows

package build

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// examples/os/busy.oro WAITS FOR A FILE ANOTHER PROGRAM HOLDS (targets/go/syscall.oro, golib-files-2026-12-22): this test holds one open and shares it
// with nobody, lets it go while the program waits, and holds it to the end; and asks for a file there is none of. That the number is
// ERROR_SHARING_VIOLATION is asked of Go first, or the program would be right by another way.
func TestBusyWaitsForAFileInUse(t *testing.T) {
	dir := t.TempDir()
	exe, from, to := filepath.Join(dir, "busy.exe"), filepath.Join(dir, "from"), filepath.Join(dir, "to")
	if err := run("../../targets", "../../examples/os/busy.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	text := []byte("a line\r\nand \x00 another")
	if err := os.WriteFile(from, text, 0o600); err != nil {
		t.Fatal(err)
	}
	said := fmt.Sprintln("copied", len(text), "bytes")
	hold := func() syscall.Handle {
		p, err := syscall.UTF16PtrFromString(from)
		if err != nil {
			t.Fatal(err)
		}
		h, err := syscall.CreateFile(p, syscall.GENERIC_READ, 0, nil, syscall.OPEN_EXISTING, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		return h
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
	same := func() {
		t.Helper()
		if b, err := os.ReadFile(to); err != nil || !bytes.Equal(b, text) {
			t.Errorf("the copy is %q, %v", b, err)
		}
		os.Remove(to)
	}
	check(said, 0, from, to)
	same()

	h := hold()
	if _, err := os.Open(from); err == nil || err.(*os.PathError).Err != syscall.Errno(32) {
		t.Fatalf("a file held open answers %v", err)
	}
	check("", 1, "-wait", "120ms", from, to)
	if _, err := os.Stat(to); err == nil {
		t.Error("a copy was made of a file in use")
	}
	go func() { time.Sleep(200 * time.Millisecond); syscall.CloseHandle(h) }()
	began := time.Now()
	check(said, 0, "-wait", "20s", from, to)
	if d := time.Since(began); d < 150*time.Millisecond {
		t.Errorf("it did not wait: %v", d)
	}
	same()
	check("", 2, filepath.Join(dir, "none"), to)
	check("", 2, from)
}
