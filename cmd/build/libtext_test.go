package build

import (
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// WHAT THE LIBRARY READS OF A TEXT (libtext-2026-12-26), each held on random values to Go's answer, or to its own law where Go has no such function, by one program that works on Go, on Windows and in a page. A fault is one line of the library changed in a copy of it.

// lehmer is the generator the programs here draw from: `next` of drawing.
func lehmer(s int64) int64 { return max(1, s*48271%2147483647) }

// seen plants each fault in a copy of the library, one line of a file changed, and asks that src's answer on Go is another or none.
func seen(t *testing.T, src, want, file string, faults ...[2]string) {
	t.Helper()
	if !planted.DueAt(t, 1) {
		return
	}
	for _, f := range faults {
		if got := relateRun(t, changedLibrary(t, file, f[0], f[1]), src, "go"); got == want {
			t.Errorf("%s: with %q for %q nothing is seen", file, f[1], f[0])
		} else {
			t.Logf("%q for %q: %s", f[1], f[0], firstDifference(got, want))
		}
	}
}

// A NUMBER READ IS THE NUMBER WRITTEN: every numeral of the set, its ends with them, and texts that are nearly numerals, a digit too many, a sign, a point, a letter, are read as Go's big.Int reads them and refused where it or the set does.
const readProgram = `use int
use num
use io
` + drawing + `
fn piece(k ∈ 0..15) (String) { case k { 10 -> "-"; 11 -> "."; 12 -> "+"; 13 -> "a"; 14 -> " "; 15 -> "é"; _ -> decimal(k) } }
fn said(o) (String) { case o { 'some(n) -> decimal(n); 'none -> "none" } }
fn told(s ∈ String) {
    b = utf8_encode(s)
    io.print_line(s ++ "|" ++ said(int.read(s, 0..65535)) ++ "|" ++ said(int.read(s, -9007199254740991..9007199254740990)) ++ "|" ++ said(int.read(s, -20..-3)) ++ "|" ++ said(num.scaled(s, 2, -99999..123456)) ++
        "|" ++ (if len(b) > 1 { said(int.read_in(b, 1, int.digits_end(b, 1), 0..999)) } else { "" }))
}
export fn main() {
    told("")
    told("65535"); told("65536"); told("99999"); told("9007199254740990"); told("9007199254740991"); told("-9007199254740991"); told("-9007199254740992")
    told("90071992547409900"); told("18446744073709551616"); told("-3"); told("-2"); told("-20"); told("-21"); told("1234.56"); told("1234.57"); told("12."); told(".5"); told("-.5"); told("-999.99"); told("-1000"); told("-0"); told("000000000000000000000000000007")
    loop i = 0, s = SEED invariant 0 <= i {
        i >= 700 -> ()
        else -> {
            // so many pieces, and most of them digits
            (t, z) = loop j = 0, t = "", z = next(s) invariant 0 <= j { j >= s / 64 % 7 -> (t, z); else -> { y = next(z); again(j + 1, t ++ piece(if z / 64 % 4 > 0 { y / 64 % 10 } else { y / 64 % 16 }), next(y)) } }
            told(if i % 4 == 0 { "-" ++ t } else if i % 4 == 1 { decimal(z / 64 % 70000) } else if i % 4 == 2 { num.decimal((z / 64 % 200000 - 100000) * 0.01, 2) } else { t })
            again(i + 1, next(z))
        }
    }
}
`

func TestANumberIsReadAsItWasWritten(t *testing.T) {
	planted.Beside(t)
	seed := relateSeed(t)
	whole, point := regexp.MustCompile(`^-?[0-9]+$`), regexp.MustCompile(`^(-?[0-9]+)(?:\.([0-9]{1,2}))?$`)
	in := func(s string, lo, hi int64) string {
		n, ok := new(big.Int).SetString(s, 10)
		if !whole.MatchString(s) || !ok || lo >= 0 && s[0] == '-' || n.Cmp(big.NewInt(lo)) < 0 || n.Cmp(big.NewInt(hi)) > 0 {
			return "none"
		}
		return n.String()
	}
	scaled := func(s string) string {
		m := point.FindStringSubmatch(s)
		if m == nil {
			return "none"
		}
		return in(m[1]+(m[2] + "00")[:2], -99999, 123456)
	}
	var want strings.Builder
	numerals := 0
	told := func(s string) {
		after := ""
		if len(s) > 1 {
			e := 1
			for e < len(s) && '0' <= s[e] && s[e] <= '9' {
				e++
			}
			after = in(s[1:e], 0, 999)
		}
		if in(s, -9007199254740991, 9007199254740990) != "none" {
			numerals++
		}
		fmt.Fprintf(&want, "%s|%s|%s|%s|%s|%s\n", s, in(s, 0, 65535), in(s, -9007199254740991, 9007199254740990), in(s, -20, -3), scaled(s), after)
	}
	for _, s := range strings.Split(",65535,65536,99999,9007199254740990,9007199254740991,-9007199254740991,-9007199254740992,90071992547409900,18446744073709551616,-3,-2,-20,-21,1234.56,1234.57,12.,.5,-.5,-999.99,-1000,-0,000000000000000000000000000007", ",") {
		told(s)
	}
	piece := []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "-", ".", "+", "a", " ", "é"}
	s := seed
	for i := range 700 {
		z, u := lehmer(s), ""
		for range s / 64 % 7 {
			y := lehmer(z)
			if z/64%4 > 0 {
				u += piece[y/64%10]
			} else {
				u += piece[y/64%16]
			}
			z = lehmer(y)
		}
		switch i % 4 {
		case 0:
			u = "-" + u
		case 1:
			u = fmt.Sprint(z / 64 % 70000)
		case 2:
			n := z/64%200000 - 100000
			sign := ""
			if n < 0 {
				sign, n = "-", -n
			}
			u = fmt.Sprintf("%s%d.%02d", sign, n/100, n%100)
		}
		told(u)
		s = lehmer(z)
	}
	if numerals < 200 {
		t.Fatalf("from %d only %d texts are numerals", seed, numerals)
	}
	src := strings.ReplaceAll(readProgram, "SEED", fmt.Sprint(seed))
	relateHolds(t, src, want.String(), "../int.oro",
		[2]string{"n > top / 10 || (n == top / 10 && d > top % 10)", "n > top / 10 || (n == top / 10 && d >= top % 10)"},
		[2]string{"d < 0 || d > 9 || n > top", "d < 0 || d > 8 || n > top"},
		[2]string{"if a >= h { 'none } else {\n        loop i = a, n = 0", "if a > h { 'none } else {\n        loop i = a, n = 0"},
		[2]string{"if n < lo { 'none }", "if n <= lo { 'none }"})
	seen(t, src, want.String(), "../num.oro",
		[2]string{"if i == from || places == 0", "if i == from"},
		[2]string{"places < 0 && i > from", "places < 0"},
		[2]string{"places == k ||", "places > k ||"})
}

// WHAT IS READ IS IN THE SET IT WAS READ IN, and is what the digits say: a caller knows both, and one off is refused.
func TestWhatIsReadIsInItsSet(t *testing.T) {
	t.Parallel()
	src := `use int
use io
use time
fn half(s ∈ String) (r ∈ 0..500) { case int.read(s, 0..1000) { 'some(n) -> n / 2; 'none -> 0 } }
fn two(b ∈ Array(0..255)) (r ∈ Int) where len(b) == 2 && b[0] == 52 && b[1] == 50 ensure r == 42 || r == -1 {
    assert int.said(b, 0, 0) == 0
    assert int.said(b, 0, 1) == 4
    case int.read_in(b, 0, 2, 0..99) { 'some(n) -> n; 'none -> -1 }
}
export fn main() { io.print_line(decimal(half(decimal(time.now() mod 2 + 84))) ++ " " ++ decimal(two(array { 52, 50 }))) }
`
	for _, target := range codecTargets() {
		if got, err := runOnMayFail(t, src, target); err != nil || got != "42 42" {
			t.Errorf("%s: %v, %q", target, err, got)
		}
	}
	refusedWith(t, "half of a thousand below 500", strings.Replace(src, "0..500)", "0..499)", 1), nil, "<= 499")
	refusedWith(t, "42 is 43", strings.Replace(src, "r == 42", "r == 43", 1), nil, "does not establish")
}

// A TEXT'S PARTS ARE WHAT GO'S strings SAYS THEY ARE: trimmed of ASCII's blanks, what it begins and ends with, its small letters, and what `inner` finds taken out by `part`; of texts of blanks, letters of one, two and four bytes, and halves alike.
const partsProgram = `use text
use io
` + drawing + `
fn piece(k ∈ 0..12) (String) { case k { 0 -> " "; 1 -> "\t"; 2 -> "\n"; 3 -> "\r"; 4 -> "\u{A0}"; 5 -> "é"; 6 -> "è"; 7 -> "𝄞"; 8 -> "Z"; 9 -> "A"; 10 -> "z"; 11 -> "@["; _ -> "a" } }
// the bytes as a line, for a text here has ends of lines in it
fn shown(s) (String) { b = utf8_encode(s); loop i = 0, w = "" { i >= len(b) -> w; else -> again(i + 1, w ++ decimal(b[i]) ++ ".") } }
fn yes(q) (String) { if q { "y" } else { "n" } }
fn made(s0, n) { loop j = 0, t = "", z = s0 invariant 0 <= j { j >= n -> (t, z); else -> { y = next(z); again(j + 1, t ++ piece(y / 64 % 13), y) } } }
export fn main() {
    loop i = 0, s = SEED invariant 0 <= i {
        i >= 500 -> ()
        else -> {
            a = next(s)
            (t, b) = made(a, a / 64 % 6)
            (p, c) = made(b, b / 64 % 3)
            u = if i % 3 == 0 { p ++ t } else if i % 3 == 1 { t ++ p } else { t }
            w = utf8_encode(u)
            (lo, hi) = text.inner(w)
            io.print_line(shown(text.trimmed(u)) ++ " " ++ shown(text.lower(u)) ++ " " ++ shown(text.part(w, lo, len(w))) ++ " " ++ yes(text.begins(u, p)) ++ yes(text.ends(u, p)) ++ yes(text.begins(p, u)) ++ yes(text.ends(p, u)))
            again(i + 1, next(c))
        }
    }
}
`

func TestATextsPartsAreGos(t *testing.T) {
	planted.Beside(t)
	seed := relateSeed(t)
	piece := []string{" ", "\t", "\n", "\r", "\u00a0", "é", "è", "𝄞", "Z", "A", "z", "@[", "a"}
	made := func(z, n int64) (string, int64) {
		s := ""
		for range n {
			z = lehmer(z)
			s += piece[z/64%13]
		}
		return s, z
	}
	shown := func(s string) (w string) {
		for i := range len(s) {
			w += fmt.Sprint(s[i]) + "."
		}
		return w
	}
	yes := func(q bool) string {
		if q {
			return "y"
		}
		return "n"
	}
	const blanks = "\t\n\v\f\r "
	small := strings.NewReplacer("A", "a", "Z", "z")
	var want strings.Builder
	s := seed
	for i := range 500 {
		a := lehmer(s)
		u, b := made(a, a/64%6)
		p, c := made(b, b/64%3)
		switch i % 3 {
		case 0:
			u = p + u
		case 1:
			u += p
		}
		fmt.Fprintf(&want, "%s %s %s %s\n", shown(strings.Trim(u, blanks)), shown(small.Replace(u)), shown(strings.TrimLeft(u, blanks)),
			yes(strings.HasPrefix(u, p))+yes(strings.HasSuffix(u, p))+yes(strings.HasPrefix(p, u))+yes(strings.HasSuffix(p, u)))
		s = lehmer(c)
	}
	src := strings.ReplaceAll(partsProgram, "SEED", fmt.Sprint(seed))
	relateHolds(t, src, want.String(), "text.oro",
		[2]string{"{ chars.lower(b[i]) : i", "{ chars.upper(b[i]) : i"},
		[2]string{"{ s } else { part(b, a, h) }", "{ s } else { part(b, a, len(b)) }"},
		[2]string{"{ host.ends(s, p) }", "{ host.begins(s, p) }"})
	if !planted.Due(t) {
		return
	}
	// Windows' cell is a loop of its own
	lib := changedLibrary(t, "text/windows.oro", "at(a, b, len(a) - len(b))", "at(a, b, 0)")
	if relateRun(t, lib, src, "windows") == want.String() {
		t.Error("an end looked for at the beginning on Windows is not seen")
	}
}

// A NAME'S NUMBER IS WHEN IT FIRST CAME, whatever came between and however often the table was exchanged for a larger one, and the number's name is it: as a map of Go's numbers the same names. Two of them, costarring and liquid, have one hash.
const namesProgram = `use names
use io
` + drawing + `
fn name(z) (String) { k = z / 64 % 900; if k % 7 == 0 { decimal(k) ++ "é" } else if k % 11 == 0 { "" } else if k % 13 == 0 { "costarring" } else if k % 17 == 0 { "liquid" } else { "n" ++ decimal(k) } }
export fn main() {
    ns = names.new()
    loop i = 0, z = SEED, line = "" invariant 0 <= i && ns.ok() {
        i >= 2500 -> io.print_line(line)
        i % 5 == 4 -> { s = name(z); again(i + 1, next(z), line ++ (case ns.known(s) { 'some(k) -> if ns.name(k) == s { decimal(k) } else { "another's" }; 'none -> "-" }) ++ " ") }
        else -> { s = name(z); k = ns.number(s); again(i + 1, next(z), line ++ (if ns.name(k) == s { decimal(k) } else { "another's" }) ++ " ") }
    }
    t = ns.table()
    loop i = 0, line = decimal(ns.size()) { i >= len(t) -> io.print_line(line); else -> again(i + 1, line ++ " " ++ t[i]) }
}
`

func TestANamesNumberIsWhenItCame(t *testing.T) {
	t.Parallel()
	seed := relateSeed(t)
	number, all := map[string]int{}, []string{}
	var want strings.Builder
	z := seed
	for i := range 2500 {
		s := fmt.Sprintf("n%d", z/64%900)
		if k := z / 64 % 900; k%7 == 0 {
			s = fmt.Sprintf("%dé", k)
		} else if k%11 == 0 {
			s = ""
		} else if k%13 == 0 {
			s = "costarring"
		} else if k%17 == 0 {
			s = "liquid"
		}
		k, there := number[s]
		switch {
		case !there && i%5 == 4:
			want.WriteString("- ")
		case !there:
			k = len(all)
			number[s], all = k, append(all, s)
			fallthrough
		default:
			fmt.Fprintf(&want, "%d ", k)
		}
		z = lehmer(z)
	}
	if len(all) < 400 {
		t.Fatalf("from %d only %d names", seed, len(all))
	}
	want.WriteString("\n" + strings.Join(append([]string{fmt.Sprint(len(all))}, all...), " ") + "\n")
	relateHolds(t, strings.ReplaceAll(namesProgram, "SEED", fmt.Sprint(seed)), want.String(), "names.oro",
		[2]string{"q.slots[free(q.slots, q.hashes[i])] := i;", "q.slots[free(q.slots, 0)] := i;"},
		[2]string{"q.items := array { if i < n { q.items[i] } else { \"\" }", "q.items := array { if i < n - 1 { q.items[i] } else { \"\" }"},
		[2]string{"i < n && h[i] == a && t[i] == s", "i < n && h[i] == a"},
		[2]string{"        q.size := n + 1\n        n\n", "        q.size := n + 1\n        n - 1\n"})
	// and the same names as one record, lent to a function of the program's
	lent := strings.NewReplacer("export fn main", "fn first(q ∈ names.Names inout, s ∈ String) (0..2^23-1) { names.number(q, s) }\nexport fn main", "ns = names.new()", "var ns := names.none()",
		"ns.ok()", "names.ok(ns)", "ns.known(s)", "names.known(ns, s)", "ns.name(k)", "names.name(ns, k)", "ns.number(s)", "first(ns, s)", "ns.table()", "names.table(ns)", "ns.size()", "ns.size")
	for _, target := range []string{"go", "windows"} {
		if got := relateRun(t, "../../lib", lent.Replace(strings.ReplaceAll(namesProgram, "SEED", fmt.Sprint(seed))), target); got != want.String() {
			t.Errorf("lent, on %s: not the same names", target)
		}
	}
	refusedWith(t, "a number no name has", "use names\nuse io\nuse os\nexport fn main() { ns = names.new(); ignore(ns.number(\"a\")); io.print_line(ns.name(len(os.Args()))) }\n", nil, "requires k < n")
}

// A MOMENT READ IS THE ONE WRITTEN, and a text that is no date, or a day there is not, is none, as Go's time.Parse has it: random moments, days that nearly are, and one letter changed.
const datesProgram = `use calendar
use io
` + drawing + `
fn two(n) (String) { decimal(n / 10 % 10) ++ decimal(n % 10) }
export fn main() {
    loop i = 0, s = SEED invariant 0 <= i {
        i >= 900 -> ()
        else -> {
            a = next(s); b = next(a); c = next(b); d = next(c)
            y = if b / 1024 % 16 == 0 { a / 64 % 3 } else { a / 64 % 10000 }
            day = two(y / 100) ++ two(y) ++ "-" ++ two(b / 64 % 14) ++ "-" ++ two(27 + c / 64 % 6)
            t = if i % 3 == 0 { m = calendar.of((a * 2^31 + b) % 315537897600000 - 62135596800000); if i % 2 == 0 { calendar.text(m) } else { calendar.date(m) } } else if i % 3 == 1 { day } else { day ++ " " ++ two(b / 64 % 25) ++ ":" ++ two(c / 64 % 61) ++ ":" ++ two(d / 64 % 61) }
            j = d / 1024 % 76
            w = utf8_encode(t)
            u = if j < len(w) && w[j] < 128 { ascii(array { if k == j { array { 45, 32, 58, 47, 65, 48 }[d / 64 % 6] } else { w[k] % 128 } : k ∈ 0..len(w) - 1 }, 0, len(w)) } else { t }
            io.print_line(u ++ "|" ++ (case calendar.read(u) { 'some(m) -> calendar.text(m) ++ " " ++ decimal(m.weekday) ++ " " ++ decimal(calendar.moment(m)); 'none -> "none" }))
            again(i + 1, next(d))
        }
    }
}
`

func TestADateIsReadAsGoReadsIt(t *testing.T) {
	t.Parallel()
	seed := relateSeed(t)
	const asked = "%04d-%02d-%02d"
	var want strings.Builder
	days, none := 0, 0
	s := seed
	for i := range 900 {
		a := lehmer(s)
		b := lehmer(a)
		c := lehmer(b)
		d := lehmer(c)
		y := a / 64 % 10000
		if b/1024%16 == 0 { // the years beside the first
			y = a / 64 % 3
		}
		day := fmt.Sprintf(asked, y, b/64%14, 27+c/64%6)
		var u string
		switch i % 3 {
		case 0:
			m := time.UnixMilli((a<<31+b)%315537897600000 - 62135596800000).UTC()
			if u = m.Format(time.DateOnly); i%2 == 0 {
				u = m.Format(time.DateTime)
			}
		case 1:
			u = day
		default:
			u = day + fmt.Sprintf(" %02d:%02d:%02d", b/64%25, c/64%61, d/64%61)
		}
		w := []byte(u)
		if j := d / 1024 % 76; j < int64(len(w)) {
			w[j] = "- :/A0"[d/64%6]
		}
		layout := time.DateOnly
		if len(w) == 19 {
			layout = time.DateTime
		}
		said := "none"
		// Go reads an hour of one figure, and more spaces than one, so that what it read is asked to be what is written
		if m, err := time.Parse(layout, string(w)); err == nil && m.Year() >= 1 && m.Format(layout) == string(w) {
			days++
			said = fmt.Sprintf("%s %d %d", m.Format(time.DateTime), (int(m.Weekday())+6)%7+1, m.UnixMilli())
		} else {
			none++
		}
		fmt.Fprintf(&want, "%s|%s\n", w, said)
		s = lehmer(d)
	}
	if days < 200 || none < 200 {
		t.Fatalf("from %d there are %d days and %d that are none", seed, days, none)
	}
	relateHolds(t, strings.ReplaceAll(datesProgram, "SEED", fmt.Sprint(seed)), want.String(), "calendar.oro",
		[2]string{"(days(y, m, d) + BEFORE) % 7 + 1", "(days(y, m, d) + BEFORE + 1) % 7 + 1"},
		[2]string{"b[4] != 45 || b[7] != 45", "b[4] != 45"},
		[2]string{"i < 0 || i > 59", "i < 0 || i > 60"},
		[2]string{"(two(b, 11), two(b, 14), two(b, 17))", "(two(b, 11), two(b, 14), two(b, 14))"},
		[2]string{"if e < 0 { -1 } else { 100 * a + e }", "100 * a + e"},
		[2]string{"x > 9 || y < 0 || y > 9", "x > 9 || y < 0 || y > 10"},
		[2]string{"if !real(y, m, d) ||", "if m < 1 || m > 12 || d < 1 || d > 31 || y < 1 ||"},
		[2]string{"y > 9999 || m < 1", "y > 9999 || y == 1 || m < 1"},
		[2]string{"48 + m.day % 10 }, 0, 10)", "48 + m.day % 9 }, 0, 10)"},
		[2]string{"pub fn text(m ∈ Moment) (String) {\n    ascii(array { 48 + m.year / 1000,", "pub fn text(m ∈ Moment) (String) {\n    ascii(array { 48,"},
		[2]string{"48 + m.second % 10 }, 0, 19)", "48 + m.second % 10 }, 0, 18)"})
}

// BYTES THAT ARE LETTERS, AS A TEXT, are Go's hex, base64 and base32 of them, of every length from none to forty.
const lettersProgram = `use base32
use base64
use hex
use io
` + drawing + `
export fn main() {
    loop n = 0, s = SEED invariant 0 <= n {
        n > 40 -> ()
        else -> {
            var b := array { 0 : _ ∈ 0..n - 1 }
            z = loop i = 0, z = s invariant 0 <= i { i >= n -> z; else -> { b[i] := z / 64 % 256; again(i + 1, next(z)) } }
            x = alloc(b)
            io.print_line(hex.text(x) ++ " " ++ base64.text(x) ++ " " ++ base64.text_url(x) ++ " " ++ base32.text(x) ++ " " ++ base32.text_hex(x))
            again(n + 1, z)
        }
    }
}
`

func TestBytesAsATextAreGosLetters(t *testing.T) {
	planted.Beside(t)
	seed := relateSeed(t)
	var want strings.Builder
	z := seed
	for n := range 41 {
		b := make([]byte, n)
		for i := range b {
			b[i], z = byte(z/64), lehmer(z)
		}
		fmt.Fprintln(&want, hex.EncodeToString(b), base64.StdEncoding.EncodeToString(b), base64.URLEncoding.EncodeToString(b), base32.StdEncoding.EncodeToString(b), base32.HexEncoding.EncodeToString(b))
	}
	src := strings.ReplaceAll(lettersProgram, "SEED", fmt.Sprint(seed))
	relateHolds(t, src, want.String(), "hex.oro", [2]string{"{ y = encode(x); ascii(y, 0, len(y)) }", "{ y = encode(x); ascii(y, 0, len(y) / 2) }"})
	seen(t, src, want.String(), "../base64.oro", [2]string{"0123456789-_\"", "0123456789-+\""})
	seen(t, src, want.String(), "../base32.oro", [2]string{"XYZ234567\")", "XYZ123456\")"})
}

// what one is told of the way from a to b: what it is worth, where its roads go from the one to the other and are worth it
const roadTold = `fn told(tail, head, n, a, b, w) (String) {
    (d, way) = road.best(tail, head, n, a, b, w)
    (at, worth) = loop i = 0, at = a, x = w.start invariant 0 <= i { i >= len(way) -> (at, x); else -> { e = way[i]; if tail[e] != at { (-1, x) } else { again(i + 1, head[e], w.along(x, e)) } } }
    good = if d == w.none { len(way) == 0 } else { at == b && worth == d }
    if good { decimal(d) } else { "no way: " ++ decimal(d) }
}
`

// THE BEST ROAD IS THE BEST, AND A ROAD: on random maps, where some places are not come to, what `best` says a way is worth is Floyd's, by lengths and by what a way bears, and the roads it answers go from the one place
// to the other, each from where the one before came to, and are worth it one after another.
const roadProgram = `use next/road
use io
` + drawing + `
` + roadTold + `export fn main() {
    loop k = 0, s0 = SEED invariant 0 <= k {
        k >= 40 -> ()
        else -> {
            n = 2 + s0 / 64 % 9
            m = next(s0) / 64 % 40
            var tail := array { 0 : _ ∈ 0..m - 1 }
            var head := array { 0 : _ ∈ 0..m - 1 }
            var worth := array { 0 : _ ∈ 0..m - 1 }
            s = loop i = 0, s = next(next(s0)) invariant 0 <= i && len(tail) == m && len(head) == m && len(worth) == m && (∀ e ∈ 0..m - 1 : tail[e] < n && head[e] < n) {
                i >= m -> s
                else -> { a = next(s); b = next(a); c = next(b); tail[i] := a / 64 % n; head[i] := b / 64 % n; worth[i] := c / 64 % 20; again(i + 1, c) }
            }
            (t, h, x) = (alloc(tail), alloc(head), alloc(worth))
            line = loop p = 0, line = "" invariant 0 <= p { p >= n * n -> line; else -> again(p + 1, line ++ told(t, h, n, p / n, p % n, road.shortest(x)) ++ "/" ++ told(t, h, n, p / n, p % n, road.widest(x)) ++ " ") }
            io.print_line(line)
            again(k + 1, s)
        }
    }
}
`

// THE SEARCH AND THE LOOK, EACH ALONE. next/road is a search of which nothing is proven and a look at what it found, whose answer is (`from`'s ensure). So a fault of the search is asked of the roads it finds, before anything
// looks, and a fault of the look of the compiler. Each is a part of the module's own text, cut at its margins: whole, the module is proven again under each fault, and with a look that does not look the proof of `from` alone
// is 47 s (libowed-2026-12-26).
//
// The network is the least that shows every fault of the search, from place 0: two roads to one place, the longer first, and one that gives no way. By a search of all of them: none of fewer roads or fewer places shows all three.
const searchesProgram = `use next/road0 as r0
use next/road1 as r1
use next/road2 as r2
use next/road3 as r3
use next/look
use io
use os
fn said(count, got) (String) { loop i = 1, s = "" invariant 1 <= i { i >= count || i >= len(got) -> s; else -> again(i + 1, s ++ " " ++ decimal(got[i])) } }
export fn main() {
    k = if len(os.Args()) > 1000 { 1 } else { 0 }
    (tail, head, x) = (array { 0, 0, 0 }, array { 1, 1, 2 }, array { 1, k, r0.FAR })
    (c0, g0) = r0.search(tail, head, 3, 0, r0.shortest(x))
    (c1, g1) = r1.search(tail, head, 3, 0, r1.shortest(x))
    (c2, g2) = r2.search(tail, head, 3, 0, r2.shortest(x))
    (c3, g3) = r3.search(tail, head, 3, 0, r3.shortest(x))
    io.print_line(said(c0, g0) ++ "," ++ said(c1, g1) ++ "," ++ said(c2, g2) ++ "," ++ said(c3, g3))
    seen = fn(worth) { if look.look(tail, head, 3, look.shortest(x), 2, array { 0, 1, 2 }, worth) { "good" } else { "a better way" } }
    io.print_line(seen(array { 0, k, k }) ++ ", " ++ seen(array { 0, 1 + k, k }))
}
`

// roadsParts is a library where the search of next/road is next/road0, the look next/look, and road1 to road3 the search with one line changed.
func roadsParts(t *testing.T, faults [3][2]string, look [2]string) string {
	t.Helper()
	dir := changedLibrary(t, "road.oro", "\npub fn best(", "\npub fn best(")
	b, err := os.ReadFile(filepath.Join(dir, "next", "road.oro"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	at := func(mark string) int {
		if strings.Count(text, mark) != 1 {
			t.Fatalf("road.oro has %q %d times, and is cut there", mark, strings.Count(text, mark))
		}
		return strings.Index(text, mark)
	}
	find, found, said, from := at("\nfn search("), at("\nfn inverse("), at("\npub fn closed("), at("\npub fn from(")
	uses := at("use heap\nuse reach\n") // the look reads neither, and the search the first
	head := text[:uses] + strings.TrimPrefix(text[uses:find], "use heap\nuse reach\n")
	search := "use heap\n" + head + strings.Replace(text[find:found], "\nfn search(", "\npub fn search(", 1)
	put := func(name, text string, f [2]string) {
		if strings.Count(text, f[0]) != 1 {
			t.Fatalf("%s has %q %d times, and the fault changes it once", name, f[0], strings.Count(text, f[0]))
		}
		if err := os.WriteFile(filepath.Join(dir, "next", name), []byte(strings.Replace(text, f[0], f[1], 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("road0.oro", search, [2]string{"pub fn search(", "pub fn search("})
	for i, f := range faults {
		put(fmt.Sprintf("road%d.oro", i+1), search, f)
	}
	put("look.oro", head+strings.Replace(text[said:from], "\nfn look(", "\npub fn look(", 1), look)
	return dir
}

// together runs a part of a test beside its other parts: each builds of files of its own, and none changes the compiler.
func together(t *testing.T, name string, part func(t *testing.T)) {
	t.Run(name, func(t *testing.T) { t.Parallel(); part(t) })
}

func TestTheBestRoadIsTheBest(t *testing.T) {
	planted.Beside(t)
	seed := relateSeed(t)
	const far = 1<<31 - 1
	var want strings.Builder
	none, some := 0, 0
	s0 := seed
	for range 40 {
		n, m := int(2+s0/64%9), int(lehmer(s0)/64%40)
		near, wide := make([]int, n*n), make([]int, n*n)
		for p := range near {
			near[p] = far
			if p%(n+1) == 0 {
				near[p], wide[p] = 0, far
			}
		}
		s := lehmer(lehmer(s0))
		for range m {
			a := lehmer(s)
			b := lehmer(a)
			s = lehmer(b)
			p, x := int(a/64)%n*n+int(b/64)%n, int(s/64%20)
			near[p], wide[p] = min(near[p], x), max(wide[p], x)
		}
		for k := range n {
			for p := range near {
				i, j := p/n*n+k, k*n+p%n
				near[p], wide[p] = min(near[p], near[i]+near[j]), max(wide[p], min(wide[i], wide[j]))
			}
		}
		for p := range near {
			if near[p] >= far {
				near[p] = far
				none++
			} else {
				some++
			}
			fmt.Fprintf(&want, "%d/%d ", near[p], wide[p])
		}
		want.WriteString("\n")
		s0 = s
	}
	if none < 100 || some < 400 {
		t.Fatalf("from %d there are %d ways and %d that are not", seed, some, none)
	}
	src := strings.ReplaceAll(roadProgram, "SEED", fmt.Sprint(seed))
	for _, target := range []string{"go", "windows", "browser"} {
		together(t, target, func(t *testing.T) {
			if _, err := exec.LookPath("node"); target == "browser" && err != nil {
				t.Skip(err)
			}
			if got := relateRun(t, "../../lib", src, target); got != want.String() {
				t.Error(firstDifference(got, want.String()))
			}
		})
	}
	if !planted.Due(t) {
		return
	}
	faults := [3][2]string{
		{"if key[x] != key[y] { key[x] - key[y] }", "if key[x] != key[y] { key[y] - key[x] }"}, // the worst first: the longer road
		{"then[e - 1] := x;", "then[e - 1] := m;"},                                             // one road of each place, and the longer
		{"come[head[e]] == 1 || a == w.none || k > m", "come[head[e]] == 1 || k > m"},          // the road that is none, taken
	}
	together(t, "faults of the search", func(t *testing.T) {
		const right = " 1, 0, 0, 1 2\ngood, a better way\n"
		if got := relateRun(t, roadsParts(t, faults, [2]string{"pub fn look(", "pub fn look("}), searchesProgram, "go"); got != right {
			t.Errorf("the roads found, without a fault and with each, and what the look says of a right answer and a wrong one: %q, and it is to be %q", got, right)
		}
	})
	together(t, "a look that does not look", func(t *testing.T) {
		dir := roadsParts(t, faults, [2]string{"w.rank(worth[j]) <= w.rank(a) { again(e + 1) }", "true { again(e + 1) }"})
		src := "use next/look\nuse io\nexport fn main() { io.print_line(if look.look(array { 0 }, array { 1 }, 2, look.shortest(array { 3 }), 2, array { 0, 1 }, array { 0, 9 }) { \"good\" } else { \"a better way\" }) }\n"
		if got := relateRun(t, dir, src, "go"); !strings.Contains(got, "of module next/look: a loop's invariant does not hold at every iteration") {
			t.Errorf("a look that does not look is to be refused for its invariant: %q", got)
		}
	})
}
