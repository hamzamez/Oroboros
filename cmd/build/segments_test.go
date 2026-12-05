package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oroboros/emit"
	"oroboros/eval"
	"oroboros/ir"
)

// bothTriples builds and runs a program on each windows triple, with declarations of
// the test's own in front of the target's: its output, or the refusal.
func bothTriples(t *testing.T, decl, src, target string) (string, error) {
	t.Helper()
	dir, targets := t.TempDir(), "../../targets"
	if decl != "" {
		if err := os.MkdirAll(filepath.Join(dir, target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, target, "mv.oro"), []byte(decl), 0o644); err != nil {
			t.Fatal(err)
		}
		targets = dir + string(os.PathListSeparator) + targets
	}
	out := t.TempDir() // apart from the declarations, which a program beside them would read as its own
	p, art := filepath.Join(out, "p.oro"), filepath.Join(out, "p.exe")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run(targets, p, target, art, "../../lib", false, false, ""); err != nil {
		return "", err
	}
	cmd := program(art)
	cmd.Dir = out
	b, err := cmd.Output()
	return strings.Join(strings.Fields(string(b)), " "), err
}

const moves = "use win/print\nuse windows/winnt\n"

// the sixteen bytes 0 … 15, and a main over them
func over16(body string) string {
	return moves + "export fn main() {\n    var b := array { k : k ∈ 0..15 }\n" + body + "\n}\n"
}

// TWO SEGMENTS OF ONE BUFFER (ADR 0084 item 6): a call owns what it is lent
// separately, x ↦ v ∗ y ↦ w, and b ↦ v is b[0:m] ↦ v₁ ∗ b[m:n] ↦ v₂, so a call is
// lent two segments of one buffer where they are apart, as a declaration over one
// buffer and two ranges whose domain says so. RtlMoveMemory over two buffers, two
// segments of one, in either order, adjacent, empty, at ranges found at run time
// under the guard that separates them, and in a definition whose `where` does; and
// refused where they meet, where the guard is missing, and where it is off by one.
//
// The faults: no declaration at two parameters, and the second segment is read after
// its buffer was lent; the disjointness left out, and two that meet are accepted; a
// writer's claim on what it hands back read as the whole buffer's, and a false
// assertion about its first byte is proven.
func TestTwoSegmentsOfOneBuffer(t *testing.T) {
	const apart = "they must be apart"
	// k is whatever the process's last error is, plus 10: what is printed is relative to it. With k ≥ 10, b[0:t] and b[k:n] are
	// apart whatever the guard says; the old compiler needs the guard to see it, the evaluator proves it unguarded, rightly
	guarded := func(guard string) string {
		return `use win/print
use windows/winnt
use windows/errhandlingapi
export fn main() {
    var b := array { k % 200 : k ∈ 0..4095 }
    k = errhandlingapi.GetLastError() % 100 + 10
    n = k + 3
    t = n - k
    if ` + guard + ` { winnt.RtlMoveMemory(b[0:t], b[k:n]) }
    print.print_int((b[0] - k) * 10000 + (b[2] - k) * 100 + b[3])
}
`
	}
	halves := moves + `fn down(b ∈ Array(0..255) linear, k ∈ 0..1000) where 2 * k <= len(b) { winnt.RtlMoveMemory(b[0:k], b[k:2 * k]) }
export fn main() {
    var b := array { k : k ∈ 0..15 }
    down(b, 8)
    print.print_int(b[0] * 100 + b[7])
}
`
	for _, c := range []struct {
		name, src, want string
		refused         bool
	}{
		{"two buffers, both read after", moves + `export fn main() {
    var b := array { k : k ∈ 0..15 }
    var c := array { 100 + k : k ∈ 0..15 }
    winnt.RtlMoveMemory(b[0:3], c[2:5])
    winnt.RtlMoveMemory(c, b)
    print.print_int(b[0] * 1000 + c[2])
}
`, "102104", false},
		{"two of one", over16("    winnt.RtlMoveMemory(b[0:3], b[10:13])\n    print.print_int(b[0] * 10000 + b[2] * 100 + b[3])"), "101203", false},
		{"the written one after", over16("    winnt.RtlMoveMemory(b[10:13], b[0:3])\n    print.print_int(b[10] * 10000 + b[12] * 100 + b[13])"), "213", false},
		{"adjacent", over16("    winnt.RtlMoveMemory(b[0:8], b[8:16])\n    print.print_int(b[0] * 100 + b[7])"), "815", false},
		{"empty", over16("    winnt.RtlMoveMemory(b[4:4], b[0:0])\n    print.print_int(b[4])"), "4", false},
		{"two moves", over16("    winnt.RtlMoveMemory(b[0:3], b[10:13])\n    winnt.RtlMoveMemory(b[4:8], b[0:4])\n    print.print_int(b[0] * 1000 + b[4])"), "10010", false},
		{"in a loop", over16("    loop i = 0 { i < 4 -> { winnt.RtlMoveMemory(b[i:i + 1], b[15 - i:16 - i]); again(i + 1) }; else -> () }\n    print.print_int(b[0] * 100 + b[3])"), "1512", false},
		{"at run time, guarded", guarded("t <= k"), "203", false},
		{"in a definition whose `where` separates them", halves, "815", false},
		{"in one whose `where` does not", strings.Replace(halves, "b[k:2 * k]", "b[k - 1:2 * k - 1]", 1), apart, true},
		{"they meet", over16("    winnt.RtlMoveMemory(b[0:3], b[2:5])\n    print.print_int(b[0])"), apart + ": 3 <= 2 or 5 <= 0, which is false", true},
		{"unguarded", guarded("true"), apart, true},
		{"off by one", guarded("t <= k + 1"), apart, true},
		{"one longer", over16("    winnt.RtlMoveMemory(b[0:4], b[10:13])\n    print.print_int(b[0])"), "requires", true},
		{"past the end", over16("    winnt.RtlMoveMemory(b[0:3], b[14:17])\n    print.print_int(b[0])"), "requires", true},
	} {
		for _, target := range []string{"windows", "windows32"} {
			got, err := bothTriples(t, "", c.src, target)
			if useEval && (c.name == "unguarded" || c.name == "off by one") { // apart at k ≥ 10, which the evaluator proves
				if err != nil || got != "203" {
					t.Errorf("%s: %s: %q, %v; want 203, the segments apart at k >= 10", target, c.name, got, err)
				}
				continue
			}
			if c.refused {
				if !says(err, c.want+"|is a segment, a part of its table, and") { // the evaluator owes a segment its ends where made
					t.Errorf("%s: %s: want it refused naming %q, got %q, %v", target, c.name, c.want, got, err)
				}
			} else if err != nil || got != c.want {
				t.Errorf("%s: %s: %q, %v; want %s", target, c.name, got, err, c.want)
			}
		}
	}

	two := over16("    winnt.RtlMoveMemory(b[0:3], b[10:13])\n    print.print_int(b[0] * 10000 + b[2] * 100 + b[3])")
	restore := oldPath() // the old compiler's faults, the variants' derivation read and its overlap check: they go at 5(e1)
	emit.PlantNoSegmentPair = true
	_, err := bothTriples(t, "", two, "windows")
	emit.PlantNoSegmentPair = false
	if err == nil {
		t.Errorf("no declaration at two parameters: want the program refused, the fault seen")
	}
	emit.PlantSegmentsOverlap = true
	_, err = bothTriples(t, "", over16("    winnt.RtlMoveMemory(b[0:3], b[2:5])\n    print.print_int(b[0])"), "windows")
	emit.PlantSegmentsOverlap = false
	if err != nil {
		t.Errorf("the disjointness left out: want two segments that meet accepted, the fault seen, got %v", err)
	}
	restore()
	// A CLAIM ON WHAT IS HANDED BACK is of the segment: ∀ i : d'[i] == s[i] over
	// b[4:7] is b'[4 + i] == s[i], so b[4] is the source's first byte and b[0] is not
	const claimed = `module windows/mv {
    fn Move(d ∈ Array(0..255) linear, s ∈ Array(0..255)) () where len(d) <= 2^31-1 && len(s) == len(d)
            ensure (∀ i ∈ 0..len(s) - 1 : d'[i] == s[i]) && s' == s && s' ↦ _ {
        host stmt call RtlMoveMemory(d, s, len(d)) stdcall lib "kernel32"
    }
}
`
	at := func(k string) string {
		return `use win/print
use windows/mv
export fn main() {
    var b := array { k : k ∈ 0..15 }
    t = array { 60, 61, 62 }
    mv.Move(b[4:7], t[0:3])
    assert b[` + k + `] == t[0]
    print.print_int(b[4])
}
`
	}
	if got, err := bothTriples(t, claimed, at("4"), "windows"); err != nil || got != "60" {
		t.Errorf("a claim on what is handed back: %q, %v; want 60", got, err)
	}
	if _, err := bothTriples(t, claimed, at("0"), "windows"); err == nil || !strings.Contains(err.Error(), "does not follow") {
		t.Errorf("a claim of another byte: want it refused, got %v", err)
	}
	restore = oldPath()
	emit.PlantSegmentBackUnrestricted = true
	_, err = bothTriples(t, claimed, at("0"), "windows")
	emit.PlantSegmentBackUnrestricted = false
	if err != nil {
		t.Errorf("the claim read as the whole buffer's: want a false assertion accepted, the fault seen, got %v", err)
	}
	restore()
	// the evaluator's: a statement's result is its written buffer, and a hypothesis read at an offset is instantiated there
	defer newPath()()
	for name, plant := range map[string]*bool{"the result unbound": &eval.PlantStmtResultUnbound, "the offset uninstantiated": &ir.PlantOffsetUninstantiated} {
		*plant = true
		_, err := bothTriples(t, claimed, at("4"), "windows")
		*plant = false
		if err == nil {
			t.Errorf("%s: the claim on what is handed back is still proven, so this test cannot see it", name)
		}
	}
}

// THE PROGRAM: a file read by chunks, the unfinished line carried to the front. Its
// buffer is refilled in place by ReadFile and moved by a definition with a `where`,
// so its length is known at each iteration by two steps of one theorem, a write in
// place is its argument's own storage (ADR 0070); each taken away refuses it.
func TestALineIsCarriedToTheFront(t *testing.T) {
	src, err := os.ReadFile("../../examples/native/tail-win.oro")
	if err != nil {
		t.Fatal(err)
	}
	const want = "three eleven-long nine-long 10-is-here seven-7 4"
	for _, target := range []string{"windows", "windows32"} {
		if got, err := bothTriples(t, "", string(src), target); err != nil || got != want {
			t.Errorf("%s: %q, %v; want %q", target, got, err, want)
		}
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	for name, plant := range map[string]*bool{
		"a write in place without its length":    &emit.PlantInPlaceNoLength,
		"a value under a mark without a length":  &emit.PlantMarkNoLength,
		"a table given back read as handed on":   &emit.PlantGivenBackConsumed,
		"no declaration at two table parameters": &emit.PlantNoSegmentPair,
	} {
		*plant = true
		_, err := bothTriples(t, "", string(src), "windows")
		*plant = false
		if err == nil {
			t.Errorf("%s: want the program refused, the fault seen", name)
		}
	}
}

// A STATEMENT OVER A BUFFER (ADR 0070): a host that returns nothing and writes a
// buffer is B ⊸ B ⊗ 1, and B ⊗ 1 ≅ B, so the statement's value is the buffer it was
// lent, wherever the header has it. A statement's value had been its first argument:
// with the buffer second, what came back was the source, and b[3] read two bytes past
// the end of a table of two (100000 where b is 100 101 2 3; the fault). A header that
// hands back `d'` from a statement is refused, since a statement returns no storage.
// Two moves in a row stand one inside the other (let-β for a linear use), and the
// first's length is the second's premise.
func TestAStatementOverABuffer(t *testing.T) {
	const decl = `module windows/mv {
    fn Put(s ∈ Array(0..255), d ∈ Array(0..255) linear) () where len(d) <= 2^31-1 && len(s) == len(d) ensure s' == s && s' ↦ _ {
        host stmt call RtlMoveMemory(d, s, len(d)) stdcall lib "kernel32"
    }
}
`
	second := `use win/print
use windows/mv
export fn main() {
    var b := array { k : k ∈ 0..3 }
    var c := array { 100 + k : k ∈ 0..1 }
    mv.Put(c, b[0:2])
    print.print_int(b[0] * 1000 + b[3])
}
`
	one := `use win/print
use windows/mv
export fn main() {
    var b := array { k : k ∈ 0..15 }
    mv.Put(b[10:13], b[0:3])
    print.print_int(b[0] * 10000 + b[2] * 100 + b[3])
}
`
	for _, target := range []string{"windows", "windows32"} {
		if got, err := bothTriples(t, decl, second, target); err != nil || got != "100003" {
			t.Errorf("%s: a buffer second: %q, %v; want 100003", target, got, err)
		}
		if got, err := bothTriples(t, decl, one, target); err != nil || got != "101203" {
			t.Errorf("%s: a buffer second, two segments of one: %q, %v; want 101203", target, got, err)
		}
	}
	emit.PlantStatementFirst = true
	got, err := bothTriples(t, decl, second, "windows")
	emit.PlantStatementFirst = false
	if err == nil && got == "100003" {
		t.Errorf("the value read as the first argument: want another answer or a refusal, the fault seen, got %s", got)
	}
	back := strings.Replace(decl, "linear) () where", "linear) (d' ∈ Array(0..255) linear) where", 1)
	if _, err := bothTriples(t, back, second, "windows"); err == nil || !strings.Contains(err.Error(), "is a host statement, which returns nothing, and its header hands back d'") {
		t.Errorf("a statement handing back a buffer: want it refused, got %v", err)
	}
	twice := over16("    winnt.RtlMoveMemory(b[0:3], b[10:13])\n    winnt.RtlMoveMemory(b[4:8], b[0:4])\n    print.print_int(b[0] * 1000 + b[4])")
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	emit.PlantNestedVersionUnread = true
	_, err = bothTriples(t, "", twice, "windows")
	emit.PlantNestedVersionUnread = false
	if err == nil || !strings.Contains(err.Error(), "requires") {
		t.Errorf("the first move's length unread: want the second refused, the fault seen, got %v", err)
	}
}

// A CALL THAT GIVES A TABLE BACK READS IT (ADR 0191 over 0069): WriteFile's triple is
// {s ↦ v} WriteFile {s ↦ v}, its claims `s' == s && s' ↦ _`, so a live buffer there
// is a read, as `b[i]` is, and the buffer is the program's after it: written to the
// console, stored into, and written again, on windows and on Go, whose io.Writer
// claims both. A call that leaves the table as it was and may keep it, the first
// claim alone, still takes the buffer: what it kept would see the store.
func TestACallThatGivesATableBackReadsIt(t *testing.T) {
	win := `use win/print
use windows/fileapi
use windows/processenv
export fn main() {
    var b := array { 65 + k : k ∈ 0..3 }
    h = processenv.GetStdHandle(2^32 - 11)
    ignore(fileapi.WriteFile(h, b[0:4]))
    b[0] := 10
    ignore(fileapi.WriteFile(h, b[0:1]))
    print.print_int(b[0])
}
`
	gosrc := `use io
use go/os as gos
use go/io/Writer
export fn main() {
    var b := array { 65 + k : k ∈ 0..3 }
    ignore(Writer.Write(gos.Stdout(), b))
    b[0] := 10
    ignore(Writer.Write(gos.Stdout(), b[0:1]))
    io.print_int(b[0])
}
`
	for _, target := range []string{"windows", "windows32"} {
		if got, err := bothTriples(t, "", win, target); err != nil || got != "ABCD 10" {
			t.Errorf("%s: %q, %v; want ABCD 10", target, got, err)
		}
	}
	if got, err := runOn(t, gosrc, "go"); err != nil || got != "ABCD 10" {
		t.Errorf("go: %q, %v; want ABCD 10", got, err)
	}
	for target, src := range map[string]string{"windows": win, "go": gosrc} {
		defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
		emit.PlantGivenBackConsumed = true
		_, err := runOnMayFail(t, src, target)
		emit.PlantGivenBackConsumed = false
		if err == nil || !strings.Contains(err.Error(), "after it has already been handed on") {
			t.Errorf("%s: the buffer handed on: want the store refused, the fault seen, got %v", target, err)
		}
	}
	const keeps = `module windows/mv {
    use windows/minwindef
    use windows/winnt
    fn Keep(h ∈ winnt.HANDLE, s ∈ Array(0..255)) (put ∈ minwindef.DWORD, r ∈ minwindef.BOOL) where len(s) <= 2^32-1 ensure s' == s {
        host expr call WriteFile(h, s, len(s), &put, NULL) stdcall lib "kernel32"
    }
}
`
	kept := strings.Replace(strings.ReplaceAll(win, "fileapi.WriteFile", "mv.Keep"), "use windows/fileapi", "use windows/mv", 1)
	if _, err := bothTriples(t, keeps, kept, "windows"); err == nil || !strings.Contains(err.Error(), "after it has already been handed on") {
		t.Errorf("a call that may keep the table: want the store after it refused, got %v", err)
	}
}
