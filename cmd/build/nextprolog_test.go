package build

// next/prolog against a second reading of its rules: resolution as Kowalski says it, over Robinson's unification by pairs that disagree and a substitution that
// is a list, with nothing of the library's machine in it: no cells, no trail, no order in which parts are made. Its every answer is checked once more, by
// putting its things for the unknowns and comparing: the question is then the head of a rule, whose goals are heads in their turn.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// plTerm is an unknown (name "" and its number), a number (name "#") or a name over its parts.
type plTerm struct {
	name  string
	n     int
	parts []*plTerm
}

type plRule struct {
	head  *plTerm
	goals []*plTerm
}

func plVar(n int) *plTerm                          { return &plTerm{n: n} }
func plNum(n int) *plTerm                          { return &plTerm{name: "#", n: n} }
func plName(name string, parts ...*plTerm) *plTerm { return &plTerm{name: name, parts: parts} }
func plCons(h, t *plTerm) *plTerm                  { return plName("[|]", h, t) }
func (t *plTerm) with(f func(*plTerm) *plTerm) *plTerm {
	if t.name == "" {
		return f(t)
	}
	u := &plTerm{name: t.name, n: t.n}
	for _, p := range t.parts {
		u.parts = append(u.parts, p.with(f))
	}
	return u
}

// say writes t as the notation reads it, its unknowns by `of`.
func (t *plTerm) say(of func(int) string) string {
	switch {
	case t.name == "":
		return of(t.n)
	case t.name == "#":
		return fmt.Sprint(t.n)
	case t.name == "[]":
		return "[]"
	case t.name == "[|]":
		s := "[" + t.parts[0].say(of)
		for t = t.parts[1]; t.name == "[|]"; t = t.parts[1] {
			s += ", " + t.parts[0].say(of)
		}
		if t.name != "[]" {
			s += " | " + t.say(of)
		}
		return s + "]"
	case len(t.parts) == 0:
		return "'" + t.name
	}
	var ps []string
	for _, p := range t.parts {
		ps = append(ps, p.say(of))
	}
	return "'" + t.name + "(" + strings.Join(ps, ", ") + ")"
}

// plSubst is a substitution: the last thing given, and the rest.
type plSubst struct {
	v    int
	t    *plTerm
	rest *plSubst
}

func (s *plSubst) of(t *plTerm) *plTerm {
	for t.name == "" {
		b := s
		for b != nil && b.v != t.n {
			b = b.rest
		}
		if b == nil {
			return t
		}
		t = b.t
	}
	return t
}
func (s *plSubst) all(t *plTerm) *plTerm {
	return t.with(func(v *plTerm) *plTerm {
		if u := s.of(v); u.name != "" {
			return s.all(u)
		} else {
			return u
		}
	})
}
func (s *plSubst) has(t *plTerm, v int) bool {
	t = s.of(t)
	if t.name == "" {
		return t.n == v
	}
	for _, p := range t.parts {
		if s.has(p, v) {
			return true
		}
	}
	return false
}

// one makes a and b one, by the first pair that disagrees and again (Robinson 1965).
func (s *plSubst) one(a, b *plTerm) (*plSubst, bool) {
	a, b = s.of(a), s.of(b)
	switch {
	case a.name == "" && b.name == "" && a.n == b.n:
		return s, true
	case a.name == "":
		return &plSubst{a.n, b, s}, !s.has(b, a.n)
	case b.name == "":
		return &plSubst{b.n, a, s}, !s.has(a, b.n)
	case a.name != b.name || a.n != b.n || len(a.parts) != len(b.parts):
		return s, false
	}
	for i := range a.parts {
		var ok bool
		if s, ok = s.one(a.parts[i], b.parts[i]); !ok {
			return s, false
		}
	}
	return s, true
}

// plProof is how a goal was come to: the rule as it was used, and its goals.
type plProof struct {
	goal *plTerm
	rule int
	used plRule
	next *plProof // in the order the goals were taken
}

type plSearch struct {
	rules []plRule
	left  int // how many rules may still be tried
	fresh int
	yes   func(*plSubst, *plProof) bool // false where no more is wanted
}

// solve takes the first goal, and each rule in order; false where the looking was stopped.
func (q *plSearch) solve(goals []*plTerm, s *plSubst, pf *plProof) bool {
	if len(goals) == 0 {
		return q.yes(s, pf)
	}
	for i, r := range q.rules {
		if r.head.name != goals[0].name {
			continue
		}
		if q.left--; q.left < 0 {
			return false
		}
		at := q.fresh
		q.fresh += 100
		anew := func(v *plTerm) *plTerm { return plVar(at + v.n) }
		used := plRule{head: r.head.with(anew)}
		for _, g := range r.goals {
			used.goals = append(used.goals, g.with(anew))
		}
		if s2, ok := s.one(goals[0], used.head); ok {
			if !q.solve(append(append([]*plTerm{}, used.goals...), goals[1:]...), s2, &plProof{goals[0], i, used, pf}) {
				return false
			}
		}
	}
	return true
}

// plChecks says that what was found is a proof: with the answer's things for the unknowns, the first goal is the first rule's head to the letter, and so on.
func plChecks(rules []plRule, question *plTerm, s *plSubst, pf *plProof) error {
	var steps []*plProof
	for ; pf != nil; pf = pf.next {
		steps = append([]*plProof{pf}, steps...)
	}
	plain := func(t *plTerm) string { return s.all(t).say(func(n int) string { return fmt.Sprint("_", n) }) }
	goals := []string{plain(question)}
	for _, p := range steps {
		if len(goals) == 0 || goals[0] != plain(p.used.head) {
			return fmt.Errorf("a goal is not the head of the rule it was made by")
		}
		// the rule used is the rule itself, its unknowns called otherwise
		written := func(t *plTerm, base int) string { return t.say(func(n int) string { return fmt.Sprint("v", n-base) }) }
		base := -1
		_ = p.used.head.with(func(v *plTerm) *plTerm { base = v.n / 100 * 100; return v })
		for _, g := range p.used.goals {
			_ = g.with(func(v *plTerm) *plTerm { base = v.n / 100 * 100; return v })
		}
		r := rules[p.rule]
		if written(r.head, 0) != written(p.used.head, base) || len(r.goals) != len(p.used.goals) {
			return fmt.Errorf("a rule that is none of them")
		}
		var next []string
		for i, g := range p.used.goals {
			if written(r.goals[i], 0) != written(g, base) {
				return fmt.Errorf("a goal that is not the rule's")
			}
			next = append(next, plain(g))
		}
		goals = append(next, goals[1:]...)
	}
	if len(goals) > 0 {
		return fmt.Errorf("goals are left")
	}
	return nil
}

// plDraw draws a thing of depth d at most over the unknowns 0..3, and a set of rules.
func plDraw(g *draws, d int) *plTerm {
	switch k := g.to(9); {
	case k < 3 || d == 0 && k > 6:
		return plVar(int(g.to(4)))
	case k == 3:
		return plNum(int(g.to(3)))
	case k == 4:
		return plName("[]")
	case k < 7 || d == 0:
		return plName("ab"[g.to(2):][:1])
	case k == 7:
		return plCons(plDraw(g, d-1), plDraw(g, d-1))
	}
	if g.to(2) == 0 {
		return plName("s", plDraw(g, d-1))
	}
	return plName("f", plDraw(g, d-1), plDraw(g, d-1))
}

const plSets = 6

// plRules is plSets sets of rules, each of three relations of two things, and `go`, which asks the first of the i-th. The last set is not drawn: it has what each fault below is seen by, whatever is drawn.
func plRules(g *draws) (rs []plRule, text string) {
	rs = append(rs, plRule{head: plName("made", plName("f", plVar(0), plVar(1)))})
	for i := range plSets {
		rel := func() string { return fmt.Sprintf("%c%d", "pqr"[g.to(3)], i) }
		rs = append(rs, plRule{plName("go", plNum(i), plVar(0), plVar(1)), []*plTerm{plName(fmt.Sprint("p", i), plVar(0), plVar(1))}})
		if i == plSets-1 {
			x, y, a, b := plVar(0), plVar(1), plName("a"), plName("b")
			rs = append(rs,
				plRule{plName("p5", x, x), []*plTerm{plName("q5", x, y), plName("r5", y, x)}}, // the first has two answers, of which the second goes on
				plRule{plName("p5", x, a), []*plTerm{plName("same", x, plName("s", x))}},      // nothing is a part of itself
				plRule{plName("p5", x, y), []*plTerm{plName("same", plName("s", a), y)}},
				plRule{plName("q5", a, a), nil}, plRule{plName("q5", b, b), nil}, plRule{plName("r5", b, b), nil}, plRule{plName("same", x, x), nil})
			continue
		}
		for _, c := range "pqr" {
			for n := range int(3 + g.to(3)) {
				r := plRule{head: plName(fmt.Sprintf("%c%d", c, i), plDraw(g, 2), plDraw(g, 2))}
				for range int(g.to(3)) * min(n, 1) {
					r.goals = append(r.goals, plName(rel(), plDraw(g, 1), plDraw(g, 1)))
				}
				rs = append(rs, r)
			}
		}
	}
	for _, r := range rs {
		name := func(n int) string { return "xyzw"[n:][:1] }
		say := func(t *plTerm) string { return strings.TrimPrefix(t.say(name), "'") }
		text += "        " + say(r.head)
		for i, q := range r.goals {
			text += []string{" if ", ", "}[min(i, 1)] + say(q)
		}
		text += "\n"
	}
	return rs, text
}

const prologProgram = `use next/prolog (prolog)
use io
export fn main() {
    r = prolog {
RULES    }
    go = prolog.called(r, "go")
    f = prolog.called(r, "f")
    prolog.with(r, 2^14, fn(p) {
        loop i = 0 invariant 0 <= i {
            i >= SETS -> ()
            else -> {
                p.clear()
                x = p.any()
                y = p.any()
                z = p.any()
                a = p.term(f, array { x, y })
                w = if i / 6 == 2 { a } else { x }
                it = p.list(array { x, y, z })
                p.ask(go, array { p.number(i mod 6), w, if i / 6 == 1 { x } else if i / 6 == 2 { p.list(array { z, x }) } else { y } })
                loop k = 0, steps = 0 invariant 0 <= k && 0 <= steps && steps <= 10000 {
                    k >= 8 || steps > 1000 -> io.print_line("enough")
                    // a few steps at a time: where it was stopped is nothing it remembers
                    else -> case p.next(37) {
                        prolog.'yes -> { io.print_line(p.text(it)); again(k + 1, steps + 37) }
                        prolog.'no -> io.print_line("no more")
                        prolog.'out_of_steps -> again(k, steps + 37)
                        prolog.'out_of_room -> io.print_line("enough")
                    }
                }
                again(i + 1)
            }
        }
    })
}
`

var plUnknown = regexp.MustCompile(`_\d+`)

// plCalled calls a line's unknowns _0, _1 … as they come.
func plCalled(line string) string {
	seen := map[string]string{}
	return plUnknown.ReplaceAllStringFunc(line, func(v string) string {
		if seen[v] == "" {
			seen[v] = fmt.Sprint("_", len(seen))
		}
		return seen[v]
	})
}

func TestPrologAnswersWhatItsRulesDo(t *testing.T) {
	planted.Beside(t)
	g := &draws{relateSeed(t)}
	rules, text := plRules(g)
	src := strings.NewReplacer("RULES", text, "SETS", fmt.Sprint(3*plSets)).Replace(prologProgram)

	// what every question is answered by, in order, and whether that is all there is
	var want [][]string
	var all []bool
	answers := 0
	for i := range 3 * plSets {
		x, y, z := plVar(0), plVar(1), plVar(2)
		a, b := x, y
		switch i / plSets {
		case 1:
			b = x
		case 2:
			a, b = plName("f", x, y), plCons(z, plCons(x, plName("[]")))
		}
		ask := plName("go", plNum(i%plSets), a, b)
		var lines []string
		q := &plSearch{rules: rules, left: 6000, fresh: 100}
		q.yes = func(s *plSubst, pf *plProof) bool {
			if err := plChecks(rules, ask, s, pf); err != nil {
				t.Fatalf("the reference is wrong of %d: %v", i, err)
			}
			said := func(v *plTerm) string { return s.all(v).say(func(n int) string { return fmt.Sprint("_", n) }) }
			lines = append(lines, plCalled("["+said(x)+", "+said(y)+", "+said(z)+"]"))
			return len(lines) < 8
		}
		all = append(all, q.solve([]*plTerm{ask}, nil, nil))
		want = append(want, lines)
		answers += len(lines)
	}
	if answers < 5 {
		t.Fatalf("%d answers are too few to say anything", answers)
	}

	// agrees says whether out is the reference's: the same answers in the same order, and `no more` only where there is no more. Where the library stopped, what it had said is said by both.
	agrees := func(out string) error {
		i, k, whole := 0, 0, 0
		for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
			switch {
			case i >= len(want):
				return fmt.Errorf("more is said than was asked")
			case line == "no more":
				if !all[i] || k != len(want[i]) {
					return fmt.Errorf("question %d: no more after %d answers of %d (all of them: %v)", i, k, len(want[i]), all[i])
				}
				i, k, whole = i+1, 0, whole+1
			case line == "enough":
				i, k = i+1, 0
			case k >= len(want[i]):
				return fmt.Errorf("question %d: an answer too many, %s", i, line)
			case plCalled(line) != want[i][k]:
				return fmt.Errorf("question %d, answer %d: %s, and the reference says %s", i, k, line[:min(len(line), 200)], want[i][k])
			default:
				k++
			}
		}
		if i != len(want) {
			return fmt.Errorf("%d questions were answered of %d", i, len(want))
		}
		if whole < 3 {
			return fmt.Errorf("only %d questions were answered to their end", whole)
		}
		return nil
	}
	targets := []string{"go", "windows"}
	if _, err := exec.LookPath("node"); err == nil {
		targets = append(targets, "browser")
	}
	for _, target := range targets {
		if err := agrees(relateRun(t, "../../lib", src, target)); err != nil {
			t.Errorf("%s: %v\n%s", target, err, text)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, f := range [][2]string{
		{"if w == v { g[STATE] := FAIL } else {", "if false { () } else {"},                                                               // an unknown in what it is given
		{"if v / 2 < g[ROOF] && 0 <= t", "if v / 2 < 0 && 0 <= t"},                                                                        // what was given is not taken back
		{"g[THEN] := cell(if c < end { fit(c + 1, end, k) } else { end })", "g[THEN] := cell(end)"},                                       // one rule is tried
		{"loop i = 0 { i >= many -> (); else -> { hold(i, NONE); again(i + 1) } }", ""},                                                   // a rule's unknowns as the last rule left them
		{"r.key[c] >= 0 || k >= 0 || r.key[c] == k -> c", "k >= 0 || r.key[c] == k -> c"},                                                 // a rule whose first part is anything is passed over
		{"if c >= end { g[STATE] := FAIL } else {", "if c >= end { g[THEN] := 0; g[END] := 0; g[PICKED] := 0; g[STATE] := FAIL } else {"}, // `no` before all was tried
	} {
		err := agrees(relateRun(t, plFaulty(t, f), src, "go"))
		if err == nil {
			t.Errorf("with the fault %q nothing was seen", f[1])
			continue
		}
		seen := err.Error() // without the occurs check a thing may have no end
		t.Logf("%q: %s", f[1], seen[:min(len(seen), 200)])
	}
}

// plFaulty is the library with prolog.oro's f[0] written f[1].
func plFaulty(t *testing.T, f [2]string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("../../lib")); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "next", "prolog.oro")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(b), f[0]); n != 1 {
		t.Fatalf("prolog.oro has %q %d times, and the fault changes it once", f[0], n)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(b), f[0], f[1], 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// ONE TEXT, READ TWICE: rules without parts that do not go round are what `next/rules` reads too, and what follows is the same, as sets.
const bothTexts = `    two(x, z) if e(x, y), e(y, z)
    near(x, y) if e(x, y)
    near(x, y) if two(x, y)
    both(x, y) if near(x, y), f(y, x)
    path(x, y) if e(x, y)
    path(x, z) if e(x, y), path(y, z)
    ring(x, y) if path(x, y), f(y, x), near(x, y)
`

const bothByRules = `use next/rules (rules)
use next/relation as rel
use io
fn said(m ∈ Array(0..1)) (String) { loop i = 0, s = "" { i >= len(m) -> s; else -> again(i + 1, s ++ decimal(m[i])) } }
fn marked(r ∈ Array(rel.Row)) (Array(0..1)) {
    var m := array { 0 : _ ∈ 0..63 }
    loop i = 0 invariant 0 <= i { i >= len(r) -> (); else -> { k = 8 * rel.first(r[i]) + rel.second(r[i]); if k < 64 { m[k] := 1 } else { () }; again(i + 1) } }
    alloc(m)
}
export fn main() {
    s = rules {
TEXT    }
    e = rel.of(array { EROWS })
    f = rel.of(array { FROWS })
    given = rules.told(rules.told(rules.nothing, rules.called(s, "e"), e), rules.called(s, "f"), f)
    ps = array { rules.called(s, "two"), rules.called(s, "near"), rules.called(s, "both"), rules.called(s, "path"), rules.called(s, "ring") }
    case rules.follow(s, given, 4096) {
        'none -> io.print_line("no room")
        'some(all) -> loop i = 0 { i >= 5 -> (); else -> { io.print_line(said(marked(rules.rows(all, ps[i])))); again(i + 1) } }
    }
}
`

const bothByProlog = `use next/prolog (prolog)
use io
fn said(m ∈ Array(0..1)) (String) { loop i = 0, s = "" { i >= len(m) -> s; else -> again(i + 1, s ++ decimal(m[i])) } }
export fn main() {
    r = prolog {
TEXTFACTS        what(0, x, y) if two(x, y)
        what(1, x, y) if near(x, y)
        what(2, x, y) if both(x, y)
        what(3, x, y) if path(x, y)
        what(4, x, y) if ring(x, y)
    }
    what = prolog.called(r, "what")
    prolog.with(r, 2^14, fn(p) {
        loop i = 0 invariant 0 <= i {
            i >= 5 -> ()
            else -> {
                p.clear()
                x = p.any()
                y = p.any()
                p.ask(what, array { p.number(i mod 5), x, y })
                var m := array { 0 : _ ∈ 0..63 }
                loop k = 0 invariant 0 <= k && k <= 10000 {
                    k >= 10000 -> io.print_line("never")
                    else -> case p.next(100000) {
                        prolog.'yes -> {
                            of = fn(w) { case p.look(w) { prolog.'number(n) -> n mod 8; prolog.'thing(_) -> 0; prolog.'anything(_) -> 0 } }
                            m[8 * of(x) + of(y)] := 1
                            again(k + 1)
                        }
                        prolog.'no -> io.print_line(said(alloc(m)))
                        prolog.'out_of_steps -> io.print_line("out of steps")
                        prolog.'out_of_room -> io.print_line("out of room")
                    }
                }
                again(i + 1)
            }
        }
    })
}
`

func TestPrologAndRulesAgree(t *testing.T) {
	t.Parallel()
	g := &draws{relateSeed(t)}
	type rel [8][8]bool
	var e, f rel
	facts, erows, frows := "", []string{}, []string{}
	for x := range 8 {
		for y := range 8 {
			if x < y && (g.to(3) == 0 || x+1 == y && x%3 == 0) {
				e[x][y] = true
				facts += fmt.Sprintf("    e(%d, %d)\n", x, y)
				erows = append(erows, fmt.Sprintf("rel.row(%d, %d)", x, y))
			}
			if g.to(3) == 0 || x == y {
				f[x][y] = true
				facts += fmt.Sprintf("    f(%d, %d)\n", x, y)
				frows = append(frows, fmt.Sprintf("rel.row(%d, %d)", x, y))
			}
		}
	}
	// the same by every thing in every place
	each := func(p func(x, y int) bool) (r rel) {
		for x := range 8 {
			for y := range 8 {
				r[x][y] = p(x, y)
			}
		}
		return r
	}
	some := func(p func(y int) bool) bool {
		for y := range 8 {
			if p(y) {
				return true
			}
		}
		return false
	}
	two := each(func(x, z int) bool { return some(func(y int) bool { return e[x][y] && e[y][z] }) })
	near := each(func(x, y int) bool { return e[x][y] || two[x][y] })
	both := each(func(x, y int) bool { return near[x][y] && f[y][x] })
	path := e
	for range 8 {
		path = each(func(x, z int) bool { return path[x][z] || some(func(y int) bool { return e[x][y] && path[y][z] }) })
	}
	ring := each(func(x, y int) bool { return path[x][y] && f[y][x] && near[x][y] })
	once := ""
	for _, r := range []rel{two, near, both, path, ring} {
		for x := range 8 {
			for y := range 8 {
				once += map[bool]string{true: "1", false: "0"}[r[x][y]]
			}
		}
		once += "\n"
	}
	src := strings.NewReplacer("TEXT", bothTexts, "EROWS", strings.Join(erows, ", "), "FROWS", strings.Join(frows, ", ")).Replace(bothByRules)
	if got := relateRun(t, "../../lib", src, "go"); got != once {
		t.Errorf("by next/rules: %s", firstDifference(got, once))
	}
	src = strings.NewReplacer("TEXTFACTS", bothTexts+facts).Replace(bothByProlog)
	relateHolds(t, src, once, "prolog.oro",
		[2]string{"g[THEN] := cell(if c < end { fit(c + 1, end, k) } else { end })", "g[THEN] := cell(end)"})
}

func TestAPrologTextIsRefusedForWhatIsWrong(t *testing.T) {
	t.Parallel()
	for _, c := range [][2]string{
		{"p('a)\n q(x) if p(x), s(x)", "no rule says when this holds"},
		{"p('a)\n p('a, 'b)", "this relation is of another number of things in another place"},
		{"p(X y)", "a `,` or a `)` stands after a part"},
		{"p([x | y, z])", "a list ends after what stands behind `|`"},
		{"p('f(1, 2)", "the rules end in the middle of one"},
		{"p(12a)", "a number is of digits"},
		{"p(1099511627777)", "a number is 2^40 at most"},
		{"p('1)", "a name begins with a letter"},
		{"p", "the rules end in the middle of one"},
		{"p('f(1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16))", "a thing is of 15 parts at most"},
		{" ", "there is no rule"},
	} {
		refusedWith(t, c[0], "use next/prolog (prolog)\nuse io\nexport fn main() {\n    r = prolog { "+c[0]+" }\n    io.print_line(decimal(prolog.called(r, \"p\")))\n}\n", nil, c[1])
	}
	asks := func(name, args string) string {
		return "use next/prolog (prolog)\nuse io\nexport fn main() {\n    r = prolog { p('a, x) }\n    o = prolog.called(r, \"" + name + "\")\n" +
			"    prolog.with(r, 100, fn(p) {\n        x = p.any()\n        p.ask(o, array { " + args + " })\n        case p.next(100) { prolog.'yes -> io.print_line(p.text(x)); prolog.'no -> io.print_line(\"-\"); prolog.'out_of_steps -> io.print_line(\"-\"); prolog.'out_of_room -> io.print_line(\"-\") }\n    })\n}\n"
	}
	refusedWith(t, "a question of the relation's two things", asks("p", "x, x"), nil, "")
	refusedWith(t, "a question of one thing", asks("p", "x"), nil, "it_is_of = 2, n = 1")
	refusedWith(t, "a relation there is not", asks("r", "x, x"), nil, "a call passes -1")
}
