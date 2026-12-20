package main

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A STORAGE TERM THAT ITERATES IS A FUNCTION, DECIDED ONCE (storagecall-2026-12-07): a map's growth and the drop glue of its
// keys are d's identity, placed after the program was decided, so windows' word count calls each, defined once in its
// module, where it had inlined them and decided their loops again in every decision after. THE PLANTED FAULT inlines them
// as before: the module then defines neither.
func TestAStorageTermIsDecidedOnce(t *testing.T) {
	src, err := os.ReadFile("../../examples/native/wordcount-win.oro")
	if err != nil {
		t.Fatal(err)
	}
	ll, err := genWin(t, string(src))
	if err != nil {
		t.Fatal(err)
	}
	for _, fn := range []string{"term.lang.maps_grow", "term.lang.maps_drop"} {
		n := 0
		for _, line := range strings.Split(ll, "\n") {
			if strings.HasPrefix(line, "define internal ") && strings.Contains(line, "@"+fn+"(") {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%s defined %d times, want once", fn, n)
		}
		if !strings.Contains(ll, "call ") || !strings.Contains(ll, "@"+fn+"(ptr %") {
			t.Errorf("%s not called", fn)
		}
	}
	ir.PlantStorageInlined = true
	defer func() { ir.PlantStorageInlined = false }()
	inl, err := genWin(t, string(src))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(inl, "@term.lang.") {
		t.Errorf("with the storage terms inlined, the module still calls one")
	}
}
