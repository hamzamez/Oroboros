package ir

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A QUANTIFIER OVER A CONJUNCTION IS ITS PARTS (storechain-2026-12-21, miniscoping): base32's encoder, eight letters a group of five
// bytes, its loop's invariant one ∀ over the eight letters' equalities. Asked whole, its negation split its cases over every instance,
// and the invariant, kept when written as eight ∀s, was not, a chain of stores read at once or not. PlantQuantifierWhole asks it whole.
func TestAQuantifierOverAConjunctionIsItsParts(t *testing.T) {
	planted.Beside(t)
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
	planted.Beside(t)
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
	// of sixteen a round: eight are read one at a time too, since a ∀ is asked at an application's argument (reversal-2026-12-22)
	var inv, round strings.Builder
	for j := range 16 {
		fmt.Fprintf(&inv, " && (∀ g ∈ 0..h - 1 : b[16 * g + %d] == x[g] + %d)", j, j)
		fmt.Fprintf(&round, "b[16 * h + %d] := x[h] + %d; ", j, j)
	}
	sixteen := "export fn f(x ∈ Array(0..99)) (r ∈ Array(Int)) where len(x) <= 1000 {\n    n = len(x)\n    var b := array { 0 : _ ∈ 0..16 * n - 1 }\n" +
		"    loop h = 0 invariant 0 <= h && h <= n && len(b) == 16 * n" + inv.String() + " { h >= n -> b; else -> { " + round.String() + "again(h + 1) } }\n}\n"
	if err := lowerClaimed(t, sixteen); err != nil {
		t.Fatalf("sixteen a round: %v", err)
	}
	PlantStoresOneAtATime = true
	defer func() { PlantStoresOneAtATime = false }()
	if err := lowerClaimed(t, sixteen); err == nil || !strings.Contains(err.Error(), "not kept by every `again`") {
		t.Errorf("with one store read a round, the invariant is still kept (%v): the test cannot see the fault", err)
	}
}

// AN INSTANCE IS WHAT A READ ASKS FOR (storechain-2026-12-21, E-matching's trigger): a ∀ whose body reads u at 2·i is instantiated at t / 2
// of a read u[t], and its own index t is an instance only of a table the body reads at i. Taken for every table, the instance at k read
// u[2k], 2k was an instance, then 4k, and the search gave up on the one-line form base32's law met. PlantEveryIndexAnInstance.
func TestAnInstanceIsWhatAReadAsksFor(t *testing.T) {
	planted.Beside(t)
	const src = `export fn h(t ∈ Array(0..255), u ∈ Array(0..255), w ∈ Array(0..255)) (z ∈ 0..0)
    where len(t) * 2 <= len(u) && len(t) <= len(w) && (∀ i ∈ 0..len(t) - 1 : t[i] == u[2 * i] * 4 + w[i] % 4)
    ensure ∀ i ∈ 0..len(t) - 1 : t[i] % 4 == w[i] % 4 { 0 }
`
	if err := lowerClaimed(t, src); err != nil {
		t.Fatalf("refused: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	PlantEveryIndexAnInstance = true
	defer func() { PlantEveryIndexAnInstance = false }()
	if err := lowerClaimed(t, src); err == nil || !strings.Contains(err.Error(), "does not establish") {
		t.Errorf("with every read's index an instance, the claim is still proven (%v): the test cannot see the fault", err)
	}
}

// A CLAIM OF THIRTY READS HAS ITS PLACES (preorderlaw-2026-12-12's rule, its witness since storechain-2026-12-21): thirty instances of one
// ∀ are each needed at once, whatever instances are chosen, so a last attempt cut at 24 places refuses what it proves. The rule's earlier
// witnesses, a claim after another and a sort's proof, need fewer since an instance is what a read asks for. PlantPlacesFew.
func TestAClaimOfThirtyReadsHasItsPlaces(t *testing.T) {
	planted.Beside(t)
	const src = `export fn h(t ∈ Array(0..255), u ∈ Array(0..255)) (z ∈ 0..0) where len(t) == 40 && len(u) == 40 && (∀ i ∈ 0..39 : t[i] == u[i] + 1) ensure t[0] + t[1] + t[2] + t[3] + t[4] + t[5] + t[6] + t[7] + t[8] + t[9] + t[10] + t[11] + t[12] + t[13] + t[14] + t[15] + t[16] + t[17] + t[18] + t[19] + t[20] + t[21] + t[22] + t[23] + t[24] + t[25] + t[26] + t[27] + t[28] + t[29] == u[0] + u[1] + u[2] + u[3] + u[4] + u[5] + u[6] + u[7] + u[8] + u[9] + u[10] + u[11] + u[12] + u[13] + u[14] + u[15] + u[16] + u[17] + u[18] + u[19] + u[20] + u[21] + u[22] + u[23] + u[24] + u[25] + u[26] + u[27] + u[28] + u[29] + 30 { 0 }
`
	if err := lowerClaimed(t, src); err != nil {
		t.Fatalf("refused: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	PlantPlacesFew = true
	defer func() { PlantPlacesFew = false }()
	if err := lowerClaimed(t, src); err == nil || !strings.Contains(err.Error(), "does not establish") {
		t.Errorf("with the places cut at 24, the sum is still proven (%v): the test cannot see the fault", err)
	}
}
