package core

import (
	"strings"
)

// RECORDS IN THE CORE (ADR 0128, data.md §4).
//
// A record is the dependent product Π_{l∈L} S_l over a static, finite label
// set. Its four forms (jrecord.go) are applications of names no program
// writes, so every pass that does not know them treats them as the free
// applications they are: pure, since none is a primitive or a definition
// (pureName), and copied as any application is.
//
// Labels become positions in two places (data.md §4.7), and this file has both:
//   - the reducer's δ-rules, at a value it can see: the lens laws read left to
//     right, which erase every record built and consumed in one reduction, as
//     a tuple's β erases a tuple;
//   - EraseRecords, on the residual, by each term's label set, computed
//     forward from its values, its declared sets and its loops' initializers.

// PlantProjectionAsImport reads `r.l`, r bound, as an import's member, as
// before ADR 0128: the planted fault TestARecordIsAFunctionOnItsLabels must
// see fail.
var PlantProjectionAsImport bool

// recordTypeName is a record set's canonical type, `record{l₁: T₁; …; lₙ: Tₙ}`.
// BRACES AND SEMICOLONS, so that no reader of the other canonical types, which
// split at a depth-zero ", " and read `F(A, B)` as an applied type, can cut a
// record or mistake it for a variant's instance.
func recordTypeName(t *Term) (string, bool) {
	if t == nil || t.Kind != KApp || len(t.Kids) < 3 || t.Kids[0].Kind != KName ||
		t.Kids[0].Name != RecSetName || t.Kids[1].Kind != KStr {
		return "", false
	}
	labels := strings.Fields(t.Kids[1].Str)
	if len(labels) != len(t.Kids)-2 {
		return "", false
	}
	parts := make([]string, len(labels))
	for i, l := range labels {
		ty := TypeName(t.Kids[2+i])
		if ty == "" {
			// A COMPONENT MAY BE AN APPLIED SUM, `Option(windef.HWND)` (ADR
			// 0136 item 4, 0164), which TypeTerm reads; a product is not one,
			// a record's labels being its positions
			if ty = TypeTerm(t.Kids[2+i]); IsProd(ty) {
				ty = ""
			}
		}
		if ty == "" {
			return "", false
		}
		parts[i] = l + ": " + ty
	}
	return "record{" + strings.Join(parts, "; ") + "}", true
}

// IsRecord reports a record's canonical type.
func IsRecord(ty string) bool {
	return strings.HasPrefix(ty, "record{") && strings.HasSuffix(ty, "}")
}

// RecordFields is a record type's labels and their types, in canonical order.
func RecordFields(ty string) ([]string, []string) {
	if !IsRecord(ty) {
		return nil, nil
	}
	var labels, types []string
	for _, part := range splitFields(ty[len("record{") : len(ty)-1]) {
		i := strings.Index(part, ": ")
		if i < 0 {
			return nil, nil
		}
		labels = append(labels, part[:i])
		types = append(types, part[i+2:])
	}
	return labels, types
}

// splitFields splits a record type's fields at its semicolons of depth zero.
func splitFields(s string) []string {
	var parts []string
	depth, start := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(', '{':
			depth++
		case ')', '}':
			depth--
		case ';':
			if depth == 0 && i+1 < len(s) && s[i+1] == ' ' {
				parts = append(parts, s[start:i])
				start = i + 2
			}
		}
	}
	return append(parts, s[start:])
}

// isRecForm reports an application of one of the record's forms of arity n.
func isRecForm(t *Term, name string, n int) bool {
	return t != nil && t.Kind == KApp && len(t.Kids) == n+1 && t.Kids[0].Kind == KName &&
		t.Kids[0].Name == name && t.Kids[1].Kind == KStr
}

// leaf is one leaf of a record set flattened: its name, its set, and its path
// of labels from the record.
type leaf struct {
	name, ty string
	path     []string
}

// recordLeaves are a record set's leaves, depth first in canonical order: the
// associativity isomorphism's order, so the flattening is a function of the
// set alone.
func recordLeaves(name, ty string, path []string) []leaf {
	labels, types := RecordFields(ty)
	var out []leaf
	for i, l := range labels {
		p := append(append([]string{}, path...), l)
		n := name + "#" + l
		if IsRecord(types[i]) {
			out = append(out, recordLeaves(n, types[i], p)...)
			continue
		}
		out = append(out, leaf{name: n, ty: types[i], path: p})
	}
	return out
}

// RecordLeafTypes are a record set's leaves' sets, depth first in canonical
// order: what leaf j of a struct's cell holds (llvm.md §6b).
func RecordLeafTypes(ty string) []string {
	var out []string
	for _, lf := range recordLeaves("", ty, nil) {
		out = append(out, lf.ty)
	}
	return out
}

// InStruct is an `_In_` struct parameter of a host declaration: its index, and
// the C type whose layout its argument is encoded by.
type InStruct struct {
	Index int
	CType string
	// LeafTypes are the struct's leaves' sets in canonical order: a leaf of a
	// callback type (`callback Q`) is a function of ours (ADR 0133). Rec is
	// its record set.
	LeafTypes []string
	Rec       string
	// Fixed is an inline array leaf's length (ADR 0136 item 3), by its index.
	Fixed map[int]int64
}

// ProjectBound is t with each name `p.l…` whose head p is a key of bound read
// as the projection (#get "l" p)…: the binder decides a.b (ADR 0128 item 3),
// for a term no Load resolved, a host declaration's `where`.
func ProjectBound(t *Term, bound map[string]*Term) *Term {
	if t == nil {
		return nil
	}
	if t.Kind == KName {
		if i := strings.Index(t.Name, "."); i > 0 {
			if _, ok := bound[t.Name[:i]]; ok && (!strings.HasPrefix(t.Name[i+1:], "'") || PlantTagIsALabel) {
				r := Name(t.Name[:i])
				for _, l := range strings.Split(t.Name[i+1:], ".") {
					r = App(Name(GetName), Str(l), r)
				}
				return r
			}
		}
		return t
	}
	if len(t.Kids) == 0 {
		return t
	}
	c := *t
	c.Kids = make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		c.Kids[i] = ProjectBound(k, bound)
	}
	return &c
}

// CallbackPrefix begins a callback type's set, `callback Q` (ADR 0133).
const CallbackPrefix = "callback "

// CallbackDecl is a named claim declared as a callback type, its parameters'
// and result's sets resolved (ADR 0053, 0133).
type CallbackDecl struct {
	Names  []string
	Params []string
	Result string
	// AtLeastOnce is the host's count's lower end, at least 1 (`calls 1`):
	// a name used in the λ is then used on every path of the call (ADR 0143,
	// 𝒰's clause k · 𝒰(e)). The default count, 0.., has lower end 0.
	AtLeastOnce bool
}

// Lifted is a λ at a callback's field, lifted to a function of ours: its
// name, the claim Q it is checked under, and the closed λ (ADR 0133).
type Lifted struct {
	Name, Claim string
	Lam         *Term
}

// AddrSuffix names the primitive whose value is a lifted function's address
// at its claim's convention (llvm.md §6c).
const AddrSuffix = "~addr"
