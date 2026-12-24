package ir_test

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// AN APPLIED SET READS BACK (ir/types.go's TypeText; totp-2026-12-21): totp's HMAC is keyed by sha1's New as a value, of the set
// hash.factory, which is `go/hash.constructor(go/hash.Hash)`, a set applied to a set. Written bare, the reader took its spelling for a
// name and a list, and the check's round trip failed. Written as the string it is, as a host struct's type, it reads back.
// THE PLANTED FAULT writes it bare again.
func TestAnAppliedSetReadsBack(t *testing.T) {
	planted.Beside(t)
	roundTrip := func() error {
		p, _, err := finalText("../examples/crypto/totp.oro", "go")
		if err != nil {
			return err
		}
		text := ir.Print(p)
		if !strings.Contains(text, "constructor(") {
			t.Fatal("totp's text no longer has an applied set")
		}
		q, err := ir.Read(text)
		if err != nil {
			return err
		}
		if again := ir.Print(q); again != text {
			t.Errorf("totp's text read back prints otherwise")
		}
		return nil
	}
	if err := roundTrip(); err != nil {
		t.Errorf("totp's text does not read back: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantAppliedSetBare = true
	err := roundTrip()
	ir.PlantAppliedSetBare = false
	if err == nil {
		t.Error("with the applied set written bare: want the text not to read back, the test sees nothing")
	}
}
