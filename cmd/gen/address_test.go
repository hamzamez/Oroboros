package gen

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// AN ENTRY POINT'S PARAMETER IS NO ADDRESS BY ITS USE (finding 213): with no set in its header, or Any, the operation
// it reaches would type it, and the caller would give the address. Refused, its name said; planted, it compiles.
func TestAnUnclaimedParameterIsNoAddress(t *testing.T) {
	dir := t.TempDir()
	build := func(header string) error {
		p := filepath.Join(dir, "p.oro")
		src := "use windows/fileapi\nuse windows/processenv\nexport fn f(" + header + ") " +
			"{\n    expect 'some(out) = processenv.GetStdHandle(1) else \"no output\"\n    fileapi.SetFilePointerEx(out, 0, 'some(p), 0)\n}\n"
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		return run("../../targets", p, "windows", filepath.Join(dir, "p.ll"), "", "../../lib", false, "")
	}
	for h, why := range map[string]string{
		"p":       "its parameter 1 is used as an address (ptr), and a program has none|its parameter p states no set", // the evaluator: ADR 0206
		"p ∈ Any": "is used as an address (ptr), and a program has none",
	} {
		if err := build(h); !says(err, why) {
			t.Errorf("f(%s): want refused (%s), got %v", h, why, err)
		}
	}
	ir.PlantAddressInferred = true
	err := build("p ∈ Any")
	ir.PlantAddressInferred = false
	if err != nil {
		t.Errorf("PlantAddressInferred: f(p ∈ Any) %v; want it compiled, the parameter an address by its use", err)
	}
}
