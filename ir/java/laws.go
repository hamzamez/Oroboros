package java

import (
	"math"
	"math/big"
	"regexp"
	"strconv"

	"oroboros/core"
	"oroboros/ir"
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
	out := map[ir.V]*big.Int{}
	if PlantJavaNoFold {
		return out
	}
	val := func(a ir.V) *big.Int {
		a = p.pl.Res(a)
		if x, ok := out[a]; ok {
			return x
		}
		if d := p.pl.Const[a]; d != nil && d.Kind == core.KInt {
			return big.NewInt(d.Int)
		}
		return nil
	}
	p.f.Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if len(s.Res) != 1 || len(s.Sub) > 0 || p.pl.Res(s.Res[0]) != s.Res[0] || p.isDbl(s.Res[0]) || p.readsDouble(s) {
				continue
			}
			args := make([]*big.Int, len(s.Args))
			ok := len(s.Args) > 0
			for j, a := range s.Args {
				args[j] = val(a)
				ok = ok && args[j] != nil
			}
			if !ok {
				continue
			}
			var x *big.Int
			op := s.Op
			switch {
			case s.Op == ir.OCall && len(args) == 2 && (s.Name == "u64+" || s.Name == "u64-" || s.Name == "u64*"):
				op = map[string]ir.Op{"u64+": ir.OAdd, "u64-": ir.OSub, "u64*": ir.OMul}[s.Name]
			case s.Op == ir.OCall && len(args) == 1 && (s.Name == "u64-of" || s.Name == "int-of-u64"):
				x = new(big.Int).Set(args[0])
			case s.Name != "" || len(args) != 2 || s.Mode == ir.MDouble || s.Mode == ir.MTrap:
				continue
			}
			if x == nil {
				switch op {
				case ir.OAdd:
					x = new(big.Int).Add(args[0], args[1])
				case ir.OSub:
					x = new(big.Int).Sub(args[0], args[1])
				case ir.OMul:
					x = new(big.Int).Mul(args[0], args[1])
				default:
					continue
				}
			}
			switch p.tyOf(s.Res[0]) {
			case "long":
				x = signed(x)
			case "int":
				if !x.IsInt64() || x.Int64() < math.MinInt32 || x.Int64() > math.MaxInt32 {
					continue
				}
			default:
				continue
			}
			out[s.Res[0]] = x
		}
	})
	return out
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
	same := func(j int) bool { return j < len(s.Args) && p.tyOf(s.Args[j]) == p.tyOf(s.Res[0]) }
	if s.Op == ir.OCall && len(s.Args) == 1 && (s.Name == "u64-of" || s.Name == "int-of-u64") && same(0) {
		return s.Args[0], true
	}
	if len(s.Args) != 2 {
		return 0, false
	}
	is := func(j int, x int64) bool {
		v := p.constOf(s.Args[j])
		return v != nil && signed(v).Cmp(big.NewInt(x)) == 0
	}
	op := s.Op
	if s.Op == ir.OCall {
		m := map[string]ir.Op{"u64+": ir.OAdd, "u64-": ir.OSub, "u64*": ir.OMul, "u64&": ir.OAnd, "u64|": ir.OOr, "u64^": ir.OXor,
			"u64<<": ir.OShl, "u64>>": ir.OShr}
		var ok bool
		if op, ok = m[s.Name]; !ok {
			return 0, false
		}
	} else if s.Name != "" || s.Mode == ir.MTrap {
		return 0, false
	}
	switch op {
	case ir.OShl, ir.OShr:
		if is(1, 0) && same(0) {
			return s.Args[0], true
		}
		return 0, false
	}
	if !same(0) || !same(1) {
		return 0, false
	}
	switch op {
	case ir.OAdd, ir.OOr, ir.OXor:
		if is(1, 0) {
			return s.Args[0], true
		}
		if is(0, 0) {
			return s.Args[1], true
		}
	case ir.OSub:
		if is(1, 0) {
			return s.Args[0], true
		}
	case ir.OMul:
		if is(1, 1) {
			return s.Args[0], true
		}
		if is(0, 1) {
			return s.Args[1], true
		}
	case ir.OAnd:
		if is(1, -1) {
			return s.Args[0], true
		}
		if is(0, -1) {
			return s.Args[1], true
		}
	}
	return 0, false
}
