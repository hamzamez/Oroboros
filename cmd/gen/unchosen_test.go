package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A SLOT NO ARM CHOSE IS NOTHING (unchosen-2026-12-24). A variant whose payload is a table has a slot for it, empty where another constructor was made; the join has the facts of the arm that chose it, and the
// prover said the empty one's beside them, a length of 3 and of 0, so the arm that made the other constructor was come to by nobody and each false claim here was accepted. The first is true.
func TestASlotNoArmChoseIsNothing(t *testing.T) {
	planted.Beside(t)
	const s = "set S = 'dot ∪ 'data(Array(0..99))\n"
	const g = "export fn run(n ∈ 0..9) (Int) { f(n) }\n"
	made := func(ensure, some, then string) string {
		return s + "fn f(n ∈ 0..9) (r ∈ Int) ensure " + ensure + " {\n    s = if n == 3 { 'data(" + some + ") } else { 'dot }\n    k = n / 4\n    case s { 'dot -> 0; 'data(t) -> " + then + " }\n}\n" + g
	}
	const option = "fn f(n ∈ 0..9, a ∈ Array(0..99)) (r ∈ Int) where len(a) >= 2 ensure n == 3 || r > 0 {\n    s = if n == 3 { 'some(a) } else { 'none }\n    case s { 'none -> 0; 'some(t) -> len(t) }\n}\n" +
		"export fn run(n ∈ 0..9) (Int) { f(n, array { 1, 2, n }) }\n"
	const looped = s + "export fn run(n ∈ 0..9) (r ∈ Int) ensure r >= 3 {\n    loop i = 0, s = 'dot {\n        i < n -> again(i + 1, if i == 5 { 'data(array { n, 2, 3 }) } else { s })\n" +
		"        else -> case s { 'dot -> 0; 'data(t) -> len(t) }\n    }\n}\n"
	// the one arm that would choose the slot is come to by nobody
	const never = s + "fn f(n ∈ 0..9) (r ∈ Int) ensure r == 7 {\n    s = if n < 0 { 'data(array { n, n }) } else { 'dot }\n    case s { 'dot -> 0; 'data(t) -> len(t) }\n}\n" + g
	const no = "does not establish its `ensure`"
	length, entry := made("r == 3", "array { n, 2, 3 }", "len(t)"), made("r > 0", "array { n + 1, 2, 3 }", "if k < len(t) { t[k] } else { 0 }")
	logicAsk(t, []logicCase{
		{"what each arm gives", made("r == 3 || r == 0", "array { n, 2, 3 }", "len(t)"), ""},
		{"the length of the one chosen, everywhere", length, no},
		{"an entry of it", entry, no},
		{"an Option's", option, no},
		{"through a loop", looped, no},
		{"of an arm nothing comes to", never, no},
	})
	if !planted.Due(t) {
		return
	}
	for what, src := range map[string]string{"length": length, "entry": entry, "option": option, "loop": looped} {
		logicPlanted(t, &ir.PlantUnchosenSaid, what, src, "")
	}
	logicPlanted(t, &ir.PlantTableOfNobody, "of an arm nothing comes to", never, "")
}
