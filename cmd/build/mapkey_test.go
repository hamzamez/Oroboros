package main

import (
	"strings"
	"testing"

	"oroboros/ir"
)

// A MAP'S KEY IS AN INTEGER (maps.md §2): JavaScript's map is an object, and an
// absent key its prototype holds was present. Planted: the key unchecked, and
// `toString`, never stored, is found.
func TestAMapsKeyIsAnInteger(t *testing.T) {
	const src = `use io
export fn main() {
    var m := map(16)
    m["cat"] := 3
    io.print_line(case m["to" ++ io.print("")  ++ "String"] { 'some(n) -> "present"; 'none -> "absent" })
}
`
	for _, target := range []string{"go", "node", "java", "windows"} {
		if _, err := buildOnly(t, src, target); err == nil || !strings.Contains(err.Error(), "a map's key is an integer") {
			t.Errorf("%s: %v; want the key refused", target, err)
		}
	}
	ir.PlantMapKeyUnchecked = true
	defer func() { ir.PlantMapKeyUnchecked = false }()
	if out, err := runOn(t, src, "node"); err != nil || out != "present" {
		t.Errorf("planted, JavaScript should find toString: %q, %v", out, err)
	}
	if out, err := runOn(t, src, "go"); err != nil || out != "absent" {
		t.Errorf("planted, Go: %q, %v", out, err)
	}
}
