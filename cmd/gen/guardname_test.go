package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A GUARD'S FACT IS OF THE VALUE, however often the program writes it (guardname-2026-12-24): len(a) read again is the len(a) the guard read, and a[0:n] made again the a[0:n] it asked.
func guardAsk(t *testing.T, header, body string) error {
	t.Helper()
	_, err := surfaceGen(t, "go", map[string]string{"p.oro": "export fn f(n ∈ 0..75, a ∈ Array(0..255), b ∈ Array(0..255)) " + header + " { " + body + " }\n"})
	return err
}

func TestAGuardOfALengthIsOfEachReadOfIt(t *testing.T) {
	planted.Beside(t)
	const rest = "array { a[n + i] : i ∈ 0..len(a) - n - 1 }"
	yes := [][2]string{
		{"(r ∈ Array(0..255))", "if n <= len(a) { " + rest + " } else { a }"},
		{"(r ∈ Array(0..255))", "if n > len(a) { a } else { " + rest + " }"},
		{"(r ∈ Array(0..255)) where n <= len(a)", rest},
		{"(r ∈ String)", `if n > len(a) { "" } else { if utf8_valid(a[n:len(a)]) { utf8_decode(a[n:len(a)]) } else { "?" } }`},
	}
	for _, p := range yes {
		if err := guardAsk(t, p[0], p[1]); err != nil {
			t.Errorf("%s { %s }: %v", p[0], p[1], err)
		}
	}
	// another table's length, and a guard one too weak: what is said of one value is of no other
	for _, p := range [][2]string{
		{"(r ∈ Array(0..255))", "if n <= len(a) + 1 { " + rest + " } else { a }"},
		{"(r ∈ Array(0..255))", "if n <= len(b) { " + rest + " } else { a }"},
		{"(r ∈ Array(0..255)) where n <= len(b)", rest},
	} {
		if err := guardAsk(t, p[0], p[1]); err == nil || !strings.Contains(err.Error(), "below 0") {
			t.Errorf("%s { %s }: want a size below 0 refused, got %v", p[0], p[1], err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantComputedAgainApart, ir.PlantSizeUnasked = true, true // a size is asked of the prover too
	defer func() { ir.PlantComputedAgainApart, ir.PlantSizeUnasked = false, false }()
	for _, p := range yes {
		if err := guardAsk(t, p[0], p[1]); err == nil {
			t.Errorf("planted, and %s { %s } is accepted still", p[0], p[1])
		}
	}
}

func TestAGuardOfASegmentIsKnown(t *testing.T) {
	planted.Beside(t)
	const head = "(r ∈ String)"
	yes := []string{
		`if n <= len(a) && utf8_valid(a[0:n]) { utf8_decode(a[0:n]) } else { "?" }`,
		`if 80 <= len(a) && 3 <= n && utf8_valid(a[0:n]) { utf8_decode(a[0:n]) } else { "?" }`,
	}
	for _, p := range yes {
		if err := guardAsk(t, head, p); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
	// a segment of another place, of another table, and one asked by an `||`, which says nothing of it
	for _, p := range []string{
		`if 1 <= n && n <= len(a) && utf8_valid(a[0:n]) { utf8_decode(a[1:n]) } else { "?" }`,
		`if n <= len(a) && n <= len(b) && utf8_valid(b[0:n]) { utf8_decode(a[0:n]) } else { "?" }`,
		`if n <= len(a) { if n == 3 || utf8_valid(a[0:n]) { utf8_decode(a[0:n]) } else { "?" } } else { "?" }`,
	} {
		if err := guardAsk(t, head, p); err == nil || !strings.Contains(err.Error(), "does not follow here") {
			t.Errorf("%s: want it refused, got %v", p, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantTwinNamedApart = true
	defer func() { ir.PlantTwinNamedApart = false }()
	for _, p := range yes {
		if err := guardAsk(t, head, p); err == nil {
			t.Errorf("planted, and %s is accepted still", p)
		}
	}
}
