package gen

import (
	"slices"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A FUNCTION SAYS WHAT MEMORY IT GIVES, AND ITS BODY DECIDES IT (ADR 0261 item 4; ir/given.go). `ensure r ↦ _` was a host declaration's alone, so a library's `line` could not say that its answer outlives the next read.
func TestAFunctionSaysWhatItGives(t *testing.T) {
	planted.Beside(t)
	const (
		to   = "export fn f(t ∈ Array(0..9), n ∈ 0..9) (r ∈ Array(0..9)) ensure r ↦ _ "
		two  = "use go/bytes\nexport fn f(n ∈ 0..9) (a ∈ Array(0..255), b ∈ Array(0..255)) ensure a ↦ _ "
		buf  = "{ var z := array { 0 : k ∈ 0..2 }; z[1] := n; z }"
		scan = "use go/bytes\nuse go/bufio\nuse go/bufio/Scanner\nexport fn f(s ∈ bufio.Scanner) (r ∈ Array(0..255)) ensure r ↦ _ "
	)
	onlyHosts := []string{"a function the host keeps has it", "it is put in a table the caller has", "it is given to a process"}
	cases := []struct{ what, src, why string }{
		{"a table made here", to + "{ array { t[k] : k ∈ 0..len(t) - 1 } }", ""},
		{"a buffer filled here", to + buf, ""},
		{"a table of constants", to + "{ array { 1, 2 } }", ""},
		{"two tables", two + "&& b ↦ _ { (" + buf + ", " + buf + ") }", ""},
		{"a host's that says it gives it", scan + "{ bytes.Clone(Scanner.Bytes(s)) }", ""},
		{"a parameter given back", "export fn f(t ∈ Array(0..9)) (r ∈ Array(0..9)) ensure t' ↦ _ && r ↦ _ && len(r) == 1 { array { 1 } }", ""},

		{"what it is given", to + "{ t }", "a part of what the function is given"},
		{"what it is given, on one path", to + "{ if n > 3 { " + buf + " } else { t } }", "a part of what the function is given"},
		{"what it is given, after a round", to + "{ loop i = 0, a = " + buf + " { i >= 3 -> a; else -> again(i + 1, t) } }", "a part of what the function is given"},
		{"what another function hands on", "fn g(t ∈ Array(0..9)) (Array(0..9)) { t }\n" + to + "{ g(t) }", "a part of what the function is given"},
		{"a buffer it is lent", "fn g(b ∈ Array(0..9) inout) (r ∈ Array(0..9)) ensure r ↦ _ { b }\nexport fn f() (Int) { var b := array { 0 : k ∈ 0..3 }; len(g(b)) }", "a part of what the function is given"},
		{"a function given a function", "fn g(h ∈ fn(u ∈ 0..9) (0..9) pure, t ∈ Array(0..9)) (r ∈ Array(0..9)) ensure r ↦ _ { if h(1) > 3 { t } else { array { h(2) } } }\n" +
			"export fn f(t ∈ Array(0..9), c ∈ 0..3) (Int) { len(g(fn(u) { if u > c { u } else { c } }, t)) }", "a part of what the function is given"},
		{"a window", scan + "{ Scanner.Bytes(s) }", "a window into the host's memory"},
		{"a host's that says nothing", scan + "{ bytes.TrimSpace(" + strings.Replace(buf, "n", "1", 1) + ") }", "does not say it gives it"},
		{"the pool of constants", "export fn f(c ∈ Bool) (r ∈ Array(0..9)) ensure r ↦ _ { if c { array { 1 } } else { array { 2 } } }", "a table of constants, which is one for every call"},
		{"one table, twice", two + "{ x = " + buf + "; (x, x) }", "a part of another of its results"},
		{"a table and a part of it", two + "{ x = " + buf + "; (x, bytes.TrimSpace(x)) }", "a part of another of its results"},
		{"a parameter, answered", "export fn f(t ∈ Array(0..9)) (r ∈ Array(0..9)) ensure t' ↦ _ { t }", "its answer may be a part of it"},
		{"a parameter, kept by an object", "use go/bytes\nuse go/bytes/Buffer\nexport fn f(t ∈ Array(0..255)) (r ∈ bytes.Buffer) ensure t' ↦ _ { bytes.NewBuffer(t) }", "may keep a part of it"},
		{"a parameter, kept by a function the host keeps", "use go/sync\nuse go/sync/WaitGroup\nexport fn f(t ∈ Array(0..255), w ∈ sync.WaitGroup) () ensure t' ↦ _ { ignore(WaitGroup.Go(w, fn() { if len(t) > 0 { ignore(t[0]) } else { () } })) }", onlyHosts[0]},
		{"a parameter, put in a table of the caller's", "export fn f(t ∈ Array(0..255), m ∈ Array(Array(0..255)) inout) () ensure t' ↦ _ { if len(m) > 0 { m[0] := t } else { () } }", onlyHosts[1]},
		{"a parameter, put in a table made here", "export fn f(t ∈ Array(0..255), q ∈ Array(0..255)) (Int) ensure t' ↦ _ { var m := array { q : _ ∈ 0..1 }; m[0] := t; if len(m[0]) > 3 { 1 } else { 2 } }", ""},
		{"a parameter, sent", "set Row = 'row(Array(0..255)) ∪ 'end\nfn give(t ∈ Array(0..255), p ∈ Address(Row)) (Int) ensure t' ↦ _ { send(p, 'row(t)); 1 }\n" +
			"fn sink() () receive Row { loop { receive { 'row(_) -> again(); 'end -> () } } }\nexport fn f(n ∈ 0..9) () { p = start(sink()); ignore(give(array { k : k ∈ 0..n }, p)); send(p, 'end) }", onlyHosts[2]},
		{"no parameter", "export fn f(t ∈ Array(0..9)) (Int) ensure q' ↦ _ { 1 }", "q is no parameter of its"},
		{"no result", "export fn f(t ∈ Array(0..9)) (r ∈ Array(0..9)) ensure q ↦ _ { t }", "q is no result of its"},
		{"in a where", "export fn f(t ∈ Array(0..9)) (Int) where t ↦ _ { 1 }", "stands in an `ensure`"},
	}
	for _, c := range cases {
		_, err := genGo(t, c.src)
		switch {
		case c.why == "" && err != nil:
			t.Errorf("%s: refused: %v", c.what, err)
		case c.why != "" && (err == nil || !strings.Contains(err.Error(), c.why)):
			t.Errorf("%s: want a refusal saying %q, got %v", c.what, c.why, err)
		}
	}

	// a closed loop's table is no part of the pool where it is said new, and is where nothing is said
	closed := "{ var b := array { 1, 2, 3 }; loop i = 0 { i >= 3 -> (); else -> { b[i] := i; again(i + 1) } }; b }"
	pooled := func(src string) bool {
		code, err := genGo(t, src)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Contains(code, "\nvar ")
	}
	said, unsaid, consts := "export fn f() (r ∈ Array(0..9)) ensure r ↦ _ "+closed, "export fn f() (r ∈ Array(0..9)) "+closed, "export fn f() (r ∈ Array(0..9)) ensure r ↦ _ { array { 1, 2 } }"
	if !pooled(unsaid) {
		t.Error("a closed loop's table is not of the pool, so the test sees nothing")
	}
	if pooled(said) || pooled(consts) {
		t.Error("a table said new is one of the pool's, the same at every call")
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range cases {
		if !slices.Contains(onlyHosts, c.why) {
			continue
		}
		ir.PlantOnlyHostsKeep = true
		if _, err := genGo(t, c.src); err != nil {
			t.Errorf("PlantOnlyHostsKeep: %s: want it believed, got %v", c.what, err)
		}
		ir.PlantOnlyHostsKeep = false
	}
	ir.PlantSaidNewPooled = true
	got := pooled(said)
	ir.PlantSaidNewPooled = false
	if !got {
		t.Error("with a closed loop's table pooled whatever is said of it: not pooled")
	}
	eval.PlantNewTablePooled = true
	_, err := genGo(t, consts)
	eval.PlantNewTablePooled = false
	if err == nil || !strings.Contains(err.Error(), "one for every call") {
		t.Errorf("with a new table of constants the pool's: want the claim refused, got %v", err)
	}
	ir.PlantMemoryBelieved = true
	_, err = genGo(t, to+"{ t }")
	ir.PlantMemoryBelieved = false
	if err != nil {
		t.Errorf("with the claim believed: still refused, %v", err)
	}
	// a rule over a window, made where the function ends
	line := "use go\nuse go/bufio\nuse go/bufio/Scanner\nfn line(s ∈ bufio.Scanner) (r ∈ Array(0..255)) ensure r ↦ _ { w = Scanner.Bytes(s); array { w[k] : k ∈ 0..len(w) - 1 } }\n" +
		"export fn f(s ∈ bufio.Scanner) (Int) { a = line(s); ignore(Scanner.Scan(s)); if len(a) > 0 { a[0] } else { 0 } }"
	if _, err := genGo(t, line); err != nil {
		t.Errorf("a line that outlives the next read: %v", err)
	}
	eval.PlantRuleSaidNew = true
	_, err = genGo(t, line)
	eval.PlantRuleSaidNew = false
	if err == nil || !strings.Contains(err.Error(), "window into the host's memory") {
		t.Errorf("with a rule said new left a rule: want the caller refused, got %v", err)
	}
}
