package ir

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A QUANTIFIER OVER A CONJUNCTION IS ITS PARTS (storechain-2026-12-21, miniscoping): base32's encoder, eight letters a group of five
// bytes, its loop's invariant one ∀ over the eight letters' equalities. Asked whole, its negation split its cases over every instance,
// and the invariant, kept when written as eight ∀s, was not, a chain of stores read at once or not. PlantQuantifierWhole asks it whole.
func TestAQuantifierOverAConjunctionIsItsParts(t *testing.T) {
	const src = `set Byte = 0..255
set Digit = 0..31

pub fn encode_by(x ∈ Array(Byte), a ∈ fn(d ∈ Digit) (Byte) pure) (r ∈ Array(Byte))
    where len(x) <= 2^40
    ensure len(r) == (len(x) + 4) / 5 * 8
{
    n = len(x) / 5
    var b := array { 61 : _ ∈ 0..(len(x) + 4) / 5 * 8 - 1 }
    loop h = 0
        invariant 0 <= h && h <= n && len(b) == (len(x) + 4) / 5 * 8 &&
            (∀ g ∈ 0..h - 1 : b[8 * g] == a(x[5 * g] / 8) && b[8 * g + 1] == a(x[5 * g] % 8 * 4 + x[5 * g + 1] / 64) && b[8 * g + 2] == a(x[5 * g + 1] / 2 % 32) && b[8 * g + 3] == a(x[5 * g + 1] % 2 * 16 + x[5 * g + 2] / 16) && b[8 * g + 4] == a(x[5 * g + 2] % 16 * 2 + x[5 * g + 3] / 128) && b[8 * g + 5] == a(x[5 * g + 3] / 4 % 32) && b[8 * g + 6] == a(x[5 * g + 3] % 4 * 8 + x[5 * g + 4] / 32) && b[8 * g + 7] == a(x[5 * g + 4] % 32))
    {
        h >= n -> b
        else -> {
            p = x[5 * h]
            q = x[5 * h + 1]
            s = x[5 * h + 2]
            t = x[5 * h + 3]
            u = x[5 * h + 4]
            c0 ∈ Byte = a(p / 8)
            c1 ∈ Byte = a(p % 8 * 4 + q / 64)
            c2 ∈ Byte = a(q / 2 % 32)
            c3 ∈ Byte = a(q % 2 * 16 + s / 16)
            c4 ∈ Byte = a(s % 16 * 2 + t / 128)
            c5 ∈ Byte = a(t / 4 % 32)
            c6 ∈ Byte = a(t % 4 * 8 + u / 32)
            c7 ∈ Byte = a(u % 32)
            b[8 * h] := c0
            b[8 * h + 1] := c1
            b[8 * h + 2] := c2
            b[8 * h + 3] := c3
            b[8 * h + 4] := c4
            b[8 * h + 5] := c5
            b[8 * h + 6] := c6
            b[8 * h + 7] := c7
            again(h + 1)
        }
    }
}


export fn main(x ∈ Array(Byte)) (Int) where len(x) <= 1000 { t = alloc(array { 65 + d : d ∈ 0..31 }); len(encode_by(x, fn(d) { t[d] })) }
`
	if !strings.Contains(src, "&& b[8 * g + 7]") {
		t.Fatal("the invariant is no longer one ∀ over a conjunction")
	}
	if err := lowerClaimed(t, src); err != nil {
		t.Fatalf("refused: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	PlantQuantifierWhole = true
	defer func() { PlantQuantifierWhole = false }()
	if err := lowerClaimed(t, src); err == nil || !strings.Contains(err.Error(), "not kept by every `again`") {
		t.Errorf("with the ∀ asked whole, the invariant is still kept (%v): the test cannot see the fault", err)
	}
}

// A CHAIN OF STORES IS READ AT ONCE (storechain-2026-12-21, McCarthy's axiom read through): base32's encoder writes the eight letters
// of a group to 8h, …, 8h + 7, and its invariant says each of every group before h. Read one store a round, the chain was eight rounds
// deep, past what an attempt spreads, and the invariant was not kept; stores to places a nonzero constant apart are at most one of them
// any index, so the read is one disjunction. PlantStoresOneAtATime reads one a round.
func TestAChainOfStoresIsReadAtOnce(t *testing.T) {
	const src = `set Byte = 0..255
set Digit = 0..31

pub fn encode_by(x ∈ Array(Byte), a ∈ fn(d ∈ Digit) (Byte) pure) (r ∈ Array(Byte))
    where len(x) <= 2^40
    ensure len(r) == (len(x) + 4) / 5 * 8
{
    n = len(x) / 5
    var b := array { 61 : _ ∈ 0..(len(x) + 4) / 5 * 8 - 1 }
    loop h = 0
        invariant 0 <= h && h <= n && len(b) == (len(x) + 4) / 5 * 8 &&
            (∀ g ∈ 0..h - 1 : b[8 * g] == a(x[5 * g] / 8)) &&
            (∀ g ∈ 0..h - 1 : b[8 * g + 1] == a(x[5 * g] % 8 * 4 + x[5 * g + 1] / 64)) &&
            (∀ g ∈ 0..h - 1 : b[8 * g + 2] == a(x[5 * g + 1] / 2 % 32)) &&
            (∀ g ∈ 0..h - 1 : b[8 * g + 3] == a(x[5 * g + 1] % 2 * 16 + x[5 * g + 2] / 16)) &&
            (∀ g ∈ 0..h - 1 : b[8 * g + 4] == a(x[5 * g + 2] % 16 * 2 + x[5 * g + 3] / 128)) &&
            (∀ g ∈ 0..h - 1 : b[8 * g + 5] == a(x[5 * g + 3] / 4 % 32)) &&
            (∀ g ∈ 0..h - 1 : b[8 * g + 6] == a(x[5 * g + 3] % 4 * 8 + x[5 * g + 4] / 32)) &&
            (∀ g ∈ 0..h - 1 : b[8 * g + 7] == a(x[5 * g + 4] % 32))
    {
        h >= n -> b
        else -> {
            p = x[5 * h]
            q = x[5 * h + 1]
            s = x[5 * h + 2]
            t = x[5 * h + 3]
            u = x[5 * h + 4]
            c0 ∈ Byte = a(p / 8)
            c1 ∈ Byte = a(p % 8 * 4 + q / 64)
            c2 ∈ Byte = a(q / 2 % 32)
            c3 ∈ Byte = a(q % 2 * 16 + s / 16)
            c4 ∈ Byte = a(s % 16 * 2 + t / 128)
            c5 ∈ Byte = a(t / 4 % 32)
            c6 ∈ Byte = a(t % 4 * 8 + u / 32)
            c7 ∈ Byte = a(u % 32)
            b[8 * h] := c0
            b[8 * h + 1] := c1
            b[8 * h + 2] := c2
            b[8 * h + 3] := c3
            b[8 * h + 4] := c4
            b[8 * h + 5] := c5
            b[8 * h + 6] := c6
            b[8 * h + 7] := c7
            again(h + 1)
        }
    }
}


export fn main(x ∈ Array(Byte)) (Int) where len(x) <= 1000 { t = alloc(array { 65 + d : d ∈ 0..31 }); len(encode_by(x, fn(d) { t[d] })) }
`
	if strings.Count(src, "b[8 * h") != 8 {
		t.Fatal("the round no longer writes eight letters")
	}
	if err := lowerClaimed(t, src); err != nil {
		t.Fatalf("refused: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	PlantStoresOneAtATime = true
	defer func() { PlantStoresOneAtATime = false }()
	if err := lowerClaimed(t, src); err == nil || !strings.Contains(err.Error(), "not kept by every `again`") {
		t.Errorf("with one store read a round, the invariant is still kept (%v): the test cannot see the fault", err)
	}
}
