package ir

import (
	"github.com/hamzamez/Oroboros/planted"
	"math/big"
	"strings"
	"sync"
	"testing"

	"github.com/hamzamez/Oroboros/emit"
)

// A PRODUCT INTO ITS SUM IS ONE PASS (limbs.go, nat.oro's muladd_small; muladd-2026-12-17): s + a·k, the product by a word read
// by the sum alone, is the ring's multiply-accumulate, one instance and one table. Its difference, where s and a·k have two
// signs, is the sum with the complement, negated where |s| > |a|·k. Every sign of s and a, either longer, and a sum that cancels,
// run with storage on windows: the answers against math/big, every cell given back once, and the sums fused. THE PLANTED FAULT
// keeps a sum and its product two instances.
func TestAProductIntoItsSum(t *testing.T) {
	const src = "fn g(n ∈ 0..30, k ∈ 1..999, e ∈ 0..3) (Int) {\n" +
		"    (x, y) = loop i = 0, x = 7, y = 3 { i >= n -> (x, y); else -> again(i + 1, x * 1000003 + i, y * 999983 + 2 * i) }\n" +
		"    s = if e == 0 { x } else if e == 1 { 0 - x } else if e == 2 { x * k + 5 } else { 0 - y * k }\n" +
		"    a = if e == 1 { y } else if e == 3 { y } else { 0 - x }\n" +
		"    s + a * k\n" +
		"}\n" +
		"export fn f(n ∈ 0..30, k ∈ 1..999, e ∈ 0..3) (0..999999) { g(n, k, e) mod 1000000 }\n"
	at := [][3]int64{{0, 1, 0}, {5, 7, 0}, {12, 999, 1}, {20, 3, 2}, {30, 500, 3}, {1, 1, 2}, {9, 77, 3}}
	var points [][]cval
	for _, q := range at {
		points = append(points, ints(q[0], q[1], q[2]))
	}
	want := func(k int) string {
		n, kk, e := at[k][0], big.NewInt(at[k][1]), at[k][2]
		x, y := big.NewInt(7), big.NewInt(3)
		for i := int64(0); i < n; i++ {
			x2 := new(big.Int).Mul(x, big.NewInt(1000003))
			x2.Add(x2, big.NewInt(i))
			y2 := new(big.Int).Mul(y, big.NewInt(999983))
			y2.Add(y2, big.NewInt(2*i))
			x, y = x2, y2
		}
		var s, a *big.Int
		switch e {
		case 0:
			s = x
		case 1:
			s = new(big.Int).Neg(x)
		case 2:
			s = new(big.Int).Mul(x, kk)
			s.Add(s, big.NewInt(5))
		default:
			s = new(big.Int).Neg(new(big.Int).Mul(y, kk))
		}
		if e == 1 || e == 3 {
			a = y
		} else {
			a = new(big.Int).Neg(x)
		}
		r := new(big.Int).Add(s, new(big.Int).Mul(a, kk))
		return r.Mod(r, big.NewInt(1000000)).String()
	}
	p := program(t, src)
	fused := func() int {
		n := 0
		var mu sync.Mutex
		was := OwnedHook
		OwnedHook = func(tg *emit.Target, f *Func) {
			mu.Lock()
			defer mu.Unlock()
			f.Walk(func(r *Region) {
				for _, s := range r.Stmts {
					if s.Op == OCall && strings.HasPrefix(s.Name, natPrefix+"muladd-small") {
						n++
					}
				}
			})
		}
		defer func() { OwnedHook = was }()
		if err := CompileWhole(p, "windows"); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := fused(); n == 0 {
		t.Error("want s + a·k one instance, none fused")
	}
	o, err := ownedOf(t, p, points, want)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.leaks) > 0 || len(o.faults) > 0 || len(o.wrong) > 0 || o.runs != len(at) {
		t.Errorf("want the answers and every cell given back once: leaks %v, faults %v, wrong %v, %d runs of %d, ended %v", o.leaks, o.faults, o.wrong, o.runs, len(at), o.ended)
	}
	if !planted.Due(t) {
		return
	}
	PlantNoMulAdd = true
	n := fused()
	PlantNoMulAdd = false
	if n > 0 {
		t.Errorf("with the sum and its product kept two: want none fused, %d", n)
	}
}
