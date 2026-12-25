package ir

import (
	"strings"
	"testing"
)

// A KEY IS SHORT HOWEVER LONG WHAT IT IS OF: one that held its parts' keys whole doubled each round of a loop, and a word count took thirty gigabytes
// (epochs-2026-12-25). Two of one key are of the same, so what is cut is hashed and not left out.
func TestAKeyIsShort(t *testing.T) {
	r := &hostRun{}
	v := hval{tab: true, key: "a"}
	for range 200 {
		v = hval{tab: true, key: r.is(v) + r.is(v)}
		if n := len(r.is(v)); n > 256 {
			t.Fatalf("what is made of itself twice is named in %d bytes", n)
		}
	}
	long := strings.Repeat("x", 500)
	if brief(long+"1") == brief(long+"2") || brief(long) != brief(long) {
		t.Error("two that differ past what is kept are said to be one")
	}
}
