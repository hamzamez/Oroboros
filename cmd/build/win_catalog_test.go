package build

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// A DIRECTORY'S FILES KEPT IN AN INSTALLER'S DATABASE (examples/win/catalog.oro) are asked back as they are, by name, and Go, which opens the same database by msi.dll, reads the longest's name in it. It is run twice, the second over what the first left.
func TestAnInstallersDatabaseKeepsWhatItIsGiven(t *testing.T) {
	dir := t.TempDir()
	files := map[string]int{"a.bin": 2048, "b's.txt": 1023, "c.dat": 70_000, "nothing": 0, "z 'quoted'.txt": 5000, "été.txt": 4096}
	all := 0
	for name, n := range files {
		all += n
		if err := os.WriteFile(filepath.Join(dir, name), make([]byte, n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "a directory"), 0o755); err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("6 files written, 0 not\n2048 a.bin\n70000 c.dat\n5000 z 'quoted'.txt\n4096 été.txt\n6 files, %d bytes\n", all)
	for _, target := range []string{"windows", "windows", "windows32"} {
		if got := winRun(t, "catalog", target, dir); got != want {
			t.Errorf("%s:\n%s\nwant\n%s", target, got, want)
		}
	}
	b, err := os.ReadFile(filepath.Join(dir, "catalog.msi"))
	if err != nil || !bytes.HasPrefix(b, []byte{0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1}) {
		t.Fatalf("it is no compound file: %x, %v", b[:min(8, len(b))], err)
	}
	// msi.dll asked by Go
	msi := syscall.NewLazyDLL("msi.dll")
	call := func(f string, args ...uintptr) {
		if r, _, _ := msi.NewProc(f).Call(args...); r != 0 {
			t.Fatalf("%s: %d", f, r)
		}
	}
	text := func(s string) uintptr {
		p, err := syscall.UTF16PtrFromString(s)
		if err != nil {
			t.Fatal(err)
		}
		return uintptr(unsafe.Pointer(p))
	}
	var db, view, rec uint32
	call("MsiOpenDatabaseW", text(filepath.Join(dir, "catalog.msi")), 0, uintptr(unsafe.Pointer(&db)))
	call("MsiDatabaseOpenViewW", uintptr(db), text("SELECT `Name` FROM `Files` WHERE `Size` = 70000"), uintptr(unsafe.Pointer(&view)))
	call("MsiViewExecute", uintptr(view), 0)
	call("MsiViewFetch", uintptr(view), uintptr(unsafe.Pointer(&rec)))
	name, n := make([]uint16, 100), uint32(100)
	call("MsiRecordGetStringW", uintptr(rec), 1, uintptr(unsafe.Pointer(&name[0])), uintptr(unsafe.Pointer(&n)))
	for _, h := range []uint32{rec, view, db} {
		call("MsiCloseHandle", uintptr(h))
	}
	if got := strings.TrimRight(syscall.UTF16ToString(name), "\x00"); got != "c.dat" {
		t.Errorf("Go reads %q", got)
	}
}
