package gen

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A ROUNDING'S BRACES IN A TAIL MAY JUMP (ADR 0328): round(S) { again(a, b) } is again(round(S) { a }, round(S) { b }), and so through a name, a choice, a case of a sum, a `var` and a rounding within it. Each program is held to
// the same one with a rounding around each value and none around a jump, by the text of its code.
func TestARoundingMayJump(t *testing.T) {
	planted.Beside(t)
	head := "export fn f(n ∈ 0..9, a ∈ F64) (F64) where 0 <= a && a <= 1 { loop i = 0, s = 0.0 { i >= n -> s; else -> "
	word := "export fn f(n ∈ 0..9, a ∈ F64) (F64) where 0 <= a && a <= 1 { loop i = 0, s = 0.0 { i >= n -> round(F64) { s }; else -> "
	cases := []struct{ what, in, out string }{
		{"a jump", "round(F64) { again(i + 1, s * 0.5 + a) }", "again(i + 1, round(F64) { s * 0.5 + a })"},
		{"a name before it", "round(F64) { y = s * a; again(i + 1, y * 0.5 + 1) }", "{ y = round(F64) { s * a }; again(i + 1, round(F64) { y * 0.5 + 1 }) }"},
		{"a choice", "round(F64) { if s * a > 0.5 { again(i + 1, s * 0.25) } else { s + a } }",
			"if round(F64) { s * a } > 0.5 { again(i + 1, round(F64) { s * 0.25 }) } else { round(F64) { s + a } }"},
		{"a case", "round(F64) { case i % 2 { 0 -> again(i + 1, s * 0.5); else -> again(i + 1, s * 0.5 + a) } }",
			"case i % 2 { 0 -> again(i + 1, round(F64) { s * 0.5 }); else -> again(i + 1, round(F64) { s * 0.5 + a }) }"},
		{"a var", "round(F64) { var c := s * 0.5; c := c + a; again(i + 1, c * 0.5) }",
			"{ var c := round(F64) { s * 0.5 }; c := round(F64) { c + a }; again(i + 1, round(F64) { c * 0.5 }) }"},
		{"a rounding within it", "round(F64) { round(F64) { again(i + 1, s * 0.5 + a) } }", "again(i + 1, round(F64) { s * 0.5 + a })"},
		{"a branch of an if", "if a > 0.5 { round(F64) { again(i + 1, s * 0.5) } } else { round(F64) { again(i + 1, s * 0.25) } }",
			"if a > 0.5 { again(i + 1, round(F64) { s * 0.5 }) } else { again(i + 1, round(F64) { s * 0.25 }) }"},
	}
	for _, target := range []string{"go", "windows", "browser", "java"} {
		for _, c := range cases {
			in, err := surfaceGen(t, target, map[string]string{"p.oro": head + c.in + " } }\n"})
			if err != nil {
				t.Errorf("%s, %s: %v", target, c.what, err)
				continue
			}
			out, err := surfaceGen(t, target, map[string]string{"p.oro": word + c.out + " } }\n"})
			if err != nil {
				t.Errorf("%s, %s, with each value rounded: %v", target, c.what, err)
			} else if numberless(in) != numberless(out) {
				t.Errorf("%s, %s: the two are not one code:\n%s\n%s", target, c.what, in, out)
			}
		}
	}
	for _, c := range []struct{ what, body, says string }{
		{"as an operand", "1 + round(F64) { again(i + 1, s) }", "again"},
		{"and goes on after it", "round(F64) { again(i + 1, s) } + 1", "stands only where a tail may"},
		{"with one argument of two", "round(F64) { again(i + 1) }", "again"},
	} {
		if _, err := surfaceGen(t, "go", map[string]string{"p.oro": head + c.body + " } }\n"}); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("a jump %s: %v", c.what, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	src := map[string]string{"p.oro": head + cases[0].in + " } }\n"}
	core.PlantRoundingNeverJumps = true
	_, err := surfaceGen(t, "go", src)
	core.PlantRoundingNeverJumps = false
	if err == nil || !strings.Contains(err.Error(), "its body does not jump") {
		t.Errorf("PlantRoundingNeverJumps: %v", err)
	}
	core.PlantRoundedTailUnrounded = true
	_, err = surfaceGen(t, "go", src)
	core.PlantRoundedTailUnrounded = false
	if err == nil {
		t.Error("PlantRoundedTailUnrounded: a jump's sums that nobody rounds are doubles all the same")
	}
}

// numberless is a program's text with its variables and labels numbered as they appear: the values that no code is left of have numbers too.
func numberless(s string) string {
	seen := map[string]string{}
	return regexp.MustCompile(`(\bv|\.[a-z]+)[0-9]+\b`).ReplaceAllStringFunc(s, func(n string) string {
		if seen[n] == "" {
			seen[n] = fmt.Sprintf("%s#%d", strings.TrimRight(n, "0123456789"), len(seen))
		}
		return seen[n]
	})
}
