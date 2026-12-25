package gen

import (
	"fmt"
	"math"
	"math/big"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// THE ROWS OF A DOUBLE AT THEIR CORNERS, as the integers' (corners_test.go): an operation of N rounded onto F64 is the exact rational rounded to the nearest, ties to even, whatever the host computes it by; and what is given back is a
// number's one double, so its zero is +0 whichever zero went in or came out (numbers.md §6.3). The corners are the zeros, each side of 1 and of 2⁵³, a tie, a number no base two holds, the least normal and subnormal numbers, and
// the ends of the set.

type doubleRow struct {
	term string
	set  string // of its operands
	n    int    // how many
	ans  string
	val  func(x, y, z *big.Rat) *big.Rat // the exact answer
}

func truth(b bool) *big.Rat {
	if b {
		return big.NewRat(1, 1)
	}
	return new(big.Rat)
}

var doubleSets = map[string]float64{"Wide": 0x1p1000, "Half": 0x1p500, "Unit": 1}

func doubleRows() []doubleRow {
	op := func(f func(z, x, y *big.Rat) *big.Rat) func(x, y, z *big.Rat) *big.Rat {
		return func(x, y, _ *big.Rat) *big.Rat { return f(new(big.Rat), x, y) }
	}
	rows := []doubleRow{
		{"round(F64) { x + y }", "Wide", 2, "F64", op((*big.Rat).Add)}, {"round(F64) { x - y }", "Wide", 2, "F64", op((*big.Rat).Sub)}, {"round(F64) { x * y }", "Half", 2, "F64", op((*big.Rat).Mul)},
		{"round(F64) { x * y }", "Unit", 2, "F64", op((*big.Rat).Mul)}, {"round(F64) { x * y + z }", "Half", 3, "F64", func(x, y, z *big.Rat) *big.Rat { // the block rounds each operation
			p, _ := new(big.Rat).Mul(x, y).Float64()
			return new(big.Rat).Add(new(big.Rat).SetFloat64(p), z)
		}}, {"round(F64) { x * x }", "Half", 1, "F64", func(x, _, _ *big.Rat) *big.Rat { return new(big.Rat).Mul(x, x) }},
		{"round(F64) { 0 - x }", "Wide", 1, "F64", func(x, _, _ *big.Rat) *big.Rat { return new(big.Rat).Neg(x) }}, {"x", "Wide", 1, "F64", func(x, _, _ *big.Rat) *big.Rat { return x }},
		{"round(F64) { x * 0 }", "Wide", 1, "F64", func(x, _, _ *big.Rat) *big.Rat { return new(big.Rat) }},
		{"if x < y { x } else { y }", "Wide", 2, "F64", func(x, y, _ *big.Rat) *big.Rat {
			if x.Cmp(y) < 0 {
				return x
			}
			return y
		}},
	}
	for c, holds := range map[string]func(int) bool{"<": func(c int) bool { return c < 0 }, "<=": func(c int) bool { return c <= 0 }, "==": func(c int) bool { return c == 0 }, "!=": func(c int) bool { return c != 0 }, ">=": func(c int) bool { return c >= 0 }, ">": func(c int) bool { return c > 0 }} {
		rows = append(rows, doubleRow{"if x " + c + " y { 1 } else { 0 }", "Wide", 2, "Int", func(x, y, _ *big.Rat) *big.Rat { return truth(holds(x.Cmp(y))) }})
	}
	return rows
}

// doubleCorners are a set's.
func doubleCorners(end float64, few bool) []float64 {
	all := []float64{0, math.Copysign(0, -1), 1, -1, 0.1, end, -end, 0x1p-1074, -0x1p-1074}
	if !few {
		all = append(all, 0x1p-1022, 0x1p-1022-0x1p-1074, 1+0x1p-52, 1-0x1p-53, 0x1p53, 0x1p53-1, 0x1p53+2, -0x1p53, math.Nextafter(end, 0), 0.3, 0x1p-537, 3*0x1p-538)
	}
	var out []float64
	for _, x := range all {
		if math.Abs(x) <= end {
			out = append(out, x)
		}
	}
	return out
}

// askDoubles gives the rows whose answers on a host are wrong, one line each.
func askDoubles(t *testing.T, h cornerHost) (wrong []string, asked int) {
	t.Helper()
	dir := t.TempDir()
	rows := doubleRows()
	src := "set Wide = set { x ∈ F64 : -2^1000 <= x && x <= 2^1000 }\nset Half = set { x ∈ F64 : -2^500 <= x && x <= 2^500 }\nset Unit = set { x ∈ F64 : -1 <= x && x <= 1 }\n"
	for i, r := range rows {
		var ps []string
		for _, v := range "xyz"[:r.n] {
			ps = append(ps, string(v)+" ∈ "+r.set)
		}
		src += fmt.Sprintf("export fn r%03d(%s) (%s) { %s }\n", i, strings.Join(ps, ", "), r.ans, r.term)
	}
	put(t, dir, "p.oro", src)
	out := map[string]string{"go": "rows.go", "java": "rows.java", "browser": "rows.mjs", "windows": "rows.ll"}[h.target]
	o := Options{Targets: "../../targets", Path: "../../lib", Src: filepath.Join(dir, "p.oro"), Target: h.target, Out: filepath.Join(dir, out), Name: "c", Package: "main", PackageSaid: h.target == "go"}
	if err := compile(o, func() {}); err != nil {
		t.Fatalf("%s: %.2000v", h.target, err)
	}
	// each language's loop over the operands' bits, and its words for a double of them
	hex := func(xs []float64, each string) string {
		s := make([]string, len(xs))
		for i, x := range xs {
			s[i] = fmt.Sprintf(each, math.Float64bits(x))
		}
		return strings.Join(s, ", ")
	}
	var b strings.Builder
	for i, r := range rows {
		few := doubleCorners(doubleSets[r.set], r.n == 3)
		var vs []string
		for _, v := range "xyz"[:r.n] {
			vs = append(vs, string(v))
		}
		args := strings.Join(vs, ", ")
		loop, call, in, end := "", "", "", ""
		switch h.target {
		case "go":
			in, end = fmt.Sprintf("{ a := bits(%s)\n", hex(few, "%#x")), "fmt.Println() }\n"
			loop, call = "for _, %s := range a { ", fmt.Sprintf("say(float64(CR%03d(%s)))", i, args)
		case "java":
			in, end = fmt.Sprintf("{ double[] a = bits(%s);\n", hex(few, "%#xL")), "System.out.println(); }\n"
			loop, call = "for (double %s : a) { ", fmt.Sprintf("say(rows.cR%03d(%s));", i, args)
		case "browser":
			in, end = fmt.Sprintf("{ const a = bits(%s);\n", hex(few, "%#xn")), "w.push('\\n'); }\n"
			loop, call = "for (const %s of a) { ", fmt.Sprintf("say(r.cR%03d(%s));", i, args)
		case "windows":
			in, end = fmt.Sprintf("{ static const u64 a[] = {%s};\n", hex(few, "%#xULL")), "put('\\n'); }\n"
			ty := map[string]string{"F64": "double", "Int": "long long"}[r.ans]
			in = fmt.Sprintf("{ %s c_r%03d(%s);\n", ty, i, strings.TrimSuffix(strings.Repeat("double, ", r.n), ", ")) + in[2:]
			loop, call = "for (int %[1]s_ = 0; %[1]s_ < sizeof a / 8; %[1]s_++) { double %[1]s = of(a[%[1]s_]); ", fmt.Sprintf("say(c_r%03d(%s));", i, args)
		}
		b.WriteString(in)
		for _, v := range vs {
			fmt.Fprintf(&b, loop, v)
		}
		b.WriteString(call + strings.Repeat(" }", r.n) + "\n" + end)
	}
	var got string
	switch h.target {
	case "go":
		put(t, dir, "main.go", "package main\nimport (\"fmt\"; \"math\")\nfunc bits(xs ...uint64) (out []float64) { for _, x := range xs { out = append(out, math.Float64frombits(x)) }; return }\nfunc say(x float64) { fmt.Printf(\" %x\", math.Float64bits(x)) }\nfunc main() {\n"+b.String()+"}\n")
		got = tool(t, dir, "go", "run", "main.go", "rows.go")
	case "java":
		put(t, dir, "Main.java", "public class Main {\nstatic double[] bits(long... xs) { double[] out = new double[xs.length]; for (int i = 0; i < xs.length; i++) out[i] = Double.longBitsToDouble(xs[i]); return out; }\nstatic void say(double x) { System.out.print(\" \" + Long.toHexString(Double.doubleToRawLongBits(x))); }\npublic static void main(String[] args) {\n"+b.String()+"}\n}\n")
		tool(t, dir, "javac", "-nowarn", "Main.java", "rows.java")
		got = tool(t, dir, "java", "Main")
	case "browser":
		put(t, dir, "main.mjs", "import * as r from './rows.mjs';\nconst w = [], d = new DataView(new ArrayBuffer(8));\nconst bits = (...xs) => xs.map(x => { d.setBigUint64(0, x); return d.getFloat64(0); });\nconst say = x => { d.setFloat64(0, x); w.push(' ' + d.getBigUint64(0).toString(16)); };\n"+b.String()+"process.stdout.write(w.join(''));\n")
		got = tool(t, dir, "node", "main.mjs")
	case "windows":
		got = driveWindows(t, dir, []string{"rows.ll"}, map[string]bool{}, "static double of(u64 b) { double d; __builtin_memcpy(&d, &b, 8); return d; }\nstatic void say(double d) { u64 b; __builtin_memcpy(&b, &d, 8); put(' '); hex(b, 0); }\n", b.String())
	}
	lines := strings.Split(strings.ReplaceAll(got, "\r", ""), "\n")
	for i, r := range rows {
		g, at := strings.Fields(lines[i]), 0
		xs := doubleCorners(doubleSets[r.set], r.n == 3)
		one := []float64{0}
		ys, zs := one, one
		if r.n > 1 {
			ys = xs
		}
		if r.n > 2 {
			zs = xs
		}
		if len(g) != len(xs)*len(ys)*len(zs) {
			t.Fatalf("%s: %s: %d answers of %d", h.target, r.term, len(g), len(xs)*len(ys)*len(zs))
		}
		said := false
		for _, x := range xs {
			for _, y := range ys {
				for _, z := range zs {
					b, err := strconv.ParseUint(g[at], 16, 64)
					at, asked = at+1, asked+1
					rat := func(x float64) *big.Rat { return new(big.Rat).SetFloat64(x) }
					want, _ := r.val(rat(x), rat(y), rat(z)).Float64() // the nearest, ties to even
					if want == 0 {
						want = 0 // a rational that rounds to zero from below is −0, and what is given is +0
					}
					if err != nil || b != math.Float64bits(want) && !said {
						said = true
						wrong = append(wrong, fmt.Sprintf("%s: %s of %s at x = %v, y = %v, z = %v is %v, and is said to be %v (%s)", h.target, r.term, r.set, x, y, z, want, math.Float64frombits(b), g[at-1]))
					}
				}
			}
		}
	}
	return wrong, asked
}

func TestEachRowOfDoublesHoldsAtItsCorners(t *testing.T) {
	planted.Beside(t)
	for _, h := range cornerHosts {
		if !h.there(t) {
			continue
		}
		t.Run(h.target, func(t *testing.T) {
			wrong, asked := askDoubles(t, h)
			for _, w := range wrong {
				t.Error(w)
			}
			t.Logf("%d rows, %d answers", len(doubleRows()), asked)
		})
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantHostGivenTwoZeros = true
	defer func() { ir.PlantHostGivenTwoZeros = false }()
	if wrong, _ := askDoubles(t, cornerHosts[0]); len(wrong) == 0 {
		t.Error("with its fault planted a zero is given back as it is held and no row says so, so the test cannot fail")
	} else {
		t.Log("planted, ", wrong[0])
	}
}
