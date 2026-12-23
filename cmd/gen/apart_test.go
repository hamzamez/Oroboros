package gen

import (
	"strings"
	"testing"
)

// R_T IS NOT IN THE PROGRAM'S SIGNATURE (ADR 0161): a use of a target's
// representation operator with no definition is not bound, in the same words on a
// target that holds the name and on one that does not.
func TestARealizationIsNotBoundInAProgram(t *testing.T) {
	t.Parallel()
	const src = "use io\n\nexport fn main() { io.print_line(decimal(big_of(5))) }\n"
	for _, target := range []string{"go", "js", "java", "windows"} {
		_, err := surfaceGen(t, target, map[string]string{"p.oro": src})
		if err == nil || !strings.Contains(err.Error(), "big_of is not bound") {
			t.Errorf("%s: a bare big_of should not be bound: %v", target, err)
		}
	}
}

// A DEFINITION KEPT AS A FUNCTION IS THE PROGRAM'S, and an entry point keeps the
// host name the program wrote. Kept under its own spelling it would be an OCall
// of `big-mod`, which the representation passes read as the target's.
func TestADefinitionOfARealizationsNameIsFresh(t *testing.T) {
	t.Parallel()
	kept := "fn big_mod(x ∈ 0..1000) (0..2000) {\n" +
		"    loop s = x, i = 0 {\n        i < 3 -> again(s + 1, i + 1)\n        else -> s\n    }\n}\n\n" +
		"export fn run(n ∈ 0..100) (0..20000) {\n"
	for i := 0; i < 9; i++ {
		kept += "    a" + string(rune('0'+i)) + " = big_mod(n + " + string(rune('0'+i)) + ")\n"
	}
	kept += "    a0 + a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8\n}\n"
	out, err := surfaceGen(t, "windows", map[string]string{"p.oro": kept})
	if err != nil {
		t.Fatal(err)
	}
	// kept by the old compiler as big_mod#own; outlined by the evaluator as big_mod~own~<its hash>, the fresh symbol's # spelled ~
	if !strings.Contains(out, `define`) || !strings.Contains(out, `big_mod#own`) && !strings.Contains(out, `big_mod~own~`) {
		t.Errorf("big_mod should be kept under its fresh symbol:\n%s", out)
	}
	const entry = "export fn big_mod(a ∈ 0..100) (0..100) { a }\n"
	for target, name := range map[string]string{"go": "GenBigMod", "windows": "gen_big_mod"} {
		out, err := surfaceGen(t, target, map[string]string{"p.oro": entry})
		if err != nil || !strings.Contains(out, name) || strings.Contains(out, "own") {
			t.Errorf("%s: the entry point should be %s: %v\n%s", target, name, err, out)
		}
	}
}
