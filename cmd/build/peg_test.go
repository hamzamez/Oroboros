package main

import (
	"path/filepath"
	"strings"
	"testing"

	"oroboros/eval"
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
	for src, why := range map[string]string{"pegbad.oro": "peg: the text is no grammar", "pegname.oro": "peg: a name no `rule` or `token` defines"} {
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
