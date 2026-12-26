package eval_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

// golibcbc-2026-12-09's two rules, each by the program that needed it:
//
//   - A REMAINDER OF UNKNOWNS IS A FUNCTION OF THEM: CryptBlocks owes len(src) % modes(m) == 0, and a guard
//     `len(p) % BlockSize(m) == 0`, with BlockSize's `ensure r == modes(self)`, establishes it, the two remainders one value by
//     congruence. PlantQuotientOpaque keys each by its text, and the guard proves nothing.
//   - A PURE CALL THAT KEEPS NOTHING GIVES ITS TABLE BACK: bytes.Clone states `ensure b' ↦ _` and purity says b' ==
//     b, so a buffer it read is the program's still. PlantPureNotUnwritten asks a pure declaration for the claim the
//     loader refuses it, and the second read is refused as a use after the buffer was handed on.
func TestAGuardOwesARemainderAndAPureCallGivesBack(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "cbc.oro")
	if err := os.WriteFile(src, []byte(`use go/bytes
use go/crypto/aes
use go/crypto/cipher
use go/crypto/cipher/Block as blk
use go/crypto/cipher/BlockMode as bm
use go/encoding/hex
use go/fmt
use result

export fn main() {
    b = case aes.NewCipher(array { k : k ∈ 0..15 }) { result.'ok(b) -> b; result.'err(e) -> abandon("a key") }
    if blk.BlockSize(b) == 16 {
        p = array { (7 * k + 1) % 256 : k ∈ 0..63 }
        m = cipher.NewCBCEncrypter(b, array { 3 * k : k ∈ 0..15 })
        var c := array { 0 : k ∈ 0..63 }
        if len(p) % bm.BlockSize(m) == 0 { bm.CryptBlocks(m, c, p) }
        fmt.Println(hex.EncodeToString(bytes.Clone(c)), hex.EncodeToString(c))
    }
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := compileWith("go", src, "", "gen", false, nil); err != nil {
		t.Fatalf("the guarded CBC program: %v; want it compiled", err)
	}
	ir.PlantQuotientOpaque = true
	_, err := compileWith("go", src, "", "gen", false, nil)
	ir.PlantQuotientOpaque = false
	if err == nil || !strings.Contains(err.Error(), "CryptBlocks requires len(src) %") {
		t.Errorf("PlantQuotientOpaque: %v; want CryptBlocks' remainder refused, the guard's not its", err)
	}
	emit.PlantPureNotUnwritten = true
	_, err = compileWith("go", src, "", "gen", false, nil)
	emit.PlantPureNotUnwritten = false
	if err == nil || !strings.Contains(err.Error(), "used after it has already been handed on") {
		t.Errorf("PlantPureNotUnwritten: %v; want the second read refused, the buffer handed on", err)
	}
}

// A RULE AT A HOST'S ARGUMENT IS ITS EXTENSION, and the host's claim on its elements is of that table (ADR 0176): a byte table
// of ⊕s of two tables' bytes at hex.EncodeToString is proven a byte table by the IR's interval of ⊕ (two bytes give a byte), where
// the rule's formula has ⊕'s laws only by a constant (its box, golibdes-2026-12-10) and [0, a + b] of two variables, 510.
// PlantRuleClaimedAsFormula owes the formula, and the claim is refused.
func TestARulesExtensionIsWhatAHostIsOwed(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "xor.oro")
	if err := os.WriteFile(src, []byte(`use go/encoding/hex
use go/bytes
use go/fmt

export fn main() {
    msg = bytes.ToUpper(utf8_encode("a message"))
    key = bytes.ToLower(utf8_encode("THE KEY!!"))
    if len(key) == len(msg) {
        fmt.Println(hex.EncodeToString(array { msg[j] ⊕ key[j] : j ∈ 0..len(msg) - 1 }))
    }
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := compileWith("go", src, "", "gen", false, nil); err != nil {
		t.Fatalf("a rule of ⊕ at a host: %v; want it compiled", err)
	}
	eval.PlantRuleClaimedAsFormula = true
	_, err := compileWith("go", src, "", "gen", false, nil)
	eval.PlantRuleClaimedAsFormula = false
	if err == nil || !strings.Contains(err.Error(), "is in Array(0..255), which is not proven here") {
		t.Errorf("PlantRuleClaimedAsFormula: %v; want the byte table's claim refused", err)
	}
}

// A LANGUAGE'S SET IN A TERM IS THAT SET (spec/typevalues.md §2): `go.as(json.Token, F64)` and `go.as(json.Token, Bool)` apply a
// function from sets to the target's types f64 and bool, so a JSON token stream's numbers and bools are counted apart.
// PlantLangSetUnbound refuses `F64` in a term, as before (golibtoken-2026-12-09).
func TestALanguagesSetIsAStaticArgument(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "tok.oro")
	if err := os.WriteFile(src, []byte(`use go
use go/encoding/json
use go/encoding/json/Decoder as dec
use go/strings as str
use go/fmt
use result

fn kind(t ∈ json.Token) (0..2) {
    case go.as(json.Token, F64)(t) {
        'some(x) -> 0
        'none -> case go.as(json.Token, Bool)(t) { 'some(x) -> 1; 'none -> 2 }
    }
}

export fn main() {
    case dec.Token(json.NewDecoder(str.NewReader("2.5"))) { result.'ok(t) -> fmt.Println(kind(t)); result.'err(e) -> fmt.Println("err") }
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := compileWith("go", src, "", "gen", false, nil); err != nil {
		t.Fatalf("F64 and Bool as static arguments: %v; want it compiled", err)
	}
	core.PlantLangSetUnbound = true
	_, err := compileWith("go", src, "", "gen", false, nil)
	core.PlantLangSetUnbound = false
	if err == nil || !strings.Contains(err.Error(), "F64") {
		t.Errorf("PlantLangSetUnbound: %v; want F64 refused as not bound", err)
	}
}

// A PURE CALL'S NEW ANSWER IS NO WINDOW (ir/lent.go, ADR 0191): bytes.Clone of a Buffer's window claims its answer new,
// `ensure r ↦ _`, so it shares no memory with the window, and a write to the Buffer between it and its read ends nothing of it. The path
// for a call that is not pure read `p.New` already; a pure call's answers were each read as a part of its arguments.
// PlantPureAnswerShared reads it so again, and the read after the write is refused.
func TestAPureCallsNewAnswerIsNoWindow(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "clone.oro")
	if err := os.WriteFile(src, []byte(`use go/bytes
use go/bytes/Buffer as buf
use go/fmt

export fn main() {
    w = bytes.NewBufferString("a window")
    c = bytes.Clone(buf.Bytes(w))
    ignore(buf.WriteString(w, " grown past its first slice, so the window's memory may move or be written"))
    fmt.Println(bytes.Equal(c, utf8_encode("a window")))
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := compileWith("go", src, "", "gen", false, nil); err != nil {
		t.Fatalf("a clone read after a call: %v; want it compiled", err)
	}
	ir.PlantPureAnswerShared = true
	_, err := compileWith("go", src, "", "gen", false, nil)
	ir.PlantPureAnswerShared = false
	if err == nil || !strings.Contains(err.Error(), "is a window into the host's memory") {
		t.Errorf("PlantPureAnswerShared: %v; want the clone read as the window, past its end", err)
	}
}

// A CONJUNCT ON A LENGTH REACHES THE ARM (sayJoin's armLength): `len(s) <= 64 && len(t) <= 1000` reads len(t) inside the
// &&'s own arm, and a length is its table's, so the arm it guards knows len(t) <= 1000 and a table of 64 + len(t) is in the
// signed word (hkdf-2026-12-10: HMAC written from Sum256, guarded so). The swapped order always worked, the first conjunct's
// values being made before the arms. Under PlantArmLengthUnread the second conjunct is dropped as before, and the size is
// held in the unsigned word and refused.
func TestAConjunctOnALengthReachesTheArm(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "conj.oro")
	if err := os.WriteFile(src, []byte(`use go
use go/encoding/hex
use go/bytes
use go/fmt
use result

fn unhex(s ∈ go.bytestring) {
    (b, e) = hex.DecodeString(s)
    case e { result.'ok(u) -> b; result.'err(x) -> abandon("hex") }
}

fn pad(k ∈ Array(0..255), m ∈ Array(0..255)) {
    array { if j < 64 { 0 } else { m[j - 64] } : j ∈ 0..63 + len(m) }
}

export fn main() {
    t = unhex("0b0b")
    s = unhex("01")
    fmt.Println(if len(s) <= 64 && len(t) <= 1000 { bytes.Equal(pad(s, t), t) } else { false })
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := compileWith("go", src, "", "gen", false, nil); err != nil {
		t.Fatalf("a table of 64 + len(t) under len(s) <= 64 && len(t) <= 1000: %v; want it compiled", err)
	}
	eval.PlantArmLengthUnread, ir.PlantSizeUnasked = true, true // the prover says it of a size too, since 2026-12-26
	_, err := compileWith("go", src, "", "gen", false, nil)
	eval.PlantArmLengthUnread, ir.PlantSizeUnasked = false, false
	if err == nil || !strings.Contains(err.Error(), "UNSIGNED word") {
		t.Errorf("PlantArmLengthUnread: %v; want the size refused, held in the unsigned word", err)
	}
}

// A HOST SET'S DIAGONAL IS THE TARGET'S (emit.HostDiagonal, golibmathbig-2026-12-10): `==` of two Go strings is Go's string
// equality, the diagonal of byte sequences the target states (`eq_bytestring`); `==` of two errors, whose `==` in Go is a
// pointer's identity, states none and is refused saying so. Under ir.PlantHostDiagonalUnread the strings' `==` stays the
// integer equality and IR_P does not verify (W5), as before.
func TestAHostSetsDiagonalIsTheTargets(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		src := filepath.Join(dir, name)
		if err := os.WriteFile(src, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return src
	}
	strs := write("strs.oro", `use go
use go/fmt

export fn main() {
    fmt.Println(go.string_of_bytes(utf8_encode("-5")) == go.string_of_bytes(utf8_encode("-5")))
}
`)
	errs := write("errs.oro", `use go
use go/errors
use go/fmt

export fn main() {
    fmt.Println(errors.New("a") == errors.New("a"))
}
`)
	if _, err := compileWith("go", strs, "", "gen", false, nil); err != nil {
		t.Fatalf("== of two Go strings: %v; want it compiled, Go's string equality", err)
	}
	if _, err := compileWith("go", errs, "", "gen", false, nil); err == nil || !strings.Contains(err.Error(), "whose diagonal target go states none") {
		t.Errorf("== of two errors: %v; want it refused, the host's == a pointer's identity", err)
	}
	ir.PlantHostDiagonalUnread = true
	_, err := compileWith("go", strs, "", "gen", false, nil)
	ir.PlantHostDiagonalUnread = false
	if err == nil || !strings.Contains(err.Error(), "W5") {
		t.Errorf("PlantHostDiagonalUnread: %v; want the integer equality refused by the verifier", err)
	}
}

// A HOST'S PARAMETER IN THE RUNG WIDENS A WORD (ADR 0219 item 5, holdsWide and big.go's widenAtCall): math/big's Sign(n) of a
// word n, in a function holding nothing past the word, is the host's Sign of big-of(n). Under ir.PlantHostBigUnwidened no rung
// runs and n reaches a `big` parameter as an int (W5), as before.
func TestAHostsBigParameterWidensAWord(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "sign.oro")
	if err := os.WriteFile(src, []byte(`use go
use go/os
use go/math/big/Int as bi
use go/fmt

export fn main() {
    n = len(os.Args())
    fmt.Println(bi.Sign(n), bi.Sign(-5))
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := compileWith("go", src, "", "gen", false, nil); err != nil {
		t.Fatalf("Sign of a word: %v; want it compiled, the word widened", err)
	}
	ir.PlantHostBigUnwidened = true
	_, err := compileWith("go", src, "", "gen", false, nil)
	ir.PlantHostBigUnwidened = false
	if err == nil || !strings.Contains(err.Error(), "W5") {
		t.Errorf("PlantHostBigUnwidened: %v; want the int at a big parameter refused by the verifier", err)
	}
}

// A BIT OPERATION KEEPS ITS BOX, IN A CLAIM TOO (golibdes-2026-12-10): `array { 255 ⊕ t[j] : … }` given where Array(0..255) is
// owed is proven: ⊕ in a claim's term is the operation, read by arith's laws as on the IR (not an uninterpreted symbol), and for
// a constant k < 2ⁿ, x ↦ x ⊕ k keeps [0, 2ⁿ). Under ir.PlantBitClaimOpaque (a symbol again) and under ir.PlantBitBoxUnread
// ([0, a + b] alone, 510) the claim does not follow.
func TestABitOperationKeepsItsBox(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "box.oro")
	if err := os.WriteFile(src, []byte(`use go/fmt

fn sum(x ∈ Array(0..255)) where len(x) == 2 { x[0] + x[1] }

export fn main() {
    t = array { 3, 250 }
    fmt.Println(sum(array { 255 ⊕ t[j] : j ∈ 0..1 }))
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := compileWith("go", src, "", "gen", false, nil); err != nil {
		t.Fatalf("a table of 255 ⊕ bytes owed Array(0..255): %v; want it proven", err)
	}
	for name, plant := range map[string]*bool{"PlantBitClaimOpaque": &ir.PlantBitClaimOpaque, "PlantBitBoxUnread": &ir.PlantBitBoxUnread} {
		*plant = true
		_, err := compileWith("go", src, "", "gen", false, nil)
		*plant = false
		if err == nil || !strings.Contains(err.Error(), "is in Array(0..255), which is not proven here") {
			t.Errorf("%s: %v; want the claim unproven", name, err)
		}
	}
}
