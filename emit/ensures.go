package emit

import (
	"math/big"

	"github.com/hamzamez/Oroboros/core"
)

// closedInt is the one integer a CLOSED integer term denotes: a literal, or
// `+`, `−`, `·` and negation of closed terms, evaluated exactly. It is how the
// reader writes a literal past int64 (as arithmetic over int64 literals), so a
// bound like 2^200 is a constant too.
func closedInt(x *core.Term) (*big.Int, bool) {
	switch {
	case x.Kind == core.KInt:
		return big.NewInt(x.Int), true
	case x.Kind != core.KApp || x.Op().Kind != core.KName:
		return nil, false
	}
	var vs []*big.Int
	for _, a := range x.Args() {
		v, ok := closedInt(a)
		if !ok {
			return nil, false
		}
		vs = append(vs, v)
	}
	switch op := arithOp(x.Op().Name, len(vs)); {
	case op == "add" && len(vs) == 2:
		return new(big.Int).Add(vs[0], vs[1]), true
	case op == "sub" && len(vs) == 2:
		return new(big.Int).Sub(vs[0], vs[1]), true
	case op == "mul" && len(vs) == 2:
		return new(big.Int).Mul(vs[0], vs[1]), true
	case op == "neg" && len(vs) == 1:
		return new(big.Int).Neg(vs[0]), true
	}
	return nil, false
}
