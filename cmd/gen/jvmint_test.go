package main

import (
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir/java"
)

// THE JVM'S `int` IS CHOSEN BY A CUT (docs/jvmint-research.md): a value whose range is `int`'s is held where its uses are. The
// sign c = x >> 62, in {−1, 0}, feeds only `long` arithmetic, so it is a `long` and nothing narrows it; the loop's counter i
// indexes a table, so it stays an `int` and the index takes no cast. With PlantIntByRange, the rule before the cut, c is an
// `int` again, `(int)` narrowed and widened back.
func TestTheJVMsIntIsChosenByACut(t *testing.T) {
	const src = "export fn sum(t ∈ Array(-2^40..2^40)) (Int) {\n" +
		"    loop i = 0, s = 0 {\n        i < len(t) -> again(i + 1, s + t[i])\n        else -> s\n    }\n}\n\n" +
		"export fn signed(x ∈ -2^62..2^62) (Int) {\n    c = x >> 62\n    x + c * 3\n}\n"
	gen := func() string {
		code, err := surfaceGen(t, "java", map[string]string{"p.oro": src})
		if err != nil {
			t.Fatal(err)
		}
		return code
	}
	narrowed := regexp.MustCompile(`final int v\d+ = \(int\)`)
	method := func(code, name string) string {
		i := strings.Index(code, name+"(")
		if i < 0 {
			t.Fatalf("no %s in %s", name, code)
		}
		if j := strings.Index(code[i+1:], "public static"); j >= 0 {
			return code[i : i+1+j]
		}
		return code[i:]
	}
	code := gen()
	if sig := method(code, "genSigned"); narrowed.MatchString(sig) {
		t.Errorf("the sign feeds only long arithmetic: want no int narrowed, got\n%s", sig)
	}
	if sum := method(code, "genSum"); !regexp.MustCompile(`int v\d+ = 0`).MatchString(sum) ||
		strings.Contains(sum, "[(int)") {
		t.Errorf("the counter indexes a table: want an int, no cast at the index, got\n%s", sum)
	}
	java.PlantIntByRange = true
	defer func() { java.PlantIntByRange = false }()
	if code := gen(); !narrowed.MatchString(method(code, "genSigned")) {
		t.Errorf("with PlantIntByRange, the sign should be an int narrowed again, so the witness can fail:\n%s", code)
	}
}
