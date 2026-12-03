package java

import (
	"math"
	"math/big"
	"regexp"
	"strconv"

	"oroboros/core"
	"oroboros/ir"
	"oroboros/ir/plan"
)

// THE JVM PRINTER'S LAWS, the Go printer's (ir/golang: readonce-2026-12-03, printerlaws-2026-12-03), each an algebra's: a closed
// value is its literal, an operation with its identity element is its other operand, a copy is a rename. C2 inlines a method by
// its bytecode's size, so each bound copy (an lstore and an lload), each spine computed again at run time and each identity
// spends that budget; the double word's theory on the JVM printed all three (reciprocal-2026-12-03's `cmp`).

// bareName is a value's name alone, v12; a digit's (v12l) is no value of its own and stays.
var bareName = regexp.MustCompile(`^\(*v([0-9]+)\)*$`)

func atoiV(s string) int { n, _ := strconv.Atoi(s); return n }

// typeNamed is the other spellings of a type a rename may cross: none, the types read off the values are compared.
func (p *printer) typeNamed(string, string) bool { return false }

// PlantCopyBound binds a copy to a variable of its own, as before (TestTheJVMPrintersLawsAreGos).
var PlantCopyBound bool

// PlantJavaNoFold leaves every closed value to its statements, as before (TestTheJVMPrintersLawsAreGos).
var PlantJavaNoFold bool

// PlantJavaNoIdentity prints an operation with its identity element as written (TestTheJVMPrintersLawsAreGos).
var PlantJavaNoIdentity bool

var (
	b64 = new(big.Int).Lsh(big.NewInt(1), 64)
	t63 = new(big.Int).Lsh(big.NewInt(1), 63)
)

// signed is c's residue mod 2⁶⁴ read signed, the value a Java long holding its 64 bits has.
func signed(c *big.Int) *big.Int {
	x := new(big.Int).Mod(c, b64)
	if x.Cmp(t63) >= 0 {
		x.Sub(x, b64)
	}
	return x
}

// longLit spells a closed value of Java type ty.
func longLit(c *big.Int, ty string) string {
	x := signed(c)
	s := x.String()
	if ty == "long" && (x.Cmp(big.NewInt(math.MinInt32)) < 0 || x.Cmp(big.NewInt(math.MaxInt32)) > 0) {
		s += "L"
	}
	if x.Sign() < 0 {
		return "(" + s + ")"
	}
	return s
}

// fold computes the closed values exactly, by what each operation means on the IR: a constant, + − · of ℤ (an exact one proven in
// its word, a wrapping one ℤ's residue), U's u64+ u64- u64*, and the rows' conversions, each the residue map mod 2⁶⁴. A value held
// in a Java long is its residue's 64 bits; one held in an int is folded only where it lies in the int. A value of the double word
// is the printer's own (double.go), and stays.
func (p *printer) fold() map[ir.V]*big.Int {
	if PlantJavaNoFold {
		return map[ir.V]*big.Int{}
	}
	// the JVM's residues: a long's 64 bits read signed, an int only where the value lies in it
	return p.pl.Fold(func(v ir.V, x *big.Int) (*big.Int, bool) {
		switch p.tyOf(v) {
		case "long":
			return signed(x), true
		case "int":
			if x.IsInt64() && x.Int64() >= math.MinInt32 && x.Int64() <= math.MaxInt32 {
				return x, true
			}
		}
		return nil, false
	}, func(s *ir.Stmt) bool { return p.isDbl(s.Res[0]) || p.readsDouble(s) })
}

// constOf is v's integer where it is a constant or a folded value.
func (p *printer) constOf(v ir.V) *big.Int {
	v = p.pl.Res(v)
	if x, ok := p.folded[v]; ok {
		return x
	}
	if d := p.pl.Const[v]; d != nil && d.Kind == core.KInt {
		return big.NewInt(d.Int)
	}
	return nil
}

// identity is the other operand where s is a monoid's operation with its identity element: x + 0, 0 + x, x − 0, x | 0, x ⊕ 0,
// x · 1, x & m with m all ones in x's Java type (−1), a shift by zero (the identity action of (ℕ, +)), the same for U's calls, and
// a row's conversion between one Java type (a long read signed or unsigned is the same 64 bits). A double word's operation is
// its own (double.go).
func (p *printer) identity(s *ir.Stmt) (ir.V, bool) {
	if len(s.Res) != 1 || PlantJavaNoIdentity || p.isDbl(s.Res[0]) || p.readsDouble(s) {
		return 0, false
	}
	same := func(a, res ir.V) bool { return p.tyOf(a) == p.tyOf(res) }
	// A ROW'S CONVERSION BETWEEN ONE JAVA TYPE is the identity: a long read signed or unsigned is the same 64 bits
	if s.Op == ir.OCall && len(s.Args) == 1 && (s.Name == "u64-of" || s.Name == "int-of-u64") && same(s.Args[0], s.Res[0]) {
		return s.Args[0], true
	}
	if s.Op != ir.OCall && s.Mode == ir.MTrap {
		return 0, false
	}
	// all ones in a Java long or int: −1
	ones := func(ir.V) *big.Int { return big.NewInt(-1) }
	constOf := func(v ir.V) *big.Int {
		if c := p.constOf(v); c != nil {
			return signed(c)
		}
		return nil
	}
	return plan.Identity(s, constOf, same, ones, true)
}
