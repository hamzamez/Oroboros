package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// PEG IS THE COMBINATORS' GRAMMAR (ADR 0251 item 7): testdata/notation/pegjson.oro writes JSON's grammar as a notation, `rule`,
// `token` and `skip` in Ford's operators, and folds the same semantics as examples/json/peg.oro, values * 1000 + depth * 10 + ok:
// each answer computed by hand from the documents. pegbad.oro is no grammar and pegname.oro names no rule, each refused in peg's
// words. eval.PlantRuleGraphForgotten computes a static rule's graph at each read, and the grammar of grammars, its
// lexemes unfolded, passes staging's step limit.
func TestPegIsTheCombinatorsGrammar(t *testing.T) {
	planted.Beside(t)
	dir := t.TempDir()
	exe := filepath.Join(dir, "pegjson.exe")
	build := func() error {
		return run("../../targets", "testdata/notation/pegjson.oro", "go", exe, "../../lib", false, false, "")
	}
	if err := build(); err != nil {
		t.Fatal(err)
	}
	docs := []string{`{"a":[1,2],"b":true}`, `[1,2]`, `[[1],2]`, `{"a" : 1}`, `[1,,2]`, `  { "x" : [ ] , "y\"z" : -1.5e3 }  `}
	const want = "5021\n3011\n4021\n2011\n1000\n3021"
	out, err := program(exe, docs...).Output()
	if got := strings.TrimSpace(strings.ReplaceAll(string(out), "\r\n", "\n")); err != nil || got != want {
		t.Errorf("printed %q (%v), want %q", got, err, want)
	}
	for src, why := range map[string]string{ // and the place: the farthest the parse came, and the name itself
		"pegbad.oro": "the notation's text is refused at line 5, column 19, `) \"y\"`: the text is no grammar", "pegname.oro": "refused at line 5, column 15, `b \"x\"`: a name no `rule` or `token` defines"} {
		err := run("../../targets", "testdata/notation/"+src, "go", filepath.Join(dir, "r.exe"), "../../lib", false, false, "")
		if err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: %v; want refused, %q", src, err, why)
		}
	}
	if !planted.Due(t) {
		return
	}
	// the grammar of grammars with its lexemes unfolded wherever they stand, as it was written until they were rules of their own
	unfolded := libraryWith(t, "pg_sp = call(2)\npg_ident = call(3)\npg_quoted = call(4)\npg_set = call(5)\n", `pg_sp = pg_spaces
pg_ident = seq(pg_alpha, many(pg_letter))
pg_quoted = alt(pg_between(34, 34, pg_but(34)), pg_between(39, 39, pg_but(39)))
pg_set = pg_between(91, 93, alt(range(0, 91), range(94, 255)))
`)
	eval.PlantRuleGraphForgotten = true
	eval.PlantLoopColdEachRound = true // its loops begun again where they ended a round before are staged within the limit (warmloop-2026-12-30)
	err = run("../../targets", "testdata/notation/pegjson.oro", "go", exe, unfolded, false, false, "")
	eval.PlantRuleGraphForgotten, eval.PlantLoopColdEachRound = false, false
	if err == nil || !strings.Contains(err.Error(), "step limit") {
		t.Errorf("under PlantRuleGraphForgotten the grammar of grammars, unfolded, should pass staging's step limit: %v", err)
	}
}

// A NOTATION READS ITS TEXT, and says where it is wrong (pegplace-2026-12-19). What a run while compiling makes of text: two texts are one where their letters are, where every two were,
// compared as the Booleans they are not, and a notation that chose by a word took its first arm; and a refusal says a place it computed, whether the application was
// staged to its `abandon` or run to it, where the first said "it crashes or does not return".
func TestANotationReadsItsText(t *testing.T) {
	planted.Beside(t)
	dir := t.TempDir()
	const kind = `pub notation kind(w ∈ String) {
    b = utf8_encode(w)
    var n := array { 0 : _ ∈ 0..1 }
    ignore(loop i = 0 { i >= len(b) -> 0; else -> { n[0] := n[0] + 1; again(i + 1) } })
    s = loop i = 0, s = "" { i >= n[0] -> s; b[i] == 32 -> again(i + 1, s); else -> again(i + 1, s ++ string_of(b[i])) }
    k = if s == "one" { 1 } else { if s != "two" { 3 } else { 2 } }
    if s == "bad" { abandon("bad, of " ++ decimal(n[0]) ++ " bytes") } else { () }
    k
}
pub notation staged(w ∈ String) {
    b = utf8_encode(w)
    n = loop i = 0 { i >= len(b) -> -1; b[i] == 41 -> i; else -> again(i + 1) }
    if n >= 0 { abandon("a parenthesis at byte " ++ decimal(n)) } else { () }
    len(b)
}
`
	if err := os.WriteFile(filepath.Join(dir, "nk.oro"), []byte(kind), 0o644); err != nil {
		t.Fatal(err)
	}
	ask := func(body string) (string, error) {
		path, exe := filepath.Join(dir, "p.oro"), filepath.Join(dir, "p.exe")
		if err := os.WriteFile(path, []byte("use io\nuse nk (kind, staged)\n\n"+body), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := run("../../targets", path, "go", exe, "../../lib", false, false, ""); err != nil {
			return "", err
		}
		out, err := program(exe).Output()
		return strings.Join(strings.Fields(string(out)), " "), err
	}
	const three = "a = kind { one }\nb = kind { two }\nc = kind { other }\nexport fn main() () { io.print_int(a * 100 + b * 10 + c) }\n"
	if got, err := ask(three); err != nil || got != "123" {
		t.Errorf("three words: want 123, got %q, %v", got, err)
	}
	for block, why := range map[string]string{"kind { bad }": "the notation at line 4 refuses its text: bad, of 5 bytes", "staged { ab ) }": "the notation at line 4 refuses its text: a parenthesis at byte 4"} {
		if _, err := ask("a = " + block + "\nexport fn main() () { io.print_int(a) }\n"); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: want %q, got %v", block, why, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantTextsAreBooleans = true
	defer func() { ir.PlantTextsAreBooleans = false }()
	if got, err := ask(three); err == nil && got == "123" {
		t.Error("with every two texts equal the three words are still told apart: the test cannot see it")
	}
}

// AN ANALYSIS FOR THE FACTS PROVES NO END (ir/interval.go; pegplace-2026-12-19): whether a loop ends is the decision's question, noted on the loop, and the passes after it take the answer. Counted, the
// emitted code being the same.
func TestAnAnalysisForTheFactsProvesNoEnd(t *testing.T) {
	asked := func() int {
		t.Helper()
		ir.EndsAsked.Zero()
		if err := run("../../targets", "../../examples/hash/random.oro", "windows", filepath.Join(t.TempDir(), "p.exe"), "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		return ir.EndsAsked.Get()
	}
	once := asked()
	if !planted.Due(t) {
		return
	}
	ir.PlantHaltsAskedAgain = true
	again := asked()
	ir.PlantHaltsAskedAgain = false
	if once == 0 || again <= once {
		t.Errorf("%d proofs of an end are asked, and %d where each analysis asks: want fewer, and some", once, again)
	}
	t.Logf("%d proofs of an end, where every analysis asking makes them %d", once, again)
}

// AN UNREAD BLOCK IS READ (eval/define.go, holdsNotation; pegplace-2026-12-19): a notation's text is refused where it is written, whether or not anything reads the constant it makes, as a
// false claim of a constant is (ADR 0204).
func TestAnUnreadBlockIsRead(t *testing.T) {
	planted.Beside(t)
	ask := func(file string) error {
		return run("../../targets", "testdata/notation/"+file, "go", filepath.Join(t.TempDir(), "p.exe"), "../../lib", false, false, "")
	}
	if err := ask("unreadbad.oro"); err == nil || !strings.Contains(err.Error(), "refused at line 6, column 20, the line's end: the text is no grammar") {
		t.Errorf("a grammar nobody reads, and no grammar: want it refused, got %v", err)
	}
	if err := ask("unread.oro"); err != nil {
		t.Errorf("a grammar nobody reads: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantNotationUnreadUnasked = true
	defer func() { eval.PlantNotationUnreadUnasked = false }()
	if err := ask("unreadbad.oro"); err != nil {
		t.Errorf("with the block asked only where it is read: want it passed by, got %v", err)
	}
}

// A NOTATION'S FAULT IS A VALUE, AND IS AT ITS PLACE (eval/notation.go, answered; ADR 0251 item 3): a notation that answers a Result gives its success, and a failure refuses the program at
// the file's line and column of the byte it names, counted in characters, in a block on one line, on many, past an indentation and past a letter of two bytes. A failure may name no place.
// The fault leaves the sum to the program.
func TestANotationsFaultIsAtItsPlace(t *testing.T) {
	planted.Beside(t)
	dir := t.TempDir()
	const lib = `use result

// the sum of a text's digits, or the place of its first byte that is none of them, a space or a line's end
pub notation digits(w ∈ String) {
    b = utf8_encode(w)
    var seen := array { 0 : _ ∈ 0..9 }
    (at, s) = loop i = 0, s = 0 {
        i >= len(b) -> (0 - 1, s)
        b[i] >= 48 && b[i] <= 57 -> { seen[b[i] - 48] := 1; again(i + 1, s + b[i] - 48) }
        b[i] == 32 || b[i] == 10 || b[i] > 127 -> again(i + 1, s)
        else -> (i, s)
    }
    if at >= 0 { result.'err((at, "no digit")) } else { result.'ok(s) }
}

// staged whole, with no run
pub notation short(w ∈ String) { if len(utf8_encode(w)) > 4 { result.'err("a text of at most four bytes") } else { result.'ok(len(utf8_encode(w))) } }
pub notation some(w ∈ String) { if len(utf8_encode(w)) > 4 { 'none } else { 'some(7) } }

// a text the run makes
pub notation twice(w ∈ String) { var n := array { 0 : _ ∈ 0..0 }; loop i = 0 { i >= 2 -> (); else -> { n[0] := n[0] + 1; again(i + 1) } }; if n[0] == 2 { w ++ w } else { w } }
`
	if err := os.WriteFile(filepath.Join(dir, "nd.oro"), []byte(lib), 0o644); err != nil {
		t.Fatal(err)
	}
	ask := func(block string) (string, error) {
		path, exe := filepath.Join(dir, "p.oro"), filepath.Join(dir, "p.exe")
		if err := os.WriteFile(path, []byte("use io\nuse nd (digits, short, some, twice)\n\na = "+block+"\nexport fn main() () { io.print_int(a) }\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := run("../../targets", path, "go", exe, "../../lib", false, false, ""); err != nil {
			return "", err
		}
		out, err := program(exe).Output()
		return strings.TrimSpace(string(out)), err
	}
	for _, c := range []struct{ block, want, why string }{
		{"digits { 1 2 3 }", "6", ""},
		{"digits {\n    12\n      34\n}", "10", ""},
		{"short { ab }", "4", ""},
		{"some { ab }", "7", ""},
		{"digits { 1 2 x 3 }", "", "the notation's text is refused at line 4, column 18, `x 3`: no digit"},
		{"digits {\n    12\n      3 ) 4\n}", "", "refused at line 6, column 9, `) 4`: no digit"},
		{"digits { 1\n  2 y\n }", "", "refused at line 5, column 5, `y`: no digit"},
		{"digits {\n  é1é 2 z\n}", "", "refused at line 5, column 9, `z`: no digit"},
		{"digits #{ 1 } 2 }#", "", "refused at line 4, column 17, `} 2`: no digit"},
		{"short { abcdef }", "", "the notation at line 4 refuses its text: a text of at most four bytes"},
		{"some { abcdef }", "", "the notation at line 4 refuses its text"},
	} {
		got, err := ask(c.block)
		if c.why == "" && (err != nil || got != c.want) {
			t.Errorf("%s: want %s, got %q, %v", c.block, c.want, got, err)
		}
		if c.why != "" && (err == nil || !strings.Contains(err.Error(), c.why)) {
			t.Errorf("%s: want refused, %q, got %q, %v", c.block, c.why, got, err)
		}
	}
	path, exe := filepath.Join(dir, "t.oro"), filepath.Join(dir, "t.exe")
	if err := os.WriteFile(path, []byte("use io\nuse nd\nexport fn main() () { io.print_line(nd.twice{ab}) }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := runOnPath(path, exe); err != nil || out != "abab" {
		t.Errorf("a text the run made: %q, %v", out, err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantNotationFaultKept = true
	defer func() { eval.PlantNotationFaultKept = false }()
	if _, err := ask("digits { 1 2 x 3 }"); err == nil || strings.Contains(err.Error(), "line 4, column 18") {
		t.Errorf("with the failure left to the program it is still placed: %v", err)
	}
}

func runOnPath(path, exe string) (string, error) {
	if err := run("../../targets", path, "go", exe, "../../lib", false, false, ""); err != nil {
		return "", err
	}
	out, err := program(exe).Output()
	return strings.TrimSpace(string(out)), err
}
