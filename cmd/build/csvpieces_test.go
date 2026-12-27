package build

import (
	"encoding/hex"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/hamzamez/oroboros/planted"
)

// A SHEET READ BY PIECES (lib/next/csv, `with`): wherever it is cut its rows, their lines and what is wrong are those of the whole. The judge is sheetSaid, which reads the whole by its fields and knows no state.

// piecesTool makes sheets of its own drawing, right ones and wrong ones, reads each cut at random and whole, and says what it was and what was seen.
const piecesTool = `use io
use next/csv
use next/hex
use result

fn draw(x ∈ 1..2147483646) (r ∈ 1..2147483646) { y = 48271 * x % 2147483647; if y < 1 { 1 } else { y } }

fn piece(k ∈ 0..12) (String) {
    case k { 0 -> ","; 1 -> "\""; 2 -> "\r"; 3 -> "\n"; 4 -> "\r\n"; 5 -> "é"; 6 -> "𝄞"; 7 -> "\"\""; 8 -> ",\""; 9 -> "\","; 10 -> "\"\r\n"; 11 -> "b"; _ -> "a" }
}
// a text of a few pieces, their number and which drawn from x
fn some(x ∈ 1..2147483646, few ∈ 1..20) (String) { loop j = 0, s = "", z = x { j >= x / 7 % few -> s; else -> { v = draw(z); again(j + 1, s ++ piece(v / 13 % 13), v) } } }

// a sheet: rows as they are written, or pieces as they come, and of some a byte that is changed
fn sheet(x ∈ 1..2147483646) (Array(0..255)) {
    y = draw(x)
    text = if y % 3 == 0 { some(draw(y), 20) } else {
        loop i = 0, w = "", z = y {
            i >= 1 + y / 5 % 4 -> w
            else -> { v = draw(z); again(i + 1, w ++ csv.row(alloc(array { some(draw((v + 7919 * j) % 2147483646 + 1), 6) : j ∈ 0..v / 11 % 3 })), v) }
        }
    }
    b = utf8_encode(text)
    n = len(b)
    c = draw(y)
    if c % 8 == 1 {
        // the first separator after a character of several bytes is put inside it, so that the two fields are a text together and none alone
        at = loop i = 0 { i + 1 >= n -> n; b[i] >= 128 && b[i + 1] == 44 -> i; else -> again(i + 1) }
        alloc(array { if i == at { 44 } else if i == at + 1 { b[at] } else { b[i] } : i ∈ 0..n - 1 })
    } else {
        at = if n > 0 { c / 4 % n } else { 0 }
        alloc(array { if i == at && c % 4 == 0 { case c / 64 % 4 { 0 -> 195; 1 -> 169; 2 -> 44; _ -> 34 } } else { b[i] } : i ∈ 0..n - 1 })
    }
}

// the first five, one for each fault that is planted: whatever is drawn, each shows its own
fn given(i ∈ 0..4) (Array(0..255)) {
    case i {
        0 -> array { 97, 195, 44, 169, 10 } // a character with a separator inside it
        1 -> utf8_encode("\"\n\n\"x")
        2 -> utf8_encode("a\n\"\n\n")
        _ -> utf8_encode("a\nb\n")
    }
}

fn shown(b ∈ Array(0..255)) (String) { if len(b) > 100000 { "?" } else { h = hex.encode(b); ascii(h, 0, len(h)) } }

// what is seen of b cut into pieces of 0 to most bytes, or whole where most is 0; no more than some rows are asked for
fn seen(b ∈ Array(0..255), x ∈ 1..2147483646, most ∈ 0..100, longest ∈ 1..2^20, rows ∈ Nat) (String) where len(b) <= 100000 {
    var w := ""
    var n := 0
    csv.with(44, longest, fn(row) {
        w := w ++ " " ++ decimal(row.line()) ++ (loop j = 0, s = "" { j >= row.width() -> s; else -> again(j + 1, s ++ "." ++ shown(utf8_encode(row.text(j)))) })
        n := (n + 1) mod 2^30
        n < rows
    }, fn(sheet) {
        loop i = 0, z = x invariant 0 <= i && i <= len(b) && sheet.ok() {
            i >= len(b) -> ()
            else -> {
                v = draw(z)
                h = if most == 0 { len(b) } else { i + v / 17 % (most + 1) }
                e = if h > len(b) { len(b) } else { h }
                ignore(sheet.put(b[i:e]))
                again(e, v)
            }
        }
        case sheet.end() { 'none -> w ++ " end"; 'some(e) -> w ++ " " ++ csv.said(e) }
    })
}

// and by decode, which says no lines
fn whole(b ∈ Array(0..255)) (String) {
    if len(b) > 100000 { "?" } else {
        case csv.decode(b) {
            result.'err(e) -> " " ++ csv.said(e)
            result.'ok(t) -> loop i = 0, w = "" { i >= csv.rows(t) -> w ++ " end"; else -> again(i + 1, loop j = 0, w = w ++ " " { j >= csv.width(t, i) -> w; else -> again(j + 1, w ++ "." ++ shown(utf8_encode(csv.text(t, i, j)))) }) }
        }
    }
}

export fn main() {
    loop i = 0, x = SEED {
        i >= 500 -> ()
        else -> {
            y = draw(x)
            b = if i < 5 { given(i) } else { sheet(y) }
            longest = if i < 5 { 1000 } else if y % 4 == 0 { 1 + y / 4 % 12 } else { 1000 }
            rows = if i == 4 { 1 } else if i < 5 { 1000 } else if y % 5 == 0 { 1 + y / 5 % 3 } else { 1000 }
            if len(b) > 100000 { io.print_line("?") } else {
                io.print_line("s " ++ decimal(longest) ++ " " ++ decimal(rows) ++ " " ++ shown(b))
                io.print_line("d" ++ whole(b))
                loop k = 0 { k >= 4 -> (); else -> { io.print_line("p" ++ seen(b, draw(y), case k { 0 -> 1; 1 -> 3; 2 -> 11; _ -> 0 }, longest, rows)); again(k + 1) } }
            }
            again(i + 1, y)
        }
    }
}
`

// sheetSaid is what reading s by pieces is to see: a row for each, its line and its fields, and how it ends.
func sheetSaid(s string, longest, rows int) string {
	out, seen, i := "", 0, 0
	line := func(at int) int { return 1 + strings.Count(s[:at], "\n") }
	for i < len(s) {
		from, size, row, text := i, 0, "", true
		long := func(n int) bool { size += n; return size > longest }
		for {
			f := ""
			if i < len(s) && s[i] == '"' {
				open := i
				for i++; ; {
					k := strings.IndexByte(s[i:], '"')
					if k < 0 {
						if long(len(s) - i) {
							return fmt.Sprintf("%s line %d: a row longer than this program takes, or a quote that has no other", out, line(from))
						}
						return fmt.Sprintf("%s line %d: a field begins with a quote and has no other", out, line(open))
					}
					f += s[i : i+k]
					if long(k) {
						return fmt.Sprintf("%s line %d: a row longer than this program takes, or a quote that has no other", out, line(from))
					}
					i += k + 1
					if i >= len(s) || s[i] != '"' {
						break
					}
					f += `"`
					i++
					if long(1) {
						return fmt.Sprintf("%s line %d: a row longer than this program takes, or a quote that has no other", out, line(from))
					}
				}
				if i < len(s) && !strings.ContainsRune(",\r\n", rune(s[i])) {
					return fmt.Sprintf("%s line %d: a field goes on after its last quote", out, line(i))
				}
			} else {
				k := strings.IndexAny(s[i:], ",\r\n\"")
				if k < 0 {
					k = len(s) - i
				}
				f = s[i : i+k]
				if long(k) {
					return fmt.Sprintf("%s line %d: a row longer than this program takes, or a quote that has no other", out, line(from))
				}
				i += k
				if i < len(s) && s[i] == '"' {
					return fmt.Sprintf("%s line %d: a quote in a field that does not begin with one", out, line(i))
				}
			}
			if long(1) {
				return fmt.Sprintf("%s line %d: a row longer than this program takes, or a quote that has no other", out, line(from))
			}
			row, text = row+"."+hex.EncodeToString([]byte(f)), text && utf8.ValidString(f)
			if i < len(s) && s[i] == ',' {
				i++
				continue
			}
			break
		}
		if i < len(s) && s[i] == '\r' {
			if i++; i >= len(s) || s[i] != '\n' {
				return fmt.Sprintf("%s line %d: a carriage return with no newline after it", out, line(i))
			}
		}
		i++
		if !text {
			return fmt.Sprintf("%s line %d: the bytes are no UTF-8", out, line(from))
		}
		out += fmt.Sprintf(" %d%s", line(from), row)
		if seen++; seen >= rows {
			break
		}
	}
	return out + " end"
}

// piecesWrong is what is wrong in what piecesTool said of its first sheets, or nothing.
func piecesWrong(out string, sheets int) string {
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 500*6 {
		return fmt.Sprintf("%d lines: %.300s", len(lines), out)
	}
	lines = lines[:sheets*6]
	met := map[string]int{}
	for i := 0; i < len(lines); i += 6 {
		f := strings.Split(lines[i], " ")
		longest, _ := strconv.Atoi(f[1])
		rows, _ := strconv.Atoi(f[2])
		b, _ := hex.DecodeString(f[3])
		want := sheetSaid(string(b), longest, rows)
		for k := 2; k < 6; k++ {
			if lines[i+k] != "p"+want {
				return fmt.Sprintf("%q, cut as %d, is seen as\n%s\nand it is\n%s", b, k-2, lines[i+k][1:], want)
			}
		}
		met[want[strings.LastIndex(want, ": ")+1:]]++
		// decode says the same but for the lines of rows; where bytes are no text a quote's fault goes before, so the two are compared where all of it is text
		if utf8.Valid(b) {
			want = sheetSaid(string(b), 1<<30, 1<<30)
			if at := strings.Index(want, " line "); at >= 0 {
				want = want[at:]
			} else {
				rows := strings.Split(strings.TrimSuffix(want, " end"), " ")
				for k := 1; k < len(rows); k++ {
					rows[k] = rows[k][strings.IndexByte(rows[k], '.'):]
				}
				want = strings.Join(rows, " ") + " end"
			}
			if lines[i+1] != "d"+want {
				return fmt.Sprintf("%q is decoded as\n%s\nand it is\n%s", b, lines[i+1][1:], want)
			}
		}
	}
	if sheets < 500 {
		return ""
	}
	for _, w := range []string{"a field begins", "a quote in", "a field goes", "a carriage", "the bytes", "a row longer"} {
		n := 0
		for k, m := range met {
			if strings.HasPrefix(strings.TrimSpace(k), w) {
				n += m
			}
		}
		if n == 0 {
			return fmt.Sprintf("of 500 sheets none is wrong as %q: the drawing asks nothing of it", w)
		}
	}
	return ""
}

func TestASheetIsItsPieces(t *testing.T) {
	planted.Beside(t)
	seed := fmt.Sprint(1 + uint64(planted.Seed(t))%2147483645)
	src := strings.Replace(piecesTool, "SEED", seed, 1)
	for _, target := range codecTargets() {
		p, err := nextProgram(t, "../../lib", src, target)
		if err != nil {
			t.Errorf("%s: %v", target, err)
		} else if bad := piecesWrong(p(), 500); bad != "" {
			t.Errorf("%s, from %s: %s", target, seed, bad)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, f := range [][3]string{ // the last is what the program stops for, where it does not run to its end
		{"    line := l\n", "    line := if e == 0 { line } else { l }\n"}, // the line ends within a field are lost where a piece ends in it
		{"    quote := o\n", "    quote := l\n"},
		{"            from := line\n", ""},
		{"out[a] >= 128 && out[a] < 192 { false }", "out[a] >= 128 && out[a] < 192 { true }", "a text cut inside a character"},
		{"line : fn() { l } })\n", "line : fn() { l } }) || true\n"}, // whatever the visitor says
	} {
		p, err := nextProgram(t, changedLibrary(t, "csv.oro", f[0], f[1]), src, "go")
		if err != nil {
			t.Errorf("the fault %q is refused, and is to be seen: %v", f[1], err)
		} else if out := p(); f[2] != "" && !strings.Contains(out, f[2]) || f[2] == "" && (strings.Count(out, "\n") != 500*6 || piecesWrong(out, 5) == "") { // by the five that are given, and not by what was drawn
			t.Errorf("the fault %q is not seen as it is to be: %.300s", f[1], out)
		}
	}
}

// piecesFile says what a file is, read so many bytes at a time, as piecesTool says it.
const piecesFile = `use int
use io
use next/csv
use next/files
use next/hex
use os
use result

fn shown(b ∈ Array(0..255)) (String) { if len(b) > 100000 { "?" } else { h = hex.encode(b); ascii(h, 0, len(h)) } }

export fn main() {
    a = os.Args()
    if len(a) != 3 { () } else {
        size = case int.read(a[2], 1..100000) { 'some(n) -> n; 'none -> 1 }
        var w := ""
        said = csv.with(44, 1000, fn(row) { w := w ++ " " ++ decimal(row.line()) ++ (loop j = 0, s = "" { j >= row.width() -> s; else -> again(j + 1, s ++ "." ++ shown(utf8_encode(row.text(j)))) }); true }, fn(sheet) {
            case files.reading_into(a[1], size, sheet) { result.'err(f) -> files.said(f); result.'ok(_) -> case sheet.end() { 'none -> "end"; 'some(e) -> csv.said(e) } }
        })
        io.print_line(w ++ " " ++ said)
    }
}
`

// A FILE IS THE SAME SHEET whatever the size of its parts; and column, which adds up a file longer than its piece, says what Go does, and of a wrong row its line.
func TestASheetOfAFileIsItsParts(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewSource(planted.Seed(t)))
	dir := t.TempDir()
	at := filepath.Join(dir, "a.csv")
	put := func(s string) {
		if err := os.WriteFile(at, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// a sheet of more than two of column's pieces, the amounts' sum, and the line after its last
	var b strings.Builder
	b.WriteString("What,\"The \"\"Amount\"\"\"\r\n")
	n, sum, least, most, line := 0, 0, 1<<40, -1<<40, 2
	for ; b.Len() < 2500000; n++ {
		v := r.Intn(2000000) - 1000000
		s, a := "", v
		if v < 0 {
			s, a = "-", -v
		}
		what := []string{"é", "\"a, \"\"b\"\"\r\nc\"", "\"\"", strings.Repeat("x", r.Intn(40))}[r.Intn(4)]
		line += 1 + strings.Count(what, "\n")
		fmt.Fprintf(&b, "%s,%s%d.%02d%s", what, s, a/100, a%100, []string{"\n", "\r\n"}[r.Intn(2)])
		sum, least, most = sum+v, min(least, v), max(most, v)
	}
	money := func(v int) string {
		s := ""
		if v < 0 {
			s, v = "-", -v
		}
		return fmt.Sprintf("%s%d.%02d", s, v/100, v%100)
	}
	small := []string{"", "a", "a,\"b\r\nc\"\"\"\r\né,𝄞\r\n", "a\n\"b", "a\r\nb\rc", "a,\xc3\n", "\"\"\n,\n"}
	source, err := os.ReadFile("../../examples/files/column.oro")
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"go", "windows"} {
		p, err := nextProgram(t, "../../lib", piecesFile, target)
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		for _, s := range small {
			put(s)
			for size := 1; size <= len(s)+1; size++ {
				if got, want := p(at, fmt.Sprint(size)), sheetSaid(s, 1000, 1<<30)+"\n"; got != want {
					t.Errorf("%s: %q, %d bytes at a time, is seen as\n%s\nand it is\n%s", target, s, size, got, want)
				}
			}
		}
		if got := p(filepath.Join(dir, "none.csv"), "7"); got != " there is none\n" {
			t.Errorf("%s: of a file that is not there: %q", target, got)
		}
		if got := p(dir, "7"); got != " it is not of the kind that was asked for\n" {
			t.Errorf("%s: of a folder: %q", target, got)
		}
		column, err := nextProgram(t, "../../lib", string(source), target)
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		put(b.String())
		if got, want := column(at, "The \"Amount\""), fmt.Sprintf("%d amounts, %s in all, from %s to %s\n", n, money(sum), money(least), money(most)); got != want {
			t.Errorf("%s: %q, and it is %q", target, got, want)
		}
		for add, want := range map[string]string{
			"x,1.234\n":                          fmt.Sprintf("line %d: The \"Amount\" is no amount: 1.234", line),
			"x\n":                                fmt.Sprintf("line %d: the row has 1 fields, and The \"Amount\" is field 2", line),
			"x,\"1\n":                            fmt.Sprintf("line %d: a field begins with a quote and has no other", line),
			"\n" + strings.Repeat("x", 70000):    fmt.Sprintf("line %d: the row has 1 fields", line),
			"x,1\n" + strings.Repeat("x", 70000): fmt.Sprintf("line %d: a row longer than this program takes", line+1),
		} {
			put(b.String() + add)
			if got := column(at, "The \"Amount\""); !strings.Contains(got, "exit status 1") || !strings.Contains(got, "column: "+want) {
				t.Errorf("%s: with %.20q at its end: %q, and it is %q", target, add, got, want)
			}
		}
	}
}

// WHAT IS PROVEN IS ASKED. That a reader stands where it would had it read the whole is `cut`'s, for any two pieces; a law or a reader that is not so is refused, each for that reason, and so is a field that may not be there and a loop that
// does not say what it keeps.
func TestAReaderByPiecesIsHeldToItsWord(t *testing.T) {
	t.Parallel()
	const law = `use io
use next/csv
use os
fn two(x ∈ Array(0..255), y ∈ Array(0..255), t ∈ Array(0..255)) ()
    where len(t) == len(x) + len(y) && (∀ i ∈ 0..len(x) - 1 : t[i] == x[i]) && (∀ i ∈ 0..len(y) - 1 : t[len(x) + i] == y[i])
    ensure csv.after(0, t, 0, len(t), 44) == csv.after(csv.after(0, x, 0, len(x), 44), y, 0, len(y), 44)
{ assert csv.cut(0, t, x, y, len(y), 44) }
export fn main() {
    n = len(os.Args())
    x = alloc(array { (n + i) % 256 : i ∈ 0..3 })
    assert two(x, x, alloc(array { if i < 4 { x[i] } else { x[i - 4] } : i ∈ 0..7 }))
    io.print_int(x[0])
}
`
	const reader = `use io
use next/csv
use os
export fn main() {
    a = os.Args()
    csv.with(44, 100, fn(row) { io.print_line(if row.width() > 1 { row.text(1) } else { "" }); true }, fn(sheet) {
        loop i = 0 invariant 0 <= i && sheet.ok() { i >= len(a) -> (); else -> { b = utf8_encode(a[i]); if len(b) < 1000 { ignore(sheet.put(b)) } else { () }; again(i + 1) } }
        case sheet.end() { 'none -> (); 'some(e) -> io.print_line(csv.said(e)) }
    })
}
`
	for _, src := range []string{law, reader} {
		if _, err := nextProgram(t, "../../lib", src, "go"); err != nil {
			t.Errorf("%v", err)
		}
	}
	for _, c := range []struct{ why, src, old, new, want string }{
		{"two pieces the wrong way round", strings.Replace(law, "csv.after(csv.after(0, x, 0, len(x), 44), y, 0, len(y), 44)", "csv.after(csv.after(0, y, 0, len(y), 44), x, 0, len(x), 44)", 1), "", "", "ensure"},
		{"a law that asks nothing of the second piece", law, " && (∀ i ∈ 0..len(y) - 1 : t[len(x) + i] == y[i])\n    ensure after", "\n    ensure after", "cut"},
		{"a quote within quotes that ends them", reader, "again(j + 1, 4, u, v, l, o)", "again(j + 1, 2, u, v, l, o)", "r == `next/csv`.after(q, b, i, j, sep)"},
		{"a field asked for that may not be there", strings.Replace(reader, "if row.width() > 1 { row.text(1) } else { \"\" }", "row.text(1)", 1), "", "", "text requires"},
		{"a loop that does not say what it keeps", strings.Replace(reader, " && sheet.ok()", "", 1), "", "", "invariant"},
	} {
		lib := "../../lib"
		if c.old != "" {
			lib = changedLibrary(t, "csv.oro", c.old, c.new)
		}
		if _, err := nextProgram(t, lib, c.src, "go"); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, and it is to be refused for %q", c.why, err, c.want)
		}
	}
}
