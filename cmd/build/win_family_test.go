package build

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// A PROCESS AND WHAT IT STARTED (examples/win/family.oro): a process of the test's that starts another are told in that order, each at its depth, with what each has committed as Windows tells the test itself, within what a process that waits changes.
func TestAProcessIsToldWithThoseItStarted(t *testing.T) {
	parent := exec.Command(os.Args[0], "-test.run=^TestSysChild$")
	parent.Env = append(os.Environ(), sysChild+"=parent")
	in, err := parent.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := parent.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := parent.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { in.Close(); parent.Wait() }()
	var child int
	line, err := bufio.NewReader(out).ReadString('\n')
	if _, e := fmt.Sscan(line, &child); err != nil || e != nil {
		t.Fatal(line, err, e)
	}
	kernel := syscall.NewLazyDLL("kernel32.dll")
	committed := func(id int) uint64 {
		h, err := syscall.OpenProcess(0x1000, false, uint32(id))
		if err != nil {
			t.Fatal(err)
		}
		defer syscall.CloseHandle(h)
		c := struct {
			cb, faults uint32
			n          [9]uintptr
		}{}
		c.cb = uint32(unsafe.Sizeof(c))
		if r, _, err := kernel.NewProc("K32GetProcessMemoryInfo").Call(uintptr(h), uintptr(unsafe.Pointer(&c)), uintptr(c.cb)); r == 0 {
			t.Fatal(err)
		}
		return uint64(c.n[8]) / 1024
	}
	name := filepath.Base(os.Args[0])
	for _, target := range []string{"windows", "windows32"} {
		b, err := exec.Command(sysExe(t, "family", target), fmt.Sprint(parent.Process.Pid)).Output()
		if err != nil {
			t.Fatal(target, err)
		}
		seen := map[int]bool{}
		for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			var id, depth int
			var program string
			var present, own uint64
			if _, err := fmt.Sscan(l, &id, &depth, &program, &present, &own); err != nil {
				t.Fatalf("%s: %q: %v", target, l, err)
			}
			want, mine := map[int]int{parent.Process.Pid: 0, child: 1}[id]
			if !mine { // a console's host, where the machine gives one
				continue
			}
			seen[id] = true
			is := committed(id)
			if depth != want || program != name || present == 0 || own > is+8192 || is > own+8192 {
				t.Errorf("%s: %q, and it is at %d, %s, with %d KB committed", target, l, want, name, is)
			}
		}
		if len(seen) != 2 || !strings.HasPrefix(string(b), fmt.Sprint(parent.Process.Pid, " 0 ")) {
			t.Errorf("%s: %q, and they are %d and the one it started, %d", target, b, parent.Process.Pid, child)
		}
	}
}
