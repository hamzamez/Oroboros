package build

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// WHAT THE LIBRARY SAID OF ITSELF AND NOTHING ASKED (leavingnext-2026-12-31): each sentence is asked here of random values, by a program that works them out as it runs, on Go, on Windows and in the browser's engine. A fault is one line of the
// library changed in a copy of it, and must be seen.

// unsaid runs src on each target and holds it to want, and then to each fault, a file of lib, what stands there once, and what is put for it.
func unsaid(t *testing.T, src string, want func(out string) error, faults ...[3]string) {
	t.Helper()
	for _, target := range []string{"go", "windows", "browser"} {
		if err := want(relateRun(t, "../../lib", src, target)); err != nil {
			t.Errorf("%s: %v", target, err)
		}
	}
	if !planted.DueAt(t, 1) {
		return
	}
	for _, f := range faults {
		dir := t.TempDir()
		if err := os.CopyFS(dir, os.DirFS("../../lib")); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, f[0])
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(string(b), f[1]); n != 1 {
			t.Fatalf("%s has %q %d times, and the fault changes it once", f[0], f[1], n)
		}
		if err := os.WriteFile(path, []byte(strings.Replace(string(b), f[1], f[2], 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		got := relateRun(t, dir, src, "go")
		if strings.HasPrefix(got, "refused: ") {
			t.Errorf("with %q for %q the program is refused, and the law is not asked: %s", f[2], f[1], got[:min(len(got), 300)])
		} else if err := want(got); err == nil {
			t.Errorf("with %q for %q nothing is seen", f[2], f[1])
		} else {
			t.Logf("%q for %q: %v", f[2], f[1], err)
		}
	}
}

func saysOnly(want string) func(string) error {
	return func(out string) error {
		if out != want {
			return fmt.Errorf("%s", firstDifference(out, want))
		}
		return nil
	}
}

// OF TWO NUMBERS NO TWO SEEDS ARE ONE (next/random): the number is found again from the state, by the inverse of each step of `stirred`, so of each number drawn, and of the ends, the state is no other's.
func TestASeedIsOfOneNumber(t *testing.T) {
	t.Parallel()
	seed := relateSeed(t)
	src := `use next/random
use io
` + wording + `
fn said(n ∈ 0..2^63-1) () { s = random.seed(n); io.print_line(decimal(n) ++ " " ++ decimal(s.a) ++ " " ++ decimal(s.b)) }
export fn main() {
    said(0)
    said(1)
    said(2^32 - 1)
    said(2^32)
    said(2^63 - 1)
    ignore(loop k = 0, s0 = ` + fmt.Sprint(seed) + ` { k >= 200 -> s0; else -> { (x, s1) = word(s0); said(x * (1 + k % 2 * 2^14)); again(k + 1, s1) } })
}
`
	back := func(x uint32) uint32 {
		inverse := func(m int64) uint32 {
			return uint32(new(big.Int).ModInverse(big.NewInt(m), big.NewInt(1<<32)).Int64())
		}
		x ^= x >> 16
		x *= inverse(0xc2b2ae35)
		x ^= x>>13 ^ x>>26
		x *= inverse(0x85ebca6b)
		return x ^ x>>16
	}
	unsaid(t, src, func(out string) error {
		lines := strings.Split(strings.TrimSpace(out), "\n")
		if len(lines) != 205 {
			return fmt.Errorf("%d lines: %s", len(lines), out)
		}
		for _, l := range lines {
			var n, a, b uint64
			if _, err := fmt.Sscan(l, &n, &a, &b); err != nil {
				return fmt.Errorf("%q: %v", l, err)
			}
			if m := uint64(back(uint32(b))^0x9e3779b9)<<32 | uint64(back(uint32(a))); m != n {
				return fmt.Errorf("the state of %d is that of %d", n, m)
			}
		}
		return nil
	}, [3]string{"next/random.oro", "high = n / 2^32\n", "high = n / 2^33\n"}, [3]string{"next/random.oro", "0xc2b2ae35", "0xc2b2ae34"})
}

// AN ERROR LED FROM ONE MODULE'S SET TO ANOTHER'S is led as functions are put together (lib/result.oro), and what is no error is left as it is.
func TestAnErrorIsLedOnAsFunctionsAre(t *testing.T) {
	t.Parallel()
	src := `use result as res
use io
` + drawing + `
set R = res.Result(Int, Int)
fn drawn(x ∈ Int) (R) { if x % 2 == 0 { res.'ok(x) } else { res.'err(x) } }
fn alike(a ∈ R, b ∈ R) (Bool) { case a { res.'ok(x) -> case b { res.'ok(y) -> x == y; res.'err(_) -> false }; res.'err(x) -> case b { res.'ok(_) -> false; res.'err(y) -> x == y } } }
export fn main() {
    f = fn(e) { e * 3 mod 1000003 }
    g = fn(e) { e + 7 }
    ignore(loop k = 0, s0 = ` + fmt.Sprint(relateSeed(t)) + ` { k >= 50 -> s0; else -> {
        s = next(s0)
        r = drawn(s / 64)
        io.print_line((if alike(res.err_map(fn(e) { e }, r), r) { "same" } else { "another" }) ++ (if alike(res.err_map(fn(e) { g(f(e)) }, r), res.err_map(g, res.err_map(f, r))) { " same" } else { " another" })
            ++ (case res.err_map(g, r) { res.'ok(x) -> if x == s / 64 { " same" } else { " another" }; res.'err(x) -> if x == s / 64 + 7 { " same" } else { " another" } }))
        again(k + 1, s)
    } })
}
`
	unsaid(t, src, saysOnly(strings.Repeat("same same same\n", 50)), [3]string{"result.oro", "'err(e) -> 'err(f(e))", "'err(e) -> 'err(f(f(e)))"})
}

// saidValue draws one value of a set that has every part a set is made of; its texts are of letters of one to four bytes and of every byte below 32. Its table has something in it: one with nothing, of pairs, is refused beside another by `==` (leavingnext-2026-12-31). TURN is U+202E, which turns a line round, or in its place a letter a source file may hold.
const saidValue = `
set Shape = 'dot ∪ 'circle(Int) ∪ 'named(String × Bool)
set V = record { name ∈ String, note ∈ Option(String), sum ∈ D(2, -10^6..10^6), at ∈ -10^9..10^9, on ∈ Array(0..9 × Bool), shape ∈ Shape }
fn letter(x ∈ Nat) (String) { case x % 6 { 0 -> string_of(x / 6 % 32); 1 -> array { "\"", "\\", "é", "TURN", "漢", "😀", "/", "\u{7f}" }[x / 6 % 8]; _ -> string_of(32 + x / 6 % 95) } }
fn wordy(s0 ∈ 1..2147483646) (w ∈ String, s ∈ 1..2147483646) {
    n = s0 / 64 % 9
    loop i = 0, w = "", s = s0 invariant 0 <= i && 1 <= s && s <= 2147483646 { i >= n -> (w, s); else -> { s1 = next(s); again(i + 1, w ++ letter(s1 / 64), s1) } }
}
fn value(s0 ∈ 1..2147483646) (v ∈ V, s ∈ 1..2147483646) {
    (a, s1) = wordy(s0)
    (b, s2) = wordy(next(s1))
    x = next(s2)
    y = next(x)
    n = 1 + y / 64 % 3
    (record {
        name : a, note : if x / 64 % 3 == 0 { 'none } else { 'some(b) }, sum : (x % 200000001 - 100000000) * 0.01, at : y % 2000000001 - 10^9, on : array { ((y / 64 + k) % 10, k % 2 == 0) : k ∈ 0..n - 1 },
        shape : case x / 64 % 4 { 0 -> 'dot; 1 -> 'circle(y - 2^30); _ -> 'named((a, y % 2 == 0)) }
    }, next(y))
}
`

// A VALUE'S JSON IS READ AS THE VALUE (next/json), and is JSON to others: Go reads it, and finds the name there. The first value's name is of the bytes that JSON has a letter for and of two it has none for: one draw in ten held no backspace. The first asked had a byte below 32 in it, and was written as it stood: no JSON, and not read.
func TestAnyValueIsReadFromItsJson(t *testing.T) {
	t.Parallel()
	const rounds = 60
	src := `use next/json
use io
` + drawing + strings.ReplaceAll(saidValue, "TURN", `\u{202e}`) + `
export fn main() {
    ignore(loop k = 0, s0 = ` + fmt.Sprint(relateSeed(t)) + ` { k >= ` + fmt.Sprint(rounds) + ` -> s0; else -> {
        (v0, s) = value(s0)
        v = if k == 0 { v0 with { name : "\u{8}\u{9}\u{a}\u{c}\u{d}\u{1}\u{1f}" } } else { v0 }
        w = json.text(V, v)
        io.print_line((case json.read(V, w) { 'some(u) -> if u == v { "same " } else { "another " }; 'none -> "none " }) ++ w)
        again(k + 1, s)
    } })
}
`
	unsaid(t, src, func(out string) error {
		lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
		if len(lines) != rounds {
			return fmt.Errorf("%d lines: %s", len(lines), out)
		}
		for _, l := range lines {
			text, same := strings.CutPrefix(l, "same ")
			var v struct{ Name string }
			if err := json.Unmarshal([]byte(text), &v); !same || err != nil {
				return fmt.Errorf("%q, and Go: %v", l, err)
			}
		}
		return nil
	}, [3]string{"next/json.oro", "if c < 32 { 117 } else { 0 }", "0"}, [3]string{"next/json.oro", "98 -> 8;", "98 -> 9;"})
}

// A LETTER PAST 65535 IN TWO HALVES, as others write it, is that letter, and a half alone is none.
func TestALetterOfTwoHalvesIsRead(t *testing.T) {
	t.Parallel()
	const src = `use io
use next/json
fn said(s ∈ String) (String) { case json.read(String, s) { 'some(t) -> t; 'none -> "none" } }
export fn main() () {
    texts = array { "\"\\ud83d\\ude00x\"", "\"\\uD83D\"", "\"\\ud83d\\u0041\"", "\"\\ude00\\ud83d\"", "\"\\udbff\\udfff\"", "\"\\ud800\\udc00\"" }
    loop i = 0 { i >= len(texts) -> (); else -> { io.print_line(said(texts[i])); again(i + 1) } }
}
`
	unsaid(t, src, saysOnly("😀x\n\uFFFD\n\uFFFDA\n\uFFFD\uFFFD\n\U0010FFFF\n\U00010000\n"), [3]string{"next/json.oro", "if l / 1024 == 55 {", "if l / 1024 == 54 {"})
}

// A VALUE'S TEXT, PUT IN A PROGRAM, IS THE VALUE (next/show): the texts one program writes stand in a second beside the same values drawn again.
func TestAnyValuesTextIsTheValueInAProgram(t *testing.T) {
	planted.Beside(t)
	const rounds = 8
	seed := relateSeed(t)
	head := "use next/show\nuse io\n" + drawing + strings.ReplaceAll(saidValue, "TURN", "e")
	draws := func(what string) string {
		return head + `
export fn main() {
    ignore(loop k = 0, s0 = ` + fmt.Sprint(seed) + ` { k >= ` + fmt.Sprint(rounds) + ` -> s0; else -> { (v, s) = value(s0); ` + what + `; again(k + 1, s) } })
}
`
	}
	first := draws("io.print_line(show.text(V, v))")
	shown := relateRun(t, "../../lib", first, "go")
	second := func(shown string) (string, error) {
		lines := strings.Split(strings.TrimSuffix(shown, "\n"), "\n")
		if len(lines) != rounds {
			return "", fmt.Errorf("%d lines: %s", len(lines), shown)
		}
		arms := ""
		for k, l := range lines {
			arms += fmt.Sprintf("    %d -> v == %s\n", k, l)
		}
		return draws(`io.print_line(if same(k, v) { "same" } else { "another" })`) + "fn same(k ∈ Int, v ∈ V) (Bool) { case k {\n" + arms + "    _ -> false\n} }\n", nil
	}
	want := strings.Repeat("same\n", rounds)
	src, err := second(shown)
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"go", "windows", "browser"} {
		if got := relateRun(t, "../../lib", first, target); got != shown {
			t.Errorf("%s writes them otherwise: %s", target, firstDifference(got, shown))
		}
	}
	if got := relateRun(t, "../../lib", src, "go"); got != want {
		t.Errorf("%s\n%s", firstDifference(got, want), shown)
	}
	if !planted.Due(t) {
		return
	}
	lib := t.TempDir()
	if err := os.CopyFS(lib, os.DirFS("../../lib")); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(lib, "next", "show.oro")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	const of, to = "92 -> 92; ", "" // a backslash as it stands
	if strings.Count(string(b), of) != 1 {
		t.Fatalf("show.oro has %q %d times", of, strings.Count(string(b), of))
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(b), of, to, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	const slash = `export fn main() { io.print_line(show.text("a\\nb")) }`
	if got := relateRun(t, lib, "use next/show\nuse io\n"+slash, "go"); got != "\"a\\nb\"\n" || relateRun(t, "../../lib", "use next/show\nuse io\n"+slash, "go") != "\"a\\\\nb\"\n" {
		t.Errorf("a backslash as it stands is not seen: %q", got)
	}
}

// ROWS WRITTEN AS A SHEET ARE READ AS THE ROWS (next/csv, `records` of the table of `text`), but that a text there may or may not be, and is there and empty, is read as one that is not.
func TestRowsAreReadFromTheirSheet(t *testing.T) {
	t.Parallel()
	src := `use next/csv
use result
use io
` + drawing + strings.ReplaceAll(saidValue, "TURN", `\u{202e}`) + `
set Row = record { name ∈ String, note ∈ Option(String), sum ∈ D(2, -10^6..10^6), at ∈ -10^9..10^9, paid ∈ Bool, left ∈ Option(0..9) }
fn row(s0 ∈ 1..2147483646) (r ∈ Row, s ∈ 1..2147483646) {
    (v, s) = value(s0)
    (record { name : v.name, note : v.note, sum : v.sum, at : v.at, paid : s % 2 == 0, left : if s / 64 % 2 == 0 { 'none } else { 'some(s / 128 % 10) } }, s)
}
fn alike(a ∈ Row, b ∈ Row) (Bool) { a.name == b.name && a.sum == b.sum && a.at == b.at && a.paid == b.paid && a.left == b.left && b.note == (case a.note { 'some(w) -> if w == "" { 'none } else { a.note }; 'none -> 'none }) }
fn said(xs ∈ Array(Row)) (String) {
    b = utf8_encode(csv.text(Row, xs))
    if len(b) > 2^40 { "long" } else {
        case csv.decode(b) {
            result.'err(e) -> csv.said(e)
            result.'ok(t) -> case csv.records(Row, t) {
                result.'err(e) -> csv.said(e)
                result.'ok(r) -> if len(r) != len(xs) { "not as many" } else { loop i = 0 invariant 0 <= i { i >= len(xs) || i >= len(r) -> "same"; alike(xs[i], r[i]) -> again(i + 1); else -> "another" } }
            }
        }
    }
}
export fn main() {
    ignore(loop k = 0, s0 = ` + fmt.Sprint(relateSeed(t)) + ` { k >= 20 -> s0; else -> {
        (a, s1) = row(s0)
        (b, s2) = row(s1)
        (c, s3) = row(s2)
        io.print_line(said(array { a, b, c }))
        again(k + 1, s3)
    } })
}
`
	unsaid(t, src, saysOnly(strings.Repeat("same\n", 20)), [3]string{"next/csv.oro", `Bool      -> if x { "true" } else { "false" }`, `Bool      -> if x { "false" } else { "true" }`})
}

// A MEMBER IS FOUND BY ITS NAME'S BYTES (jsonread-2027-01-01): a name is compared where it stands, and a text is made of it only behind a backslash. Names one letter off at either end, shorter, longer and empty; the name itself with an escape
// at its start, in it and at its end; and names past ASCII.
func TestAMemberIsFoundByItsNamesBytes(t *testing.T) {
	src := `use io
use next/json

set N = record { name ∈ Int }

fn in_n(s ∈ String) () { case json.read(N, s) { 'some(r) -> io.print_int(r.name); 'none -> io.print("none") }; io.print(" ") }

export fn main() () {
    in_n("{\"name\": 1}")
    in_n("{\"nam\": 9, \"names\": 9, \"\": 9, \"xame\": 9, \"namx\": 9, \"Name\": 9, \"name\": 2}")
    in_n("{\"nam\": 9, \"names\": 9, \"\": 9}")
    in_n("{\"n\\u0061me\": 3}")
    in_n("{\"\\u006eame\": 4}")
    in_n("{\"nam\\u0065\": 5}")
    in_n("{\"nam\\u0066\": 9, \"x\\u0061me\": 9, \"name\\n\": 9, \"na\\u006de\": 6}")
    in_n("{\"name\\n\": 9}")
    in_n("{\"namé\": 9, \"名name\": 9, \"name\": 7}")
    io.print_line("")
}
`
	answersOn(t, src, "1 2 none 3 4 5 6 none 7", "go", "windows")
}

// AN OPTION OF AN OPTION IS NO JSON (next/json): 'none and 'some('none) would both be null. It was taken, written and read as another; it is refused where it is written and where it is read, and an Option in a table in one is not.
func TestAnOptionOfAnOptionIsNoJson(t *testing.T) {
	t.Parallel()
	const head = "use io\nuse next/json\nset T = Option(Option(0..9))\nset In = Option(Array(Option(Int)))\n"
	const refused = "!null_once requires !within"
	answersOn(t, head+"export fn main() () { io.print_line(json.text(T, 'some('none))) }\n", refused, "go")
	answersOn(t, head+"export fn main() () { case json.read(T, \"null\") { 'some(_) -> io.print_line(\"some\"); 'none -> io.print_line(\"none\") } }\n", refused, "go")
	answersOn(t, head+"export fn main() () { case json.read(In, \"[null, 2]\") { 'some(v) -> io.print_line(json.text(In, v)); 'none -> io.print_line(\"none\") } }\n", "[null,2]", "go", "windows")
}

// A NAME THE RULES HAVE NOT is -1 (next/rules and next/prolog, `called`), and whoever is given that is refused. `prolog.name_word` was not, and made of a misspelt name a word that is another thing's.
func TestANameTheRulesHaveNotIsRefused(t *testing.T) {
	t.Parallel()
	const datalog = `use io
use next/rules (rules)
use relation as rel
r = rules { inside(who, g) if member(who, g) }
export fn main() () {
    given = rules.told(rules.nothing, rules.called(r, "TOLD"), rel.of(array { rel.row(1, 2) }))
    case rules.follow(r, given, 100) { 'some(all) -> io.print_int(len(rules.rows(all, rules.called(r, "ROWS")))); 'none -> io.print_int(-1) }
}
`
	const horn = "use io\nuse next/prolog (prolog)\nr = prolog { holds(a) }\nexport fn main() () { io.print_int(prolog.name_word(prolog.called(r, \"NAME\"), 0)) }\n"
	named := func(src string, names ...string) string { return strings.NewReplacer(names...).Replace(src) }
	answersOn(t, named(datalog, "TOLD", "member", "ROWS", "inside"), "1", "go")
	answersOn(t, named(datalog, "TOLD", "membr", "ROWS", "inside"), "!told's parameter p is declared in 0..31, and a call passes -1", "go")
	answersOn(t, named(datalog, "TOLD", "member", "ROWS", "isnide"), "!rows's parameter p is declared in 0..31, and a call passes -1", "go")
	answersOn(t, named(horn, "NAME", "hold"), "!name_word's parameter k is declared in Nat, and a call passes -1", "go")
}
