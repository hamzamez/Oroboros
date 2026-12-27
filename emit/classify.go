package emit

import (
	"sort"
	"strings"
)

// ArithOp and CmpOp expose this package's operator classification: every
// spelling four targets use for add, sub, mul, neg, div, rem and the six
// comparisons. They exist for experiments/irproto (docs/ir-research.md, P3), so
// a prototype analysis counts and narrows exactly as the interval pass does and
// its numbers compare. A copy of the table could disagree; a wrapper cannot.

// ArithOp is the arithmetic `name` performs with n operands, or "".
func ArithOp(name string, n int) string { return arithOp(name, n) }

// CmpOp is the comparison `name` is: "eq", "ne", "lt", "le", "gt", "ge", or "".
func CmpOp(name string) string {
	for _, k := range []string{"eq", "ne", "lt", "le", "gt", "ge"} {
		if isOp(name, k) {
			return k
		}
	}
	return ""
}

// IsLengthName reports whether a primitive named `name` is a length: the
// language's `len`, a primitive of kind "len", or a target's spelling of one
// (`go.len`), exactly as isLength decides it.
func (tg *Target) IsLengthName(name string) bool {
	if name == "len" {
		return true
	}
	if p, ok := tg.Prims.Get(name); ok && p.Kind == "len" {
		return true
	}
	return isOp(name, "alen") || isOp(name, "slen")
}

// HostType is the host's spelling of a language type on this target: `int64`,
// `[]int16`, `map[int64]string`. It is the one table every printer reads, and it
// is exported for the same prototype.
func (tg *Target) HostType(name string) string { return tg.ty(name) }

// IsCheckedName reports whether a primitive is a checked arithmetic form
// (`add-exact`, `Math.addExact`): the operation, in mode `trap`
// (docs/spec/ir.md §4.4). It is interval.go's uncheckedName, so the IR and the
// analysis agree on what -checked produced.
func IsCheckedName(name string) bool {
	_, ok := uncheckedName(name)
	return ok
}

// Agrees reports whether a value of type got may flow where want is required:
// the type checker's own relation (docs/spec/types.md), which the IR's verifier
// applies to every flow edge (docs/spec/ir.md W5) rather than defining its own.
func (tg *Target) Agrees(got, want string) bool {
	c := &checker{tgt: tg, types: map[string]string{}}
	return c.agree("", got, want) == nil
}

// ExportName is the Go backend's spelling of an exported function's name
// (`native-dot` → `NativeDot`), which the gauntlet's callers are written
// against. The IR's Go printer spells names with it so the two agree.
func ExportName(s string) string { return export(s) }

// CallOf is the text of a call of a function of the program, of n arguments.
func (tg *Target) CallOf(name string, n int) string {
	spelled := export(name)
	switch b, _ := tg.ResolveBackend(); b { // as the printer spells the function
	case "js":
		spelled = jsMangle(name)
	case "java":
		spelled = javaMangle(name)
	}
	return spelled + "(" + strings.TrimSuffix(strings.Repeat("%s, ", n), ", ") + ")"
}

// JSMangle is the JavaScript backend's spelling of a name, which the IR's
// JavaScript printer uses so callers see the same exports.
func JSMangle(s string) string { return jsMangle(s) }

// MultiPrimDests reports whether a several-result template assigns into
// destinations (a host that signals failure out of band) rather than being the
// tuple itself; FillDests writes those destinations in.
func MultiPrimDests(form string, n int) bool       { return multiPrimDests(form, n) }
func FillDests(form string, dests []string) string { return fillDests(form, dests) }

// JavaMangle and JavaRecordName are the Java backend's spellings of a name
// and of a several-results record, which the IR's Java printer uses so callers
// see the same class.
func JavaMangle(s string) string         { return javaMangle(s) }
func JavaRecordName(tys []string) string { return javaRecordName(tys) }

// Boxed spells a type as an object where the target says one is needed (a
// JVM generic cannot take a primitive), and as itself elsewhere.
func (tg *Target) BoxedType(name string) string { return tg.boxed(name) }

// FindAlloc is the target's allocator, which `build` asks for bytes.
func (tg *Target) FindAlloc() (Prim, bool) { return tg.findAlloc() }

// ReprBytes is how many bytes the declared representation holding [lo, hi]
// occupies, or 0 if the target declares none.
func (tg *Target) ReprBytes(lo, hi int64) int { return tg.reprBytes(lo, hi) }

// SpelledChecked is the checked form of the language's arithmetic operation op
// ("add", "sub", "mul", "div", "neg") on a target that finds its realizations
// by spelling: the `checked` of the declaration a printer spells op by, where
// every such declaration names the same one, and "" otherwise. A checked form
// that is a term (a definition, not a template) is inlined as a stated one is
// (ADR 0089, templates-research §3).
func (tg *Target) SpelledChecked(op string) string {
	names := make([]string, 0, tg.Prims.Len())
	for n := range tg.Prims.All() {
		names = append(names, n)
	}
	sort.Strings(names)
	found := ""
	for _, n := range names {
		q := tg.Prims.At(n)
		if q.Kind != "expr" || IsCheckedName(n) || q.Checked == "" || ArithOp(n, len(q.Args)) != op {
			continue
		}
		if found != "" && found != q.Checked {
			return ""
		}
		found = q.Checked
	}
	return found
}
