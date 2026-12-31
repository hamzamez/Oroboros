package build

import (
	"bytes"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/hamzamez/oroboros/planted"
)

// THE CODECS AND THE FORMATTING OF lib/next: hex, utf16, csv, split and format, each held to what its file says of itself, on random values, by programs that work them out as they run. The judge is Go's library where it has the function,
// and the law itself where it has not. A fault is one line of the library changed in a copy of it, and must be seen.

// nextProgram builds src against the library in lib and answers how to run it.
func nextProgram(t *testing.T, lib, src, target string) (func(args ...string) string, error) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "p.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	art, _ := artifact(dir, target)
	if err := run("../../targets", path, target, art, lib, false, false, ""); err != nil {
		return nil, err
	}
	name := []string{art}
	if target == "js" {
		name = []string{"node", art}
	}
	return func(args ...string) string {
		t.Helper()
		all := append(append([]string{}, name[1:]...), args...)
		b, err := program(name[0], all...).CombinedOutput()
		if err != nil {
			return fmt.Sprintf("%s: %v\n%s", target, err, b)
		}
		return strings.ReplaceAll(string(b), "\r\n", "\n")
	}, nil
}

// changedLibrary is a copy of the library with old, which stands once in lib/next/file, written as new.
func changedLibrary(t *testing.T, file, old, new string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("../../lib")); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "next", file)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(b), old); n != 1 {
		t.Fatalf("%s has %q %d times, and the fault changes it once", file, old, n)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(b), old, new, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func codecTargets() []string {
	targets := []string{"go", "windows"}
	if _, err := exec.LookPath("node"); err == nil {
		targets = append(targets, "js")
	}
	return targets
}

// csvLaw makes tables of the texts that csv must quote, writes each by rows and whole, and says whether it reads back what was written.
const csvLaw = `use io
use next/csv
use result

fn draw(x ∈ 1..2147483646) (r ∈ 0..2147483646) { 48271 * x % 2147483647 }
fn some(x ∈ 0..2147483646) (r ∈ 1..2147483646) { if x < 1 { 1 } else { x } }

fn piece(k ∈ 0..11) (String) {
    case k { 0 -> ","; 1 -> "\""; 2 -> "\r"; 3 -> "\n"; 4 -> "\r\n"; 5 -> "é"; 6 -> "𝄞"; 7 -> " "; 8 -> ";"; 9 -> "\"\""; 10 -> "b"; _ -> "a" }
}

// one table read back: 0, or what differs
fn wrong(seed ∈ 1..2147483646, sep ∈ csv.Separator) (0..9) {
    var fields := array { "" : _ ∈ 0..11 }
    var widths := array { 1 : _ ∈ 0..2 }
    x = loop i = 0, x = seed invariant len(fields) == 12 {
        i >= 12 -> x
        else -> {
            y = some(draw(x))
            (s, z) = loop j = 0, s = "", z = y { j >= y / 7 % 4 -> (s, z); else -> { v = some(draw(z)); again(j + 1, s ++ piece(v / 13 % 12), v) } }
            fields[i] := s
            again(i + 1, z)
        }
    }
    ignore(loop i = 0, x = x invariant len(widths) == 3 { i >= 3 -> x; else -> { y = some(draw(x)); widths[i] := 1 + y / 11 % 4; again(i + 1, y) } })
    text = loop i = 0, w = "" { i >= 3 -> w; else -> again(i + 1, w ++ csv.row_by(alloc(array { fields[4 * i + j] : j ∈ 0..widths[i] - 1 }), sep)) }
    b = utf8_encode(text)
    if len(b) > 100000 { 8 } else {
        case csv.decode_by(b, sep) {
            result.'err(e) -> 1
            result.'ok(t) ->
                if csv.rows(t) != 3 { 2 } else {
                    bad = loop i = 0 {
                        i >= 3 -> 0
                        csv.width(t, i) != widths[i] -> 3
                        else -> {
                            same = loop j = 0 { j >= csv.width(t, i) || j >= 4 -> true; csv.text(t, i, j) == fields[4 * i + j] -> again(j + 1); else -> false }
                            if same { again(i + 1) } else { 4 }
                        }
                    }
                    if bad > 0 { bad } else if sep != 44 { 0 } else {
                        w = csv.encode(t)
                        if len(w) != len(b) { 5 } else { loop i = 0 { i >= len(b) || i >= len(w) -> 0; w[i] != b[i] -> 6; else -> again(i + 1) } }
                    }
                }
        }
    }
}

export fn main() {
    (n, x) = loop i = 0, n = 0, x = SEED {
        i >= 400 -> (n, x)
        else -> { y = some(draw(x)); r = wrong(y, if i % 3 == 0 { 59 } else { 44 }); if r > 0 { io.print_line("table " ++ decimal(y) ++ ": " ++ decimal(r)); again(i + 1, n + 1, y) } else { again(i + 1, n, y) } }
    }
    io.print_line(decimal(n) ++ " wrong")
}
`

func TestATableOfTextsReadsBackAsItWasWritten(t *testing.T) {
	planted.Beside(t)
	seed := fmt.Sprint(1 + uint64(planted.Seed(t))%2147483645)
	src := strings.Replace(csvLaw, "SEED", seed, 1)
	for _, target := range codecTargets() {
		p, err := nextProgram(t, "../../lib", src, target)
		if err != nil {
			t.Errorf("%s: %v", target, err)
			continue
		}
		if got := p(); got != "0 wrong\n" {
			t.Errorf("%s, from %s:\n%.600s", target, seed, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, f := range [][2]string{
		// a quote within a field written once
		{`b[i] == 34 -> again(i + 1, i, w ++ texts.part(b, a, i) ++ "\"")`, `b[i] == 34 -> again(i + 1, i, w ++ texts.part(b, a, i))`},
		// a lone carriage return left bare
		{`b[i] == sep || b[i] == 10 || b[i] == 13 || b[i] == 34 -> true; else -> again(i + 1) }
    if !asks`, `b[i] == sep || b[i] == 10 || b[i] == 34 -> true; else -> again(i + 1) }
    if !asks`},
	} {
		p, err := nextProgram(t, changedLibrary(t, "csv.oro", f[0], f[1]), src, "go")
		if err != nil {
			t.Errorf("the fault %q is refused, and is to be seen by the law: %v", f[1], err)
		} else if got := p(); got == "0 wrong\n" {
			t.Errorf("with the fault %q every table reads back: the law sees nothing", f[1])
		}
	}
}

// csvTool reads a file and writes it again, and says its fields in hexadecimal, one line a row, or what is wrong. It copies the bytes first: on Windows a table made of what os.ReadFile gives is not known to be one, a fault of the compiler found here.
const csvTool = `use io
use os
use result
use next/csv
use next/hex

fn shown(s ∈ String) (String) { b = utf8_encode(s); if len(b) > 100000 { "?" } else { h = hex.encode(b); ascii(h, 0, len(h)) } }

export fn main() {
    av = os.Args()
    if len(av) < 3 { 1 } else {
        case os.ReadFile(av[1]) {
            result.'err(e) -> 1
            result.'ok(raw) -> if len(raw) < 1 || len(raw) > 2^30 { 1 } else {
                b = alloc(array { raw[i] : i ∈ 0..len(raw) - 1 })
                case csv.decode(b) {
                    result.'err(e) -> { io.print_line(csv.said(e)); 0 }
                    result.'ok(t) -> {
                        io.print_line(loop i = 0, w = "" {
                            i >= csv.rows(t) -> w
                            else -> again(i + 1, loop j = 0, w = w ++ (if i == 0 { "" } else { "\n" }) { j >= csv.width(t, i) -> w; else -> again(j + 1, w ++ "." ++ shown(csv.text(t, i, j))) })
                        })
                        case os.WriteFile(av[2], csv.encode(t)) { result.'ok(u) -> 0; result.'err(e) -> 1 }
                    }
                }
            }
        }
    }
}
`

// Go's encoding/csv is the judge: what it writes is read here, and what is written here it reads. It loses two things, and they are put right before the two are compared: a carriage return before a line end within a field, and a row of one
// empty field, which it writes as an empty line and then reads as nothing.
func TestACsvFileIsReadAsGoReadsIt(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewSource(planted.Seed(t)))
	pieces := []string{",", "\"", "\r", "\n", "\r\n", "é", "𝄞", " ", ";", "a", "bc", "\\.", "\t"}
	faults := map[string]string{
		"a,\"b\nc":          "line 1: a field begins with a quote and has no other\n",
		"a\nb,c\"d\n":       "line 2: a quote in a field that does not begin with one\n",
		"a\nb,\"c\"d\n":     "line 2: a field goes on after its last quote\n",
		"a\nb\rc\n":         "line 2: a carriage return with no newline after it\n",
		"a,\xff\n":          "line 1: the bytes are no UTF-8\n",
		"a\nb,\xc3\n\xa9\n": "line 2: the bytes are no UTF-8\n",
	}
	for _, target := range []string{"go", "windows"} {
		p, err := nextProgram(t, "../../lib", csvTool, target)
		if err != nil {
			t.Errorf("%s: %v", target, err)
			continue
		}
		dir := t.TempDir()
		in, out := filepath.Join(dir, "in.csv"), filepath.Join(dir, "out.csv")
		for n := 0; n < 20; n++ {
			var rows [][]string
			for i := 0; i < 1+r.Intn(30); i++ {
				row := make([]string, 1+r.Intn(4))
				for j := range row {
					for k := r.Intn(4); k > 0; k-- {
						row[j] += pieces[r.Intn(len(pieces))]
					}
				}
				rows = append(rows, row)
			}
			var b bytes.Buffer
			w := csv.NewWriter(&b)
			if err := w.WriteAll(rows); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(in, b.Bytes(), 0o644); err != nil {
				t.Fatal(err)
			}
			want := ""
			for _, row := range rows {
				for _, f := range row {
					want += "." + hex.EncodeToString([]byte(f))
				}
				want += "\n"
			}
			if got := p(in, out); got != want {
				t.Fatalf("%s: Go wrote %q\nand it is read as\n%s\nand is\n%s", target, b.String(), got, want)
			}
			back, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			rd := csv.NewReader(bytes.NewReader(back))
			rd.FieldsPerRecord = -1
			read, err := rd.ReadAll()
			if err != nil {
				t.Fatalf("%s: Go does not read %q: %v", target, back, err)
			}
			for _, row := range rows {
				for j := range row {
					row[j] = strings.ReplaceAll(row[j], "\r\n", "\n")
				}
			}
			if fmt.Sprintf("%q", read) != fmt.Sprintf("%q", rows) {
				t.Fatalf("%s: written %q\nGo reads %q\nand it is %q", target, back, read, rows)
			}
		}
		for src, want := range faults {
			if err := os.WriteFile(in, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			if got := p(in, out); got != want {
				t.Errorf("%s: %q is said to be %q, and is %q", target, src, got, want)
			}
		}
	}
}

// textsTool says what utf16, split and format make of texts of its own drawing, one line for each, and what they are, for Go to judge.
const textsTool = `use io
use next/format
use next/hex
use next/split
use next/utf16

fn draw(x ∈ 1..2147483646) (r ∈ 1..2147483646) { y = 48271 * x % 2147483647; if y < 1 { 1 } else { y } }

fn piece(k ∈ 0..9) (String) {
    case k { 0 -> "a"; 1 -> "aa"; 2 -> "x"; 3 -> "/"; 4 -> "é"; 5 -> "𝄞"; 6 -> "\u{FFFF}"; 7 -> "\u{10FFFF}"; 8 -> "→"; _ -> "\u{E000}" }
}
fn some(x ∈ 1..2147483646) (String) { loop j = 0, s = "", z = x { j >= x / 7 % 7 -> s; else -> { v = draw(z); again(j + 1, s ++ piece(v / 13 % 10), v) } } }

fn shown(b ∈ Array(0..255)) (String) { if len(b) > 100000 { "?" } else { h = hex.encode(b); ascii(h, 0, len(h)) } }

fn same(o, s) (String) { case o { 'some(r) -> if r == s { " back" } else { " not back" }; 'none -> " none" } }

fn units(s ∈ String) (String) {
    u = utf16.encode(s)
    if len(u) > 100000 { "?" } else {
        v = utf16.big(u)
        f = alloc(array { if i == 0 { 0xFE } else if i == 1 { 0xFF } else { v[i - 2] } : i ∈ 0..2 * len(u) + 1 })
        shown(utf16.little(u)) ++ same(utf16.decode(u), s) ++ same(utf16.of_file(f), s)
    }
}

fn cut(s ∈ String, sep ∈ String) (String) where sep != "" {
    t = split.cut(s, sep)
    list = loop i = 0, w = "" { i >= len(t) -> w; else -> again(i + 1, w ++ "." ++ shown(utf8_encode(t[i]))) }
    list ++ (if split.fits(t, sep) { if split.join(t, sep) == s { " back" } else { " not back" } } else { " unfit" })
}

export fn main() {
    loop i = 0, x = SEED {
        i >= 60 -> ()
        else -> {
            y = draw(x)
            z = draw(y)
            s = some(y)
            n = if y % 2 == 0 { z * 1000 } else { 0 - z }
            w = z % 12
            b = 2 + y % 35
            sep = case z / 5 % 4 { 0 -> "a"; 1 -> "aa"; 2 -> "/"; _ -> "→" }
            io.print_line("s " ++ shown(utf8_encode(s)) ++ " " ++ shown(utf8_encode(sep)) ++ " " ++ decimal(n) ++ " " ++ decimal(b) ++ " " ++ decimal(w))
            io.print_line("u " ++ units(s))
            io.print_line("c " ++ cut(s, sep))
            io.print_line("f " ++ (if split.fits(array { s, "x" }, sep) { "fits" } else { "unfit" }))
            io.print_line("b " ++ format.in_base(n, b))
            io.print_line("g " ++ format.grouped(decimal(n) ++ ".5", case i % 3 { 0 -> ","; 1 -> "’"; _ -> ", " }))
            io.print_line("l " ++ shown(utf8_encode(format.left(s, w))))
            io.print_line("r " ++ shown(utf8_encode(format.right(s, w))))
            io.print_line("m " ++ shown(utf8_encode(format.center(s, w))))
            again(i + 1, z)
        }
    }
    io.print_line(format.columns(3, array { format.'left, format.'right, format.'center, format.'left }, fn(i, j) { if j == 3 { "|" } else { some(draw(1 + SEED % 1000000 + 8 * i + j)) ++ (if i == 0 && j == 0 { "............" } else { "" }) } }))
}
`

// textsWrong is what is wrong in what textsTool said, or nothing.
func textsWrong(out string) string {
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 60*9+3 {
		return fmt.Sprintf("%d lines: %.300s", len(lines), out)
	}
	text := func(h string) string { b, _ := hex.DecodeString(h); return string(b) }
	pad := func(s string, l, r int) string {
		return strings.Repeat(" ", max(l, 0)) + s + strings.Repeat(" ", max(r, 0))
	}
	for i := 0; i < 60; i++ {
		l := lines[9*i : 9*i+9]
		f := strings.Split(l[0], " ")
		s, sep := text(f[1]), text(f[2])
		var b, w int
		fmt.Sscan(f[4], &b)
		fmt.Sscan(f[5], &w)
		n, _ := new(big.Int).SetString(f[3], 10)
		units := ""
		for _, u := range utf16.Encode([]rune(s)) {
			units += fmt.Sprintf("%02x%02x", u%256, u/256)
		}
		cut := ""
		for _, p := range strings.Split(s, sep) {
			cut += "." + hex.EncodeToString([]byte(p))
		}
		// the domain: two pieces fit where a cut of the two joined gives them back
		fits := "unfit"
		if got := strings.Split(s+sep+"x", sep); len(got) == 2 && got[0] == s && got[1] == "x" {
			fits = "fits"
		}
		digits := strings.TrimPrefix(f[3], "-")
		grouped := ""
		for k, d := range digits {
			if k > 0 && (len(digits)-k)%3 == 0 {
				grouped += []string{",", "’", ", "}[i%3]
			}
			grouped += string(d)
		}
		if n.Sign() < 0 {
			grouped = "-" + grouped
		}
		gap := w - len([]rune(s))
		for k, want := range []string{"u " + units + " back back", "c " + cut + " back", "f " + fits, "b " + n.Text(b), "g " + grouped + ".5",
			"l " + hex.EncodeToString([]byte(pad(s, 0, gap))), "r " + hex.EncodeToString([]byte(pad(s, gap, 0))), "m " + hex.EncodeToString([]byte(pad(s, max(gap, 0)/2, gap-max(gap, 0)/2)))} {
			if l[k+1] != want {
				return fmt.Sprintf("of %s, %q and %q:\n%s\nand it is\n%s", l[0], s, sep, l[k+1], want)
			}
		}
	}
	at := -1
	for _, l := range lines[540:] {
		p := []rune(l)
		if p[len(p)-1] != '|' || at >= 0 && at != len(p) {
			return fmt.Sprintf("the last column of\n%s\nbegins at two places", strings.Join(lines[540:], "\n"))
		}
		at = len(p)
	}
	return ""
}

func TestTextsInUnitsInPiecesAndInColumns(t *testing.T) {
	planted.Beside(t)
	seed := fmt.Sprint(1 + uint64(planted.Seed(t))%2147483645)
	src := strings.ReplaceAll(textsTool, "SEED", seed)
	for _, target := range codecTargets() {
		p, err := nextProgram(t, "../../lib", src, target)
		if err != nil {
			t.Errorf("%s: %v", target, err)
		} else if bad := textsWrong(p()); bad != "" {
			t.Errorf("%s, from %s: %s", target, seed, bad)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, f := range [][3]string{
		{"utf16.oro", `again(i + 4, p + 2)`, `again(i + 4, p + 1)`},
		{"split.oro", `f == len(b) - len(p)`, `f <= len(b) - len(p)`},
		{"format.oro", `(e - i) % 3 == 0`, `(e - i) % 3 == 1`}, // where the separator is no ASCII
		{"format.oro", `x ∈ 0..127 = b[i]; t[k] := x`, `x ∈ 0..127 = b[a]; t[k] := x`},
		{"format.oro", `t[i] := chars.digit_of(m % b)`, `t[i] := chars.digit_of(a % b)`},
		{"format.oro", `i == 0 -> again(i - 1, r ++ s)`, `i == n -> again(i - 1, r ++ s)`},
		{"format.oro", `'left -> again(j + 1, more(l, " ", gap) ++ ts[k], b + 2)`, `'left -> again(j + 1, more(l, " ", gap) ++ ts[k], 2)`},
	} {
		p, err := nextProgram(t, changedLibrary(t, f[0], f[1], f[2]), src, "go")
		if err != nil {
			t.Errorf("the fault %q is refused, and is to be seen: %v", f[2], err)
		} else if textsWrong(p()) == "" {
			t.Errorf("with the fault %q nothing is seen", f[2])
		}
	}
}

// A program that joins what may not fit is refused, and says so.
func TestAJoinThatMayNotFitIsRefused(t *testing.T) {
	t.Parallel()
	const src = "use io\nuse os\nuse next/split\nexport fn main() {\n    a = os.Args()\n    io.print_line(split.join(a, \",\"))\n}\n"
	_, err := nextProgram(t, "../../lib", src, "go")
	if err == nil || !strings.Contains(err.Error(), "join requires") || !strings.Contains(err.Error(), "fits") {
		t.Errorf("a join of the program's arguments: %v", err)
	}
	if _, err := nextProgram(t, "../../lib", strings.Replace(src, "split.join(a, \",\")", "if split.fits(a, \",\") { split.join(a, \",\") } else { \"\" }", 1), "go"); err != nil {
		t.Errorf("and one that asks first: %v", err)
	}
}

// WHAT IS NO NUMERAL IS ITSELF, a numeral is grouped however long and whatever separates it, and a number of any size is written in any base.
func TestGroupingAndBasesAtTheirEdges(t *testing.T) {
	t.Parallel()
	const src = `use io
use next/format
fn text(i ∈ 0..15) (String) {
    case i {
        0 -> ""; 1 -> "-"; 2 -> "."; 3 -> "-1."; 4 -> "1.2.3"; 5 -> "1234é"; 6 -> "1234567.89é"; 7 -> "--1234"; 8 -> ".1234"; 9 -> "+1234"
        10 -> "1234."; 11 -> "-123456"; 12 -> "000000"; 13 -> "1234567.12345"; 14 -> "123"; _ -> format.repeated("1234567890", 200)
    }
}
export fn main() {
    loop i = 0 { i >= 16 -> (); else -> {
        loop j = 0 { j >= 4 -> (); else -> { io.print_line("[" ++ format.grouped(text(i), case j { 0 -> ","; 1 -> ""; 2 -> "a→b"; _ -> format.repeated("-", 65) }) ++ "]"); again(j + 1) } }
        again(i + 1)
    } }
    loop b = 2 { b > 36 -> (); else -> { io.print_line(format.in_base(2^62 - b, b) ++ " " ++ format.in_base(b - 2^62, b) ++ " " ++ format.in_base(b - 2, b) ++ " " ++ format.in_base(b * b, b)); again(b + 1) } }
    io.print_line(format.in_base(loop i = 0, n = 1 { i >= 50 -> n; else -> again(i + 1, n * 4) }, 16))
}
`
	texts := []string{"", "-", ".", "-1.", "1.2.3", "1234é", "1234567.89é", "--1234", ".1234", "+1234", "1234.", "-123456", "000000", "1234567.12345", "123", strings.Repeat("1234567890", 200)}
	numeral := regexp.MustCompile(`^(-?)([0-9]+)(\.[0-9]*)?$`)
	var want strings.Builder
	for _, s := range texts {
		for _, sep := range []string{",", "", "a→b", strings.Repeat("-", 65)} {
			r := s
			if m := numeral.FindStringSubmatch(s); m != nil {
				r = m[1]
				for k, d := range m[2] {
					if k > 0 && (len(m[2])-k)%3 == 0 {
						r += sep
					}
					r += string(d)
				}
				r += m[3]
			}
			fmt.Fprintf(&want, "[%s]\n", r)
		}
	}
	for b := int64(2); b <= 36; b++ {
		f := func(n int64) string { return strconv.FormatInt(n, int(b)) }
		fmt.Fprintln(&want, f(1<<62-b), f(b-(1<<62)), f(b-2), f(b*b))
	}
	fmt.Fprintln(&want, new(big.Int).Lsh(big.NewInt(1), 100).Text(16))
	for _, target := range codecTargets() {
		p, err := nextProgram(t, "../../lib", src, target)
		if err != nil {
			t.Errorf("%s: %v", target, err)
			continue
		}
		got, all := strings.Split(p(), "\n"), strings.Split(want.String(), "\n")
		for i := range all {
			if i >= len(got) || got[i] != all[i] {
				t.Errorf("%s, line %d: %.300q, and it is %.300q", target, i+1, strings.Join(got[min(i, len(got)):min(i+1, len(got))], ""), all[i])
				break
			}
		}
	}
}

// A TEXT KNOWN WHEN THE PROGRAM RUNS IS CUT ON EVERY TARGET: it may have a piece more than its length, which on windows32 is more than a table holds, and the program was refused (numeralwidth-2026-12-31).
func TestATextIsCutOnEveryTarget(t *testing.T) {
	t.Parallel()
	const src = "use io\nuse int\nuse next/split\nuse time\nexport fn main() () {\n    s = if time.unix() < 0 { \"a\" } else { \"a b  c\" }\n    io.print_line(int.decimal(len(split.cut(s, \" \"))))\n}\n"
	for _, target := range []string{"go", "windows", "windows32"} {
		if got, err := runOnMayFail(t, src, target); err != nil || got != "4" {
			t.Errorf("%s: %q, %v; want 4", target, got, err)
		}
	}
}
