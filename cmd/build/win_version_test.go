package build

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// THE VERSION IN A FILE (examples/win/version.oro), found by its signature, is VerQueryValue's. Of its own files Windows tells 6.2 for 10.0 to a program whose manifest names no Windows after 8, and a program's of ours names none
// (cmd/oro's manifest, emit/target.go), so there the two may differ, and in nothing else.
func TestAFilesVersionIsWindowsOwn(t *testing.T) {
	version := syscall.NewLazyDLL("version.dll")
	system := filepath.Join(os.Getenv("SystemRoot"), "System32")
	files := []string{filepath.Join(system, "kernel32.dll"), filepath.Join(system, "ntdll.dll"), filepath.Join(system, "cmd.exe"), filepath.Join(system, "shell32.dll")}
	var want strings.Builder
	for _, f := range files {
		w, _ := syscall.UTF16PtrFromString(f)
		n, _, err := version.NewProc("GetFileVersionInfoSizeW").Call(uintptr(unsafe.Pointer(w)), 0)
		if n == 0 {
			t.Fatal(f, err)
		}
		b := make([]byte, n)
		if r, _, err := version.NewProc("GetFileVersionInfoW").Call(uintptr(unsafe.Pointer(w)), 0, n, uintptr(unsafe.Pointer(&b[0]))); r == 0 {
			t.Fatal(f, err)
		}
		root, _ := syscall.UTF16PtrFromString(`\`)
		var at *[13]uint32
		var size uint32
		if r, _, err := version.NewProc("VerQueryValueW").Call(uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(root)), uintptr(unsafe.Pointer(&at)), uintptr(unsafe.Pointer(&size))); r == 0 || size != 52 {
			t.Fatal(f, size, err)
		}
		fmt.Fprintf(&want, "%s %d.%d.%d.%d\n", f, at[2]>>16, at[2]&0xffff, at[3]>>16, at[3]&0xffff)
	}
	none := filepath.Join(t.TempDir(), "none.dll")
	fmt.Fprintf(&want, "%s no version\n", none)
	got, err := exec.Command(sysExe(t, "version", "windows"), append(files, none)...).CombinedOutput()
	if err != nil || strings.ReplaceAll(string(got), " 6.2.", " 10.0.") != want.String() {
		t.Errorf("%v\n%s\nwant\n%s", err, got, want.String())
	}
	// a 32-bit process is given SysWOW64's files under System32's name, so of these it is asked that each has a version
	got, err = exec.Command(sysExe(t, "version", "windows32"), append(files, none)...).CombinedOutput()
	if err != nil || strings.Count(string(got), "no version") != 1 || strings.Count(string(got), "\n") != len(files)+1 {
		t.Errorf("windows32: %v\n%s", err, got)
	}
}
