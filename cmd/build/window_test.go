package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/plan"
	"github.com/hamzamez/oroboros/planted"
)

// A WINDOW ENDS (ADR 0191 items 2–3, W18, docs/window-research.md): a table a host
// call answers is a part of the host's memory unless the call claims it given, and
// is read before the first call that may write that memory. Each refused program is
// wrong in Go, or one the rule cannot tell from it; each accepted one is what a Go
// programmer writes, with no copy. Planted: no window at all, and the bytes printed
// are the next write's; the reducer's rule off, and a copy made in time is refused;
// a window followed along no edge, along no back edge; an owner own wherever it was
// handed, and own where no call claims it new.
func TestAWindowEnds(t *testing.T) {
	const use = `use go
use go/bufio
use go/bufio/Scanner
use go/bufio/Reader
use go/bytes
use go/bytes/Buffer
use go/strings
use go/fmt
use go/log
use go/os as gos
use go/os/File
use result
export fn main() {
`
	const lines = `    s = bufio.NewScanner(strings.NewReader("one two\nthree\nfour o\n"))
`
	const first = `    b = bytes.NewBufferString("first")
    v = Buffer.Bytes(b)
`
	const reset = `    ignore(Buffer.Reset(b))
    ignore(Buffer.WriteString(b, "SECOND"))
`
	prog := func(body string) string { return use + body + "}\n" }
	for _, c := range []struct{ name, body, want string }{
		{"a count in the window", lines + `    fmt.Println(loop n = 0 { n < 1000 && Scanner.Scan(s) -> again(n + (bytes.Count(Scanner.Bytes(s), utf8_encode("o")) % 100)); else -> n })
`, "4"},
		{"a line written out, its window given to another's writer", lines + `    out = gos.Stdout()
    loop k = 0 {
        k < 1000 && Scanner.Scan(s) -> {
            v = Scanner.Bytes(s)
            if bytes.Contains(v, utf8_encode("two")) { ignore(File.Write(out, v)) }
            again(k + 1)
        }
        else -> ()
    }
`, "one two"},
		{"two scanners' windows, neither inside the other", lines + `    t = bufio.NewScanner(strings.NewReader("one two\nx"))
    ignore(Scanner.Scan(s))
    a = Scanner.Bytes(s)
    ignore(Scanner.Scan(t))
    fmt.Println(bytes.Equal(a, Scanner.Bytes(t)))
`, "true"},
		{"a look before reading", `    r = bufio.NewReader(strings.NewReader("abc"))
    (m, e) = Reader.Peek(r, 2)
    ignore(e)
    k = if len(m) == 2 && m[0] == 97 { "a" } else { "other" }
    (c, f) = Reader.ReadString(r, 99)
    ignore(f)
    fmt.Println(k, c)
`, "a abc"},
		{"a copy made in time", first + `    k = go.string_of_bytes(v)
` + reset + `    fmt.Println(k)
`, "first"},
		{"a length, which is the view's", first + reset + `    fmt.Println(len(v))
`, "5"},
	} {
		if out, err := runOn(t, prog(c.body), "go"); err != nil || out != c.want {
			t.Errorf("%s: %q, %v; want %q", c.name, out, err, c.want)
		}
	}
	late := first + reset + `    fmt.Println(go.string_of_bytes(v))
`
	kept := lines + `    ignore(Scanner.Scan(s))
    v = bytes.TrimSpace(Scanner.Bytes(s))
    ignore(Scanner.Scan(s))
    fmt.Println(go.string_of_bytes(v))
`
	around := lines + `    loop k = 0, prev = utf8_encode("") {
        k < 100 && Scanner.Scan(s) -> { v = Scanner.Bytes(s); fmt.Println(bytes.Equal(v, prev)); again(k + 1, v) }
        else -> ()
    }
`
	// read in an arm of each round, where it goes by the arm's name for it, and ended later in the round (unzip-2026-12-20)
	rounds := first + `    fmt.Println(loop i = 0, s = 0 {
        i >= len(v) -> s
        else -> { x = v[i]; ignore(Buffer.Reset(b)); ignore(Buffer.WriteString(b, "SECON")); again(i + 1, (s * 10 + x) % 1000000) }
    })
`
	escaped := `    b = bytes.NewBufferString("first")
    ignore(log.SetOutput(b))
    v = Buffer.Bytes(b)
    ignore(log.Output(1, "hello"))
    fmt.Println(go.string_of_bytes(v))
`
	notNew := `    r = bufio.NewReader(strings.NewReader("abc"))
    (m, e) = Reader.Peek(r, 2)
    ignore(e)
    ignore(File.Write(gos.Stdout(), m))
`
	for name, body := range map[string]string{"read after its end": late, "a part of it read after its end": kept,
		"carried to the next time round": around, "read again the next time round": rounds, "an owner a package keeps": escaped, "an owner not known to be new": notNew,
		"an owner's own writer": first + `    ignore(Buffer.Write(b, v))
`,
		"ended on one path": first + `    if len(v) > 2 { ignore(Buffer.Reset(b)) } else { () }
    fmt.Println(go.string_of_bytes(v))
`,
		"a wrapper made from its owner": first + `    ignore(bufio.NewWriter(b))
    fmt.Println(go.string_of_bytes(v))
`,
		"another name of its owner": lines + `    q = Scanner.Split(s, bufio.ScanWords())
    ignore(Scanner.Scan(s))
    v = Scanner.Bytes(s)
    ignore(Scanner.Scan(q))
    fmt.Println(go.string_of_bytes(v))
`,
	} {
		if _, err := buildOnly(t, prog(body), "go"); err == nil || !strings.Contains(err.Error(), "is a window into the host's memory") {
			t.Errorf("%s: %v; want it refused", name, err)
		}
	}
	const answered = "use go/bytes\nuse go/bytes/Buffer\nexport fn f(b ∈ bytes.Buffer) (Array(0..255)) { Buffer.Bytes(b) }\nexport fn main() { f(bytes.NewBufferString(\"x\")) }\n"
	if _, err := buildOnly(t, answered, "go"); err == nil || !strings.Contains(err.Error(), "leaves the function") {
		t.Errorf("a window answered: %v", err)
	}

	if !planted.Due(t) {
		return
	}
	emit.PlantNoWindows = true
	out, err := runOn(t, prog(late), "go")
	emit.PlantNoWindows = false
	if err != nil || out != "SECON" {
		t.Errorf("planted, no window: %q, %v; want SECON, the next write's bytes", out, err)
	}
	ir.PlantWindowGivenAway = true
	_, err = buildOnly(t, answered, "go")
	ir.PlantWindowGivenAway = false
	if err != nil {
		t.Errorf("planted, a window answered is taken: %v", err)
	}
	for _, p := range []struct {
		plant *bool
		body  string
	}{{&ir.PlantWindowNotShared, kept}, {&ir.PlantWindowBackEdge, around}, {&ir.PlantPiForgetsItsWindow, rounds}, {&ir.PlantWindowOwnerKept, escaped}, {&ir.PlantWindowOwnerNew, notNew}} {
		*p.plant = true
		_, err := buildOnly(t, prog(p.body), "go")
		*p.plant = false
		if err != nil {
			t.Errorf("planted, the program should be accepted, so the rule's refusal is its own: %v", err)
		}
	}
}

// A HANDLE READ OUT OF A WINDOW IS A VALUE (ADR 0191, ir/lent.go): the archive's table of entries is the host's, an entry is one wherever it is kept, and opening one is a call that
// leads back to the archive. So the table is not read after it, and its copy is, which the rule before refused too: a handle was read as the table's memory. The fault forgets the way
// back, that an element is a part of its table's owner, and a read after the call is taken.
func TestAHandleOfAWindowIsAValue(t *testing.T) {
	planted.Beside(t)
	prog := func(table, body string) string {
		return `use go/archive/zip
use go/archive/zip/Reader as Archive
use go/archive/zip/File as Entry
use go/archive/zip/Writer as zw
use go/bytes
use go/bytes/Buffer
use go/fmt
use result
fn opens(e) { case Entry.Open(e) { result.'ok(c) -> { ignore(c); 1 }; result.'err(x) -> { ignore(x); 0 } } }
export fn main() {
    sink = bytes.NewBufferString("")
    w = zip.NewWriter(sink)
    ignore(zw.Create(w, "one"))
    ignore(zw.Create(w, "two"))
    ignore(zw.Close(w))
    d = bytes.Clone(Buffer.Bytes(sink))
    case zip.NewReader(bytes.NewReader(d), len(d)) {
        result.'ok(a) -> { es = ` + table + "\n" + body + ` }
        result.'err(x) -> fmt.Println(x)
    }
}
`
	}
	const all = `fmt.Println(loop i = 0, n = 0 { i >= len(es) -> n; else -> again(i + 1, n + opens(es[i])) })`
	const held = `if len(es) == 2 { e = es[1]; k = opens(e); fmt.Println(k, Entry.Name(e)) }`
	const late = `if len(es) == 2 { k = opens(es[0]); fmt.Println(k, Entry.Name(es[1])) }`
	// the handle out of a copy of the table: no element of the archive's own table, and still a way to the archive
	const through = `hs = alloc(es)
 if len(hs) == 2 && len(es) == 2 { k = opens(hs[0]); fmt.Println(k, Entry.Name(es[1])) }`
	for _, c := range []struct{ name, table, body, want string }{
		{"each entry opened, of a copy", "alloc(Archive.File(a))", all, "2"},
		{"an entry kept past the call", "Archive.File(a)", held, "1 two"},
		{"a copy read after the call", "alloc(Archive.File(a))", late, "1 two"},
	} {
		if out, err := runOn(t, prog(c.table, c.body), "go"); err != nil || out != c.want {
			t.Errorf("%s: %q, %v; want %q", c.name, out, err, c.want)
		}
	}
	for _, body := range []string{all, late, through} {
		if _, err := buildOnly(t, prog("Archive.File(a)", body), "go"); err == nil || !strings.Contains(err.Error(), "read after `go/archive/zip/File`.Open") {
			t.Errorf("the archive's table read after an entry is opened: %v", err)
		}
	}
	if planted.Due(t) {
		ir.PlantElementApart = true
		_, err := buildOnly(t, prog("Archive.File(a)", through), "go")
		ir.PlantElementApart = false
		if err != nil {
			t.Errorf("with the way back forgotten, the late read is to be taken: %v", err)
		}
	}
}

// A WINDOW'S READ STAYS BEFORE ITS END (ir/plan, windows): W18 asks the order of the IR, and the Go printer wrote a read of one use where the use is, past the call that writes the
// memory, a table's read being free to move. Each reads the first text and is printed after the second is written: a byte in an expression, and a host's
// call that only looks. The fault moves the call.
func TestAWindowsReadStaysBeforeItsEnd(t *testing.T) {
	prog := func(body string) string {
		return `use go/bytes
use go/bytes/Buffer
use go/fmt
export fn main() {
    b = bytes.NewBufferString("first")
    v = Buffer.Bytes(b)
` + body + "}\n"
	}
	const after = `ignore(Buffer.Reset(b)); ignore(Buffer.WriteString(b, "SECON"))`
	for _, c := range []struct{ name, body, want string }{
		{"a call that looks", `    s = bytes.Contains(v, utf8_encode("first")); ` + after + `; fmt.Println(s)
`, "true"},
		{"a byte in an expression", `    if len(v) > 2 { x = v[len(v) - 1]; ` + after + `; fmt.Println((x * 10 + 1) % 1000) }
`, "161"},
	} {
		if out, err := runOn(t, prog(c.body), "go"); err != nil || out != c.want {
			t.Errorf("%s: %q, %v; want %q", c.name, out, err, c.want)
		}
		if c.want != "true" || !planted.Due(t) {
			continue // the byte is bound whatever the rule says
		}
		plan.PlantWindowReadMoves = true
		out, err := runOn(t, prog(c.body), "go")
		plan.PlantWindowReadMoves = false
		if err != nil || out == c.want {
			t.Errorf("%s, with the read moved: %q, %v; want the second text's", c.name, out, err)
		}
	}
}

// A READ OF AN OBJECT STAYS BEFORE ITS CHANGE (ir/plan, object): a host's call declared pure is a function of what it is given, and an object is given as it is then. Each reads an object into an expression used once, after the object has
// changed: a text index read in anew, a buffer formatted and written to, a buffer counted through two pure calls. The fault moves them.
func TestAReadOfAnObjectStaysBeforeItsChange(t *testing.T) {
	const use = `use go
use go/bytes
use go/bytes/Buffer
use go/index/suffixarray as sa
use go/index/suffixarray/Index
use go/os
use go/path/filepath
use go/strings
use go/fmt
fn f(s ∈ go.bytestring) (Int) {
`
	for _, c := range []struct{ name, body, want, moved string }{
		{"an index read in anew", `    x = sa.New(utf8_encode("banana"))
    sink = bytes.NewBufferString("")
    ignore(Index.Write(sa.New(utf8_encode("cccc")), sink))
    r = Index.Lookup(x, utf8_encode("an"), -1)
    ignore(Index.Read(x, sink))
    len(r)
`, "2", "0"},
		{"a buffer formatted", `    k = bytes.NewBufferString(s)
    ys = array { fmt.Sprint(k), "y" }
    ignore(Buffer.WriteString(k, "more"))
    ignore(fmt.Println(filepath.ToSlash(filepath.Join(ys...))))
    0
`, "bed/y 0", "bedmore/y 0"},
		{"a buffer counted", `    k = bytes.NewBufferString(s)
    n = strings.Count(fmt.Sprint(k), "e")
    ignore(Buffer.WriteString(k, "eee"))
    n + 1
`, "2", "5"},
	} {
		src := use + c.body + "}\nexport fn main() { loop i = 0 { i >= len(os.Args()) || i > 9 -> (); else -> { fmt.Println(f(strings.Repeat(\"bed\", i + 1))); again(i + 1) } } }\n" // a text of a loop's variable: one of constants is bound whatever the rule says
		if out, err := runOn(t, src, "go"); err != nil || strings.Join(strings.Fields(out), " ") != c.want {
			t.Errorf("%s: %q, %v; want %q", c.name, out, err, c.want)
		}
		if !planted.Due(t) {
			continue
		}
		plan.PlantObjectReadMoves = true
		out, err := runOn(t, src, "go")
		plan.PlantObjectReadMoves = false
		if err != nil || strings.Join(strings.Fields(out), " ") != c.moved {
			t.Errorf("%s, with the read moved: %q, %v; want %q, the changed object's", c.name, out, err, c.moved)
		}
	}
}

// A WINDOW'S OWNERS ARE A COMPONENT (window-research §3, the connection graph): a text's bytes, an xml.CharData's, are the decoder's
// until its next Token, reached through the token the decoder answered. Written into a fresh buffer before that call they are read
// in time, and the program is accepted; read after it, refused; and where the decoder is one no call claims new, read from what
// any name may hold, refused at any call. With every answer taken for anyone's, as before the graph, the first is refused too.
func TestAWindowsOwnersAreAComponent(t *testing.T) {
	planted.Beside(t)
	const head = `use go
use go/os as gos
use go/encoding/xml
use go/encoding/xml/Decoder as Tokens
use go/encoding/xml/CharData as Text
use go/bytes
use go/bytes/Buffer
use go/fmt
use io
use result
`
	inTime := head + `export fn main() {
    d = xml.NewDecoder(gos.Stdin())
    b = bytes.NewBufferString("")
    loop k = 0 {
        k >= 1000000 -> ()
        else -> case Tokens.Token(d) {
            result.'err(e) -> ignore(e)
            result.'ok(t) -> case go.as(xml.Token, xml.CharData)(t) {
                'some(c) -> { (n, w) = Buffer.Write(b, Text.bytes(c)); ignore(n); ignore(w); again(k + 1) }
                'none -> again(k + 1)
            }
        }
    }
    ignore(fmt.Println(Buffer.String(b)))
}
`
	late := head + `export fn main() {
    d = xml.NewDecoder(gos.Stdin())
    case Tokens.Token(d) {
        result.'err(e) -> ignore(e)
        result.'ok(t) -> case go.as(xml.Token, xml.CharData)(t) {
            'none -> ignore(t)
            'some(c) -> {
                first = Text.bytes(c)
                ignore(Tokens.Token(d))
                if len(first) > 0 { io.print_int(first[0]) } else { () }
            }
        }
    }
}
`
	if _, err := buildOnly(t, inTime, "go"); err != nil {
		t.Errorf("a text's bytes written into a fresh buffer before the next Token: %v", err)
	}
	if _, err := buildOnly(t, late, "go"); err == nil || !strings.Contains(err.Error(), "read after `go/encoding/xml/Decoder`.Token") {
		t.Errorf("a text's bytes read after the next Token: %v; want it refused", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantOwnerGraphUnbuilt = true
	_, err := buildOnly(t, inTime, "go")
	ir.PlantOwnerGraphUnbuilt = false
	if err == nil || !strings.Contains(err.Error(), "is given to `go/bytes/Buffer`.Write") {
		t.Errorf("with every answer anyone's, the bytes written in time: %v; want them refused, as before the graph", err)
	}
}
