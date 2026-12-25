package emit

import (
	"iter"
	"reflect"
)

// A TARGET'S DECLARATIONS ARE A LOAD AND A PROGRAM'S, ONE OVER THE OTHER (checktrim-2026-12-18). A compile's signature is the
// coproduct Σ_T ⊎ Σ_P: the target's operations as loaded, and the program's own, its outlined functions and the instances it makes,
// under names the load does not hold. So the load is frozen once and shared by every compile its process hands it to, and a
// compile writes only the layer above it: a lookup is the layer's, then the load's, a name the layer deleted being absent; the
// left-biased union of two finite functions, minus what was deleted. Copying the load for each compile, 2,780 declarations on Go,
// was most of what a memoized load still cost (loadmemo.go), and the reflection that copied it read every field's kind.
//
// Every write goes through Set and Delete, and every one of those through SetPrim and DeletePrim (version.go), which take a version;
// version_test.go's scan finds any other.
type Overlay[V any] struct {
	base map[string]V // the frozen load, shared; never written once frozen
	own  map[string]V // this compile's, above it
	gone map[string]bool
	n    int
}

// OverlayOf is a table holding m, unfrozen: a load being made, or a test's target.
func OverlayOf[V any](m map[string]V) Overlay[V] {
	return Overlay[V]{own: m, n: len(m)}
}

// Get is n's value and whether it is declared.
func (o *Overlay[V]) Get(n string) (V, bool) {
	if v, ok := o.own[n]; ok {
		return v, true
	}
	if o.gone[n] {
		var zero V
		return zero, false
	}
	v, ok := o.base[n]
	return v, ok
}

// At is n's value, the zero value where n is not declared: a map's index.
func (o *Overlay[V]) At(n string) V {
	v, _ := o.Get(n)
	return v
}

// Has says whether n is declared.
func (o *Overlay[V]) Has(n string) bool {
	_, ok := o.Get(n)
	return ok
}

// Len is how many names are declared.
func (o *Overlay[V]) Len() int { return o.n }

// set declares n as v, in this layer (version.go's SetPrim, which takes a version, is the one caller for a target's declarations).
func (o *Overlay[V]) set(n string, v V) {
	if PlantOverlayWritesTheLoad && o.base != nil {
		if !o.Has(n) {
			o.n++
		}
		o.base[n] = v
		return
	}
	if !o.Has(n) {
		o.n++
	}
	if o.own == nil {
		o.own = map[string]V{}
	}
	o.own[n] = v
	delete(o.gone, n)
}

// del undeclares n.
func (o *Overlay[V]) del(n string) {
	if !o.Has(n) {
		return
	}
	o.n--
	delete(o.own, n)
	if _, ok := o.base[n]; ok {
		if o.gone == nil {
			o.gone = map[string]bool{}
		}
		o.gone[n] = true
	}
}

// All is every declaration, the layer's first; in no order a caller may rely on, as a map's.
func (o *Overlay[V]) All() iter.Seq2[string, V] {
	return func(yield func(string, V) bool) {
		for n, v := range o.own {
			if !yield(n, v) {
				return
			}
		}
		for n, v := range o.base {
			if _, mine := o.own[n]; mine || o.gone[n] {
				continue
			}
			if !yield(n, v) {
				return
			}
		}
	}
}

// frozen is the table as one map, the layer folded into the load: what a memoized load holds, shared from then on.
func (o *Overlay[V]) frozen() Overlay[V] {
	if len(o.own) == 0 && len(o.gone) == 0 {
		return Overlay[V]{base: o.base, n: o.n}
	}
	m := make(map[string]V, o.n)
	for n, v := range o.All() {
		m[n] = v
	}
	return Overlay[V]{base: m, n: len(m)}
}

// untouched is whether every name load holds, a frozen table, is here as it is there: this is a layer over it that writes and deletes none of them.
func (o *Overlay[V]) untouched(load *Overlay[V]) bool {
	if len(o.gone) > 0 || reflect.ValueOf(o.base).UnsafePointer() != reflect.ValueOf(load.base).UnsafePointer() {
		return false
	}
	for n := range o.own {
		if _, ok := o.base[n]; ok {
			return false
		}
	}
	return true
}

// fork is a fresh layer over a frozen table: what each compile is handed.
func (o *Overlay[V]) fork() Overlay[V] {
	if len(o.own) != 0 || len(o.gone) != 0 {
		panic("emit: an overlay forked before it was frozen")
	}
	return Overlay[V]{base: o.base, n: o.n}
}

// PlantOverlayWritesTheLoad writes a compile's declarations into the frozen load itself, as a shared map would: the next compile
// sees them (loadcopy_test.go's TestACompileWritesOnlyItsOwnTarget, cmd/gen's TestTheLoadMemoChangesNoEmission).
var PlantOverlayWritesTheLoad bool
