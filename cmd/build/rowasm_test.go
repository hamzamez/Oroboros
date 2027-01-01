package build

import (
	"math/big"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/ir/llvm"
	"github.com/hamzamez/oroboros/planted"
)

// ALGORITHM M'S ROW IS TWO CARRY CHAINS (rowasm-research §4, ADR 0249): the kernel and the loop it stands for compute one function.
// Products of i and j digits, i and j from 1 to 18, so each remainder of the eight digits a turn is met, of digits all ones, whose
// every column carries on both chains, alternating, sparse and mixed; each product's residues modulo 2^61 − 1, which no one wrong
// digit keeps, against math/big's. With each, the
// rows of the other three addends: the quotient and remainder of xy + 5 by y (o −= q·b), x ± y·k and their difference (s + a·k, s's digits
// or their complements), y·k alone. Built for a machine with BMI2 and ADX, for one without, and asking the machine.
const rowProducts = "use io\n\n" +
	"fn digit(p ∈ 0..3, i ∈ 0..18) (0..2^64-1) {\n" +
	"    case {\n" +
	"        p == 0 -> 2^64 - 1\n" +
	"        p == 1 -> if i % 2 == 0 { 2^64 - 1 } else { 1 }\n" +
	"        p == 2 -> if i % 3 == 0 { 2^63 } else { 0 }\n" +
	"        else -> (i * 11400714819323198485 + 9) mod 2^64\n" +
	"    }\n" +
	"}\n\n" +
	"fn number(p ∈ 0..3, n ∈ 1..18) (Nat) {\n" +
	"    loop i = 0, x = 1 {\n" +
	"        i >= n -> x\n" +
	"        else -> again(i + 1, x * 2^64 + digit(p, i))\n" +
	"    }\n" +
	"}\n\n" +
	"export fn main() {\n" +
	"    loop k = 0 {\n" +
	"        k >= 5184 -> ()\n" +
	"        else -> {\n" +
	"            x = number(k / 324 % 4, k / 18 % 18 + 1)\n" +
	"            y = number(k / 1296, k % 18 + 1)\n" +
	"            z = x * y\n" +
	"            w = digit(k % 4, k % 19) / 4\n" +
	"            m = 2^61 - 1\n" +
	"            io.print_line(decimal(z % m))\n" +
	"            io.print_line(decimal((z + 5) / y % m))\n" +
	"            io.print_line(decimal((z + 5) % y % m))\n" +
	"            io.print_line(decimal((x + y * w) % m))\n" +
	"            io.print_line(decimal((x - y * w) % m))\n" +
	"            io.print_line(decimal(y * w % m))\n" +
	"            again(k + 1)\n" +
	"        }\n" +
	"    }\n" +
	"}\n"

func rowAnswers() string {
	b64 := new(big.Int).Lsh(big.NewInt(1), 64)
	m := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 61), big.NewInt(1))
	g, _ := new(big.Int).SetString("11400714819323198485", 10)
	digit := func(p, i int) *big.Int {
		ones := new(big.Int).Sub(b64, big.NewInt(1))
		switch {
		case p == 0, p == 1 && i%2 == 0:
			return ones
		case p == 1:
			return big.NewInt(1)
		case p == 2 && i%3 == 0:
			return new(big.Int).Lsh(big.NewInt(1), 63)
		case p == 2:
			return new(big.Int)
		}
		d := new(big.Int).Mul(big.NewInt(int64(i)), g)
		return d.Mod(d.Add(d, big.NewInt(9)), b64)
	}
	number := func(p, n int) *big.Int {
		x := big.NewInt(1)
		for i := 0; i < n; i++ {
			x.Add(x.Mul(x, b64), digit(p, i))
		}
		return x
	}
	var out []string
	for k := 0; k < 5184; k++ {
		x, y := number(k/324%4, k/18%18+1), number(k/1296, k%18+1)
		z := new(big.Int).Mul(x, y)
		w := new(big.Int).Rsh(digit(k%4, k%19), 2)
		z5, yw := new(big.Int).Add(z, big.NewInt(5)), new(big.Int).Mul(y, w)
		for _, v := range []*big.Int{z, new(big.Int).Quo(z5, y), new(big.Int).Rem(z5, y), new(big.Int).Add(x, yw), new(big.Int).Sub(x, yw), yw} {
			out = append(out, new(big.Int).Rem(v, m).String())
		}
	}
	return strings.Join(out, " ")
}

// rowSigned is the same loop written in the language over digits of either sign, which is no row of naturals. The table hangs on the program's arguments: one written out is folded into the loop, which is then no row of a table from outside, and the faults below changed nothing (the night of 2027-01-01).
const rowSigned = "use io\nuse os\n\n" +
	"fn row(a ∈ Array(-2^62..2^62), y ∈ -2^62..2^62, n ∈ 0..10) () where n <= len(a) {\n" +
	"    var o := array { 0 : j ∈ 0..9 }\n" +
	"    c = loop i = 0, k = 0 {\n" +
	"        i >= n -> k\n" +
	"        else -> {\n" +
	"            t = a[i] * y + o[i] + k\n" +
	"            o[i] := t & (2^64 - 1)\n" +
	"            again(i + 1, t >> 64)\n" +
	"        }\n" +
	"    }\n" +
	"    loop i = 0 {\n" +
	"        i >= n -> ()\n" +
	"        else -> { io.print_line(decimal(o[i])); again(i + 1) }\n" +
	"    }\n" +
	"    io.print_line(decimal(c))\n" +
	"}\n\n" +
	"export fn main() {\n" +
	"    t = array { -5, 4611686018427387904, 7, -1, 3, -4611686018427387904, 0, 1, -1, 12 }\n" +
	"    m = len(os.Args())\n" +
	"    var b := array { if m < 9 { t[i] } else { 0 } : i ∈ 0..9 }\n" +
	"    a = alloc(b)\n" +
	"    loop n = 0 {\n" +
	"        n >= 3 -> ()\n" +
	"        else -> {\n" +
	"            row(a, (n - 1) * 4000000000000000000 + n, 8 + n)\n" +
	"            again(n + 1)\n" +
	"        }\n" +
	"    }\n" +
	"}\n"

// rowPrinting is a row of naturals that prints at each digit, which no block may stand for.
var rowPrinting = strings.NewReplacer("            o[i] := t", "            io.print_int(i)\n            o[i] := t", "-2^62..2^62", "0..2^62",
	"-5, 4611686018427387904, 7, -1, 3, -4611686018427387904, 0, 1, -1, 12", "5, 4611686018427387904, 7, 1, 3, 4611686018427387903, 0, 1, 1, 12",
	"(n - 1) * 4000000000000000000", "n * 2000000000000000000").Replace(rowSigned)

// rowOver is what either prints: the digits of a·y, the first 8, 9 and 10 of a, and the last carry, print saying whether each place is too.
func rowOver(a []int64, y func(n int64) int64, print bool) string {
	m := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 64), big.NewInt(1))
	var out []string
	for n := int64(0); n < 3; n++ {
		var digits []string
		k := new(big.Int)
		for i, x := range a[:8+n] {
			t := new(big.Int).Mul(big.NewInt(x), big.NewInt(y(n)))
			t.Add(t, k)
			if print {
				out = append(out, strconv.Itoa(i))
			}
			digits = append(digits, new(big.Int).And(t, m).String())
			k = t.Rsh(t, 64)
		}
		out = append(append(out, digits...), k.String())
	}
	return strings.Join(out, " ")
}

func TestTheRowIsTwoCarryChains(t *testing.T) {
	if testing.Short() {
		t.Skip("builds windows programs")
	}
	on := func(src, machine string) (string, error) {
		llvm.MachineFacts = machine
		defer func() { llvm.MachineFacts = "" }()
		return runOnMayFail(t, src, "windows")
	}
	want := rowAnswers()
	signed := rowOver([]int64{-5, 4611686018427387904, 7, -1, 3, -4611686018427387904, 0, 1, -1, 12},
		func(n int64) int64 { return (n-1)*4000000000000000000 + n }, false)
	printing := rowOver([]int64{5, 4611686018427387904, 7, 1, 3, 4611686018427387903, 0, 1, 1, 12},
		func(n int64) int64 { return n*2000000000000000000 + n }, true)
	if _, err := on(rowProducts, "adx"); err != nil && strings.Contains(err.Error(), "0xc000001d") {
		t.Skip("an illegal instruction: this machine has no BMI2 and ADX, so the kernel cannot be run here")
	}
	for _, machine := range []string{"plain", "adx", ""} {
		if got, err := on(rowProducts, machine); err != nil || got != want {
			t.Errorf("products, the machine %q: not math/big's: %v\n%.200s\n%.200s", machine, err, got, want)
		}
	}
	for _, machine := range []string{"plain", "adx"} {
		if got, err := on(rowSigned, machine); err != nil || got != signed {
			t.Errorf("a row of signed digits, the machine %q: %v\n got %s\nwant %s", machine, err, got, signed)
		}
		if got, err := on(rowPrinting, machine); err != nil || got != printing {
			t.Errorf("a row that prints, the machine %q: %v\n got %s\nwant %s", machine, err, got, printing)
		}
	}
	if !planted.Due(t) {
		return
	}
	// a division whose row is wrong may never end its correction, which is as good as a wrong answer, and is not waited for
	limit := programLimit
	programLimit = 10 * time.Second
	defer func() { programLimit = limit }()
	llvm.PlantRowAsmChainsCut = true
	got, err := on(rowProducts, "adx")
	llvm.PlantRowAsmChainsCut = false
	if err == nil && got == want {
		t.Error("with the chains cut at each turn the answers should be wrong, so the witness can fail")
	}
	llvm.PlantRowAsmComplementDropped = true
	got, err = on(rowProducts, "adx")
	llvm.PlantRowAsmComplementDropped = false
	if err == nil && got == want {
		t.Error("with the division's row run without its complements the quotients should be wrong, so the witness can fail")
	}
	llvm.PlantRowAsmSignUnread = true
	got, err = on(rowSigned, "adx")
	llvm.PlantRowAsmSignUnread = false
	if err == nil && got == signed {
		t.Error("a row of signed digits taken as naturals should answer wrong, so the witness can fail")
	}
	llvm.PlantRowAsmEffectDropped = true
	got, err = on(rowPrinting, "adx")
	llvm.PlantRowAsmEffectDropped = false
	if err == nil && got == printing {
		t.Error("a row that prints, taken as a block, should lose what it prints, so the witness can fail")
	}
}
