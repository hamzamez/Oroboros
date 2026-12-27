package build

import (
	"fmt"
	"math/bits"
	"math/rand"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// expr is an expression of testdata/grammar_operators.oro's operators: a number where op is nil. The operand of a prefix or a postfix one is at a.
type expr struct {
	n    int
	op   *operator
	a, b *expr
}

// write is e's text with the operators whose places are in the set `round` in parentheses, their places counted in the order they are met.
func (e *expr) write(round uint, at *int) string {
	if e.op == nil {
		return fmt.Sprint(e.n)
	}
	i := *at
	*at++
	s := ""
	switch e.op.how {
	case "prefix":
		s = e.op.text + e.a.write(round, at)
	case "postfix":
		s = e.a.write(round, at) + e.op.text
	default:
		s = e.a.write(round, at) + e.op.text
		s += e.b.write(round, at)
	}
	if round>>i&1 == 1 {
		return "(" + s + ")"
	}
	return s
}

// postfix is the tree that a text has by the ladder of rules the operators stand for, parentheses apart: its numbers and operators in the order they close, which says the tree whole. ""
// where the text is no expression.
func postfix(s string) string {
	l := &ladder{s: s}
	start := l.spaces(0)
	e, ev := l.expression(start)
	if e < 0 || l.spaces(e) < len(s) {
		return ""
	}
	var out []string
	open := 0
	for _, x := range ev {
		switch rule := x / 2000; {
		case x%2000 < 1000:
			open = x % 1000
		case rule == 12:
			out = append(out, s[open:x%1000])
		case rule != 2:
			out = append(out, "#"+fmt.Sprint(rule))
		}
	}
	return strings.Join(out, " ")
}

// THE FEWEST PARENTHESES (lib/grammar.oro, fewest): of a random tree with operators of every kind, what is written reads, by the ladder of rules, as that tree, and no choice of what to put
// in parentheses reads so with fewer: every choice is tried, of trees of up to six operators. Each clause of the rule is planted out of a copy of the library.
func TestTheFewestParentheses(t *testing.T) {
	planted.Beside(t)
	r := rand.New(rand.NewSource(planted.Seed(t)))
	var draw func(ops int) *expr
	draw = func(ops int) *expr {
		if ops == 0 {
			return &expr{n: 1 + r.Intn(9)}
		}
		e := &expr{op: &operators[r.Intn(len(operators))]}
		if r.Intn(3) == 0 { // the loosest prefix one, which takes what is after it
			e.op = &operators[2]
		}
		if e.op.how == "prefix" || e.op.how == "postfix" {
			e.a = draw(ops - 1)
			return e
		}
		k := r.Intn(ops)
		e.a, e.b = draw(k), draw(ops-1-k)
		return e
	}
	// a tree for each fault below, which a draw may miss, and then random ones
	num := func(n int) *expr { return &expr{n: n} }
	of := func(i int, a, b *expr) *expr { return &expr{op: &operators[i], a: a, b: b} }
	const less, not, minus, times, power = 0, 2, 4, 5, 7
	fixed := []*expr{of(power, of(power, num(1), num(2)), num(3)), of(less, of(less, num(1), num(2)), num(3)), of(minus, of(times, num(2), of(not, num(1), nil)), num(3)),
		of(times, of(power, num(2), of(times, num(1), of(not, num(3), nil))), num(4)), of(minus, num(1), of(minus, num(2), num(3))), of(less, num(1), of(less, num(2), num(3)))}
	sizes := []int{2, 2, 3, 4, 2, 2}
	const trees = 1000
	var texts, tree []string
	var least []int
	for len(texts) < trees {
		n := 1 + r.Intn(6)
		e := draw(n)
		if i := len(texts); i < len(fixed) {
			e, n = fixed[i], sizes[i]
		}
		at := 0
		all := e.write(1<<n-1, &at)
		want := postfix(all)
		if want == "" {
			t.Fatalf("%q is no expression, and every operator of it is in parentheses", all)
		}
		few := n + 1
		for round := uint(0); round < 1<<n; round++ {
			if k := bits.OnesCount(round); k < few {
				if at = 0; postfix(e.write(round, &at)) == want {
					few = k
				}
			}
		}
		if r.Intn(2) == 0 { // what is there twice is there once
			all = "(" + all + ")"
		}
		texts, tree, least = append(texts, all), append(tree, want), append(least, few)
	}
	differ := func(lib string) (int, string) {
		t.Helper()
		exe := filepath.Join(t.TempDir(), "f.exe")
		if err := run("../../targets", "testdata/grammar_fewest.oro", "go", exe, lib, false, false, ""); err != nil {
			t.Fatal(err)
		}
		n, first := 0, ""
		for i := 0; i < trees; i += 50 {
			out, err := program(exe, texts[i:i+50]...).Output()
			lines := strings.Split(strings.TrimRight(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n"), "\n")
			if err != nil || len(lines) != 50 {
				t.Fatalf("%d lines of 50, %v", len(lines), err)
			}
			for j, got := range lines {
				if postfix(got) != tree[i+j] || strings.Count(got, "(") != least[i+j] {
					if n++; first == "" {
						first = fmt.Sprintf("%q is written %q, of the tree %q and not %q, or with more than %d parentheses", texts[i+j], got, postfix(got), tree[i+j], least[i+j])
					}
				}
			}
		}
		return n, first
	}
	if n, first := differ("../../lib"); n > 0 {
		t.Errorf("%d of %d trees, the first: %s", n, trees, first)
	}
	if !planted.Due(t) {
		return
	}
	for what, change := range map[string][2]string{
		"an operator that leans to the right is one that leans to the left":     {"tie = if how[rule(k)] == AT_RIGHT || how[rule(k)] == ALONE { m } else { m - 1 }", "tie = m - 1"},
		"a prefix operator at the end of a left operand is let take the next":   {"if level[d - 1] <= tie || edge[d - 1] <= m {", "if level[d - 1] <= tie {"},
		"a prefix operator within parentheses is thought to take what is after": {"e = if need || !open? { 256 }", "e = if !open? { 256 }"},
		"the parentheses that are there are kept":                               {"{ gone[b] := 1; gone[k] := 1 }", "{ () }"},
		"an operand to the right may be of the operator's own level":            {"(if h == AT_LEFT || h == ALONE { m + 1 } else { m })", "m"},
	} {
		if n, _ := differ(libraryWith(t, change[0], change[1])); n == 0 {
			t.Errorf("planted: %s, and no tree of %d says so", what, trees)
		}
	}
}

// EVERY FAULT OF A TEXT IS TOLD, IN ONE READING, AND NO OTHER (lib/grammar.oro, faults): of a random file of settings, some of them spoiled, what is said is what is said of each spoiled
// one by itself, at its own line, in order, and of a file with none spoiled nothing. Each clause of how a reading goes on is planted out of a copy of the library.
func TestEveryFaultOfATextIsTold(t *testing.T) {
	planted.Beside(t)
	r := rand.New(rand.NewSource(planted.Seed(t)))
	good := []string{"a = 1;", "bc = \"x;y\";", "d = [1, \"z;\", [2, []]];", "e = [];", " f=[ \"]\" ] ;"}
	bad := []string{"a = ;", "a 1;", "= 1;", "a = 1 2;", "a = [1, , 2];", "a = [1;", "a = \"x;", "a = [\"x, 2];", "a = 1;;", "?;", "a = b;", "a = [1 \"y;\"];", "a = 1x;", "7;"}
	const files = 199 // an odd number: beside the program itself, the arguments are even in number
	texts := make([]string, files)
	for i := range texts {
		lines := make([]string, r.Intn(9))
		for j := range lines {
			if lines[j] = good[r.Intn(len(good))]; r.Intn(3) == 0 {
				lines[j] = bad[r.Intn(len(bad))]
			}
			lines[j] += "\n"
		}
		texts[i] = strings.Join(lines, "")
	}
	differ := func(lib string) (int, string) {
		t.Helper()
		exe := filepath.Join(t.TempDir(), "w.exe")
		if err := run("../../targets", "testdata/grammar_faults.oro", "go", exe, lib, false, false, ""); err != nil {
			t.Fatal(err)
		}
		told := func(texts []string) [][]string {
			out, err := program(exe, texts...).Output()
			all := strings.Split(strings.TrimSuffix(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n.\n"), "\n.\n")
			if err != nil || len(all) != len(texts) {
				t.Fatalf("%d answers of %d, %v", len(all), len(texts), err)
			}
			said := make([][]string, len(all))
			for i, a := range all {
				said[i] = strings.FieldsFunc(a, func(c rune) bool { return c == '\n' })
			}
			return said
		}
		n, first := 0, ""
		miss := func(format string, args ...any) {
			if n++; first == "" {
				first = fmt.Sprintf(format, args...)
			}
		}
		alone := map[string]string{}
		one := append([]string{"a = 1;\n"}, bad...)
		for i := range bad {
			one[i+1] += "\n"
		}
		if len(one)%2 == 0 {
			one = append(one, "a = 1;\n")
		}
		for i, said := range told(one) {
			if want := min(i, 1); one[i] != "a = 1;\n" && len(said) != want || one[i] == "a = 1;\n" && len(said) != 0 {
				miss("of %q alone: %q", one[i], said)
			} else if want == 1 && len(said) == 1 {
				alone[one[i]] = strings.TrimPrefix(said[0], "line 1, ")
			}
		}
		// what is said of some lines by hand, so that the measure is measured
		for line, want := range map[string]string{
			"a = ;\n":         "column 5: expected a value, found `;`",
			"a 1;\n":          "column 3: expected `=`, found `1;`",
			"= 1;\n":          "column 1: expected a setting or the end of the text, found `= 1;`",
			"a = [1, , 2];\n": "column 9: expected a value, found `, 2];`",
			"a = \"x;\n":      "column 8: expected `\"`, the line ends there",
		} {
			if alone[line] != want {
				miss("of %q alone %q, want %q", line, alone[line], want)
			}
		}
		for i, said := range told(texts) {
			var want []string
			for j, line := range strings.SplitAfter(texts[i], "\n") {
				if w := alone[line]; w != "" {
					want = append(want, fmt.Sprintf("line %d, %s", j+1, w))
				}
			}
			if strings.Join(said, "\n") != strings.Join(want, "\n") {
				miss("%q:\n%s\nwant\n%s", texts[i], strings.Join(said, "\n"), strings.Join(want, "\n"))
			}
		}
		// going on within a value: each fault of a list, a list whose mended item is empty mended as a whole, a fault that is found past the next one, and what is passed over that would break off itself
		within := []string{"a = [1, ?, [2, !, 3], 4]; b = ;", "a = [1, , 2, ?]; b = 2; c 3;", "a = <x; b = ; c = 1;", "a 1 \"x; b = 2; c 3;"}
		answers := []string{
			"line 1, column 9: expected a value, found `?, [2, !, 3], 4]; b = ;`|line 1, column 16: expected a value, found `!, 3], 4]; b = ;`|line 1, column 31: expected a value, found `;`",
			"line 1, column 9: expected a value, found `, 2, ?]; b = 2; c 3;`|line 1, column 27: expected `=`, found `3;`",
			"line 1, column 13: expected a value, found `; c = 1;`|line 1, column 21: expected `>`, the text ends there",
			"line 1, column 3: expected `=`, found `1 \"x; b = 2; c 3;`|line 1, column 18: expected `=`, found `3;`"}
		for i, said := range told(within) {
			if got := strings.Join(said, "|"); got != answers[i] {
				miss("%q: %s\nwant %s", within[i], got, answers[i])
			}
		}
		return n, first
	}
	if n, first := differ("../../lib"); n > 0 {
		t.Errorf("%d are told wrong, the first: %s", n, first)
	}
	if !planted.Due(t) {
		return
	}
	for what, change := range map[string][2]string{
		"what is read past a fault is itself at fault":           {"again(starts[starts[256 + r]], to, sp + 1, ne, 0, 1, w,", "again(starts[starts[256 + r]], to, sp + 1, ne, 0, quiet, w,"},
		"a token broken off is passed over from where it breaks": {"if token?(names, places, r) { kat[i - 1] } else { from }", "from"},
		"the faults are said as they are found":                  {"at[j - 1] <= p -> j;", "at[j - 1] >= 0 -> j;"},
		"the outermost rule is the one to mend":                  {"kat[i - 1] > fs -> {", "fs < 0 || kat[i - 1] < fs -> {"},
	} {
		if n, _ := differ(libraryWith(t, change[0], change[1])); n == 0 {
			t.Errorf("planted: %s, and nothing of %d files says so", what, files)
		}
	}
}

// A SHEET OF CONDITIONS (examples/text/alarms.oro), its answers worked by hand: a right one plainly, and of a wrong one every fault, those of the grammar and those of its names in one order.
func TestASheetIsToldAllThatIsWrongWithIt(t *testing.T) {
	t.Parallel()
	const want = `fields days, amount, country;
late = days > 30 or days > 7 and amount > 1000;
far = not (country == "FR" or country == "BE");
both = late and far and not late;

line 2, column 15: expected a value, found 'or amount > 1000;'
line 3, column 8: nothing above has the name 'dayz'
line 3, column 29: expected a comparison, 'and', 'or' or ')', found '7 or late);'
line 4, column 15: expected a comparison, 'and', 'or' or ';', found '= "DE";'
line 5, column 1: 'old' is given above already
line 5, column 38: expected 'and', 'or' or ')', found ';'
line 6, column 29: expected 'and', 'or' or ';', the text ends there

line 1, column 13: expected ',' or ';', found 'amount;'
line 2, column 6: expected '=', found 'is days > 30;'
line 3, column 23: expected a value, found ';'
line 4, column 8: expected a test, found '1;'`
	if got := answered(t, "../../examples/text/alarms.oro"); got != strings.ReplaceAll(want, "'", "`") {
		t.Errorf("printed\n%s\nwant\n%s", got, want)
	}
}
