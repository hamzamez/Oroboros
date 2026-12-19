package main

import (
	"math/big"
	"strings"
	"testing"

	"oroboros/ir/llvm"
	"oroboros/planted"
)

// ALGORITHM M'S ROW IS TWO CARRY CHAINS (rowasm-research §4, ADR 0249): the kernel and the loop it stands for compute one function.
// Products of i and j digits, i and j from 1 to 18, so each remainder of the eight digits a turn is met, of digits all ones, whose
// every column carries on both chains, alternating, sparse and mixed; each product's residues modulo 2^61 − 1, which no one wrong
// digit keeps, against math/big's. Built for a machine with BMI2 and ADX, for one without, and asking the machine.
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
	"            ignore(io.print_line(decimal(x * y % (2^61 - 1))))\n" +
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
		z := new(big.Int).Mul(number(k/324%4, k/18%18+1), number(k/1296, k%18+1))
		out = append(out, z.Mod(z, m).String())
	}
	return strings.Join(out, " ")
}

// rowSigned is the same loop written in the language over digits of either sign, which is no row of naturals.
const rowSigned = "use io\n\n" +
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
	"        else -> { ignore(io.print_line(decimal(o[i]))); again(i + 1) }\n" +
	"    }\n" +
	"    ignore(io.print_line(decimal(c)))\n" +
	"}\n\n" +
	"export fn main() {\n" +
	"    loop n = 0 {\n" +
	"        n >= 3 -> ()\n" +
	"        else -> {\n" +
	"            row(array { -5, 4611686018427387904, 7, -1, 3, -4611686018427387904, 0, 1, -1, 12 }, (n - 1) * 4000000000000000000 + n, 8 + n)\n" +
	"            again(n + 1)\n" +
	"        }\n" +
	"    }\n" +
	"}\n"

func rowSignedAnswers() string {
	a := []int64{-5, 4611686018427387904, 7, -1, 3, -4611686018427387904, 0, 1, -1, 12}
	m := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 64), big.NewInt(1))
	var out []string
	for n := int64(0); n < 3; n++ {
		y, k := big.NewInt((n-1)*4000000000000000000+n), new(big.Int)
		for _, x := range a[:8+n] {
			t := new(big.Int).Mul(big.NewInt(x), y)
			t.Add(t, k)
			out = append(out, new(big.Int).And(t, m).String())
			k = t.Rsh(t, 64)
		}
		out = append(out, k.String())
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
	want, signed := rowAnswers(), rowSignedAnswers()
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
	}
	if !planted.Due(t) {
		return
	}
	llvm.PlantRowAsmChainsCut = true
	got, err := on(rowProducts, "adx")
	llvm.PlantRowAsmChainsCut = false
	if err == nil && got == want {
		t.Error("with the chains cut at each turn the products should be wrong, so the witness can fail")
	}
	llvm.PlantRowAsmSignUnread = true
	got, err = on(rowSigned, "adx")
	llvm.PlantRowAsmSignUnread = false
	if err == nil && got == signed {
		t.Error("a row of signed digits taken as naturals should answer wrong, so the witness can fail")
	}
}
