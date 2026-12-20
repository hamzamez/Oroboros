package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/emit"
)

// A TARGET'S FORMER IS A STATIC FUNCTION FROM SETS (ADR 0220 item 4): `set Constructor(H) = host "func() ${H}"` in go/hash,
// a module, applied in a header (`h ∈ Constructor(H)` under a static H, `(Constructor(SHA3))`), in an alias
// (`set Factory = Constructor(Hash)`), and spelled by filling its template with its arguments' spellings. A generic HKDF over
// SHA3-256 compiles to Go's own call, and a value of Factory a Go variable must declare is `func() hash.Hash`. Planted: a
// former in a module refused, as before; a former's name unresolved in an alias, which then spells nothing.
func TestATargetsFormerIsAStaticFunction(t *testing.T) {
	const generic = "use io\nuse go\nuse result\nuse go/crypto/hkdf\nuse go/crypto/sha3\nuse go/encoding/hex\n\nexport fn main() {\n" +
		"    case hkdf.Key(sha3.SHA3)(sha3.New256Func(), array { 1, 2, 3 }, array { 4, 5 }, \"info\", 16) {\n" +
		"        result.'ok(b) -> io.print_line(go.text(hex.EncodeToString(b)))\n" +
		"        result.'err(e) -> { ignore(e); io.print_line(\"err\") }\n    }\n}\n"
	const chosen = "use io\nuse go\nuse result\nuse go/hash\nuse go/crypto/hkdf\nuse go/crypto/sha256\nuse go/encoding/hex\n\n" +
		"export fn main(n ∈ 0..9) {\n    h = if n > 4 { sha256.NewFunc() } else { sha256.NewFunc() }\n" +
		"    case hkdf.Key(hash.Hash)(h, array { 1, 2, 3 }, array { 4, 5 }, \"info\", 16) {\n" +
		"        result.'ok(b) -> io.print_line(go.text(hex.EncodeToString(b)))\n" +
		"        result.'err(e) -> { ignore(e); io.print_line(\"err\") }\n    }\n}\n"
	code, err := onGo(t, generic)
	if err != nil || !strings.Contains(code, "(sha3.New256)") || !strings.Contains(code, "hkdf.Key(") {
		t.Fatalf("HKDF generic over SHA3-256: want Go's call at sha3.New256, got %v\n%s", err, code)
	}
	code, err = onGo(t, chosen)
	if err != nil || !strings.Contains(code, " func() hash.Hash") {
		t.Fatalf("a Factory a variable declares: want func() hash.Hash, got %v\n%s", err, code)
	}
	emit.PlantFormerUnresolved = true
	code, err = onGo(t, chosen)
	emit.PlantFormerUnresolved = false
	if err == nil && strings.Contains(code, " func() hash.Hash") {
		t.Errorf("emit.PlantFormerUnresolved: the alias still spells func() hash.Hash, so this test cannot see its former resolved")
	}
	emit.PlantModuleFormerRefused = true
	_, err = onGo(t, generic)
	emit.PlantModuleFormerRefused = false
	if err == nil {
		t.Errorf("emit.PlantModuleFormerRefused: a former in a module still loads, so this test cannot see it accepted")
	}
}
