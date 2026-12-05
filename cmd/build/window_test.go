package main

import (
	"strings"
	"testing"

	"oroboros/emit"
	"oroboros/ir"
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
		"carried to the next time round": around, "an owner a package keeps": escaped, "an owner not known to be new": notNew,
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
	if _, err := buildOnly(t, "use go/bytes\nuse go/bytes/Buffer\nexport fn f(b ∈ bytes.Buffer) (Array(0..255)) { Buffer.Bytes(b) }\nexport fn main() { f(bytes.NewBufferString(\"x\")) }\n", "go"); err == nil || !strings.Contains(err.Error(), "leaves the function") {
		t.Errorf("a window answered: %v", err)
	}

	emit.PlantNoWindows = true
	out, err := runOn(t, prog(late), "go")
	emit.PlantNoWindows = false
	if err != nil || out != "SECON" {
		t.Errorf("planted, no window: %q, %v; want SECON, the next write's bytes", out, err)
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	emit.PlantWindowReadMoved = true
	_, err = buildOnly(t, prog(first+"    k = go.string_of_bytes(v)\n"+reset+"    fmt.Println(k)\n"), "go")
	emit.PlantWindowReadMoved = false
	if err == nil {
		t.Error("planted, a copy made in time is moved past the write, and should be refused")
	}
	for _, p := range []struct {
		plant *bool
		body  string
	}{{&ir.PlantWindowNotShared, kept}, {&ir.PlantWindowBackEdge, around}, {&ir.PlantWindowOwnerKept, escaped}, {&ir.PlantWindowOwnerNew, notNew}} {
		*p.plant = true
		_, err := buildOnly(t, prog(p.body), "go")
		*p.plant = false
		if err != nil {
			t.Errorf("planted, the program should be accepted, so the rule's refusal is its own: %v", err)
		}
	}
}
