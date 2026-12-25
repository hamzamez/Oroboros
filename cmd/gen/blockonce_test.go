package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A CONSTANT'S BLOCK IS READ ONCE (the raylib session's 11, 2026-12-25), however often the constant is named, and the program is the one it was. A block in a definition's body is read where the body is staged, as before.
func TestAConstantsBlockIsReadOnce(t *testing.T) {
	const src = `notation count(w ∈ String) (Int) { b = utf8_encode(w); loop i = 0, n = 0 { i >= len(b) -> n; b[i] == 35 -> again(i + 1, n + 1); else -> again(i + 1, n) } }
T = array { count { ### }, count { # } }
one = count { ##### }
fn at(i ∈ 0..1, k ∈ 0..100) (Int) { T[i] + k * one }
export fn f(i ∈ 0..1) (Int) { at(i, 0) + at(i, 1) + at(i, 2) + at(i, 3) + one }
export fn g(i ∈ 0..1) (Int) { at(i, 4) * one }
`
	of := func() (string, int) {
		from := eval.BlocksRead.Get()
		out, err := genGo(t, src)
		if err != nil {
			t.Fatal(err)
		}
		return out, eval.BlocksRead.Get() - from
	}
	out, n := of()
	if n == 0 || n%3 != 0 || n > 9 { // three blocks, once a staging
		t.Errorf("three constants' blocks were read %d times", n)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantBlockReadAgain = true
	defer func() { eval.PlantBlockReadAgain = false }()
	if again, _ := of(); again != out {
		t.Errorf("read once, the program is\n%s\nand read at each use\n%s", out, again)
	}
}
