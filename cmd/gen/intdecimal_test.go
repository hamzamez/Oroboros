package gen

import (
	"github.com/hamzamez/oroboros/planted"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

// AN INTEGER OF ANY SIZE IS AN INTEGER (ADR 0235). What `decimal` takes, and math/big's functions, is declared by the target's name for ℤ, `big`, which the check of an argument's kind
// did not know: a text or a fraction reached the IR's verifier and was refused in its words, and `decimal(())` compiled and printed 0. A set of the host's own, big.Rat, had no kind either.
// THE PLANTED FAULTS are the two as they were.
func TestAnIntegerOfAnySizeIsAnInteger(t *testing.T) {
	refused := func(e string) string {
		_, err := onGo(t, "use go/math/big/Int as bi\nuse go/math/big/Rat as rat\nuse go/math/big\nexport fn f(n ∈ 0..9) (String) { decimal("+e+") }\n")
		if err == nil {
			return "accepted"
		}
		return err.Error()
	}
	for e, want := range map[string]string{
		`"a"`:                "in argument 1 of decimal: a string literal is String, but Int is required here",
		"()":                 "in argument 1 of decimal: () is a tuple, but Int is required here",
		"array { 1 }":        "is a table, but Int is required here",
		"2.5":                "a float literal is N, but Int is required here: a number with a fraction has a numeral for each count of places, num.decimal(x, 2)",
		"bi.Abs(true)":       "Abs: a boolean literal is Bool, but Int is required here",
		"rat.Sign(7)":        "`go/math/big`.Rat is required here, whose values only the host's functions make",
		"rat.Sign(())":       "`go/math/big`.Rat is required here, whose values only the host's functions make",
		"rat.Sign(array{1})": "`go/math/big`.Rat is required here, whose values only the host's functions make",
	} {
		if got := refused(e); !strings.Contains(got, want) {
			t.Errorf("decimal(%s): %s; want %s", e, got, want)
		}
	}
	if got := refused("bi.Abs(n - 9) + rat.Sign(big.NewRat(n, 7))"); got != "accepted" {
		t.Errorf("an integer and a Rat where each is asked: %s", got)
	}
	eval.PlantBigNoKind = true
	if got := refused("()"); got != "accepted" {
		t.Errorf("planted, decimal(()): %s; want it accepted, as it was", got)
	}
	eval.PlantBigNoKind = false
	eval.PlantHostsOwnUnsaid = true
	if got := refused("rat.Sign(7)"); !strings.Contains(got, "W5") {
		t.Errorf("planted, rat.Sign(7): %s; want the verifier's words", got)
	}
	eval.PlantHostsOwnUnsaid = false
}

// A READ OF A LITERAL TABLE IS ONE OF THE ENTRIES ITS INDEX CAN REACH, not of the whole table: t(i) ∈ hull t([a, b]) for i ∈ [a, b]. The powers of ten read at 0 were known as 1..10^18 on
// windows, where a definition is a block, and n times that left the words: num.decimal(n, 0) was 29,457 lines of LLVM, and is 2,124. THE PLANTED FAULT reads the whole table.
func TestAReadOfALiteralTableIsItsEntries(t *testing.T) {
	planted.Beside(t)
	const table = "fn pow10(k ∈ 0..18) (1..10^18) { array { 1, 10, 100, 1000, 10000, 100000, 1000000, 10000000, 100000000, 1000000000, 10000000000, 100000000000, 1000000000000,\n" +
		"    10000000000000, 100000000000000, 1000000000000000, 10000000000000000, 100000000000000000, 1000000000000000000 }[k] }\n"
	const src = table + "export fn f(n ∈ -2^53+1..2^53-1, k ∈ 0..1) (String) { p = pow10(k); decimal(n * p) }\n" // of a k known here, the call is its value
	big := func() bool {
		code, err := surfaceGen(t, "windows", map[string]string{"p.oro": src})
		if err != nil {
			t.Fatal(err)
		}
		return strings.Contains(code, "i128") || strings.Contains(code, "nat.")
	}
	if big() {
		t.Error("n times one of a table's first two entries, 1 and 10, left the word")
	}
	claim := func(i, r string) error {
		_, err := surfaceGen(t, "windows", map[string]string{"p.oro": "export fn f(i ∈ " + i + ") (" + r + ") { array { 100, 1, 2, 100 }[i] }\n"})
		return err
	}
	if err := claim("1..2", "1..2"); err != nil {
		t.Errorf("entries 1 and 2 are 1 and 2: %v", err)
	}
	if claim("1..2", "1..1") == nil || claim("0..2", "1..2") == nil || claim("1..3", "1..2") == nil {
		t.Error("a claim that leaves an entry out was accepted")
	}
	// a table written after is no literal: its entry is what was stored
	if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": "export fn f(n ∈ 0..1000) (1..2) { var b := array { 1, 2 }; b[0] := n; b[0] }\n"}); err == nil {
		t.Error("a store's value was read as the literal's")
	}
	if planted.Due(t) {
		ir.PlantEntryIsTheTables, ir.PlantFitUnasked = true, true // the prover, asked the fit, knows the entries too
		defer func() { ir.PlantEntryIsTheTables, ir.PlantFitUnasked = false, false }()
		if !big() {
			t.Error("planted: the whole table read, and the product is in the word still")
		}
	}
}

// A CONSTANT'S NUMERAL IS A CONSTANT: ℤ's rendering is one text on every target (ADR 0095, 0235), so `decimal(42)` is "42" while compiling, and a number's at k places, which is written over it.
// One past the word is the code's, which asks for the integers above it. THE PLANTED FAULT leaves every one to the host.
func TestAConstantsNumeralIsAConstant(t *testing.T) {
	code := func(target, e string) string {
		out, err := surfaceGen(t, target, map[string]string{"p.oro": "use io\nuse num\nexport fn f() (String) { " + e + " }\n"})
		if err != nil {
			t.Fatalf("%s on %s: %v", e, target, err)
		}
		return out
	}
	for _, tg := range []string{"go", "js", "java"} {
		for e, want := range map[string]string{"decimal(42)": `"42"`, "decimal(0 - 7)": `"-7"`, `decimal(1) ++ "/" ++ decimal(3)`: `"1/3"`, "num.decimal(1 ÷ 8, 2)": `"0.12"`} {
			if got := code(tg, e); !strings.Contains(got, want) {
				t.Errorf("%s on %s: want the text %s\n%s", e, tg, want, got)
			}
		}
	}
	if got := code("go", "decimal(2^70)"); !strings.Contains(got, "SetString(") {
		t.Errorf("2^70 past the word: want Go's constant of any size\n%s", got)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantNumeralAtRunTime = true
	defer func() { eval.PlantNumeralAtRunTime = false }()
	if got := code("go", "decimal(42)"); strings.Contains(got, `"42"`) {
		t.Errorf("planted: the numeral is a constant still\n%s", got)
	}
}

// A LIBRARY FILE'S BLOCK CLOSES INTO THE FILE'S MODULE (ADR 0166). It closed into the program: what followed a block in a library file was dropped in silence, and the file's `pub` reached no module,
// which then hid nothing; and compiled alone, its block had a name of its own, so the file that names its child was read twice. Seen first in lib/int.oro, the first library file with a block.
// THE PLANTED FAULTS are the two as they were.
func TestALibraryFilesBlockClosesIntoIt(t *testing.T) {
	const lib = "fn hidden(n ∈ 0..9) (Int) { n + 1 }\nmodule inner {\n    pub fn twice(n ∈ 0..9) (Int) { n * 2 }\n}\npub fn after(n ∈ 0..9) (Int) { hidden(n) }\n"
	use := func(e string) error {
		_, err := surfaceGen(t, "go", map[string]string{"lb.oro": lib, "p.oro": "use lb\nuse lb/inner\nexport fn f(n ∈ 0..9) (Int) { " + e + " }\n"})
		return err
	}
	if err := use("lb.after(n) + inner.twice(n)"); err != nil {
		t.Errorf("what follows a block is the file's: %v", err)
	}
	if err := use("lb.hidden(n)"); err == nil || !strings.Contains(err.Error(), "does not make it `pub`") {
		t.Errorf("a private name of a file with a block: %v; want it refused", err)
	}
	core.PlantBlockClosesToRoot = true
	if err := use("lb.after(n)"); err == nil {
		t.Error("planted: what follows the block is found still")
	}
	core.PlantBlockClosesToRoot = false
	alone := func() error {
		dir := t.TempDir()
		return run("../../targets", "../../lib/int.oro", "go", filepath.Join(dir, "p.go"), "", "../../lib", false, "")
	}
	if err := alone(); err != nil {
		t.Errorf("lib/int.oro compiled alone: %v", err)
	}
	core.PlantEntryBlocksAbsolute = true
	defer func() { core.PlantEntryBlocksAbsolute = false }()
	if err := alone(); err == nil {
		t.Error("planted: a compiled library's block by its own name alone, and the file is not read twice")
	}
}
