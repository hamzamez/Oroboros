package eval_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/eval"
	"oroboros/ir"
)

// golibcbc-2026-12-09's two rules, each by the program that needed it:
//
//   - A REMAINDER OF UNKNOWNS IS A FUNCTION OF THEM: CryptBlocks owes len(src) % modes(m) == 0, and a guard
//     `len(p) % BlockSize(m) == 0`, with BlockSize's `ensure r == modes(self)`, establishes it, the two remainders one value by
//     congruence. PlantQuotientOpaque keys each by its text, and the guard proves nothing.
//   - A PURE CALL THAT KEEPS NOTHING GIVES ITS TABLE BACK: hex.EncodeToString states `ensure src' ↦ _` and purity says src' ==
//     src, so a buffer read by it twice is the program's still. PlantPureNotUnwritten asks a pure declaration for the claim the
//     loader refuses it, and the second read is refused as a use after the buffer was handed on.
func TestAGuardOwesARemainderAndAPureCallGivesBack(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "cbc.oro")
	if err := os.WriteFile(src, []byte(`use go/crypto/aes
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
        fmt.Println(hex.EncodeToString(c), hex.EncodeToString(c))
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
// of ⊕s at hex.EncodeToString is proven a byte table by the IR's interval of ⊕ (two bytes give a byte), where the rule's formula
// held ⊕ as a symbol of no law. PlantRuleClaimedAsFormula owes the formula, and the claim is refused.
func TestARulesExtensionIsWhatAHostIsOwed(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "xor.oro")
	if err := os.WriteFile(src, []byte(`use go/encoding/hex
use go/fmt

export fn main() {
    msg = utf8_encode("a message")
    fmt.Println(hex.EncodeToString(array { msg[j] ⊕ 64 : j ∈ 0..len(msg) - 1 }))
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

// A PURE CALL'S NEW ANSWER IS NO WINDOW (ir/window.go, ADR 0191): bytes.Clone of a Buffer's window claims its answer new,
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
	eval.PlantArmLengthUnread = true
	_, err := compileWith("go", src, "", "gen", false, nil)
	eval.PlantArmLengthUnread = false
	if err == nil || !strings.Contains(err.Error(), "UNSIGNED word") {
		t.Errorf("PlantArmLengthUnread: %v; want the size refused, held in the unsigned word", err)
	}
}
