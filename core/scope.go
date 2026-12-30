package core

// A SCOPED BUFFER IS A BINDER — docs/spec/tables.md §2.4, spec/local.md.
//
//	(build-map m cap body)              ≡  (build-map cap (fn (m) body))
//	(local b (table n 0) body)          ≡  (build n (fn (b) body))
//
// J's reader reads a block's state binders into trees (jparse.go), and D makes
// the core form (desugar.go). The λ of the core form is never a function
// value — it sits where a backend consumes it structurally (tables.md §14.1) —
// so it is a binding occurrence, and the source writes it as one, as `let`
// writes its redex as a binding (binding.md §1). The fold is on the right, so
// the scope is sequential: nᵢ sees b₁ … bᵢ₋₁.
//
// What this returns IS the core form, term for term: `Fn` over the body the
// reader already built, exactly what `(fn (b) body)` reads as. So nothing below
// the reader knows the binder form exists, and emission cannot change.

// LocalName is the scope of local state (spec/local.md).
const LocalName = "local"

// CellName heads a cell's scope until the loader translates it away: the core
// form `(#cell e (fn (x) body))`, a binder x holding e. `#` starts no
// identifier, so no program writes one.
const CellName = "#cell"

// PlaceName heads a buffer's scope in program order until the loader
// translates it away (ADR 0052, spec/local.md §2.1): `(#place b (fn (b) body))`
// inside build's region, a state binder b holding the region's table. It is a
// cell whose value is a table, written element by element.
const PlaceName = "#place"

// BorrowName heads a λ's body whose parameters are places, `(#borrow p…
// (fn (p…) body))`: the buffers a caller lends, written in program order, the
// λ's value the buffers' last versions first, then the body's (local.md §2.1).
const BorrowName = "#borrow"

// MapPlaceName heads a map buffer's scope in program order (ADR 0058,
// spec/local.md §2.1): a place whose value is a map, whose element write is
// `insert` where a table's is `set`.
const MapPlaceName = "#mapplace"

// CapacityPrefix spells the binder of a map place's capacity, `#cap-m` for the
// place m: `(#mapplace m (fn (m) body) #cap-m)` carries it (maps.md §6).
const CapacityPrefix = "#cap-"

// localPlace is a program-order buffer's binder: build's region for the
// initializer, as localBinder makes it, with the region's binder a place.
func localPlace(x string, e, body *Term) *Term {
	inner := App(Name(PlaceName), Name(x), Fn([]string{x}, body))
	if headIsName(e, TableName) || headIsName(e, "array") {
		return localBinder(x, e, inner)
	}
	// A BUFFER HOLDING ANOTHER TABLE'S VALUE: (adopt e (fn (x) …)), a fresh
	// region whose contents are e's, which the reducer moves in when e is a
	// fresh region and copies otherwise (reduce.go, adopt).
	return App(Name(AdoptName), e, Fn([]string{x}, inner))
}

func headIsName(t *Term, name string) bool {
	return t.Kind == KApp && len(t.Kids) > 0 && t.Kids[0].Kind == KName && t.Kids[0].Name == name
}

// AdoptName is the buffer former whose region is given, (adopt e (fn (b)
// body)): the state translation threads it as build's, and δ makes it one.
const AdoptName = "adopt"

// zeroSort reports a literal that is the zero of one sort, and the sort:
// `false` of bool, `0.0` of f64.
func zeroSort(f *Term) (string, bool) {
	switch {
	case f.Kind == KBool && f.Int == 0:
		return "bool", true
	case f.Kind == KDec && f.Dec.P.Sign() == 0: // N has one zero (ADR 0086)
		return "f64", true
	}
	return "", false
}

// ofOneValue is a rule whose every element is one literal as that literal: `array { 0 : k ∈ 0..n - 1 }` names its index and says nothing of it, and is `array { 0 : _ ∈ 0..n - 1 }`. Named, it was a loop that wrote zeros
// into fresh memory (found by writing the compiler's book, 2026-12-30). PlantNamedIndexFilled.
func ofOneValue(f *Term) *Term {
	if PlantNamedIndexFilled || f.Kind != KFn || len(f.Params) != 1 || IsTupleBinder(f.Params[0]) {
		return f
	}
	switch b := f.Body(); b.Kind {
	case KInt, KDec, KStr, KBool:
		return b
	}
	return f
}

// PlantNamedIndexFilled fills a table of one literal by a loop where its index has a name, as before (TestAZeroTableNamesItsIndex).
var PlantNamedIndexFilled bool

// ZerosSet is what a buffer made of `0` is claimed to be, a table of numbers.
const ZerosSet = "buffer #numbers"

// ZeroPartsSet begins what a buffer made of a product of zeros is claimed to be, `(0, false)`: 0_{A×B} = (0_A, 0_B), so its components' tables are each the host's
// zeroed memory, and no loop fills them. What follows says each part's: n a number, b a truth value, f a double.
const ZeroPartsSet = "buffer #zeros "

// zeroParts is that claim of a rule whose every element is one product of zeros, "" of any other.
func zeroParts(f *Term) string {
	if PlantZeroPartsFilled || f.Kind != KFn || len(f.Params) != 1 || IsTupleBinder(f.Params[0]) {
		return ""
	}
	t := f.Body()
	if t.Kind != KFn || !isTupleLam(t) {
		return ""
	}
	a := t.Body()
	if a.Kind != KApp || len(a.Kids) < 3 || a.Kids[0].Kind != KName || a.Kids[0].Name != t.Params[0] {
		return ""
	}
	parts := ""
	for _, k := range a.Kids[1:] {
		sort, zero := zeroSort(k)
		switch {
		case k.Kind == KInt && k.Int == 0:
			parts += "n"
		case zero && sort == "bool":
			parts += "b"
		case zero:
			parts += "f"
		default:
			return ""
		}
	}
	return ZeroPartsSet + parts
}

// PlantZeroPartsFilled fills a table made of a product of zeros by a loop, as before (TestATableOfZerosIsOfNumbers).
var PlantZeroPartsFilled bool

// localBinder is D of one binder of a `local` around its body.
func localBinder(x string, e, body *Term) *Term {
	head := func(t *Term, name string) bool {
		return t.Kind == KApp && len(t.Kids) > 0 && t.Kids[0].Kind == KName && t.Kids[0].Name == name
	}
	rebind := func(fill *Term) *Term { // (let x fill body), inside the scope
		return App(Fn([]string{x}, body), fill)
	}
	switch {
	case head(e, TableName) && len(e.Kids) == 3:
		n, f := e.Kids[1], ofOneValue(e.Kids[2])
		// THE ZERO OF A TYPE is what a fresh buffer holds (tables.md §14.3), so
		// a table of it is build's own zero-filled form, with no fill loop.
		// `0` is the zero of every set of numbers, and leaves which to the stores;
		// `false` and `0.0` name the zero of one sort. Each is a claim, checked by
		// ascribing the buffer. -0.0 is not a fresh buffer's zero.
		if f.Kind == KInt && f.Int == 0 {
			return App(Name(BuildName), n, Fn([]string{x}, rebind(App(Name(AscribeName), Str(ZerosSet), Name(x)))))
		}
		if elem, ok := zeroSort(f); ok {
			return App(Name(BuildName), n, Fn([]string{x}, rebind(App(Name(AscribeName), Str("buffer "+elem), Name(x)))))
		}
		if parts := zeroParts(f); parts != "" {
			return App(Name(BuildName), n, Fn([]string{x}, rebind(App(Name(AscribeName), Str(parts), Name(x)))))
		}
		// A FILL LOOP: element i is (f i), or v for a literal v (the constant
		// table K v). The size is bound once, since the loop reads it again.
		var elem *Term
		switch f.Kind {
		case KInt, KDec, KStr, KBool:
			elem = f
		default:
			elem = App(f, Name("#i"))
		}
		loop := App(Name("loop"),
			Fn([]string{"#i", x}, App(Name("if"), App(Name(">="), Name("#i"), Name("#n")),
				Name(x),
				App(Name("again"), App(Name("+"), Name("#i"), Int(1)),
					App(Name("set"), Name(x), Name("#i"), elem)))),
			Int(0), Name(x))
		return App(Fn([]string{"#n"}, App(Name(BuildName), Name("#n"), Fn([]string{x}, rebind(loop)))), n)
	case head(e, "array"):
		elems := e.Kids[1:]
		var fill *Term = Name(x)
		for i, el := range elems {
			fill = App(Name("set"), fill, Int(int64(i)), el)
		}
		inner := body
		if len(elems) > 0 {
			inner = rebind(fill)
		}
		return App(Name(BuildName), Int(int64(len(elems))), Fn([]string{x}, inner))
	}
	return App(Name(CellName), e, Fn([]string{x}, body))
}

// FilledBy is fn(n, f) { var b := array { f(k) : k ∈ 0..n-1 }; b }, the loop a `var`'s table is filled by, of a function given.
func FilledBy() *Term {
	loop := App(Name("loop"),
		Fn([]string{"#i", "#b"}, App(Name("if"), App(Name(">="), Name("#i"), Name("#n")),
			Name("#b"),
			App(Name("again"), App(Name("+"), Name("#i"), Int(1)),
				App(Name("set"), Name("#b"), Name("#i"), App(Name("#f"), Name("#i")))))),
		Int(0), Name("#b"))
	return Fn([]string{"#n", "#f"}, App(Name(BuildName), Name("#n"), Fn([]string{"#b"}, loop)))
}
