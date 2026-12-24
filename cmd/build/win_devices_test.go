package build

import (
	"fmt"
	"maps"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// devicesByGo counts the devices present by class through cfgmgr32, by their names and not by a list of setupapi's.
func devicesByGo(t *testing.T) map[string]int {
	t.Helper()
	cfg := syscall.NewLazyDLL("cfgmgr32.dll")
	call := func(f string, args ...uintptr) uintptr { r, _, _ := cfg.NewProc(f).Call(args...); return r }
	const present = 0x100
	var n uint32
	if r := call("CM_Get_Device_ID_List_SizeW", uintptr(unsafe.Pointer(&n)), 0, present); r != 0 {
		t.Fatal(r)
	}
	ids := make([]uint16, n+4096)
	if r := call("CM_Get_Device_ID_ListW", 0, uintptr(unsafe.Pointer(&ids[0])), uintptr(len(ids)), present); r != 0 {
		t.Fatal(r)
	}
	by := map[string]int{}
	for ids[0] != 0 {
		k := 0
		for ids[k] != 0 {
			k++
		}
		var at, kind uint32
		class, size := make([]uint16, 256), uint32(512)
		if r := call("CM_Locate_DevNodeW", uintptr(unsafe.Pointer(&at)), uintptr(unsafe.Pointer(&ids[0])), 0); r != 0 {
			t.Fatal(syscall.UTF16ToString(ids), r)
		}
		name := "none"
		if r := call("CM_Get_DevNode_Registry_PropertyW", uintptr(at), 8, uintptr(unsafe.Pointer(&kind)), uintptr(unsafe.Pointer(&class[0])), uintptr(unsafe.Pointer(&size)), 0); r == 0 {
			name = syscall.UTF16ToString(class)
		}
		by[name]++
		ids = ids[k+1:]
	}
	return by
}

// THE DEVICES PRESENT (examples/win/devices.oro), counted by class through setupapi, are those cfgmgr32 names. A device may come or go between the two, so a difference is asked for again.
func TestTheDevicesPresentAreCounted(t *testing.T) {
	for _, target := range []string{"windows", "windows32"} {
		var got, want map[string]int
		for range 3 {
			want = devicesByGo(t)
			got = map[string]int{}
			lines := strings.Split(strings.TrimSpace(winRun(t, "devices", target, ".")), "\n")
			all := 0
			for _, l := range lines[:len(lines)-1] {
				var n int
				var class string
				if _, err := fmt.Sscan(l, &n, &class); err != nil {
					t.Fatal(l, err)
				}
				got[class] = n
				all += n
			}
			if end := fmt.Sprintf("%d devices, ", all); !strings.HasPrefix(lines[len(lines)-1], end) {
				t.Fatalf("%s: %q after %d", target, lines[len(lines)-1], all)
			}
			if len(got) == 0 {
				t.Fatal("no machine has none")
			}
			if maps.Equal(got, want) {
				break
			}
		}
		if !maps.Equal(got, want) {
			t.Errorf("%s: %v, want %v", target, got, want)
		}
	}
}
