package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A LOOP OF A KNOWN FEW ROUNDS IS WORKED OUT: what T applications of its body reach bounds a double it changes, whatever the change is (raylib's wall 27, a place doubled and a strength halved). The bounds here are the largest values themselves, and one less is refused.
func TestALoopOfFewRoundsIsWorkedOut(t *testing.T) {
	planted.Beside(t)
	const doubled = `set Dot = set { x ∈ F64 : 0 <= x && x <= 800 }
export fn f(x ∈ Dot) (r ∈ F64) ensure r <= MOST { loop i = 0, p = x { i >= 6 -> p; else -> again(i + 1, round(F64, p * 2)) } }`
	const cloud = `set Dot = set { x ∈ F64 : 0 <= x && x <= 800 }
export fn f(x ∈ Dot) (r ∈ F64) ensure 0 <= r && r <= MOST { loop i = 0, p = x, a = 1.0, s = 0.0 { i >= 5 -> s; else -> again(i + 1, round(F64, p * 2), round(F64, a * 0.5), round(F64, s + round(F64, p * a))) } }`
	const arms = `set Dot = set { x ∈ F64 : 1 <= x && x <= 2 }
export fn f(x ∈ Dot, n ∈ 0..100) (r ∈ F64) ensure r <= MOST { loop i = 0, p = x { i >= 4 -> p; i == n -> again(i + 1, round(F64, p * 3)); else -> again(i + 1, round(F64, p * 2)) } }`
	const inner = `set Dot = set { x ∈ F64 : 0 <= x && x <= 1 }
export fn f(x ∈ Dot) (r ∈ F64) ensure r <= MOST { loop i = 0, p = x { i >= 3 -> p; else -> again(i + 1, loop j = 0, q = p { j >= 2 -> q; else -> again(j + 1, round(F64, q * 2)) }) } }`
	const many = `set Dot = set { x ∈ F64 : 0 <= x && x <= 800 }
export fn f(x ∈ Dot) (r ∈ F64) { loop i = 0, p = x { i >= 2000 -> p; else -> again(i + 1, round(F64, p * 2)) } }`
	const of32 = `set F32 = float(2, 24, -126, 127)
set Dot = set { x ∈ F32 : 0 <= x && x <= 800 }
export fn f(x ∈ Dot) (r ∈ F32) ensure r <= MOST { loop i = 0, p = x { i >= 6 -> p; else -> again(i + 1, round(F32, p * 2)) } }`
	of := func(src, most string) string { return strings.Replace(src, "MOST", most, 1) }
	const no = "does not establish"
	logicAsk(t, []logicCase{
		{"doubled six times", of(doubled, "51200"), ""}, // 800·2⁶
		{"and less than it reaches", of(doubled, "51199"), no},
		{"a cloud's sum", of(cloud, "80000"), ""},
		{"the most of two steps", of(arms, "162"), ""}, // 2·3⁴: which round takes which arm is not known of the interval
		{"and less", of(arms, "161"), no},
		{"a loop in a loop", of(inner, "64"), ""}, // 2^(2·3)
		{"and less", of(inner, "63"), no},
		{"in 32 bits", of(of32, "51200"), ""},
		{"and less", of(of32, "51199"), no},
		{"and of 32 bits", strings.Replace(of(of32, "51200"), "i >= 6", "i >= 2000", 1), "may overflow"},
		{"past every double", many, "may overflow F64"}, // 800·2²⁰⁰⁰
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &ir.PlantRoundTooFew, "a round too few is worked out", of(doubled, "25600"), "")
	logicPlanted(t, &ir.PlantRoundsOfDoublesAlone, "none is in 32 bits", of(of32, "51200"), "overflow")
	logicPlanted(t, &ir.PlantRoundsNotWorked, "none is", of(doubled, "51200"), "overflow")
}
