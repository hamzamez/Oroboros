package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A HOST'S INTEGER OF ANY SIZE IS AN INTEGER TO THE LOGIC, and its being answered asks for the rung that holds it (ir/prove.go isZ, ir/builder.go
// holdsWide; golibecdsa-2026-12-12). A guard on it is a fact under it; nothing else is known of it; and a program whose one integer past the
// word is the host's compares it there.
func TestAHostsBigIsAnIntegerToTheLogic(t *testing.T) {
	gen := func(body string) error {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": "use go/math/big/Int as bi\nfn need(p ∈ Int) (Int) where p > 0 { 7 mod p }\n" +
			"export fn f(b ∈ Array(0..255)) (Bool) {\n    p = bi.SetBytes(b)\n    " + body + "\n}\n"})
		return err
	}
	const guarded, bare = "if p > 0 { need(p) == 1 } else { false }", "p > 0"
	for _, body := range []string{guarded, bare, "p mod 7 == 1", "p == bi.SetBytes(b)", "if p > 5 { assert 2 * p > 11; true } else { false }"} {
		if err := gen(body); err != nil {
			t.Errorf("%s: %v", body, err)
		}
	}
	for body, want := range map[string]string{
		"need(p) == 1":                                   "> 0, which does not follow here",
		"assert p <= 2^63 - 1; true":                     "does not follow at its point: p <= 9223372036854775807",
		"if p > 5 { assert p > 6; true } else { false }": "does not follow at its point: p > 6",
	} {
		if err := gen(body); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: want %q, got %v", body, want, err)
		}
	}
	ir.PlantBigNoInteger = true
	if err := gen(guarded); err == nil || !strings.Contains(err.Error(), "> 0, which does not follow here") {
		t.Errorf("with a host's integer no integer, want the guarded call refused, got %v", err)
	}
	ir.PlantBigNoInteger = false
	ir.PlantHostBigResultUnasked = true
	defer func() { ir.PlantHostBigResultUnasked = false }()
	if err := gen(bare); err == nil || !strings.Contains(err.Error(), "W5") {
		t.Errorf("with the rung unasked, want the verifier's W5, got %v", err)
	}
}
