package build

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A FAILURE, AS lib/grammar DEFINES IT: a place and the things expected there, joined by the farther and at one place by the union. want nil is nothing expected yet, the zero.
type failure struct {
	at   int
	want map[string]bool
}

func (f failure) join(g failure) failure {
	switch {
	case f.at > g.at || g.want == nil:
		return f
	case g.at > f.at || f.want == nil:
		return g
	}
	w := map[string]bool{}
	for _, m := range []map[string]bool{f.want, g.want} {
		for x := range m {
			w[x] = true
		}
	}
	return failure{f.at, w}
}

func (f failure) same(g failure) bool {
	return f.at == g.at && (f.want == nil) == (g.want == nil) && fmt.Sprint(f.want) == fmt.Sprint(g.want)
}

// peg is a grammar's meaning written down as it is defined: from a place of s, the place it ends at, -1 where it fails, and the join of every failure met on the way.
type peg func(s string, at int) (int, failure)

func expects(at int, what ...string) failure {
	f := failure{at, map[string]bool{}}
	for _, w := range what {
		f.want[w] = true
	}
	return f
}
func pegText(t string) peg {
	return func(s string, at int) (int, failure) {
		if strings.HasPrefix(s[at:], t) {
			return at + len(t), failure{}
		}
		return -1, expects(at, "`"+t+"`")
	}
}
func pegOf(name string, in func(byte) bool) peg {
	return func(s string, at int) (int, failure) {
		if at < len(s) && in(s[at]) {
			return at + 1, failure{}
		}
		return -1, expects(at, name)
	}
}
func pegSeq(ps ...peg) peg {
	return func(s string, at int) (int, failure) {
		log := failure{}
		for _, p := range ps {
			e, f := p(s, at)
			log = log.join(f)
			if at = e; e < 0 {
				break
			}
		}
		return at, log
	}
}
func pegAlt(ps ...peg) peg {
	return func(s string, at int) (int, failure) {
		log := failure{}
		for _, p := range ps {
			e, f := p(s, at)
			if log = log.join(f); e >= 0 {
				return e, log
			}
		}
		return -1, log
	}
}
func pegMany(p peg) peg {
	return func(s string, at int) (int, failure) {
		log := failure{}
		for {
			e, f := p(s, at)
			if log = log.join(f); e < 0 {
				return at, log
			}
			at = e
		}
	}
}
func pegOpt(p peg) peg { return pegAlt(p, pegSeq()) }
func pegNot(p peg) peg {
	return func(s string, at int) (int, failure) {
		if e, _ := p(s, at); e >= 0 {
			return -1, expects(at)
		}
		return at, failure{}
	}
}

// pegNamed is a rule by its name, and where token a thing by itself.
func pegNamed(name string, token bool, p peg) peg {
	return func(s string, at int) (int, failure) {
		e, f := p(s, at)
		if f.want != nil && (e < 0 && f.at == at) {
			f = expects(at, name)
		} else if token && e >= 0 && f.at == e {
			f = failure{}
		}
		return e, f
	}
}

// smallLanguage is testdata/grammar_expected.oro's.
func smallLanguage() peg {
	var thing peg
	again := func(s string, at int) (int, failure) { return thing(s, at) }
	digit := pegOf("a digit", func(c byte) bool { return c >= '0' && c <= '9' })
	small := pegOf("`a` to `z`", func(c byte) bool { return c >= 'a' && c <= 'z' })
	some := func(p peg) peg { return pegSeq(p, pegMany(p)) }
	sp := pegNamed("space", true, pegMany(pegAlt(pegOf("a line's end, a space", func(c byte) bool { return c == ' ' || c == '\n' }),
		pegSeq(pegText("#"), pegMany(pegOf("(most)", func(c byte) bool { return c != '\n' })), pegOf("`\\n`", func(c byte) bool { return c == '\n' })))))
	word := pegNamed("a word", true, pegSeq(pegNot(pegSeq(pegText("let"), pegNot(small))), some(small)))
	number := pegNamed("a number", true, pegSeq(pegOpt(pegText("-")), some(digit), pegOpt(pegSeq(pegText("."), some(digit)))))
	list := pegSeq(pegText("("), pegOpt(pegSeq(sp, again, pegMany(pegSeq(sp, pegText(";"), sp, again)))), sp, pegText(")"))
	thing = pegNamed("a thing", false, pegAlt(list, word, number, pegSeq(pegText("let"), sp, word, sp, pegText("="), sp, again)))
	return pegSeq(sp, thing, sp, func(s string, at int) (int, failure) {
		if at == len(s) {
			return at, failure{}
		}
		return -1, expects(at, "the end of the text")
	})
}

// sentence is a failure as the library's `wrong` says it, the expected things sorted.
func sentence(s string, f failure) string {
	at := f.at
	for at > 0 && at < len(s) && s[at] >= 128 && s[at] < 192 { // a letter's first byte
		at--
	}
	line := 1 + strings.Count(s[:at], "\n")
	column := 1 + len([]rune(s[strings.LastIndex(s[:at], "\n")+1:at]))
	var ws []string
	for w := range f.want {
		if w != "(most)" || len(f.want) == 1 {
			ws = append(ws, w)
		}
	}
	if len(ws) == 0 {
		ws = []string{"something else"}
	}
	sort.Strings(ws)
	found := "the text ends there"
	if at < len(s) {
		rest, _, _ := strings.Cut(s[at:], "\n")
		if len(rest) > 24 { // 24 bytes at most, and no letter cut
			n := 24
			for n > 1 && rest[n] >= 128 && rest[n] < 192 {
				n--
			}
			rest = rest[:n]
		}
		if found = "found `" + rest + "`"; rest == "" {
			found = "the line ends there"
		}
	}
	return fmt.Sprintf("line %d, column %d: %s | %s", line, column, strings.Join(ws, " | "), found)
}

// spoken is the library's sentence in the same form.
func spoken(line string) string {
	head, rest, ok := strings.Cut(line, ": expected ")
	i := max(strings.LastIndex(rest, ", found "), strings.LastIndex(rest, ", the text ends"), strings.LastIndex(rest, ", the line ends"))
	if !ok || i < 0 {
		return line
	}
	ws := strings.FieldsFunc(strings.ReplaceAll(rest[:i], " or ", "\x00"), func(r rune) bool { return r == 0 })
	if len(ws) == 2 { // a, b or c
		ws = append(strings.Split(strings.ReplaceAll(ws[0], "a line's end, a space", "a line's end\x00a space"), ", "), ws[1])
		for i := range ws {
			ws[i] = strings.ReplaceAll(ws[i], "\x00", ", ")
		}
	}
	sort.Strings(ws)
	return head + ": " + strings.Join(ws, " | ") + " | " + rest[i+2:]
}

// smallTexts are texts of the small language and near it.
func smallTexts(r *rand.Rand, n int) []string {
	pieces := []string{"(", ")", ";", "let", "=", "a", "ab", "-", "-1", "1.5", "2.", " ", " ", "\n", "#x\n", "#", "é", "(a;b)", "let a = "}
	out := []string{"(a;b)", "", "let", "(a b", "2.", "let ab = (1;2.5)", "# never ends", "(a;)", "let let = 1", "a ;aaaaaaaaaaaaaaaaaaaaaaééé"}
	for len(out) < n {
		s := ""
		for k := 1 + r.Intn(7); k > 0; k-- {
			s += pieces[r.Intn(len(pieces))]
		}
		out = append(out, s)
	}
	return out
}

// libraryWith is the library's folder with one text of lib/grammar.oro changed, a fault of it.
func libraryWith(t *testing.T, old, new string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("../../lib")); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "grammar.oro")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(b), old) != 1 {
		t.Fatalf("lib/grammar.oro does not hold %q once", old)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(b), old, new, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// THE JOIN OF TWO FAILURES IS ASSOCIATIVE, COMMUTATIVE AND IDEMPOTENT, nothing yet its zero, and a rule's name a homomorphism of it on failures at the rule's start or past it: the laws
// lib/grammar states of a failure, asked of the definition the library is held to below.
func TestFailuresAreASemilattice(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewSource(planted.Seed(t)))
	draw := func() failure {
		if r.Intn(6) == 0 {
			return failure{}
		}
		f := expects(r.Intn(3))
		for _, w := range []string{"a", "b", "c"} {
			if r.Intn(2) == 0 {
				f.want[w] = true
			}
		}
		return f
	}
	named := func(f failure) failure { // of a rule called at 0 that fails
		_, g := pegNamed("n", false, func(string, int) (int, failure) { return -1, f })("", 0)
		return g
	}
	for range 5000 {
		a, b, c := draw(), draw(), draw()
		if !a.join(b).same(b.join(a)) || !a.join(b.join(c)).same(a.join(b).join(c)) || !a.join(a).same(a) || !a.join(failure{}).same(a) {
			t.Fatalf("%v, %v, %v", a, b, c)
		}
		if !named(a.join(b)).same(named(a).join(named(b))) {
			t.Fatalf("a name does not keep the join of %v and %v", a, b)
		}
		if named(a).at != a.at {
			t.Fatalf("a name moves %v", a)
		}
	}
}

// WHERE A TEXT IS WRONG AND WHAT WAS EXPECTED IS THE JOIN OF EVERY FAILURE OF THE GRAMMAR'S MEANING (lib/grammar.oro, trace): the library's machine, which keeps its log in a second and a
// third run, against the meaning written down above, on random texts of a small language and near it. Each rule of the log is planted out of a copy of the library.
func TestAFailureIsTheJoinOfWhatWasTried(t *testing.T) {
	planted.Beside(t)
	texts := smallTexts(rand.New(rand.NewSource(planted.Seed(t))), 400)
	differ := func(lib string) (int, string) {
		t.Helper()
		exe := filepath.Join(t.TempDir(), "g.exe")
		if err := run("../../targets", "testdata/grammar_expected.oro", "go", exe, lib, false, false, ""); err != nil {
			t.Fatal(err)
		}
		n, first, whole := 0, "", smallLanguage()
		for len(texts)%50 != 0 {
			texts = append(texts, "a")
		}
		for i := 0; i < len(texts); i += 50 { // each answer a line, a text's own line ends said `\n`
			out, err := program(exe, texts[i:i+50]...).Output()
			lines := strings.Split(strings.ReplaceAll(strings.TrimRight(string(out), "\r\n"), "\r\n", "\n"), "\n")
			if err != nil || len(lines) != 50 {
				t.Fatalf("%d lines of 50, %v", len(lines), err)
			}
			for j, got := range lines {
				s := texts[i+j]
				e, f := whole(s, 0)
				want := "right"
				if e < 0 {
					want, got = sentence(s, f), spoken(got)
				}
				if got != want {
					if n++; first == "" {
						first = fmt.Sprintf("%q: %s\nwant %s", s, got, want)
					}
				}
			}
		}
		return n, first
	}
	if n, first := differ("../../lib"); n > 0 {
		t.Errorf("%d of %d texts, the first %s", n, len(texts), first)
	}
	if !planted.Due(t) {
		return
	}
	for what, change := range map[string][2]string{
		"the last failure and not the farthest": {"f = if quiet == 0 && w > far { w } else { far }", "f = if quiet == 0 { w } else { far }"},
		"a not-predicate's failures logged":     {"{ 'failtwice -> 1; _ -> quiet }", "{ 'failtwice -> quiet; _ -> quiet }"},
		"how a token might have gone on, said":  {"if quiet == 0 && pos == goal && token?(names, at, r) { kw[sp - 1] } else { nw }", "nw"},
		"a name beside what it stands for":      {"65536 + r, far, kw[sp - 1], goal, full)", "65536 + r, far, nw, goal, full)"},
	} {
		if n, _ := differ(libraryWith(t, change[0], change[1])); n == 0 {
			t.Errorf("planted: %s, and no text of %d says so", what, len(texts))
		}
	}
}

// operator is one of testdata/grammar_operators.oro's: its text, its rule's number, its level and how it stands.
type operator struct {
	text  string
	rule  int
	level int
	how   string
}

// The rules are numbered as they are written, 0 the start and 1 the spaces.
var operators = []operator{{"<", 3, 1, "none"}, {">", 4, 1, "none"}, {"~", 5, 2, "prefix"}, {"+", 6, 3, "left"}, {"-", 7, 3, "left"}, {"*", 8, 4, "left"},
	{"-", 9, 5, "prefix"}, {"^", 10, 6, "right"}, {"!", 11, 7, "postfix"}}

// ladder is the grammar a block of operators stands for, as lib/grammar states it (pg_climb): E(k), a rule a level, each written out.
type ladder struct {
	s   string
	log failure
}

func (l *ladder) read(p peg, at int) int {
	e, f := p(l.s, at)
	l.log = l.log.join(f)
	return e
}

func (l *ladder) spaces(at int) int {
	return l.read(pegNamed("space", true, pegMany(pegText(" "))), at)
}

// expression is `sum`, rule 2: E(1) between its events.
func (l *ladder) expression(at int) (int, []int) {
	e, ev := l.level(1, l.spaces(at))
	return e, append(append([]int{4000 + at}, ev...), 5000+e)
}

// level is E(k) at a place: an operand, and the tails of the levels 7 to k, or after a prefix operator of a level those looser than it.
func (l *ladder) level(k, at int) (int, []int) {
	outer := l.log
	l.log = failure{}
	e, ev := l.climb(k, at)
	if e < 0 && l.log.at == at {
		l.log = expects(at, "an expression")
	}
	l.log = outer.join(l.log)
	return e, ev
}

func (l *ladder) climb(k, at int) (int, []int) {
	e, ev, top := -1, []int(nil), 7
	for _, o := range operators {
		if e >= 0 || o.how != "prefix" {
			continue
		}
		if a := l.read(pegText(o.text), at); a >= 0 {
			if b, in := l.level(o.level, l.spaces(a)); b >= 0 {
				e, top = b, o.level-1
				ev = append(append([]int{o.rule*2000 + at}, in...), o.rule*2000+1000+b)
			}
		}
	}
	if e < 0 {
		if b := l.read(pegNamed("a number", true, pegSeq(pegOf("a digit", isDigit), pegMany(pegOf("a digit", isDigit)))), at); b >= 0 {
			e, ev = b, []int{24000 + at, 25000 + b}
		} else if a := l.read(pegText("("), at); a >= 0 {
			if b, in := l.expression(l.spaces(a)); b >= 0 {
				e, ev = l.read(pegText(")"), l.spaces(b)), in
			}
		}
	}
	if e < 0 {
		return -1, nil
	}
	for level := top; level >= k; level-- {
		for again := true; again; {
			again = false
			for _, o := range operators {
				if o.level != level || o.how == "prefix" {
					continue
				}
				a := l.spaces(e)
				b := l.read(pegText(o.text), a)
				if b < 0 {
					continue
				}
				var in []int
				if o.how != "postfix" {
					right := level + 1
					if o.how == "right" {
						right = level
					}
					if b, in = l.level(right, l.spaces(b)); b < 0 {
						continue
					}
				}
				ev = append(append(append(ev, o.rule*2000+a), in...), o.rule*2000+1000+b)
				e, again = b, o.how == "left" || o.how == "postfix"
				break
			}
		}
	}
	return e, ev
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// OPERATORS BY LEVELS ARE THE LADDER OF RULES THEY STAND FOR (lib/grammar.oro, pg_climb): the same texts, the same events in the same order, and where a text is wrong the same place and
// the same things expected, on random expressions and texts near them. One code serves every level, and what says which was called, how a level leans and where a prefix operator's operand
// ends are each planted.
func TestOperatorsAreTheLadder(t *testing.T) {
	planted.Beside(t)
	r := rand.New(rand.NewSource(planted.Seed(t)))
	texts := []string{"1+2*3", "2^3^2", "10-4-3", "2^-1*3", "~1<2<3", "~1<2", "-2^2!", "1<2<3", "1 + ~ 2 + 3 < 4", "(1", "", "3!!", "- -1", "1 2"}
	for len(texts) < 600 {
		s := ""
		for n := 1 + r.Intn(5); n > 0; n-- {
			for r.Intn(4) == 0 {
				s += []string{"-", "~", " ", "("}[r.Intn(4)]
			}
			s += []string{"1", "23", "(4)", "(5+6)", "7!"}[r.Intn(5)]
			if n > 1 || r.Intn(6) == 0 {
				s += []string{"<", ">", "+", "-", "*", "^", " + ", "^", ")", "!"}[r.Intn(10)]
			}
		}
		texts = append(texts, s)
	}
	const source = "testdata/grammar_operators.oro"
	differ := func(lib, source string) (int, int, string) {
		t.Helper()
		exe := filepath.Join(t.TempDir(), "o.exe")
		if err := run("../../targets", source, "go", exe, lib, false, false, ""); err != nil {
			t.Fatal(err)
		}
		n, right, first := 0, 0, ""
		for i := 0; i < len(texts); i += 50 {
			out, err := program(exe, texts[i:i+50]...).Output()
			answers := strings.Split(strings.TrimSuffix(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n.\n"), "\n.\n")
			if err != nil || len(answers) != 50 {
				t.Fatalf("%d answers of 50, %v", len(answers), err)
			}
			for j, got := range answers {
				s := texts[i+j]
				l := &ladder{s: s}
				start := l.spaces(0)
				e, ev := l.expression(start)
				want := ""
				if e >= 0 {
					if e = l.spaces(e); e < len(s) {
						l.log = l.log.join(expects(e, "the end of the text"))
						e = -1
					}
				}
				if e < 0 {
					if want = "wrong"; got != want {
						want, got = sentence(s, l.log), spoken(got)
					}
				} else {
					right++
					want = strings.Trim(strings.ReplaceAll(fmt.Sprint(ev), " ", "\n"), "[]")
				}
				if got != want {
					if n++; first == "" {
						first = fmt.Sprintf("%q: %s\nwant %s", s, got, want)
					}
				}
			}
		}
		return n, right, first
	}
	n, right, first := differ("../../lib", source)
	if n > 0 {
		t.Errorf("%d of %d texts, the first %s", n, len(texts), first)
	}
	if right < 100 || right > 500 {
		t.Errorf("%d of %d texts are expressions; the search wants both kinds", right, len(texts))
	}
	if !planted.Due(t) {
		return
	}
	// the faults are the parse's, and a program that says no sentence compiles in half the time
	b, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	short := filepath.Join(t.TempDir(), "short.oro")
	if err := os.WriteFile(short, []byte(strings.Replace(string(b), "grammar.wrong(sums, src)", `"wrong"`, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	for what, change := range map[string][2]string{
		"every level answers as the loosest":       {"gc[g - 2] := 'level(q + k - 1)", "gc[g - 2] := 'level(q + n)"},
		"right leans left":                         {"if how == 114 { q + k - 1 } else { q + k }", "q + k"},
		"none is said twice":                       {"if how == 108 || how == 111 { g - t }", "if how == 108 || how == 111 || how == 110 { g - t }"},
		"a prefix operator takes one operand only": {"gc[a + 1] := 'call(q + ol[j] - 1)", "gc[a + 1] := 'call(q + n)"},
	} {
		if n, _, _ := differ(libraryWith(t, change[0], change[1]), short); n == 0 {
			t.Errorf("planted: %s, and no text of %d says so", what, len(texts))
		}
	}
}

// tree is a parse's tree as testdata/grammar_backwards.oro prints it over its text s: each node by its rule's number, a token by its letters. A name's predicate runs `let` and leaves
// nothing of it. A place is one letter, 33 on from it, of more than a byte past place 93: a text of 89 letters is longer once its spaces are written, and a tree read by bytes and places modulo 90 failed on one draw in some hundreds.
func tree(told, s string) string {
	events, out := []rune(told), ""
	for i := 0; i+3 <= len(events); i += 3 {
		r, at := int(events[i]-'0')*10+int(events[i+1]-'0'), int(events[i+2]-33)
		if r%2 == 1 {
			out += ")"
			continue
		}
		out += fmt.Sprintf("(%d", r/2)
		if i+6 <= len(events) && int(events[i+3]-'0')*10+int(events[i+4]-'0') == r+1 {
			if end := int(events[i+5] - 33); s[at:end] != "" && s[at] != '[' { // `[ ]` is `[]`
				out += " " + s[at:end]
			}
		}
	}
	return out
}

// A TREE IS WRITTEN AS A TEXT WHOSE TREE IT IS (lib/grammar.oro, unparse), on random texts of a language with operators, a word that is no name, comments, an optional comma no event tells
// of and a token within a token: written with a space, each text has the tree it was written of, and writes itself again; written with nothing, it is the text without its spaces.
func TestAGrammarReadBackwards(t *testing.T) {
	planted.Beside(t)
	r := rand.New(rand.NewSource(planted.Seed(t)))
	sp := func() string { return []string{"", "", "", " ", "  ", "#a 1\n"}[r.Intn(6)] }
	var sum func(deep int) string
	operand := func(deep int) string {
		s := []string{"", "", "", "-", "- -"}[r.Intn(5)] + sp()
		switch k := r.Intn(6); {
		case k == 0 && deep > 0:
			s += "(" + sum(deep-1) + ")"
		case k == 1 && deep > 0:
			s += "[" + sum(deep-1) + sp() + "," + sum(deep-1) + "]"
		case k == 2:
			s += "[" + sp() + "]"
		case k == 3:
			s += []string{"x", "lets", "le"}[r.Intn(3)]
		default:
			s += []string{"1", "20", "3.50"}[r.Intn(3)]
		}
		return s + sp() + []string{"", "", "!"}[r.Intn(3)]
	}
	sum = func(deep int) string {
		s := sp() + operand(deep)
		for n := r.Intn(3); n > 0; n-- {
			s += sp() + []string{"+", "-", "*", "^"}[r.Intn(4)] + sp() + operand(deep)
		}
		return s
	}
	var texts []string
	for len(texts) < 300 {
		s := ""
		for r.Intn(3) == 0 {
			s += sp() + "let " + sp() + "a" + sp() + "=" + sum(0) + ";"
		}
		if s += sum(2) + sp() + []string{"", ","}[r.Intn(2)] + sp(); len(s) < 90 { // a place is one letter of the program's output
			texts = append(texts, s)
		}
	}
	bare := strings.NewReplacer("#a 1\n", "", " ", "")
	differ := func(lib string) (int, string) {
		t.Helper()
		exe := filepath.Join(t.TempDir(), "b.exe")
		if err := run("../../targets", "testdata/grammar_backwards.oro", "go", exe, lib, false, false, ""); err != nil {
			t.Fatal(err)
		}
		answers := func(texts []string) [][]string { // each text's events, its plain text with nothing and with a space
			var all [][]string
			for i := 0; i < len(texts); i += 50 {
				out, err := program(exe, texts[i:i+50]...).Output()
				if err != nil {
					t.Fatal(err)
				}
				lines := strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n")
				for len(lines) > 1 {
					n := 3
					if lines[0] == "wrong" {
						n = 1
					}
					all, lines = append(all, append(lines[:n:n], "", "")[:3]), lines[n:]
				}
			}
			if len(all) != len(texts) {
				t.Fatalf("%d answers of %d", len(all), len(texts))
			}
			return all
		}
		n, first := 0, ""
		bad := func(format string, args ...any) {
			if n++; first == "" {
				first = fmt.Sprintf(format, args...)
			}
		}
		once := answers(texts)
		spaced := make([]string, len(texts))
		for i, a := range once {
			if a[0] == "wrong" {
				t.Fatalf("%q is no text of the language, and it was drawn as one", texts[i])
			}
			if want := strings.TrimSuffix(bare.Replace(texts[i]), ","); a[1] != want {
				bad("%q with nothing between is %q, want %q", texts[i], a[1], want)
			}
			spaced[i] = a[2]
		}
		for i, a := range answers(spaced) {
			switch {
			case a[0] == "wrong":
				bad("%q is written %q, no text of the language", texts[i], spaced[i])
			case tree(a[0], spaced[i]) != tree(once[i][0], texts[i]):
				bad("%q is written %q, of another tree:\n%s\n%s", texts[i], spaced[i], tree(once[i][0], texts[i]), tree(a[0], spaced[i]))
			case a[2] != spaced[i]:
				bad("%q is written again as %q", spaced[i], a[2])
			}
		}
		return n, first
	}
	if n, first := differ("../../lib"); n > 0 {
		t.Errorf("%d of %d texts, the first %s", n, len(texts), first)
	}
	if !planted.Due(t) {
		return
	}
	for what, change := range map[string][2]string{
		"a comma no event tells of is written": {"if d > 1 { (0, n) } else { again(pc, k, sp, n, rd, wait, quiet, 1) }", "again(pc + d, k, sp - 1, n, rd, wait, quiet, 0)"},
		"a gap forgotten when a choice fails":  {"kw[sp] := wait", "kw[sp] := 0"},
	} {
		if n, _ := differ(libraryWith(t, change[0], change[1])); n == 0 {
			t.Errorf("planted: %s, and no text of %d says so", what, len(texts))
		}
	}
}

// A TREE A PROGRAM MADE is written by the grammar, its tokens by the letters it points at; one the grammar has no text of, or that does not tell which of two texts it is, is refused
// and not guessed.
func TestAGrammarWritesAProgramsTree(t *testing.T) {
	t.Parallel()
	exe := filepath.Join(t.TempDir(), "t.exe")
	if err := run("../../targets", "testdata/grammar_tree.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	out, err := program(exe).Output()
	const want = "[12,7]\n[ 12 , 7 ]\nrefused\nrefused\nrefused"
	if got := strings.TrimSpace(strings.ReplaceAll(string(out), "\r\n", "\n")); err != nil || got != want {
		t.Errorf("%q (%v), want %q", got, err, want)
	}
}

// answered is what a program of examples/, built for Go, prints for its arguments.
func answered(t *testing.T, source string, args ...string) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "p.exe")
	if err := run("../../targets", source, "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	out, err := program(exe, args...).Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(strings.ReplaceAll(string(out), "\r\n", "\n"))
}

// EXPRESSIONS BY LEVELS OF OPERATORS (examples/num/calc.oro), each answer worked by hand.
func TestTheCalculatorAnswers(t *testing.T) {
	t.Parallel()
	cases := [][2]string{{"2 + 3 * 4", "14"}, {"10 - 4 - 3", "3"}, {"2 ^ 3 ^ 2", "512"}, {"-2 ^ 2", "-4"}, {"2 * -3 + 1", "-5"}, {"7 % 4 * 2", "6"},
		{"-(1 + 2)", "-3"}, {"(1 + 2", "line 1, column 7: expected `^`, `*`, `/`, `%`, `+`, `-` or `)`, the text ends there"},
		{"7 / (3 - 3)", "line 1, column 3: nothing is divided by zero"}, {"99999999999 * 99999999999", "line 1, column 13: a number of more than fifteen digits"}}
	var args, want []string
	for _, c := range cases {
		args, want = append(args, c[0]), append(want, c[1])
	}
	if got := answered(t, "../../examples/num/calc.oro", args...); got != strings.Join(want, "\n") {
		t.Errorf("printed\n%s\nwant\n%s", got, strings.Join(want, "\n"))
	}
}

// WHY A DOCUMENT IS NO JSON, IN WORDS A PERSON READS (examples/json/why.oro).
func TestWhyADocumentIsNoJSON(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	var args, want []string
	for i, c := range [][2]string{{`{"a": [1, 2.5e-3, "\u00e9 é"], "b": true}`, "right"},
		{"{\n  \"tls\": true\n  \"port\": 8080\n}", "line 3, column 3: expected `,` or `}`, found `\"port\": 8080`"},
		{"[1, 2, ]", "line 1, column 8: expected a value, found `]`"},
		{`{"é": .5}`, "line 1, column 7: expected a value, found `.5}`"},
		{`{a: 1}`, "line 1, column 2: expected a string or `}`, found `a: 1}`"},
		{`["\u12g4"]`, "line 1, column 7: expected a hexadecimal digit, found `g4\"]`"},
		{"[1, [2, 3]", "line 1, column 11: expected `,` or `]`, the text ends there"},
		{"{\"a\": \"xyz\n}", "line 1, column 11: expected an escape or `\"`, the line ends there"},
		{"{} {}", "line 1, column 4: expected the end of the text, found `{}`"}} {
		path := filepath.Join(dir, fmt.Sprint(i))
		if err := os.WriteFile(path, []byte(c[0]), 0o644); err != nil {
			t.Fatal(err)
		}
		args, want = append(args, path), append(want, path+": "+c[1])
	}
	if got := answered(t, "../../examples/json/why.oro", args...); got != strings.Join(want, "\n") {
		t.Errorf("printed\n%s\nwant\n%s", got, strings.Join(want, "\n"))
	}
}

// A DOCUMENT WITHOUT ITS SPACES (examples/json/squeeze.oro) is what Go's own json.Compact makes of it.
func TestSqueezeIsGosCompact(t *testing.T) {
	t.Parallel()
	docs := []string{`{ "a" : [ 1 , 2 ] , "b c" : { } }`, " [ [ ] , [ true , false , null ] ]\n", `{"x\"y" : -1.5e+3 , "é" : "a  b"}`, `7`}
	var want []string
	for _, d := range docs {
		var b bytes.Buffer
		if err := json.Compact(&b, []byte(d)); err != nil {
			t.Fatal(err)
		}
		want = append(want, b.String())
	}
	if got := answered(t, "../../examples/json/squeeze.oro", docs...); got != strings.Join(want, "\n") {
		t.Errorf("printed\n%s\nwant\n%s", got, strings.Join(want, "\n"))
	}
}
