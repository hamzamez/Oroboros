package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// removals is a program of 3,000 random inserts, removals and reads of 40 keys that collide in windows' table, put being what is stored at step i, and got what is read of it as an integer.
func removals(key, put, got string) string {
	return `use io
export fn main() {
    var m := map(40)
    s = loop i = 0, x = 7, s = 0 {
        i >= 3000 -> s
        else -> {
            y = (x * 1109 + 12345) mod 65536
            k = (y / 16) mod 40 * 64 - 1000
            j = (y / 7) mod 40 * 64 - 1000
            if y mod 5 < 2 { remove(m, ` + key + `) } else { if len(m) < 40 { m[` + key + `] := ` + put + ` } else { () } }
            t = case m[` + strings.ReplaceAll(key, "k", "j") + `] { ` + got + `; 'none -> 3 }
            again(i + 1, y, (s * 31 + t + len(m)) mod 1000003)
        }
    }
    ks = keys(m)
    c = loop i = 0, n = 0 { i >= len(ks) -> n; else -> again(i + 1, if m[ks[i]] == 'none { n } else { n + 1 }) }
    ignore(io.print_int(len(m)))
    ignore(io.print_int(c))
    io.print_int(s)
}
`
}

// removed is what it prints, computed here on Go's own map: at(i) what is read of what step i stored.
func removed(at func(i int) int) (n, s int) {
	m := map[int]int{}
	x := 7
	for i := range 3000 {
		y := (x*1109 + 12345) % 65536
		k, j := y/16%40*64-1000, y/7%40*64-1000
		if y%5 < 2 {
			delete(m, k)
		} else if len(m) < 40 {
			m[k] = i
		}
		t := 3
		if v, ok := m[j]; ok {
			t = at(v)
		}
		s, x = (s*31+t+len(m))%1000003, y
	}
	return len(m), s
}

// A KEY IS REMOVED (maps.md §3.4, ADR 0279): m[k ↦ ⊥] at every shape a map has, its values words, products and numbers past the word, its keys integers and texts, on each target the same as Go's own map.
func TestAKeyIsRemoved(t *testing.T) {
	big := func(i int) int { // (i + 1)⁹ mod 1009
		r := 1
		for range 9 {
			r = r * (i + 1) % 1009
		}
		return r
	}
	for _, c := range []struct {
		name, src string
		at        func(int) int
	}{
		{"words", removals("k", "i", "'some(v) -> v"), func(i int) int { return i }},
		{"products", removals("k", "(i, i + 1)", "'some((v, w)) -> v + w"), func(i int) int { return 2*i + 1 }},
		{"texts", removals(`"n" ++ decimal(k)`, "i", "'some(v) -> v"), func(i int) int { return i }},
		{"numerals", removals("k", "(i + 1) ^ 9", "'some(v) -> v mod 1009"), big},
	} {
		n, s := removed(c.at)
		want := strings.Join([]string{itoa(n), itoa(n), itoa(s)}, " ")
		for _, target := range []string{"go", "browser", "windows"} {
			t.Run(c.name+"/"+target, func(t *testing.T) {
				if got, err := runOn(t, c.src, target); err != nil || strings.Join(strings.Fields(got), " ") != want {
					t.Errorf("%q, want %s: %v", got, want, err)
				}
			})
		}
	}
	// WHAT IS KNOWN AFTER ONE: at most one entry fewer, and each entry one there was; and what is not
	const good = `fn drop(k ∈ Int) (Int) { var m := map(4); m[1] := 7; m[2] := 9; remove(m, k); assert len(m) <= 2 && len(m) >= 0; m[3] := 8; len(m) }
export fn main() () { ignore(drop(1)) }`
	if _, err := buildOnly(t, good, "go"); err != nil {
		t.Errorf("a claim that holds after a removal: %v", err)
	}
	const false_ = `fn drop(k ∈ Int) (Int) { var m := map(4); m[1] := 7; n = len(m); remove(m, k); assert len(m) >= n; len(m) }
export fn main() () { ignore(drop(1)) }`
	if _, err := buildOnly(t, false_, "go"); err == nil || !strings.Contains(err.Error(), "len(m) >= n") {
		t.Errorf("a map is said as long after a removal: %v", err)
	}
	for src, want := range map[string]string{
		"export fn main() () { var b := array { 1, 2 }; remove(b, 0) }":                                                                         "takes an entry out of a map",
		"export fn main() () { var m := map(4); m[1] := 2; remove(m) }":                                                                         "`remove(m, k)` (docs/spec/maps.md §3.4); it is given 1 argument(s)",
		"export fn main() () { var m := map(4); m[1] := 2; remove(m[1], 1) }":                                                                   "what is given here in the map's place is an Option",
		"export fn main() () { m = map { 1 : 2 }; remove(m, 1) }":                                                                               "what is given here, a map, is a value",
		"export fn main() () { var p := record { m : map { 1 : 2 } }; remove(p.m, 1) }":                                                         "is lent a map by the name of the `var` that holds it",
		"fn f(m ∈ Map(Int, Int)) () { remove(m, 1) }\nexport fn main() () { var m := map(4); m[1] := 2; f(m) }":                                 "is a value, which never changes: a name bound with `=`, or a parameter without `inout`",
		"fn f(m ∈ Map(Int, Int) inout, k ∈ 0..9) () { if k > 2 { remove(m, k) } }\nexport fn main() () { var m := map(4); m[1] := 2; f(m, 1) }": "",
		"fn remove(x ∈ Int) (Int) { x + 1 }\nexport fn main() () { ignore(remove(3)) }":                                                         "",
		"export fn main() () { var remove := 3; remove := 4; ignore(remove) }":                                                                  "",
	} {
		_, err := buildOnly(t, src, "go")
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: %v, want %q", src, err, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantRemoveKeepsLength = true
	if _, err := buildOnly(t, false_, "go"); err != nil {
		t.Errorf("with a removal said to take nothing, the false claim should pass, or the fault is not one: %v", err)
	}
	ir.PlantRemoveKeepsLength = false
	ir.PlantMapsUnrealized = true
	if _, err := buildOnly(t, removals("k", "i", "'some(v) -> v"), "windows"); err == nil {
		t.Error("a map's operations left for windows' printer, which has none, and it built")
	}
	ir.PlantMapsUnrealized = false
	n, s := removed(big)
	want := strings.Join([]string{itoa(n), itoa(n), itoa(s)}, " ")
	ir.PlantPlacesLeftOpen = true
	got, err := runOnMayFail(t, removals("k", "(i + 1) ^ 9", "'some(v) -> v mod 1009"), "windows")
	ir.PlantPlacesLeftOpen = false
	if err == nil && strings.Join(strings.Fields(got), " ") == want {
		t.Error("the numerals' places left open by a removal, and every read was right")
	}
}

// A GUARDED MAP OF NUMERALS IS THE MAP: `len(m) < 40` names it again in its arm, and the numerals beside it were not, so the store there was into a value nothing defined.
func TestAGuardedMapOfNumeralsIsTheMap(t *testing.T) {
	const src = `use io
export fn main() {
    var m := map(40)
    s = loop i = 0, s = 0 {
        i >= 300 -> s
        else -> {
            if len(m) < 40 { m[i mod 60] := (i + 1) ^ 9 } else { () }
            t = case m[i mod 13] { 'some(v) -> v mod 1009; 'none -> 3 }
            again(i + 1, (s * 31 + t) mod 1000003)
        }
    }
    io.print_int(s)
}
`
	const want = "530257"
	for _, target := range []string{"go", "windows"} {
		if got, err := runOn(t, src, target); err != nil || strings.TrimSpace(got) != want {
			t.Errorf("%s: %q, want %s: %v", target, got, want, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantGuardedMapUnpaired = true
	got, err := runOnMayFail(t, src, "windows")
	ir.PlantGuardedMapUnpaired = false
	if err == nil && strings.TrimSpace(got) == want {
		t.Error("the table beside a guarded map is a value nothing defines, and the program ran well")
	}
}
