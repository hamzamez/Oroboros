package build

import (
	"strings"
	"testing"
)

// AN ECHO OF THIS MACHINE'S OWN (examples/win/ping.oro): four of four come back from 127.0.0.1, each as long as it was sent; and what is no address is refused. Nothing is sent to any other.
func TestThisMachineAnswersItself(t *testing.T) {
	for target, do := range winBuild(t, "ping") {
		if s, ok := do(".", "127.0.0.1"); !ok || strings.ReplaceAll(s, "late", "in time") != "32 bytes, in time\n31 bytes, in time\n30 bytes, in time\n29 bytes, in time\n4 of 4\n" {
			t.Errorf("%s: %q", target, s)
		}
		if s, ok := do(".", "127.0.0"); ok || s != "ping: no address in numbers: 127.0.0\n" {
			t.Errorf("%s: %q", target, s)
		}
	}
}
