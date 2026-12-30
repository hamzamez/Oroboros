package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

const wellKnown = `use windows/securitybaseapi as sb

export fn main() (Int) {
    var b := array { 0 : i ∈ 0..LAST }
    var n := 68
    sb.CreateWellKnownSid(1, 'none, b, n)
}
`

const encrypt = `use windows/bcrypt as bc

export fn f(h ∈ bc.BCRYPT_KEY_HANDLE) (Int) {
    var b := array { 0 : i ∈ 0..63 }
    var v := array { 0 : i ∈ 0..15 }
    var o := array { 0 : i ∈ 0..63 }
    (n, r) = bc.BCryptEncrypt(h, b[0:LAST], 'none, v, o, 1)
    ignore(r)
    n % 100
}
`

// A HOST'S CALL WITH AN OPTIONAL ARGUMENT IS A CALL AS ANY (windows-net-2026-12-24): behind the wrapper that reads its `'none` as NULL, what its `where` says of a cell is of what the cell holds, and a
// part of a table given beside it moves the optional one's place. The two were refused, each beside a right program.
func TestAnOptionalArgumentBesideACell(t *testing.T) {
	planted.Beside(t)
	ask := func(what, src, want string) {
		t.Helper()
		if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": src}); want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: want %q, got %v", what, want, err)
		}
	}
	at := func(src, last string) string { return strings.ReplaceAll(src, "LAST", last) }
	ask("68 bytes, and 68 said", at(wellKnown, "67"), "")
	ask("67 bytes, and 68 said", at(wellKnown, "66"), "requires cbSid <= len(pSid), which is false, with pSid = a table, cbSid = 68")
	ask("a part of a table beside a 'none", at(encrypt, "16"), "")
	ask("a part past its end", at(encrypt, "65"), "b[0:65] is a segment, a part of its table, and its ends are outside it")
	if !planted.Due(t) {
		return
	}
	eval.PlantReferenceOwed = true
	ask("of the reference", at(wellKnown, "67"), "which does not follow here")
	eval.PlantReferenceOwed = false
	emit.PlantSegmentOptionLost = true
	ask("the place not moved", at(encrypt, "16"), "but ptr is required here")
	emit.PlantSegmentOptionLost = false
}

// A GUARD BUILT OF AN OUTLINED TEST'S ANSWER implies less in the text than it did (W6): the names it justified go, by the verifier's own rule, where only a guard that was the answer itself was looked at.
func TestAGuardOfAnOutlinedTest(t *testing.T) {
	planted.Beside(t)
	const src = `fn whole(a ∈ Array(0..255)) { len(a) >= 8 && a[2] <= len(a) }

export fn f(n ∈ 0..75, a ∈ Array(0..255)) (r ∈ 0..1) { if n == 0 || !whole(a) { 0 } else { 1 } }
`
	if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": src}); err != nil {
		t.Error(err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantPiOfPartKept = true
	defer func() { ir.PlantPiOfPartKept = false }()
	if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": src}); err == nil || !strings.Contains(err.Error(), "W6") {
		t.Errorf("planted, the name kept: %v", err)
	}
}

// A BLOCK IN A BLOCK THAT ANSWERS A TABLE'S LENGTH. `past` compares what `sum` answers, the length of the table both read, and the function made of past's block had a name saying so of the table, by a guard that is of the answer.
// The definitions are not kept as functions first, or neither is a block.
func TestABlockInABlockThatAnswersALength(t *testing.T) {
	const src = `fn sum(r ∈ Array(0..99), n ∈ 0..50) (s ∈ Int, l ∈ Int) where n <= len(r) ensure l == len(r) && 0 <= s && s <= 4100 {
    s = loop i = 0, t = 0 { i < n && t < 4000 -> again(i + 1, t + r[i]); else -> t }
    (s, len(r))
}
fn past(r ∈ Array(0..99), n ∈ 0..50, k ∈ Nat) (0..9999) where n <= len(r) {
    (s, l) = sum(r, n)
    if k < l { s + r[k] + loop i = 0, t = 0 { i < n && t < 3900 -> again(i + 1, t + r[i]); else -> t } } else { s }
}
export fn f(a ∈ Array(0..99), b ∈ Array(0..99), i ∈ 0..500, j ∈ 0..500) (0..99999) {
    if len(a) >= 50 && len(b) >= 40 { past(a, 50, i) + past(b, 40, j) } else { 0 }
}
`
	eval.Factor = false
	defer func() { eval.Factor = true }()
	if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": src}); err != nil {
		t.Error(err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantPiOfMadeKept = true
	defer func() { ir.PlantPiOfMadeKept = false }()
	if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": src}); err == nil || !strings.Contains(err.Error(), "W6") {
		t.Errorf("planted, the name kept: %v", err)
	}
}

// A GIFT BESIDE A TABLE THE CALL IS LENT (ADR 0261, windows-sys-2026-12-24): FindFirstVolumeA writes a volume's name and gives what FindVolumeClose takes, which closing twice does not have.
func TestAGiftBesideALentTable(t *testing.T) {
	planted.Beside(t)
	src := func(close string) string {
		return `use windows/winbase
use windows/fileapi

export fn main() (Int) {
    var name := array { 0 : _ ∈ 0..260 }
    case winbase.FindFirstVolumeA(name) { 'none -> 0; 'some(h) -> ` + close + ` }
}
`
	}
	ask := func(what, src, want string) {
		t.Helper()
		if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": src}); want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: want %q, got %v", what, want, err)
		}
	}
	once := src("fileapi.FindVolumeClose(h)")
	ask("closed once", once, "")
	ask("closed twice", src("fileapi.FindVolumeClose(h) + fileapi.FindVolumeClose(h)"), "is given up again")
	if !planted.Due(t) {
		return
	}
	emit.PlantGiftUnmoved = true
	defer func() { emit.PlantGiftUnmoved = false }()
	ask("planted", once, "which does not say it gives it")
}
