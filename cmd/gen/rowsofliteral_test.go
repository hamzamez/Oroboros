package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A LITERAL TABLE'S ROWS ARE THE ONES WRITTEN (ir/prove.go, ofChoice and lengthAt; secondoperand-2026-12-23): t(i) is a choice among them, a read of it a choice of
// their reads, and its length of their lengths. Each true claim stands beside one too much.
func TestALiteralsRowsAreTheOnesWritten(t *testing.T) {
	planted.Beside(t)
	two := func(body string) string {
		return "export fn f(k ∈ Array(0..255), l ∈ Array(0..255), i ∈ 0..1) (0..255) where len(k) == 32 && len(l) == 40 { t = array { k, l }; " + body + " }\n"
	}
	bytes := func(set string) string {
		return "fn need(t ∈ Array(Array(0..255))) (Int) { len(t) }\nexport fn f(k ∈ Array(0..255), l ∈ Array(" + set + ")) (Int) { need(array { k, l }) }\n"
	}
	all := func(rows string) string {
		return "fn all(t ∈ Array(Array(0..255))) (Int) where ∀ i ∈ 0..len(t)-1 : len(t[i]) == 32 { len(t) }\n" +
			"export fn f(k ∈ Array(0..255), l ∈ Array(0..255)) (Int) where len(k) == 32 && len(l) <= 32 { all(array { " + rows + " }) }\n"
	}
	either := func(claim string) string {
		return "fn need(t ∈ Array(Array(0..255)), i ∈ 0..5) (Int) where " + claim + " { i }\n" +
			"export fn f(k ∈ Array(0..255), l ∈ Array(0..255), i ∈ 0..5) (Int) where len(k) == 32 && len(l) == 40 { need(array { k, l }, i) }\n"
	}
	logicAsk(t, []logicCase{
		{"one table twice", "export fn f(k ∈ Array(0..255), i ∈ 0..1) (0..255) where len(k) == 32 { t = array { k, k }; t[i][31] }\n", ""},
		{"one table twice, past it", "export fn f(k ∈ Array(0..255), i ∈ 0..1) (0..255) where len(k) == 32 { t = array { k, k }; t[i][32] }\n", "a table[32] is an indexing"},
		{"the shorter's length", two("t[i][31]"), ""},
		{"past the shorter", two("t[i][32]"), "a table[32] is an indexing"},
		{"the longer's, where it is that one", two("if i == 1 { t[i][39] } else { 0 }"), ""},
		{"the longer's, where it is the other", two("if i == 0 { t[i][39] } else { 0 }"), "a table[39] is an indexing"},
		{"two tables of bytes", bytes("0..255"), ""},
		{"one of them not of bytes", bytes("0..256"), "need's parameter t is in Array(Array(0..255))"},
		{"a claim of every row", all("k, k"), ""},
		{"a claim of every row, false of one", all("k, l"), "all requires"},
		{"a row where there is one", either("i >= len(t) || len(t[i]) >= 32"), ""},
		{"a row past the last says nothing", either("len(t[i]) == 7 || i <= 1"), "need requires"},
	})
	logicPlanted(t, &ir.PlantEntrysLengthANumber, "with a row's length a number or nothing", two("t[i][31]"), "a table[31] is an indexing")
	logicPlanted(t, &ir.PlantChoiceOfTablesUnread, "with a choice of tables read as nothing", bytes("0..255"), "need's parameter t is in Array(Array(0..255))")
}

// WHAT A SECOND OPERAND SAID IS KNOWN where its condition held (ir/prove.go, stated): `a && b` is an `if`, and what b's call answers is said in its arm.
func TestWhatASecondOperandSaidIsKnown(t *testing.T) {
	planted.Beside(t)
	quo := func(guard string) string {
		return "use go/fmt\nuse go/math/big\nuse go/math/big/Rat\n" +
			"fn f(a, t) { if " + guard + " { fmt.Println(Rat.String(Rat.Quo(Rat.Inv(a), t))); () } else { () } }\n" +
			"export fn main() { f(Rat.SetInt64(3), Rat.SetInt64(5)) }\n"
	}
	logicAsk(t, []logicCase{
		{"both", quo("Rat.Sign(a) != 0 && Rat.Sign(t) != 0"), ""},
		{"neither is nothing", quo("!(Rat.Sign(a) == 0 || Rat.Sign(t) == 0)"), ""},
		{"one or the other", quo("Rat.Sign(a) != 0 || Rat.Sign(t) != 0"), "Inv requires"},
		{"the second is nothing", quo("Rat.Sign(a) != 0 && Rat.Sign(t) == 0"), "Quo's `where` is false at a call"},
		{"the second is asked only where the first is nothing", quo("Rat.Sign(a) != 0 && (Rat.Sign(a) != 0 || Rat.Sign(t) != 0)"), "Quo requires"},
	})
	// AND A TRUTH VALUE'S CALL, whose answer is no variable (boolpromise-2026-12-23)
	take := func(guard string) string {
		return "use go/fmt\nuse go/reflect\nuse go/reflect/Value\n" +
			"export fn main() { case reflect.ValueOf(7) { 'some(v) -> if " + guard + " { fmt.Println(Value.Interface(v)); () } else { () }; 'none -> () } }\n"
	}
	logicAsk(t, []logicCase{
		{"a truth value's promise, last", take("Value.Kind(v) == 2 && Value.CanInterface(v)"), ""},
		{"and first", take("Value.CanInterface(v) && Value.Kind(v) == 2"), ""},
		{"one or the other", take("Value.Kind(v) == 2 || Value.CanInterface(v)"), "Interface requires"},
		{"and not it", take("Value.Kind(v) == 2 && !Value.CanInterface(v)"), "Interface requires"},
	})
	logicPlanted(t, &ir.PlantTruthPromiseUnseen, "with a truth value's promise unseen", take("Value.Kind(v) == 2 && Value.CanInterface(v)"), "Interface requires")
	logicPlanted(t, &ir.PlantArmsClaimsForgotten, "with what the second's call says forgotten", quo("Rat.Sign(a) != 0 && Rat.Sign(t) != 0"), "Quo requires")
}
