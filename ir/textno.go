package ir

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/presburger"
)

// A TEXT IS A NUMBER TO THE PROVER. The texts are countable, so there is an injection ι of them into ℤ, and a = b is ι(a) = ι(b): an equation of texts is an equation of numbers, with all that follows from one (it is symmetric and
// transitive, a table's element is what was stored there, two reads at one place are one), and nothing follows that is not so of the texts: what holds of every number in ι(a)'s place holds of ι(a). ι is any injection, so the texts a
// program writes out may be given their numbers, each its own, and "" is 0. Nothing else is said of ι: a text has no order here and no sum. (Ackermann 1954; Nelson and Oppen 1980: equality with uninterpreted functions, in a theory with infinitely many elements.)
//
// An equation was a proposition of its own, named by its two sides: `a == b` gave nothing of `b == a`, and a text put into a table was not known to be there.

// PlantTextsNamed leaves an equation of texts a proposition named by its sides, as before (TestATextStoredIsThere).
var PlantTextsNamed bool

// PlantTextsOneNumber gives every text a program writes out one number, a ι that is no injection (TestATextStoredIsThere).
var PlantTextsOneNumber bool

// isText is whether values of a type are texts, held by their number.
func isText(ty string) bool { return ty == "string" && !PlantTextsNamed }

// asNumber is whether the prover holds a value of a type as a number that can be equal to another or not: an integer, or a text by ι. An order or a sum asks isZ.
func asNumber(ty string) bool { return isZ(ty) || isText(ty) }

// textNumber is ι of a text the program writes out.
func (x *prover) textNumber(s string) presburger.Lin {
	if s == "" {
		return presburger.Const(0)
	}
	if x.textNos == nil {
		x.textNos = map[string]int64{}
	}
	n, ok := x.textNos[s]
	if !ok {
		n = int64(len(x.textNos)) + 1
		if PlantTextsOneNumber {
			n = 0
		}
		x.textNos[s] = n
	}
	return presburger.Const(n)
}

// textVar is whether a variable of a formula is a text's number.
func (x *prover) textVar(v string) bool {
	var id int
	_, err := fmt.Sscanf(v, "v%d", &id)
	return err == nil && fmt.Sprintf("v%d", id) == v && id < len(x.f.Types) && isText(x.f.Types[id])
}

// writtenAs is a text whose number is n, as a program writes it: the one written out that has it, or else one that is not, another for each n (ι is any injection).
func (x *prover) writtenAs(n *big.Int) string {
	if n.Sign() == 0 {
		return `""`
	}
	for s, k := range x.textNos {
		if n.IsInt64() && n.Int64() == k {
			return strconv.Quote(s)
		}
	}
	if x.madeUp == nil {
		x.madeUp = map[string]string{}
	}
	s, ok := x.madeUp[n.String()]
	for i := 0; !ok; i++ {
		s = string(rune('a'+i%26)) + strings.Repeat("a", i/26)
		_, used := x.textNos[s]
		for _, m := range x.madeUp {
			used = used || m == s
		}
		ok = !used
	}
	x.madeUp[n.String()] = s
	return strconv.Quote(s)
}

// writtenText is ι of a claim's term that is a text written out.
func (x *prover) writtenText(e *Expr) (presburger.Lin, bool) {
	if PlantTextsNamed || e.K != ESym || len(e.Args) != 0 || !strings.HasPrefix(e.X, "\"") {
		return presburger.Lin{}, false
	}
	s, err := strconv.Unquote(e.X)
	if err != nil {
		return presburger.Lin{}, false
	}
	return x.textNumber(s), true
}

// textConst is ι of a value that is a text written out.
func (x *prover) textConst(s *Stmt) (presburger.Lin, bool) {
	if PlantTextsNamed || s.Lit == nil || s.Lit.Kind != core.KStr {
		return presburger.Lin{}, false
	}
	return x.textNumber(s.Lit.Str), true
}
