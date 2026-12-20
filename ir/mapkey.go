package ir

import (
	"fmt"

	"github.com/hamzamez/Oroboros/core"
	"github.com/hamzamez/Oroboros/emit"
)

// checkMapKeys refuses a map whose key is neither an integer nor a string (maps.md §2, ADR
// 0189 item 7): a lookup is by a dictionary whose equality is Δ_K, which every target has for
// the two. A product's, K₁ × K₂, is the dictionary of its components, not built. Decided on
// the IR's types, where each map of the function has its key's.
func checkMapKeys(tg *emit.Target, f *Func) error {
	if PlantMapKeyUnchecked {
		return nil
	}
	for _, ty := range f.Types {
		k, _, ok := core.MapTypes(ty)
		if !ok {
			k, _, ok = core.MapTypes(tg.ValueType(ty))
		}
		if !ok || core.MapKeyOK(k) || core.MapKeyOK(tg.ValueType(k)) || k == "?" || k == "any" {
			continue // an integer, or a key nothing types, refused in those words below
		}
		return fmt.Errorf("a map's key is an integer or a string, and this one's is %s: a lookup needs a dictionary whose "+
			"equality is the key's on every target, built for the two alone (maps.md §2, ADR 0189)", core.ShowSet(k))
	}
	return nil
}

// PlantMapKeyUnchecked lets a key be of any sort, as before: a Boolean's
// table of cells on windows is then no table of integers (TestAMapOfEveryKeyWithAnEquality).
var PlantMapKeyUnchecked bool
