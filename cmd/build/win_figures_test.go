package build

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// winRun builds a program of examples/win for a member of the windows family and runs it in a directory.
func winRun(t *testing.T, name, target, dir string) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), name+".exe")
	if err := run("../../targets", "../../examples/win/"+name+".oro", target, exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(exe)
	c.Dir = dir
	b, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v\n%s", target, err, b)
	}
	return string(b)
}

// THE MACHINE'S FIGURES (examples/win/figures.oro) are what Go's library answers: runtime's, os's, and for the memory and the volume the same calls made by syscall, whose layouts are written here by hand.
func TestTheMachinesFiguresAreGos(t *testing.T) {
	kernel := syscall.NewLazyDLL("kernel32.dll")
	memory := struct {
		length, load uint32
		n            [7]uint64
	}{length: 64}
	if r, _, err := kernel.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&memory))); r == 0 {
		t.Fatal(err)
	}
	var volume uint64
	if r, _, err := kernel.NewProc("GetDiskFreeSpaceExA").Call(0, 0, uintptr(unsafe.Pointer(&volume)), 0); r == 0 {
		t.Fatal(err)
	}
	name, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("processors %d\npage %d\ngranularity 65536\nmemory %d\nsome of it free\nvolume %d\nsystem %s\nname %s\n",
		runtime.NumCPU(), os.Getpagesize(), memory.n[0], volume, filepath.Join(os.Getenv("SystemRoot"), "system32"), name)
	for _, target := range []string{"windows", "windows32"} {
		got := winRun(t, "figures", target, ".")
		up, _, _ := kernel.NewProc("GetTickCount64").Call()
		head, last, ok := strings.Cut(got, "up ")
		var was uint64
		if _, err := fmt.Sscan(last, &was); !ok || err != nil || was > uint64(up) || uint64(up)-was > 60_000 {
			t.Errorf("%s: up %q, and it is %d", target, last, up)
		}
		if !strings.EqualFold(head, want) { // the directory's case is Windows' own, by which way it is asked
			t.Errorf("%s:\n%s\nwant\n%s", target, head, want)
		}
	}
}
