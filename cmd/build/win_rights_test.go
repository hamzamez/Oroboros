package build

import (
	"fmt"
	"syscall"
	"testing"
	"unsafe"
)

// WHAT THE PROCESS MAY DO (examples/win/rights.oro) is what its token says to the test, which started it and has the same.
func TestTheProcesssRightsAreItsTokens(t *testing.T) {
	token, err := syscall.OpenCurrentProcessToken()
	if err != nil {
		t.Fatal(err)
	}
	defer token.Close()
	ask := func(class uint32) (v uint32) {
		var n uint32
		if err := syscall.GetTokenInformation(token, class, (*byte)(unsafe.Pointer(&v)), 4, &n); err != nil {
			t.Fatal(class, err)
		}
		return v
	}
	up := "elevated"
	if ask(syscall.TokenElevation) == 0 {
		up = "not elevated"
	}
	want := fmt.Sprintf("%s, %s, session %d\n", up, []string{"?", "whole", "greater", "lesser"}[ask(syscall.TokenElevationType)], ask(syscall.TokenSessionId))
	for _, target := range []string{"windows", "windows32"} {
		if got := winRun(t, "rights", target, "."); got != want {
			t.Errorf("%s: %q, want %q", target, got, want)
		}
	}
}
