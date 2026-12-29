package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A NOTATION'S TEXT MAY HOLD THE PROGRAM'S EXPRESSIONS (ADR 0304): the notation says where they are and asks for their values, and the compiler reads each where the block stands. Here `sum { x; y; … }` adds what stands between its semicolons:
// a word of the text that is not asked for is nobody's name, one that is asked for is the block's scope's, whatever the notation's own names are, and what is wrong with one is said at its place.
func TestATextHoldsTheProgramsExpressions(t *testing.T) {
	planted.Beside(t)
	// a sum of what stands between semicolons, as far as a "|", behind which are words
	const sum = `pub notation sum(w ∈ String, of) {
    b = utf8_encode(w)
    n = loop i = 0 { i >= len(b) || b[i] == 124 -> i; else -> again(i + 1) }
    f = loop i = 0, a = 0, f = fn() { 0 } {
        i > n -> f
        i == n || b[i] == 59 -> again(i + 1, i + 1, fn() { f() + of(a, i) })
        else -> again(i + 1, a, f)
    }
    f()
}
pub notation whole(w ∈ String, of) { of(0, len(utf8_encode(w))) }
`
	asked := func(use, body, more string) (string, string) {
		got, err := surfaceGen(t, "go", map[string]string{"s.oro": sum, "q.oro": "use s (sum)\nTOP = 40\nR = record { m : 7 }\nfn twice(x) { 2 * x }\npub fn own(x) { sum { x; TOP; twice(x); R.m | } }\n",
			"p.oro": "use s" + use + "\nuse int\nuse q\n" + more + "export fn g(a ∈ 0..100, f ∈ 0..100) (Int) { " + body + " }\n"})
		if err != nil {
			return "", err.Error()
		}
		return got, ""
	}
	for _, c := range [][2]string{
		{"sum { a; f | }", "return (v0 + v1)"},                        // the notation's own `a` and `f` are others
		{"sum { a * f; 3 |}", "return ((v0 * v1) + 3)"},               // an expression, and one of no name
		{"sum { a | nobody's name, a.b.c, if }", "return v0"},         // words that are not asked for
		{"sum { r = 2 * a; r |}", "!\"=\" after an expression"},       // no expression
		{"r = record { v : a }; sum { r.v; f |}", "return (v0 + v1)"}, // a field
		{"sum { int.abs(a - 5) |}", "(v0 - 5)"},                       // another module's function
		{"q.own(1)", "return 50"},                                     // a block in a module reads that module's names, hidden or not
		{"sum { if a < f { a } else { f } |}", "if (v0 < v1)"},
		{"s.whole { loop i = 0 { i >= a -> i; else -> again(i + 1) } }", "for ; ; "},
		{"s.whole { again(a) }", "!`again`"},
		{"s.whole { case int.abs(a) { 'some(v) -> v; 'none -> 0 } }", "!a `case` cannot stand in a notation's text"},
		{"sum { nobody; a |}", "!nobody is not bound"},
		{"sum { a; f f |}", "!`f f |`: \"f\" after an expression"},
		{"sum { a | g }", "return v0"}, // the function's own name, and no call of it
		{"sum { g(a, f) |}", "!is asked for inside itself: recursion is not in the language"},
		{"sum { a; |}", "!expression"},
		{"sum { TOP |}", "!TOP is not bound"}, // q's, and private there
	} {
		got, bad := asked(" (sum)", c[0], "")
		if want, no := strings.CutPrefix(c[1], "!"); no && !strings.Contains(bad, want) || !no && !strings.Contains(got, want) {
			t.Errorf("%s: want %s, got %s%s", c[0], c[1], got, bad)
		}
	}
	if got, bad := asked("", "s.sum { a; f |}", ""); !strings.Contains(got, "return (v0 + v1)") {
		t.Errorf("written with its module it is not read: %s%s", got, bad)
	}
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": strings.Replace(sum, "String, of) {", "String,\n    of) {", 1) + "export fn g(a ∈ 0..9) (Int) { a }\n"}); err == nil || !strings.Contains(err.Error(), "on another line than its name") {
		t.Errorf("a parameter for the expressions on a second line, which a file using the notation does not read, is taken: %v", err)
	}
	const colours = "set Colour = 'red ∪ 'blue(Nat)\nfn worth(c ∈ Colour) (Int) { case c { 'red -> 7; 'blue(n) -> n } }\n"
	const tagged = "x = s.whole { 'blue(a) }; y = s.whole { 'red }; worth(x) + worth(y)"
	if got, bad := asked("", tagged, colours); !strings.Contains(got, "return (v0 + 7)") { // a tag is a name of its own kind (conslist-2026-12-29 §5)
		t.Errorf("a tag in a text is not read: %s%s", got, bad)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantWrittenTagUnread = true
	_, unread := asked("", tagged, colours)
	core.PlantWrittenTagUnread = false
	if !strings.Contains(unread, "is no name in scope here") {
		t.Errorf("with no tag of a text taken, a text with one is refused as %q", unread)
	}
	core.PlantWrittenAllAsked = true
	_, bad := asked(" (sum)", "sum { a | nobody's name }", "")
	core.PlantWrittenAllAsked = false
	if bad == "" {
		t.Errorf("with every word of a text asked, one that is nobody's is taken all the same, so this test cannot see the rule")
	}
	core.PlantWrittenUnresolved = true
	got, bad := asked(" (sum)", "q.own(1)", "")
	core.PlantWrittenUnresolved = false
	if strings.Contains(got, "return 50") {
		t.Errorf("with a text's names left as they are written a module's own are found all the same, so this test cannot see the rule: %s", bad)
	}
}

// A LOOP OVER THE TEXT IS RUN, whatever it carries: which expression it asks for, and how often it goes round, is the text's to say. It writes the arithmetic one round after the other, a cell's too, in the order of the
// text; with a guard of the program's it is refused, and a loop of the notation that asks for nothing stays a loop.
func TestALoopOverTheTextIsRun(t *testing.T) {
	planted.Beside(t)
	asked := func(meaning, body string) (string, string) {
		got, err := surfaceGen(t, "go", map[string]string{"p.oro": `pub notation sum(w ∈ String, of) { b = utf8_encode(w); ` + meaning + ` }
export fn g(a ∈ 0..100, f ∈ 0..100) (Int) { ` + body + ` }
`})
		if err != nil {
			return "", err.Error()
		}
		return got, ""
	}
	const (
		plain = "loop i = 0, a = 0, s = 0 { i == len(b) -> s + of(a, i); b[i] == 59 -> again(i + 1, i + 1, s + of(a, i)); else -> again(i + 1, a, s) }"
		cell  = "var s := 0; loop i = 0, a = 0 { i == len(b) -> { s := 2 * s + of(a, i) }; b[i] == 59 -> { s := 2 * s + of(a, i); again(i + 1, i + 1) }; else -> again(i + 1, a) }; s"
		dyn   = "loop i = 0, a = 0, s = 0 { i == len(b) || s > 50 -> s; b[i] == 59 -> again(i + 1, i + 1, s + of(a, i)); else -> again(i + 1, a, s) }"
		after = "x = " + plain + "; loop k = 0, y = x { k >= 9 -> y; else -> again(k + 1, 3 * y mod 101) }"
	)
	for _, c := range [][3]string{
		{plain, "sum { a; f; a * f }", "return ((v0 + v1) + (v0 * v1))"},
		{cell, "sum { a; f }", "return ((2 * v0) + v1)"},
		{dyn, "sum { a; f; }", "!something the program works out has a part in it"},
		{after, "sum { a; f }", "for ; ; "},
	} {
		got, bad := asked(c[0], c[1])
		if want, no := strings.CutPrefix(c[2], "!"); no && !strings.Contains(bad, want) || !no && !strings.Contains(got, want) {
			t.Errorf("%s: want %s, got %s%s", c[0], c[2], got, bad)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantTextLoopIsCode = true
	_, bad := asked(plain, "sum { a; f }")
	eval.PlantTextLoopIsCode = false
	if !strings.Contains(bad, "not known while compiling") {
		t.Errorf("planted, the loop as code: %q, and this test sees nothing", bad)
	}
}

// WHAT A NOTATION WORKS OUT FROM ITS TEXT ALONE IS WORKED OUT WHILE COMPILING, wherever it stands in the body, and what it asks of the program is the program's: one function of both, and no line between them for its
// writer to draw. A table it fills and a loop that counts leave nothing behind; whether it refuses its text may not be the program's to say; what it prints is printed, once; and an exact quotient, which staging knows
// and no run makes, is a block's value too.
func TestATextIsReadWhileCompiling(t *testing.T) {
	planted.Beside(t)
	asked := func(def, body string) (string, string) {
		got, err := surfaceGen(t, "go", map[string]string{"p.oro": "use io\nuse result\n" + def + "\nexport fn g(a ∈ 1..100, f ∈ 1..100) (Int) { " + body + " }\n"})
		if err != nil {
			return "", err.Error()
		}
		return got, ""
	}
	const (
		// the digits of the text, sorted into a table, and what they come to times the program's
		filled = `pub notation k(w ∈ String, of) {
    b = utf8_encode(w)
    s = { var t := array { 0 : i ∈ 0..9 }; loop i = 0 { i >= len(b) -> (); b[i] >= 48 && b[i] <= 57 -> { t[b[i] - 48] := t[b[i] - 48] + 1; again(i + 1) }; else -> again(i + 1) }; t }
    n = loop d = 0, n = 0 { d > 9 -> n; else -> again(d + 1, n + d * s[d]) }
    if n > 30 { result.'err((0, "too much")) } else { result.'ok(n * of(1, 2)) }
}`
		theirs = `pub notation k(w ∈ String, of) { if of(1, 2) > 3 { result.'err("too much") } else { result.'ok(1) } }`
		quo    = `pub notation k(w ∈ String) { b = utf8_encode(w); s = { var t := array { 0 : i ∈ 0..3 }; loop i = 0 { i >= len(b) -> (); else -> { t[i mod 4] := b[i]; again(i + 1) } }; t }; result.'ok(s[1] ÷ 4) }`
		says   = `pub notation k(w ∈ String, of) { io.print_line("read"); of(1, 2) }`
	)
	for _, c := range [][3]string{
		{filled, "k { a 1 2 3 4 }", "return (10 * v0)"},
		{filled, "k { a 9 9 9 9 }", "!too much"},
		{theirs, "k { a }", "!is known only when the program runs"},
		{quo, "if k { b } > 24 { a } else { f }", "return v0"},
		{says, "x = k { a }; x + x", `fmt.Println("read")`},
		{"pub notation k(w ∈ String, of) { of(0, len(w)) }\nfn p(x) { io.print_line(\"asked\"); x }", "x = k { p(a) }; x + x", `fmt.Println("asked")`},
	} {
		c[0] = strings.Replace(c[0], "len(w)", "len(utf8_encode(w))", 1)
		got, bad := asked(c[0], c[1])
		want, no := strings.CutPrefix(c[2], "!")
		if no && !strings.Contains(bad, want) || !no && strings.Count(got, want) != 1 || strings.Contains(got, "for ;") {
			t.Errorf("%s: want %s once and no loop, got %s%s", c[1], c[2], got, bad)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantTextStaged = true
	got, bad := asked(filled, "k { a 1 2 3 4 }")
	eval.PlantTextStaged = false
	if strings.Contains(got, "return (10 * v0)") {
		t.Errorf("planted, the text's part left to the program, and it is the same code, so this test sees nothing: %s", bad)
	}
	eval.PlantBlockByNoParts = true
	_, bad = asked(quo, "if k { b } > 24 { a } else { f }")
	eval.PlantBlockByNoParts = false
	if !strings.Contains(bad, "it makes quo") {
		t.Errorf("planted, a block run whole or not at all: %q, and this test sees nothing", bad)
	}
}
