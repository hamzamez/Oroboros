package build

import (
	"fmt"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// THE ODBC DRIVERS A MACHINE HAS (examples/win/drivers.oro) are those the driver manager names in UTF-16. The 64-bit machine's and the 32-bit's are two lists, and Go asks for this process's.
func TestTheODBCDriversAreNamed(t *testing.T) {
	odbc := syscall.NewLazyDLL("odbc32.dll")
	var env uintptr
	if r, _, _ := odbc.NewProc("SQLAllocHandle").Call(1, 0, uintptr(unsafe.Pointer(&env))); int16(r) != 0 {
		t.Fatal(int16(r))
	}
	odbc.NewProc("SQLSetEnvAttr").Call(env, 200, 3, 0)
	var want strings.Builder
	n, way := 0, uintptr(2)
	for ; ; n, way = n+1, 1 {
		name, more := make([]uint16, 256), make([]uint16, 1024)
		var a, b int16
		r, _, _ := odbc.NewProc("SQLDriversW").Call(env, way, uintptr(unsafe.Pointer(&name[0])), 256, uintptr(unsafe.Pointer(&a)), uintptr(unsafe.Pointer(&more[0])), 1024, uintptr(unsafe.Pointer(&b)))
		if int16(r) != 0 && int16(r) != 1 {
			break
		}
		fmt.Fprintln(&want, syscall.UTF16ToString(name))
	}
	odbc.NewProc("SQLFreeHandle").Call(1, env)
	fmt.Fprintf(&want, "%d drivers\n", n)
	if got := winRun(t, "drivers", "windows", "."); got != want.String() {
		t.Errorf("%s\nwant\n%s", got, want.String())
	}
	got := strings.Split(strings.TrimSpace(winRun(t, "drivers", "windows32", ".")), "\n")
	if last := got[len(got)-1]; last != fmt.Sprintf("%d drivers", len(got)-1) {
		t.Errorf("windows32: %q", got)
	}
}
