package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/js"
	"github.com/hamzamez/oroboros/planted"
)

// mapKeys counts words, the names every JavaScript object answers for among them, in the
// order on strings, which UTF-16's is not (｡ before 😀), and keeps strings, Booleans and
// records as values.
const mapKeys = `use io

fn count(ws ∈ Array(String)) where len(ws) <= 100 {
    var m := map(100)
    loop i = 0 {
        i >= len(ws) -> ()
        else -> {
            n = case m[ws[i]] { 'some(x) -> x; 'none -> 0 }
            m[ws[i]] := n + 1
            again(i + 1)
        }
    }
    ks = keys(m)
    loop i = 0 {
        i >= len(ks) -> ()
        else -> {
            io.print_line(ks[i] ++ "=" ++ (case m[ks[i]] { 'some(x) -> decimal(x); 'none -> "?" }))
            again(i + 1)
        }
    }
    io.print_line(decimal(len(m)))
}

fn fruit(k ∈ String) {
    var m := map(10)
    m["a"] := "apple"
    m["a"] := "plum"
    case m[k] { 'some(s) -> s; 'none -> "none" }
}

fn flag(k ∈ String) {
    var m := map(10)
    m["x"] := true
    m["y"] := false
    case m[k] { 'some(b) -> if b { "t" } else { "f" }; 'none -> "none" }
}

fn price(k ∈ String) (Int) { case map { "a" : 1, "__proto__" : 300 }[k] { 'some(v) -> v; 'none -> 0 } }

fn pair(a ∈ String, n ∈ 0..9) { var m := map(4); m["k"] := n; m[a] := 2; m }
fn riap(a ∈ String, n ∈ 0..9) { var m := map(4); m[a] := 2; m["k"] := n; m }
fn yes(b) { if b { "yes" } else { "no" } }

export fn main() {
    count(array { "the", "cat", "__proto__", "the", "toString", "cat", "the", "｡", "😀", "10", "9" })
    io.print_line(fruit("a") ++ " " ++ fruit("toString"))
    io.print_line(flag("x") ++ " " ++ flag("y") ++ " " ++ flag("valueOf"))
    io.print_line(decimal(price("__proto__")) ++ " " ++ decimal(price("constructor")))
    io.print_line(yes(pair("x", 1) == riap("x", 1)) ++ " " ++ yes(pair("x", 1) == riap("y", 1)))
}
`

const mapKeysWant = "10=1 9=1 __proto__=1 cat=2 the=3 toString=1 ｡=1 😀=1 8 plum none t f none 300 0 yes no"

// A MAP OF EVERY KEY WITH AN EQUALITY (ADR 0189 item 7), the integers and the strings: Go's
// map[string]V, the JVM's HashMap, JavaScript's object with no prototype, and the LLVM
// layer's table of cells, a key held by its address and found by a hash of its bytes; `keys`
// in the order on strings, `==` the diagonal, an absent key absent. A Boolean's and a
// product's key are refused by name. The faults:
//   - JavaScript's a plain object, which answers for `toString`;
//   - a map from outside trusted to be one made here;
//   - `keys(m)` a move of the map, which is then read no more;
//   - a Boolean key unchecked, refused on windows by the table's own types.
func TestAMapOfEveryKeyWithAnEquality(t *testing.T) {
	planted.Beside(t)
	for _, target := range []string{"go", "browser", "java", "windows"} {
		if out, err := runOn(t, mapKeys, target); err != nil || out != mapKeysWant {
			t.Errorf("%s: printed %q, %v; want %s", target, out, err, mapKeysWant)
		}
	}
	const boolean = "use io\nexport fn main() { var m := map(4); m[true] := 2; io.print_int(len(m)) }\n"
	for _, target := range []string{"go", "browser", "java", "windows"} {
		if _, err := buildOnly(t, boolean, target); err == nil || !strings.Contains(err.Error(), "a map's key is an integer or a string") {
			t.Errorf("%s: %v; want a Boolean key refused", target, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	js.PlantStringKeysInherit = true
	out, err := runOnMayFail(t, mapKeys, "browser")
	js.PlantStringKeysInherit = false
	if err == nil && out == mapKeysWant {
		t.Error("a plain object should answer for toString")
	}
	ir.PlantMapKeyUnchecked = true
	_, err = runOnMayFail(t, boolean, "windows")
	ir.PlantMapKeyUnchecked = false
	if err == nil {
		t.Error("a Boolean key unchecked: windows has no such cell and should refuse it")
	}
}

// countInMap counts digits in a map.
const countInMap = `use io

fn count(a ∈ Array(0..9)) {
    var m := map(10)
    loop i = 0 {
        i >= len(a) -> ()
        else -> { m[a[i]] := (case m[a[i]] { 'some(n) -> n; 'none -> 0 }) + 1; again(i + 1) }
    }
    io.print_int(case m[3] { 'some(n) -> n; 'none -> 0 })
}

export fn main() { count(array { 3, 1, 3 }) }
`

// A COUNT KEPT IN A MAP IS BOUNDED by the loop's trips, as a histogram's in a table is
// (trip.go's theorem on cells): each stored value is at most max(e + 1, 1), e a value read of
// the map. The faults: a map's read no read of its cells; a value fresh or an increment and
// never both; and on windows, whose map is a table after the decision, the read's fact lost.
func TestACountKeptInAMapIsBounded(t *testing.T) {
	planted.Beside(t)
	for _, target := range []string{"go", "browser", "java", "windows"} {
		if out, err := runOn(t, countInMap, target); err != nil || out != "2" {
			t.Errorf("%s: printed %q, %v; want 2", target, out, err)
		}
	}
	// THE COUNT IS PROVEN IN THE WORD. Unproven, a map's values are held exactly where a target has an integer of any size
	// (mapvalues-2026-12-17), so on Go the fault shows as the count's class past the word, `*big.Int`, not as a refusal
	if code, err := genGo(t, countInMap); err != nil || strings.Contains(code, "big.Int") {
		t.Errorf("go: want the count proven in the word, %v", err)
	}
	if !planted.Due(t) {
		return
	}
	for name, f := range map[string]struct {
		plant  *bool
		target string
	}{
		"PlantMapElemUnread":   {&ir.PlantMapElemUnread, "go"},
		"PlantElemFreshOrStep": {&ir.PlantElemFreshOrStep, "go"},
		"PlantMapReadFactLost": {&ir.PlantMapReadFactLost, "windows"},
	} {
		if f.target == "go" { // the generator a process of its own, its faults by ORO_PLANTS
			t.Setenv("ORO_PLANTS", "ir."+name)
			code, err := genGo(t, countInMap)
			t.Setenv("ORO_PLANTS", "")
			if err == nil && !strings.Contains(code, "big.Int") || err != nil && !strings.Contains(err.Error(), "cannot be proven") {
				t.Errorf("%s: the count should not be proven in the word: %v", name, err)
			}
			continue
		}
		*f.plant = true
		_, err := runOn(t, byDigits(countInMap), f.target) // windows, whose printing asks nothing of a count
		*f.plant = false
		if err == nil || !strings.Contains(err.Error(), "cannot be proven") {
			t.Errorf("%s: the count should not be proven: %v", name, err)
		}
	}
}
