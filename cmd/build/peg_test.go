package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oroboros/eval"
	"oroboros/ir"
	"oroboros/planted"
)

// PEG IS THE COMBINATORS' GRAMMAR (ADR 0251 item 7): testdata/notation/pegjson.oro writes JSON's grammar as a notation, `rule`,
// `token` and `skip` in Ford's operators, and folds the same semantics as examples/json/peg.oro, values * 1000 + depth * 10 + ok:
// each answer computed by hand from the documents. pegbad.oro is no grammar and pegname.oro names no rule, each refused in peg's
// words. eval.PlantRuleGraphForgotten computes a static rule's graph at each read, and the grammar of grammars passes staging's
// step limit.
func TestPegIsTheCombinatorsGrammar(t *testing.T) {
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
		"pegbad.oro": "the notation at line 5 refuses its text: peg: the text is no grammar, line 1 of it, at `) \"y\"`", "pegname.oro": "peg: a name no `rule` or `token` defines, line 1 of it, at `b \"x\"`"} {
		err := run("../../targets", "testdata/notation/"+src, "go", filepath.Join(dir, "r.exe"), "../../lib", false, false, "")
		if err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: %v; want refused, %q", src, err, why)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantRuleGraphForgotten = true
	err = build()
	eval.PlantRuleGraphForgotten = false
	if err == nil || !strings.Contains(err.Error(), "step limit") {
		t.Errorf("under PlantRuleGraphForgotten the grammar of grammars should pass staging's step limit: %v", err)
	}
}

// A NOTATION READS ITS TEXT, and says where it is wrong (pegplace-2026-12-19). What a run while compiling makes of text: two texts are one where their letters are, where every two were,
// compared as the Booleans they are not, and a notation that chose by a word took its first arm; and a refusal says a place it computed, whether the application was
// staged to its `abandon` or run to it, where the first said "it crashes or does not return".
func TestANotationReadsItsText(t *testing.T) {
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
		if err := os.WriteFile(path, []byte("use io\nuse nk\n\n"+body), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := run("../../targets", path, "go", exe, "../../lib", false, false, ""); err != nil {
			return "", err
		}
		out, err := program(exe).Output()
		return strings.Join(strings.Fields(string(out)), " "), err
	}
	const three = "a = kind { one }\nb = kind { two }\nc = kind { other }\nexport fn main() () { ignore(io.print_int(a * 100 + b * 10 + c)) }\n"
	if got, err := ask(three); err != nil || got != "123" {
		t.Errorf("three words: want 123, got %q, %v", got, err)
	}
	for block, why := range map[string]string{"kind { bad }": "the notation at line 4 refuses its text: bad, of 5 bytes", "staged { ab ) }": "the notation at line 4 refuses its text: a parenthesis at byte 4"} {
		if _, err := ask("a = " + block + "\nexport fn main() () { ignore(io.print_int(a)) }\n"); err == nil || !strings.Contains(err.Error(), why) {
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
		ir.EndsAsked = 0
		if err := run("../../targets", "../../examples/io/jsonfmt.oro", "go", filepath.Join(t.TempDir(), "p.exe"), "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		return ir.EndsAsked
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
	ask := func(file string) error {
		return run("../../targets", "testdata/notation/"+file, "go", filepath.Join(t.TempDir(), "p.exe"), "../../lib", false, false, "")
	}
	if err := ask("unreadbad.oro"); err == nil || !strings.Contains(err.Error(), "peg: the text is no grammar") {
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
