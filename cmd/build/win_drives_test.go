package build

import (
	"fmt"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// THE DRIVES THERE ARE (examples/win/drives.oro): the letters, the kinds, the file systems and the sizes are what the same questions asked of kernel32 by syscall, in UTF-16, answer. What is free changes as it is asked, so it is held to be no more than the size, and near.
func TestTheDrivesAreTheKernels(t *testing.T) {
	kernel := syscall.NewLazyDLL("kernel32.dll")
	letters, _, _ := kernel.NewProc("GetLogicalDrives").Call()
	var want []string
	var frees []uint64
	for i := 0; i < 26; i++ {
		if letters>>i&1 == 0 {
			continue
		}
		root := string(rune('A'+i)) + `:\`
		w, _ := syscall.UTF16PtrFromString(root)
		k, _, _ := kernel.NewProc("GetDriveTypeW").Call(uintptr(unsafe.Pointer(w)))
		l := root + " " + map[uintptr]string{0: "unknown", 1: "unknown", 2: "removable", 3: "fixed", 4: "remote", 5: "disc", 6: "memory"}[k]
		var name [261]uint16
		var size, free uint64
		a, _, _ := kernel.NewProc("GetVolumeInformationW").Call(uintptr(unsafe.Pointer(w)), 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(&name[0])), 261)
		b, _, _ := kernel.NewProc("GetDiskFreeSpaceExW").Call(uintptr(unsafe.Pointer(w)), 0, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&free)))
		if a != 0 && b != 0 {
			l += fmt.Sprintf(" %s %d", syscall.UTF16ToString(name[:]), size)
		} else {
			free = 0
		}
		want, frees = append(want, l), append(frees, free)
	}
	for _, target := range []string{"windows", "windows32"} {
		got := strings.Split(strings.TrimSpace(winRun(t, "drives", target, ".")), "\n")
		if len(got) != len(want) {
			t.Fatalf("%s: %q, want %q", target, got, want)
		}
		for i, l := range got {
			var free uint64
			if frees[i] > 0 {
				k := strings.LastIndex(l, " ")
				if _, err := fmt.Sscan(l[k+1:], &free); err != nil {
					t.Fatal(l, err)
				}
				l = l[:k]
			}
			if l != want[i] || free > frees[i]+1<<32 || frees[i] > free+1<<32 {
				t.Errorf("%s: %q with %d free, want %q with %d", target, l, free, want[i], frees[i])
			}
		}
	}
}
