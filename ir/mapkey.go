package ir

import (
	"fmt"

	"oroboros/core"
	"oroboros/emit"
)

// checkMapKeys refuses a map whose key is no integer (maps.md §2): a lookup is
// by a dictionary whose equality is the key's, and only the integers have one
// on every target. JavaScript's is an object, which answers for `toString` and
// every other name its prototype holds, and loses a store under `__proto__`.
// The map over every K with Δ_K is ADR 0189 item 7, not built. Decided on the
// IR's types, where each map of the function has its key's.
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
		return fmt.Errorf("a map's key is an integer, and this one's is %s: a lookup needs a dictionary whose "+
			"equality is the key's on every target, built for the integers alone (maps.md §2, ADR 0189)", core.ShowSet(k))
	}
	return nil
}

// PlantMapKeyUnchecked lets a key be of any sort, as before: JavaScript then
// answers for an absent key (TestAMapsKeyIsAnInteger).
var PlantMapKeyUnchecked bool
