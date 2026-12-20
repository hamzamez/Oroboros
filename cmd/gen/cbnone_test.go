package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A CALLBACK'S RESULT FLOWS INTO ITS CLAIM'S (ADR 0190 item 2): a λ at WalkDir answering only 'none answers the host's nil,
// Option(error)'s absent point, which has no type but the one its claim demands. Planted: ir.PlantClaimResultUndemanded
// leaves the result undemanded, and the Go printer writes `return 0` in a func returning error, a program Go refuses.
func TestACallbacksNoneIsItsClaimsAbsentPoint(t *testing.T) {
	const src = "use io\nuse go/path/filepath as fp\nuse result\n\nexport fn main() {\n" +
		"    r = fp.WalkDir(\"x\", fn(p, d, err) { 'none })\n" +
		"    case r { result.'ok(u) -> io.print_int(1); result.'err(e) -> { ignore(e); io.print_int(0) } }\n}\n"
	// the callback's body, `func(…) error { … }`, not main's own `return 0`
	callback := func(code string) string {
		i := strings.Index(code, ") error {")
		if i < 0 {
			return ""
		}
		j := strings.Index(code[i:], "\n\t}")
		if j < 0 {
			return code[i:]
		}
		return code[i : i+j]
	}
	code, err := onGo(t, src)
	if b := callback(code); err != nil || !strings.Contains(b, "return nil") {
		t.Fatalf("a callback answering 'none: want `return nil`, got %v\n%s", err, code)
	}
	ir.PlantClaimResultUndemanded = true
	code, err = onGo(t, src)
	ir.PlantClaimResultUndemanded = false
	if err == nil && strings.Contains(callback(code), "return nil") {
		t.Errorf("ir.PlantClaimResultUndemanded: still `return nil`, so this test cannot see the demand")
	}
}
