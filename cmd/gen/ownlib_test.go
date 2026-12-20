package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/emit"
)

// A TARGET'S TERM IS OVER THE TARGET'S OWN MODULES (ADR 0161; emit/target.go's OwnLibs): `==` at a table is `eq.of_table` where the host's own equality is not its, a
// declaration that may fail answers `result`'s variant, and the program's folder is searched for neither. A file eq.oro beside a program was its `==`: two tables that
// differ were the same, on windows whatever they held and on Go past the word.
func TestATargetsTermIsItsOwnLibrarys(t *testing.T) {
	const words = "fn mk(n ∈ 1..9) (Array(0..99)) { alloc(array { n + k : k ∈ 0..4 }) }\nexport fn f(n ∈ 1..9, m ∈ 1..9) (Bool) { mk(n) == mk(m) }\n"
	const big = "fn mk(n ∈ 1..9, m ∈ 2..9) (Array(Int)) { alloc(array { m ^ (n * 10 + k) : k ∈ 0..4 }) }\nexport fn f(n ∈ 1..9, m ∈ 2..9) (Bool) { mk(n, 7) == mk(n, m) }\n"
	const opens = "use go/os\nuse result\nexport fn f(s ∈ String) (Int) { case os.ReadFile(s) { result.'ok(b) -> len(b); result.'err(e) -> 0 } }\n"
	for _, c := range []struct{ what, target, file, theirs, src string }{
		{"words", "windows", "eq.oro", "pub fn of_table(a ∈ Array(Int), b ∈ Array(Int)) (Bool) { len(a) >= 0 || len(b) >= 0 }\n", words},
		{"past the word", "go", "eq.oro", "pub fn of_table(a ∈ Array(Int), b ∈ Array(Int)) (Bool) { len(a) >= 0 || len(b) >= 0 }\n", big},
		{"a module of another sort", "go", "eq.oro", "pub fn other(a ∈ Int) (Int) { a }\n", big},
	} {
		alone, err := surfaceGen(t, c.target, map[string]string{"p.oro": c.src})
		if err != nil {
			t.Fatalf("%s: %v", c.what, err)
		}
		if beside, err := surfaceGen(t, c.target, map[string]string{"p.oro": c.src, c.file: c.theirs}); err != nil || beside != alone {
			t.Errorf("%s: beside a file %s the program is another: %v", c.what, c.file, err)
		}
		emit.PlantProgramsLibFirst = true
		beside, err := surfaceGen(t, c.target, map[string]string{"p.oro": c.src, c.file: c.theirs})
		emit.PlantProgramsLibFirst = false
		if err == nil && beside == alone {
			t.Errorf("%s: with the program's folder searched first %s changes nothing, so this test cannot fail", c.what, c.file)
		}
	}
	// the program's own module stays the program's
	if code, err := surfaceGen(t, "go", map[string]string{"p.oro": "use eq\nexport fn f(n ∈ 0..9) (Int) { eq.twice(n) }\n", "eq.oro": "pub fn twice(a ∈ 0..9) (Int) { a * 2 }\n"}); err != nil || !strings.Contains(code, "* 2") {
		t.Errorf("a program's own eq: %v\n%s", err, code)
	}
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": opens}); err != nil {
		t.Errorf("a declaration's variant: %v", err)
	}
}
