package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A MODULE'S OWN SYMBOL IS IN SCOPE IN ITS DEFINITIONS' CLAIMS, as it is in their bodies (core/reduce.go, qualifySig; winvar-2026-12-28): windows/variant declares `fn kind(…)` and its own `taken` asks
// `v.vt == kind(v.held, v.hi)`.
func TestAModulesSymbolInItsOwnClaim(t *testing.T) {
	planted.Beside(t)
	taken := func(kind string) string {
		return "use windows/variant\nuse windows/bstr\nexport fn main() { case bstr.from(\"a\") { 'some(t) -> { v = variant.text(t); case variant.taken(" + kind + ") { 'some(b) -> ignore(bstr.read(b)); 'none -> () } }; 'none -> () } }\n"
	}
	right := lawCase{"a text taken out", taken("v"), ""}
	for _, c := range []lawCase{
		right,
		{"a kind written over another", taken("v with { vt : 7 }"), "`where` is false at a call"},
	} {
		if e := c.onWindows(t); e != "" {
			t.Error(e)
		}
	}
	if !planted.Due(t) {
		return
	}
	core.PlantOwnSymbolUnboundInAClaim = true
	defer func() { core.PlantOwnSymbolUnboundInAClaim = false }()
	if right.onWindows(t) == "" {
		t.Error("with a module's own symbol unbound in its claims, a text is taken out all the same")
	}
}
