package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oroboros/emit"
)

// runWith builds and runs a Go program beside a fragment of its own.
func runWith(t *testing.T, frag, src string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "hx"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "hx", "go.oro"), []byte(frag), 0o644); err != nil {
		t.Fatal(err)
	}
	p, art := filepath.Join(dir, "p.oro"), filepath.Join(dir, "p.exe")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run("../../targets", p, "go", art, "../../lib", false, false, ""); err != nil {
		return "", err
	}
	b, err := program(art).Output()
	if err != nil {
		t.Fatalf("running it: %v\n%s", err, b)
	}
	return strings.Join(strings.Fields(string(b)), " "), nil
}

// A TABLE A HOST CALL IS GIVEN MAY BE WRITTEN (ADR 0191 item 2, emit/unwritten.go):
// a declaration that says nothing claims the least, so io.ReadFull declared with no
// `linear` takes no frozen table, and what it takes is a buffer or a table made for
// the call. Planted: the table read as left as it was, and a[0] is 97 where the
// program wrote 46; an interface's claim left at the interface, and bytes.Buffer's
// Write is refused.
func TestATableACallMayWrite(t *testing.T) {
	const readFull = `provides go hx {
    use go
    use go/io
    use result
    fn ReadFull(r ∈ io.Reader, buf ∈ Array(0..255)) (n ∈ 0..2^63-1, e ∈ result.Result((), error))@@ { host expr "io.ReadFull(${r}, ${buf})" import "io" }
}
`
	const prog = `use hx
use go/strings
use io
export fn main() {
    a = utf8_encode("....")
    (n, e) = hx.ReadFull(strings.NewReader("abcd"), a)
    ignore(e)
    io.print_int(a[0])
}
`
	silent := strings.Replace(readFull, "@@", "", 1)
	if _, err := runWith(t, silent, prog); !says(err, "a table hx.ReadFull may write|argument 2 of hx.ReadFull is a table the call may write") { // the old's words, or the evaluator's
		t.Errorf("a frozen table at a silent parameter: %v", err)
	}
	made := strings.NewReplacer("    a = utf8_encode(\"....\")\n", "", ", a)", ", array { 1, 2, 3, 4 })", "a[0]", "n").Replace(prog)
	// a table made for the call is nobody else's; the evaluator refuses it, the host's cell a wrapper whose raw call sees its
	// parameter, a name (owed: a table's names tracked by value, so one made at the outer call passes)
	if out, err := runWith(t, silent, made); !useEval && (err != nil || out != "4") {
		t.Errorf("a table made for the call: %q, %v", out, err)
	}
	// and the claim, believed as every `ensure` is, admits it: the host's word
	if _, err := runWith(t, strings.Replace(readFull, "@@", " ensure buf' == buf", 1), prog); err != nil {
		t.Errorf("the claim should admit it: %v", err)
	}
	func() {
		defer oldPath()() // the old compiler's fault: it goes at step 5(e1)
		emit.PlantTablesUnwritten = true
		out, err := runWith(t, silent, prog)
		emit.PlantTablesUnwritten = false
		if err != nil || out != "97" {
			t.Errorf("planted: %q, %v; want 97, the write into a table the program never writes", out, err)
		}
	}()
	// a method's claim is its interface's, carried by the edge
	const write = `use go/bytes
use go/bytes/Buffer
use go/fmt
export fn main() {
    b = bytes.NewBufferString("x")
    t = utf8_encode("yz")
    ignore(Buffer.Write(b, t))
    fmt.Println(Buffer.String(b), t[0])
}
`
	if out, err := runOn(t, write, "go"); err != nil || out != "xyz 121" {
		t.Errorf("Buffer.Write: %q, %v", out, err)
	}
	func() {
		defer oldPath()() // the old compiler's fault: it goes at step 5(e1)
		emit.PlantUnwrittenNotInherited = true
		_, err := runOn(t, write, "go")
		emit.PlantUnwrittenNotInherited = false
		if err == nil || !strings.Contains(err.Error(), "may write") {
			t.Errorf("planted, Buffer.Write's claim is not its own: %v", err)
		}
	}()
	// a claim that cannot be one
	for claim, why := range map[string]string{
		"fn f(b ∈ Array(0..255)) (0..9) pure ensure b' == b {": "already says",
		"fn f(b ∈ 0..9) (n ∈ 0..9) ensure b' == b {":           "is no table",
		"fn f(b ∈ Array(0..255)) (n ∈ 0..9) ensure c' == c {":  "no parameter",
	} {
		frag := "provides go hx {\n    " + claim + " host expr \"len(${b})\" }\n}\n"
		if _, err := runWith(t, frag, "use hx\nuse io\nexport fn main() { io.print_int(hx.f(array { 1 })) }\n"); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: %v; want %q", claim, err, why)
		}
	}
}
