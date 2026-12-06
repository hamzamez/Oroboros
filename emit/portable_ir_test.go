package emit_test

import (
	"regexp"
	"strings"
	"testing"

	"oroboros/emit"
)

// Each program here is printed by the compiler that ships (compiledCode), its target with its library layers.

// THE TOTALISATION, EMITTED, ON THE HOST THAT SIGNALS FAILURE BY THROWING.
//
// A fallible host call is a partial map `A ⇀ B`, which is a total `A → B + E`.
// No host gives the coproduct: Go gives a product plus a convention and Node
// throws. So the target declares the CALL that produces the pair and the
// DISCRIMINATOR that reads it, and the compiler learns nothing about exceptions
// — which is what this checks, on the emitted text.
func TestJavaScriptEmitsTheTotalisationAndItsImport(t *testing.T) {
	out, err := compiledCode(t, "node", `use os
use result
export fn main() (Int) { case os.ReadFile("f") { result.'ok(src) -> len(src); result.'err(k) -> 0 } }`)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`let v\d+`, `try \{`, `fs\.readFileSync`, `catch \(e\)`, `=== null`,
	} {
		if !regexp.MustCompile(want).MatchString(out) {
			t.Errorf("missing %s in:\n%s", want, out)
		}
	}
	// THE IMPORT IS THE OTHER HALF, and it is the half this backend did not
	// have: an `import` is a field Go, Java and x86 all honour and JavaScript
	// dropped, because no target file for this host had ever declared one.
	if !emit.JSImports["node:fs"] {
		t.Error("the declaration's import \"node:fs\" was dropped")
	}
	if got := emit.JSImportAlias("node:fs"); got != "fs" {
		t.Errorf("the alias of node:fs is fs, got %q", got)
	}
}

// AND AN IMPORT IS RECORDED WHEREVER A HOST CALL IS RESOLVED, not only on the
// several-results path: a single-result call, one import, no continuation. The
// old test added a Node declaration by hand (`path.join()`), the shape that had
// emitted a ReferenceError; no declaration of Node's has that shape today, so it
// is asked of Go's `utf8.Valid`, one result, one import, through the printers'
// one import rule.
func TestASingleResultPrimKeepsItsImport(t *testing.T) {
	out, err := compiledCode(t, "go", "use go/unicode/utf8\nexport fn main(b ∈ Array(0..255)) (Bool) { utf8.Valid(b) }\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "utf8.Valid(") || !emit.Imports["unicode/utf8"] {
		t.Errorf("a single-result call dropped its import \"unicode/utf8\" (%v):\n%s", emit.Imports, out)
	}
	goBuilds(t, map[string]string{"main": out})
}

// THE SAME CALL ON THE HOST WHERE FAILURE IS IN THE TYPES, and a file's bytes
// held as the host gives them.
//
// `Files.readAllBytes` gives a `byte[]` and the JVM's byte is SIGNED. Until ADR
// 0083 the element 0..255 was a `short[]` and this cell copied every file into
// one; now a byte holds 0..255 read `b & 0xFF`, so the destination is the
// host's own array, and no copy loop is emitted.
func TestJavaEmitsDeclaredDestinationsAndTheWidening(t *testing.T) {
	out, err := compiledCode(t, "java", `use os
use result
export fn main() (Int) { case os.ReadFile("f") { result.'ok(src) -> len(src); result.'err(k) -> 0 } }`)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`byte\[\] v\d+`, // the host's own array, read unsigned (ADR 0083)
		`Files\.readAllBytes`, `catch \(`,
	} {
		if !regexp.MustCompile(want).MatchString(out) {
			t.Errorf("missing %s in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "short[]") || strings.Contains(out, "for (int $oroI") {
		t.Errorf("a file's bytes were copied:\n%s", out)
	}
}

// A NARROWED LOOP VARIABLE TAKES A CAST ON ITS INITIALISER.
//
// Narrowing is decided per loop, so an INNER loop can narrow while the outer
// does not — and the inner's initial value is computed from the outer's
// variable, which is then a `long` assigned to an `int`. javac calls it
// "possible lossy conversion" and refuses the file; nothing else would see it.
// monotone-2026-08-27 closed the half where the inner loop's EXITS are read;
// this is the half where its ENTRY is written.
//
// Found by the first program with a nested scanner to reach this host —
// examples/io/freq.oro's word scanner — which is the argument for programs over
// construct suites arriving again.
func TestANarrowedLoopInitialiserIsCast(t *testing.T) {
	out, err := compiledCode(t, "java", `fn word_end(s, i) {
    loop j = i + 1 {
        j >= len(s) -> j
        s[j] == 32 -> j
        else -> again(j + 1)
    }
}
export fn scan(s ∈ Array(0..255)) (Int) where len(s) < 1000 {
    loop i = 0, n = 0 {
        i >= len(s) -> n
        else -> { ni = word_end(s, i); again(ni, if ni > i { 1 } else { 0 }) }
    }
}`)
	if err != nil {
		t.Fatal(err)
	}
	// The property, stated rather than spelled: every `int` local whose
	// initialiser mentions a `long` local carries a cast. Checking it directly
	// is what makes the test survive a change of variable names.
	longs := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(strings.TrimSpace(line))
		if len(f) >= 4 && f[0] == "long" && f[2] == "=" {
			longs[f[1]] = true
		}
		if len(f) >= 4 && f[0] == "int" && f[2] == "=" {
			rhs := strings.Join(f[3:], " ")
			for l := range longs {
				if strings.Contains(rhs, l) && !strings.Contains(rhs, "(int)") {
					t.Errorf("a narrowed initialiser reads the wide %s "+
						"without a cast: %s", l, strings.TrimSpace(line))
				}
			}
		}
	}
	// The anti-vacuity guard. Refusing to narrow is always safe, so a test that
	// only ever saw wide locals would pass forever while checking nothing.
	if !strings.Contains(out, "int ") || len(longs) == 0 {
		t.Skipf("neither shape present; this test needs one narrow and one wide "+
			"local to mean anything:\n%s", out)
	}
}

// A BUFFER NOBODY WRITES TO TAKES ITS ELEMENT TYPE FROM THE HOST CALL IT IS
// PASSED TO, because the host is the thing that reads it.
//
// A scratch buffer handed to a host with no store anywhere has nothing in the
// program to say its element, and it came out `[]int`, which the host does not
// take. Found on the first program to call a GENERATED Go method.
//
// The rule is consulted ONLY where the stores decide nothing, and the control
// below is that half: a buffer the program writes into keeps what its stores
// give it, and where the host's declaration fixes a byte while a store puts
// 100000 in it, that is refused at the call (ADR 0170, Theorem D′'s premise).
func TestAnUnwrittenBufferTakesTheHostsDeclaredElement(t *testing.T) {
	got, err := compiledCode(t, "go", `use os
use result
export fn f() (Int) {
    var b := array { 0 : _ ∈ 0..7 }
    case os.WriteFile("x", b) { result.'ok(u) -> 0; result.'err(k) -> 1 }
}`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "make([]byte, 8)") && !strings.Contains(got, "[]byte") {
		t.Errorf("a buffer only the host reads takes the host's element:\n%s", got)
	}
	_, err = compiledCode(t, "go", `use os
use result
export fn f() (Int) {
    var b := array { 0 : _ ∈ 0..7 }
    b[0] := 100000
    case os.WriteFile("x", b) { result.'ok(u) -> 0; result.'err(k) -> 1 }
}`)
	if err == nil || !strings.Contains(err.Error(), "0..255") {
		t.Errorf("a byte buffer storing 100000 must be refused, naming the declared element; got %v", err)
	}
}
