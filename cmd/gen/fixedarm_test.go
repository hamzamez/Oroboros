package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir/golang"
)

// A HOST'S `[n]E` IN AN ARM (golibnetip6-2026-12-13). Go slices no call's result, so a table of a fixed length is received in a variable and sliced; as the second half of `a && b`
// the call was written in place, an array where a slice is wanted, and the program did not build. An arm that holds one is a block. THE PLANTED FAULT writes it in place.
func TestAFixedTableInAnArm(t *testing.T) {
	const src = "use go\nuse go/net/netip\nuse go/net/netip/Addr as ad\nuse go/bytes\n" +
		"export fn f(a ∈ netip.Addr, b ∈ Array(0..255), c ∈ Bool) (Bool) { if c { bytes.Equal(ad.As16(a), b) } else { false } }\n"
	sliced := func() bool {
		code, err := onGo(t, src)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Contains(code, "As16()\n") && strings.Contains(code, "h[:]") && !strings.Contains(code, "bytes.Equal((")
	}
	if !sliced() {
		t.Error("the array is passed as it is")
	}
	golang.PlantArrayInAnArm = true
	defer func() { golang.PlantArrayInAnArm = false }()
	if sliced() {
		t.Error("planted: the array is sliced still")
	}
}
