package build

import (
	"fmt"
	"syscall"
	"testing"
	"unsafe"
)

// THE WINDOWS IT IS RUN ON (examples/win/edition.oro) is what the registry answers Go, and its build is the kernel's own.
func TestTheEditionIsTheRegistrys(t *testing.T) {
	path, _ := syscall.UTF16PtrFromString(`SOFTWARE\Microsoft\Windows NT\CurrentVersion`)
	var key syscall.Handle
	if err := syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, path, 0, syscall.KEY_READ, &key); err != nil {
		t.Fatal(err)
	}
	defer syscall.RegCloseKey(key)
	read := func(name string) []uint16 {
		w, _ := syscall.UTF16PtrFromString(name)
		var b [256]uint16
		n := uint32(len(b) * 2)
		if err := syscall.RegQueryValueEx(key, w, nil, nil, (*byte)(unsafe.Pointer(&b[0])), &n); err != nil {
			t.Fatal(name, err)
		}
		return b[:n/2]
	}
	text := func(name string) string { return syscall.UTF16ToString(read(name)) }
	ubr := read("UBR")
	want := fmt.Sprintf("%s %s, build %s.%d\n", text("EditionID"), text("DisplayVersion"), text("CurrentBuildNumber"), uint32(ubr[0])|uint32(ubr[1])<<16)
	v, err := syscall.GetVersion()
	if err != nil || fmt.Sprint(v>>16) != text("CurrentBuildNumber") {
		t.Errorf("the kernel's build is %d (%v)", v>>16, err)
	}
	for _, target := range []string{"windows", "windows32"} {
		if got := winRun(t, "edition", target, "."); got != want {
			t.Errorf("%s: %q, want %q", target, got, want)
		}
	}
}
