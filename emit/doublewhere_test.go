package emit

import (
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A DOUBLE'S BOUNDS ARE NO RANGE: a host's `where 0 <= v && v <= 1` on a parameter in F64 is met by 0.5, and made the range 0..1 it was refused there. An integer's bounds
// are its range. THE PLANTED FAULT: PlantDoubleBoundIsARange.
func TestADoublesWhere(t *testing.T) {
	planted.Beside(t)
	const src = "fn vol(v ∈ F64) () where 0 <= v && v <= 1 { host stmt \"vol(${v})\" }\nfn num(v ∈ Int) () where 0 <= v && v <= 1 { host stmt \"num(${v})\" }\n" +
		"fn two(v ∈ F64) () where 0 < v && v < 1 || 2 < v && v < 3 { host stmt \"two(${v})\" }\n" +
		"set Half = float(2, 24, -126, 127)\nfn one(v ∈ float(2, 24, -126, 127)) () where 0 <= v && v <= 1 { host stmt \"one(${v})\" }\nfn own(v ∈ Half) () where 0 <= v && v <= 1 { host stmt \"own(${v})\" }\n"
	ranged := func() (vol, num bool) {
		tg, err := loadOne(t, src)
		if err != nil {
			t.Fatal(err)
		}
		of := func(n string) bool { b := tg.Prims.At(n).Bounds; return len(b) > 0 && b[0] != "" }
		return of("vol") || of("two") || of("one") || of("own"), of("num")
	}
	if v, n := ranged(); v || !n {
		t.Errorf("the double's bounds are a range: %v; the integer's: %v", v, n)
	}
	if !planted.Due(t) {
		return
	}
	PlantFormatBoundIsARange = true
	v, _ := ranged()
	PlantFormatBoundIsARange = false
	if !v {
		t.Error("planted, the bounds of a format within F64 were still no range")
	}
	PlantDoubleBoundIsARange = true
	defer func() { PlantDoubleBoundIsARange = false }()
	if v, _ := ranged(); !v {
		t.Error("planted, a double's bounds were still no range")
	}
}
