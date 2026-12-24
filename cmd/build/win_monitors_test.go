package build

import (
	"fmt"
	"syscall"
	"testing"
	"unsafe"
)

// THE MONITORS (examples/win/monitors.oro) ARE THOSE THE SAME CALLS ANSWER GO, whose structs are written here by hand: the wide forms, so nothing of the program's own is asked twice.
func TestTheMonitorsAreGos(t *testing.T) {
	user := syscall.NewLazyDLL("user32.dll")
	type rect struct{ left, top, right, bottom int32 }
	box := func(r rect) string {
		return fmt.Sprintf("%dx%d at %d,%d", r.right-r.left, r.bottom-r.top, r.left, r.top)
	}
	want, n := "", 0
	each := syscall.NewCallback(func(m, dc, rc, data uintptr) uintptr {
		info := struct {
			size       uint32
			all, free  rect
			flags      uint32
			deviceName [32]uint16
		}{size: 104}
		if r, _, err := user.NewProc("GetMonitorInfoW").Call(m, uintptr(unsafe.Pointer(&info))); r == 0 {
			t.Error(err)
		}
		var mode [220]byte // DEVMODEW: dmSize at 68, dmBitsPerPel at 168, dmPelsWidth at 172, dmPelsHeight at 176, dmDisplayFrequency at 184
		mode[68] = 220
		at := func(i int) int { return int(*(*uint32)(unsafe.Pointer(&mode[i]))) }
		if r, _, err := user.NewProc("EnumDisplaySettingsW").Call(uintptr(unsafe.Pointer(&info.deviceName)), 0xffffffff, uintptr(unsafe.Pointer(&mode))); r == 0 {
			t.Error(err)
		}
		main := ""
		if info.flags&1 != 0 {
			main = ", the main one"
		}
		want += fmt.Sprintf("%s%s: %s, free %s\n  %dx%d dots of %d bits, %d a second, %d%%\n", syscall.UTF16ToString(info.deviceName[:]), main, box(info.all), box(info.free),
			at(172), at(176), at(168), at(184), at(172)*100/int(info.all.right-info.all.left))
		n++
		return 1
	})
	if r, _, err := user.NewProc("EnumDisplayMonitors").Call(0, 0, each, 0); r == 0 {
		t.Fatal(err)
	}
	want += fmt.Sprintf("%d monitors\n", n)
	for _, target := range []string{"windows", "windows32"} {
		if got := winRun(t, "monitors", target, "."); got != want {
			t.Errorf("%s:\n%s\nwant\n%s", target, got, want)
		}
	}
}
