package emit

import (
	"sort"
	"strings"

	"github.com/hamzamez/Oroboros/core"
)

// THE TABLE TYPE: INTRODUCTION, ELIMINATION AND STORE (types.md §3.1).
//
// The checker's types are the scalars, the declared names, and two
// constructors: Table(σ), spelled `array σ` or `buffer σ`, and Map(κ, σ),
// spelled `map κ σ`. Every table and map form was typed UNKNOWN until
// tabletype-2026-09-29, and unknown agrees with everything, so a signature was
// never checked against a table-valued body: `(array 1.0 2.0)` under a result
// declared f64 compiled to a Go function returning []float64.
//
// The fix types each form by its CONSTRUCTOR and leaves the element unknown
// where the form does not state it: `?`. One rule joins the relation, for the
// unknown element only (compatible): Table(?) agrees with every table and every
// host type that realizes one; Map(?, ?) with every map. A known element is
// compared as it always was, invariantly.
//
// THE ELIMINATOR AND THE STORE (tableelim-2026-09-29). A read (a i) has type σ
// and (len a) has type int; a store demands its value at σ. An open element is
// a UNIFICATION VARIABLE, not a wildcard: the first store or read solves it, on
// the buffer's root name. Two open elements: `?`, nothing known, and `?int`,
// the element sort ℤ with its realization open — which realization holds an
// integer is the IR's (ADR 0033), so a store of 104 must not make a buffer that
// hex.Encode's (buffer (int 0 255)) then refuses.
//
// Open elements never reach the IR. The IR types tables by unification and W5
// reads this relation over the IR's types, which name each element or say
// `any`, so the relation W5 reads is unchanged on every input it sees — the
// lesson of ADR 0033, where relaxing a relation for one check weakened the
// verifier. The one rule for KNOWN elements, a language table against a host
// type that realizes it, compares host types, which W5's last step already does.

const (
	unknownElem = "?"
	openInt     = "?int" // the sort ℤ, realization open
)

var (
	mapOfUnknown = "map " + unknownElem + " " + unknownElem
)

// isOpen reports an open element: a unification variable.
func isOpen(e string) bool { return e == unknownElem || e == openInt }

// tableParts splits a language table type into its constructor and element.
func tableParts(ty string) (cons, elem string, ok bool) {
	for _, c := range []string{"array ", "buffer "} {
		if strings.HasPrefix(ty, c) {
			return c[:len(c)-1], ty[len(c):], true
		}
	}
	return "", "", false
}

// openTable reports a table or map type whose element is open.
func openTable(ty string) bool {
	if ty == mapOfUnknown {
		return true
	}
	_, e, ok := tableParts(ty)
	return ok && isOpen(e)
}

// elemAgrees is the relation on elements where one may be open: `?` agrees
// with anything, `?int` with any element of the integer sort.
func (tg *Target) elemAgrees(x, y string) bool {
	switch {
	case x == unknownElem || y == unknownElem || x == "" || y == "":
		return true
	case x == openInt:
		return y == openInt || isIntSort(tg, y)
	case y == openInt:
		return isIntSort(tg, x)
	}
	return compatible(tg, x, y)
}

// openAgrees is compatible's rule for a type with an open element: it agrees
// with its own constructor, element by element, and with nothing else.
func (tg *Target) openAgrees(a, b string) bool {
	if a == mapOfUnknown || b == mapOfUnknown {
		return isMapType(a) && isMapType(b)
	}
	ea, oka := tg.tableElem(a)
	eb, okb := tg.tableElem(b)
	return oka && okb && tg.elemAgrees(ea, eb)
}

// realizesTable reports that host is a host type that ρ_T gives the same
// realization as the language table lang: Go's `slice-float64` and `(array
// f64)` are both []float64. It compares host types, as W5's last step does.
func (tg *Target) realizesTable(lang, host string) bool {
	_, e, ok := tableParts(lang)
	if !ok || isOpen(e) || core.ArrayElem(host) != "" {
		return false
	}
	h := tg.HostType(host)
	return h != "" && !strings.HasPrefix(h, "/*") && tg.HostType("array "+e) == h
}

// isMapType reports a map type.
func isMapType(ty string) bool {
	_, _, ok := core.MapTypes(ty)
	return ok
}

// tableElem reports whether ty is a table type and gives its element: a
// language table's or buffer's, or a host type's by ρ_T's kernel — Go's
// `slice-float64` is realized as []float64 = ρ(array f64), so it is a table of
// f64. The inverse is taken over a finite candidate set, and an element is
// given only when it is unique; the IR's unifier inverts an alias the same way
// (ir/typing.go aliasOf).
func (tg *Target) tableElem(ty string) (string, bool) {
	if e := core.ArrayElem(ty); e != "" {
		return e, true
	}
	h := tg.HostType(ty)
	if h == "" || strings.HasPrefix(h, "/*") {
		return "", false
	}
	var elems []string
	for _, e := range tg.elemCandidates() {
		if e != ty && tg.HostType("array "+e) == h {
			elems = append(elems, e)
		}
	}
	if len(elems) == 0 {
		return "", false
	}
	for _, e := range elems[1:] {
		if tg.HostType(e) != tg.HostType(elems[0]) {
			return "", true // two readings: a table, with no one element
		}
	}
	return elems[0], true
}

// elemCandidates are the element types an alias is inverted over: the
// language's scalars and every type the target declares, in a fixed order so
// the checker is a function of its input.
func (tg *Target) elemCandidates() []string {
	out := []string{"int", "f64", "bool", "string"}
	hosts := make([]string, 0, len(tg.Types))
	for k := range tg.Types {
		hosts = append(hosts, k)
	}
	sort.Strings(hosts)
	return append(out, hosts...)
}

// constructorWord names an open type's constructor in a refusal.
func constructorWord(ty string) string {
	switch {
	case strings.HasPrefix(ty, "buffer "):
		return "buffer"
	case isMapType(ty):
		return "map"
	}
	return "table"
}
