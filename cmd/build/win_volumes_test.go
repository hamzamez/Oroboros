package build

import (
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// THE VOLUMES (examples/win/volumes.oro): their names and their file systems, in the order found, are what FindFirstVolumeW, FindNextVolumeW and GetVolumeInformationW answer.
func TestTheVolumesAreTheKernels(t *testing.T) {
	kernel := syscall.NewLazyDLL("kernel32.dll")
	var name [261]uint16
	h, _, _ := kernel.NewProc("FindFirstVolumeW").Call(uintptr(unsafe.Pointer(&name[0])), 261)
	if h == ^uintptr(0) {
		t.Fatal("no volume")
	}
	var want []string
	for {
		var system [261]uint16
		there, _, _ := kernel.NewProc("GetVolumeInformationW").Call(uintptr(unsafe.Pointer(&name[0])), 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(&system[0])), 261)
		s := "-"
		if there != 0 {
			s = syscall.UTF16ToString(system[:])
		}
		want = append(want, syscall.UTF16ToString(name[:])+" "+s)
		if more, _, _ := kernel.NewProc("FindNextVolumeW").Call(h, uintptr(unsafe.Pointer(&name[0])), 261); more == 0 {
			break
		}
	}
	kernel.NewProc("FindVolumeClose").Call(h)
	for _, target := range []string{"windows", "windows32"} {
		if got := strings.TrimSpace(winRun(t, "volumes", target, ".")); got != strings.Join(want, "\n") {
			t.Errorf("%s: %q, want %q", target, got, want)
		}
	}
}
