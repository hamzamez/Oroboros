package emit

import (
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// THE LIMB LIBRARY AS A THEORY (ADR 0035).
//
// Each definition f of targets/theory/limb.oro is a lemma about V_n = [0, Bⁿ), B = 2²⁴,
// presented by ι(o) = Σ oᵢ·Bⁱ: under its precondition P, ι(f(ā)) is the
// operation on ι(ā) when the result lies in the program's one set, and f traps
// otherwise (guard). Its typing, its linearity and its refinement obligations
// (every index, every divisor) are properties of the definition under P, not
// of a call: so they are checked ONCE per specialisation (n, lim), here, and a
// use is an INSTANCE whose obligation is P at its arguments.
//
// The only precondition is k ≠ 0, for `div-small` and `rem-small`; at a use it
// is the program's own division obligation, which the refinement layer has
// discharged on the residual before the rung is chosen. Everything else about
// a use (that its word arithmetic stays in the word) is decided at the site by
// the IR, with the site's facts, like any code.

// limbSigs is each definition's type once n and lim are applied: its
// parameters, its result, and whether its second parameter is a divisor.
var limbSigs = map[string]struct {
	params  []string
	result  string
	divisor bool
}{
	"of":        {[]string{"int"}, "array int", false},
	"add":       {[]string{"array int", "array int"}, "array int", false},
	"sub":       {[]string{"array int", "array int"}, "array int", false},
	"mul":       {[]string{"array int", "array int"}, "array int", false},
	"mul-small": {[]string{"array int", "int"}, "array int", false},
	"div-small": {[]string{"array int", "int"}, "array int", true},
	"rem-small": {[]string{"array int", "int"}, "int", true},
	"lt":        {[]string{"array int", "array int"}, "bool", false},
	"le":        {[]string{"array int", "array int"}, "bool", false},
	"gt":        {[]string{"array int", "array int"}, "bool", false},
	"ge":        {[]string{"array int", "array int"}, "bool", false},
	"eq":        {[]string{"array int", "array int"}, "bool", false},
	"to-host":   {[]string{"array int"}, core.BigType, false},
	"render":    {[]string{"array int"}, "string", false},
	// Z(V_n), the group completion (ADR 0098): the same shapes, signed
	"sof":        {[]string{"int"}, "array int", false},
	"sadd":       {[]string{"array int", "array int"}, "array int", false},
	"ssub":       {[]string{"array int", "array int"}, "array int", false},
	"smul":       {[]string{"array int", "array int"}, "array int", false},
	"smul-small": {[]string{"array int", "int"}, "array int", false},
	"sdiv-small": {[]string{"array int", "int"}, "array int", true},
	"srem-small": {[]string{"array int", "int"}, "int", true},
	"slt":        {[]string{"array int", "array int"}, "bool", false},
	"sle":        {[]string{"array int", "array int"}, "bool", false},
	"sgt":        {[]string{"array int", "array int"}, "bool", false},
	"sge":        {[]string{"array int", "array int"}, "bool", false},
	"seq":        {[]string{"array int", "array int"}, "bool", false},
	"srender":    {[]string{"array int"}, "string", false},
}

// natSigs is K(ℕ*)'s definitions' types (ADR 0099): limbSigs' shapes, signed
// by construction, with no width.
var natSigs = map[string]struct {
	params  []string
	result  string
	divisor bool
}{
	"of":   limbSigs["of"],
	"copy": {[]string{"array int"}, "array int", false},
	"add":  limbSigs["add"],
	"sub":  limbSigs["sub"],
	"mul":  limbSigs["mul"],
	// the square, μ(a, a) by polarization (karatsuba-research.md §12)
	"sqr":       {[]string{"array int"}, "array int", false},
	"mul-small": limbSigs["mul-small"],
	// the ring's multiply-accumulate by a word, s + a·k (muladd-2026-12-17)
	"muladd-small": {[]string{"array int", "array int", "int"}, "array int", false},
	"div-small":    limbSigs["div-small"],
	"rem-small":    limbSigs["rem-small"],
	"lt":           limbSigs["lt"],
	"le":           limbSigs["le"],
	"gt":           limbSigs["gt"],
	"ge":           limbSigs["ge"],
	"eq":           limbSigs["eq"],
	"render":       limbSigs["render"],
	// Algorithm D, by a numeral: the divisor's zero is the program's own
	// division obligation, discharged before the rung is chosen
	"div": {[]string{"array int", "array int"}, "array int", false},
	"rem": {[]string{"array int", "array int"}, "array int", false},
	// the one set, a bounded program's on K(ℕ*) (ADR 0029): the bound's bits
	"fit":        {[]string{"array int", "int"}, "array int", false},
	"fit-signed": {[]string{"array int", "int"}, "array int", false},
	// ADR 0082's operations, 2-adic on the sign and magnitude (targets/llvm/nat.oro's
	// bits): a shift's count a word, `mod`'s divisor the program's obligation
	"band": {[]string{"array int", "array int"}, "array int", false},
	"bor":  {[]string{"array int", "array int"}, "array int", false},
	"bxor": {[]string{"array int", "array int"}, "array int", false},
	"bnot": {[]string{"array int"}, "array int", false},
	"bshl": {[]string{"array int", "int 0 9223372036854775807"}, "array int", false},
	"bshr": {[]string{"array int", "int 0 9223372036854775807"}, "array int", false},
	"bmod": {[]string{"array int", "array int"}, "array int", false},
	// r : ℤ ⇀ S onto the signed word, the partial inverse of `of`, called only
	// where the value is proven in S (ADR 0079 item 4)
	"word":     {[]string{"array int"}, "int", false},
	"unsigned": {[]string{"array int"}, "u64", false},
}

// NatSteps is every step of K(ℕ*) a program may take, by its name.
func NatSteps() []string {
	var out []string
	for n := range natSigs {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// LimbShape reports how the limb rung takes a host-shaped bignum operation:
// the library definition, and whether its second operand is a machine word
// (the widened word of `big* x (big-of k)`, `big/ x (big-of k)`, or
// `big%-small`'s k). "" means the library has no form for it.
func LimbShape(name string, wordOperand bool) string {
	switch name {
	case "big*":
		if wordOperand {
			return "mul-small"
		}
		return "mul"
	case "big/":
		if wordOperand {
			return "div-small"
		}
		return ""
	case "big%-small":
		return "rem-small"
	case "big%":
		return ""
	case "decimal":
		return "to-host"
	}
	if f, ok := limbOf[name]; ok {
		return strings.TrimPrefix(f, limbPrefix)
	}
	return ""
}

// LimbWidth is the rung's width and top-limb ceiling for a program enforcing
// [0, 2^bits) (ADR 0029): n = ⌈bits/24⌉ limbs, and the top one under
// 2^(bits − 24(n−1)).
func LimbWidth(bits int) (n int, lim int64) {
	n = (bits + limbBits - 1) / limbBits
	return n, limbLimit(bits, n)
}
