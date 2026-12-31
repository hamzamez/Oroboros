package build

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// growForms are loops over a text: the body of a function of n, c and w, and whether Go writes the text in place.
var growForms = []struct {
	body    string
	inPlace bool
}{
	{`loop i = 0, s = "" { i == n -> s; else -> again(i + 1, s ++ w) }`, true},
	{`loop i = 0, s = w { i == n -> s ++ "."; else -> again(i + 1, s ++ "a" ++ w ++ "é") }`, true},
	{`loop i = 0, s = "" { i == n -> s; else -> again(i + 1, if i mod 3 == c { s ++ w } else { s }) }`, true},
	{`loop i = 0, s = "" { i == n -> s; i == 5 -> s ++ "!"; i mod 3 == c -> again(i + 1, s); else -> again(i + 1, s ++ (if i mod 2 == 0 { "x" } else { w })) }`, true},
	{`loop i = 0, s = "" { i == n -> s; else -> again(i + 1, loop j = 0, t = s ++ "(" { j == c -> t ++ ")"; else -> again(j + 1, t ++ w) }) }`, true},
	{`loop i = 0, s = "" { i == n -> s; else -> again(i + 1, s ++ (loop j = 0, t = "" { j == c -> t; else -> again(j + 1, t ++ w) })) }`, true},
	{`{ (s, t) = loop i = 0, s = "", t = "<" { i == n -> (s, t); else -> again(i + 1, s ++ w, t ++ "b") }; t ++ s ++ t }`, true},
	{`loop i = 0, s = "" { i == n -> s; else -> again(i + 1, s ++ (w ++ "=" ++ (if i == c { w } else { "." }))) }`, true},
	{`loop i = 0, s = "" { i == n -> s; else -> { p = w ++ "="; again(i + 1, s ++ p ++ p) } }`, true},
	{`loop i = 0, s = w { i == n -> s ++ s; else -> again(i + 1, s ++ "k") }`, false},
	// and those that read a version once there is a later one, or hand it to another
	{`loop i = 0, s = "" { i == n -> s; else -> { t = s ++ "x"; again(i + 1, if i mod 3 == c { t } else { s }) } }`, false},
	{`loop i = 0, s = "" { i == n -> s; else -> { t = s ++ "x"; again(i + 1, s ++ t) } }`, false},
	{`loop i = 0, s = w { i == n -> s; else -> again(i + 1, s ++ s) }`, false},
	{`loop i = 0, s = "" { i == n -> s; else -> { t = s ++ "x"; u = s ++ "y"; again(i + 1, if i mod 3 == c { u } else { t }) } }`, false},
	{`{ (s, t) = loop i = 0, s = "a", t = "b" { i == n -> (s, t); else -> again(i + 1, t, s ++ w) }; s ++ "," ++ t }`, false},
	{`{ (s, t) = loop i = 0, s = "a", t = "b" { i == n -> (s, t); else -> again(i + 1, s ++ w, s) }; s ++ "," ++ t }`, false},
}

// growProgram calls each on numbers known only as it runs, or the compiler would run the loops itself.
func growProgram(bodies []string) string {
	var src strings.Builder
	src.WriteString("use io\nuse os\n")
	for i, b := range bodies {
		fmt.Fprintf(&src, "fn g%d(n ∈ 0..9, c ∈ 0..2, w ∈ String) (String) { %s }\n", i, b)
	}
	src.WriteString("export fn main() {\n    one = len(os.Args()) mod 2\n")
	for i := range bodies {
		for _, a := range []string{`0, one, "p"`, `one, 0, "αb"`, `4 * one, one, "-"`, `7 * one, 2 * one, "yz"`} {
			fmt.Fprintf(&src, "    io.print_line(g%d(%s))\n", i, a)
		}
	}
	src.WriteString("}\n")
	return src.String()
}

// A TEXT A LOOP ADDS TO IS WRITTEN IN PLACE (ir/growtext.go), on Go and on windows, and is the text it was.
func TestATextThatGrowsIsWrittenInPlace(t *testing.T) {
	planted.Beside(t)
	var bodies []string
	for _, f := range growForms {
		bodies = append(bodies, f.body)
	}
	fixed := growProgram(bodies)
	want := ownedRun(t, "windows", fixed, "")
	if got := ownedRun(t, "go", fixed, ""); got != want {
		t.Errorf("on Go:\n%.900s\nand on windows:\n%.900s", got, want)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantTextCopied = true
	if got := ownedRun(t, "go", fixed, ""); got != want {
		t.Errorf("in place:\n%.900s\nand copied:\n%.900s", want, got)
	}
	ir.PlantTextCopied = false
	for _, target := range []string{"go", "windows"} {
		ir.PlantTextOldTaken = true
		if got := ownedRun(t, target, fixed, ""); got == want {
			t.Errorf("%s, PlantTextOldTaken: a version is written over, and it prints the same", target)
		}
		ir.PlantTextOldTaken = false
		ir.PlantTextPartsSwapped = true
		if got := ownedRun(t, target, fixed, ""); got == want {
			t.Errorf("%s, PlantTextPartsSwapped: a text's parts are written the second first, and it prints the same", target)
		}
		ir.PlantTextPartsSwapped = false
	}
}

// growTerm is a text of a random loop: how it is written, and what it is at i, c, s, t, w and an inner loop's u.
type growTerm struct {
	src string
	is  func(e growEnv) string
}

type growEnv struct {
	i, c       int
	s, t, w, u string
}

// Random ones against what they mean, worked out here: neither target is the other's judge, both writing in place.
func TestRandomTextsThatGrow(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewSource(planted.Seed(t)))
	leaf := []growTerm{{"s", func(e growEnv) string { return e.s }}, {"t", func(e growEnv) string { return e.t }}, {"w", func(e growEnv) string { return e.w }}, {`"k"`, func(growEnv) string { return "k" }}}
	var text func(d int) growTerm
	text = func(d int) growTerm {
		if d == 0 || r.Intn(3) == 0 {
			return leaf[[]int{0, 0, 0, 1, 1, 2, 3}[r.Intn(7)]]
		}
		switch r.Intn(5) {
		case 0:
			k, a, b := r.Intn(3), text(d-1), text(d-1)
			return growTerm{fmt.Sprintf("(if (i + %d) mod 3 == c { %s } else { %s })", k, a.src, b.src), func(e growEnv) string {
				if (e.i+k)%3 == e.c {
					return a.is(e)
				}
				return b.is(e)
			}}
		case 1:
			from, end, more := text(d-1), []string{"", ` ++ ")"`}[r.Intn(2)], text(0)
			return growTerm{fmt.Sprintf("(loop j = 0, u = %s { j == c -> u%s; else -> again(j + 1, u ++ %s) })", from.src, end, more.src), func(e growEnv) string {
				u := from.is(e) + strings.Repeat(more.is(e), e.c)
				if end != "" {
					u += ")"
				}
				return u
			}}
		case 2:
			a, b, c := text(d-1), text(0), text(0)
			return growTerm{"(" + a.src + " ++ " + b.src + " ++ " + c.src + ")", func(e growEnv) string { return a.is(e) + b.is(e) + c.is(e) }}
		}
		a, b := leaf[r.Intn(2)], text(d-1)
		return growTerm{"(" + a.src + " ++ " + b.src + ")", func(e growEnv) string { return a.is(e) + b.is(e) }}
	}
	args := []struct {
		src  string
		n, c int
		w    string
	}{{`0, one, "p"`, 0, 1, "p"}, {`one, 0, "αb"`, 1, 0, "αb"}, {`4 * one, one, "-"`, 4, 1, "-"}, {`3 * one, 2 * one, "yz"`, 3, 2, "yz"}} // a text that doubles stays short
	var bodies, want []string
	for range 16 {
		s0, t0, s1, t1, early := text(1), text(1), text(2), text(2), r.Intn(2) == 0
		out := ""
		if early {
			out = "i == 2 -> (s, t); "
		}
		bodies = append(bodies, fmt.Sprintf(`{ (s, t) = loop i = 0, s = "", t = w { i == n -> (%s, %s); %selse -> again(i + 1, %s, %s) }; s ++ "|" ++ t }`, s0.src, t0.src, out, s1.src, t1.src))
		for _, a := range args {
			e := growEnv{c: a.c, t: a.w, w: a.w}
			for ; e.i != a.n && !(early && e.i == 2); e.i++ {
				e.s, e.t = s1.is(e), t1.is(e)
			}
			if e.i == a.n {
				e.s, e.t = s0.is(e), t0.is(e)
			}
			want = append(want, e.s+"|"+e.t)
		}
	}
	src := strings.ReplaceAll(strings.ReplaceAll(growProgram(bodies), "n ∈ 0..9", "n ∈ 0..4"), `7 * one`, `3 * one`)
	for _, target := range []string{"go", "windows"} {
		got := strings.Split(ownedRun(t, target, src, ""), "\n")
		for i, w := range want {
			if i >= len(got) || got[i] != w {
				t.Fatalf("%s\n%s, line %d: %q, and it is %q", bodies[i/4], target, i, got[min(i, len(got)-1)], w)
			}
		}
	}
}

// And which of them Go writes in place, as one variable declared once.
func TestWhichTextsAreWrittenInPlace(t *testing.T) {
	emitted := func(body, plants string) string {
		t.Helper()
		return emittedFor(t, "export fn g(n ∈ 0..9, c ∈ 0..2, w ∈ String) (String) { "+body+" }\n", "go", plants)
	}
	for _, f := range growForms {
		if out := emitted(f.body, ""); strings.Contains(out, "[]byte(nil)") != f.inPlace {
			t.Errorf("%s\nin place: want %v, and it is\n%s", f.body, f.inPlace, out)
		} else if strings.Contains(out, "var v") && strings.Contains(out, " []byte\n") {
			t.Errorf("%s\na version has a variable of its own:\n%s", f.body, out)
		}
	}
	// and windows the same ones, whose text's room is a function of its length
	for _, f := range growForms {
		out := emittedFor(t, "export fn g(n ∈ 0..9, c ∈ 0..2, w ∈ String) (String) { "+f.body+" }\n", "windows", "")
		if strings.Contains(out, "@term.lang.text_add(") != f.inPlace {
			t.Errorf("%s\non windows in place: want %v", f.body, f.inPlace)
		}
	}
	if !planted.Due(t) {
		return
	}
	if out := emitted(`loop i = 0, s = "" { i == n -> s; else -> again(i + 1, s ++ (w ++ "=" ++ w)) }`, ""); strings.Contains(out, " + v") || strings.Count(out, " = append(v") != 3 {
		t.Errorf("a text made only to be added is made:\n%s", out)
	}
	if out := emitted(growForms[0].body, "ir.PlantTextCopied"); strings.Contains(out, "[]byte(nil)") {
		t.Errorf("PlantTextCopied: written in place:\n%s", out)
	}
}

// THE ROOM OF A GROWING TEXT IS A FUNCTION OF ITS LENGTH (targets/llvm/lang.oro, text_add): its region holds the next power of two of its bytes. Texts that stop at, before and past each such size are what they
// should be, the heap is whole after them, and what they had is given back: 400 texts of 60,000 letters beside one of 4,000,000 take no more than the one.
func TestAGrowingTextHasRoom(t *testing.T) {
	lengths := []int{0, 1, 54, 55, 56, 118, 119, 120, 247, 248, 1015, 1016, 65527, 65528, 1048566, 1048567, 1048568, 2097143, 2097144, 2097145, 4000000}
	var want, ns []string
	h, at := 7, 0
	for n := 0; at < len(lengths); n++ {
		if n == lengths[at] {
			want, ns = append(want, fmt.Sprintf("%d %d", n, h)), append(ns, fmt.Sprint(n))
			at++
		}
		h = (h*31 + 'x') % 1000003
	}
	src := `use io
use os
use int
use windows/heapapi
use windows/psapi
use windows/processthreadsapi
fn row(n ∈ 0..4000000, w ∈ String) (String) { loop i = 0, s = "" { i == n -> s; else -> again(i + 1, s ++ w) } }
fn sum(b ∈ Array(0..255)) (0..1000002) { loop i = 0, h = 7 { i < len(b) -> again(i + 1, (h * 31 + b[i]) mod 1000003); else -> h } }
export fn main() {
    one = len(os.Args()) mod 2
    ns = array { ` + strings.Join(ns, ", ") + ` }
    loop i = 0 { i >= len(ns) -> (); else -> { b = utf8_encode(row(ns[i] * one, "x")); io.print_line(int.decimal(len(b)) ++ " " ++ int.decimal(sum(b))); again(i + 1) } }
    loop k = 0 { k == 400 -> (); else -> { if len(utf8_encode(row(20000 * one, "abc"))) != 60000 { io.print_line("no") } else { () }; again(k + 1) } }
    io.print_line(if heapapi.HeapValidate(heapapi.GetProcessHeap(), 0, 'none) != 0 { "whole" } else { "broken" })
    (c, r) = psapi.K32GetProcessMemoryInfo_ex(processthreadsapi.GetCurrentProcess())
    io.print_line(if r != 0 && c.PeakWorkingSetSize < 20000000 { "given back" } else { "kept" })
}
`
	want = append(want, "whole", "given back")
	printed := func(targets string) string {
		dir := t.TempDir()
		path, exe := filepath.Join(dir, "p.oro"), filepath.Join(dir, "p.exe")
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := run(targets, path, "windows", exe, "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(exe).Output()
		if err != nil {
			return "stopped: " + err.Error()
		}
		return strings.ReplaceAll(strings.TrimSpace(string(out)), "\r", "")
	}
	got := strings.Split(printed("../../targets"), "\n")
	for i, w := range want {
		if i >= len(got) || got[i] != w {
			t.Fatalf("line %d: want %q, got %q", i, w, got[min(i, len(got)-1)])
		}
	}
	if !planted.Due(t) {
		return
	}
	// a room taken for twice what it is, and a text moved whose old region is given back by nobody
	for _, f := range [][]string{{"(a - 1) | 63", "(a - 1) | 127", "(b - 1) | 63", "(b - 1) | 127"}, {"r = release(p, n, 1)\n        u", "u"}} {
		targets := filepath.Join(t.TempDir(), "targets")
		if err := os.CopyFS(targets, os.DirFS("../../targets")); err != nil {
			t.Fatal(err)
		}
		lang := filepath.Join(targets, "llvm", "lang.oro")
		b, err := os.ReadFile(lang)
		if err != nil {
			t.Fatal(err)
		}
		planted := strings.NewReplacer(f...).Replace(string(b))
		if planted == string(b) {
			t.Fatalf("no %q in the term: it is written otherwise", f[0])
		}
		if err := os.WriteFile(lang, []byte(planted), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := printed(targets); got == strings.Join(want, "\n") {
			t.Errorf("%q changed, and it prints the same", f[0])
		}
	}
}

// A TEXT A FUNCTION GREW AND ANSWERED IS ITS CALLER'S TO GIVE BACK, whether it is read there or printed. What a function makes was asked of its finished text, where one that grew in place begins in a region
// asked of the heap by the allocator's own calls and is no birth to be seen: 400 texts of 60,000 letters stayed until the program ended (closedwin-2026-12-27).
func TestAGrownTextAnsweredIsGivenBack(t *testing.T) {
	closing(t)
	const src = `use io
use time
use windows/heapapi
use windows/psapi
use windows/processthreadsapi
fn row(n ∈ 0..20000, w ∈ String) (String) { loop i = 0, s = "" { i == n -> s; else -> again(i + 1, s ++ w) } }
export fn main() {
    one = if time.unix() < 0 { 0 } else { 1 }
    loop k = 0 { k == 400 -> (); else -> { if len(utf8_encode(row(20000 * one, "abc"))) != 60000 { io.print_line("no") } else { () }; again(k + 1) } }
    loop k = 0 { k == 3 -> (); else -> { io.print_line(row(k * one, "ab") ++ "|"); again(k + 1) } }
    io.print_line(if heapapi.HeapValidate(heapapi.GetProcessHeap(), 0, 'none) != 0 { "whole" } else { "broken" })
    (c, r) = psapi.K32GetProcessMemoryInfo_ex(processthreadsapi.GetCurrentProcess())
    io.print_line(if r != 0 && c.PeakWorkingSetSize < 20000000 { "given back" } else { "kept" })
}
`
	const want = "| ab| abab| whole given back"
	answersOn(t, src, want, "windows")
	if !planted.Due(t) {
		return
	}
	ir.PlantMadeAskedLate = true
	defer func() { ir.PlantMadeAskedLate = false }()
	if got, _ := answeredOn(t, src, want, "windows"); !strings.Contains(got, "kept") {
		t.Errorf("PlantMadeAskedLate: the texts are given back all the same: %.200s", got)
	}
}

// A CHARACTER ADDED TO A GROWING TEXT IS WRITTEN AT ITS END, no text of it made: concat-char!(b, c) is b ++ string_of(c) at both ends of each length its UTF-8 may have, alone and beside texts,
// where the text it is added to has room and where it has none.
func TestACharacterIsWrittenAtTheEnd(t *testing.T) {
	scalars := []int{0x41, 0x7f, 0x80, 0x7ff, 0x800, 0xfff, 0x1000, 0xd7ff, 0xe000, 0xfffd, 0xffff, 0x10000, 0x1f600, 0x3ffff, 0x40000, 0x10ffff}
	var list, want []string
	for _, c := range scalars {
		list = append(list, fmt.Sprint(c))
	}
	hash := func(s string) string {
		h := 7
		for i := range len(s) {
			h = (h*31 + int(s[i])) % 1000003
		}
		return fmt.Sprintf("%d %d", len(s), h)
	}
	for n := range 40 {
		s := ""
		for i := range n {
			s += string(rune(scalars[i%len(scalars)]))
			if i%3 == 0 {
				s += "é" + string(rune(scalars[n%len(scalars)]))
			}
		}
		want = append(want, hash(s))
	}
	src := `use io
use os
use int
fn line(t ∈ Array(65..1114111), n ∈ 0..40, k ∈ 0..15) (String) where len(t) == 16 && (∀ i ∈ 0..len(t) - 1 : t[i] <= 55295 || t[i] >= 57344) {
    loop i = 0, s = "" invariant 0 <= i {
        i >= n -> s
        i % 3 == 0 -> again(i + 1, s ++ string_of(t[i % 16]) ++ ("é" ++ string_of(t[k])))
        else -> again(i + 1, s ++ string_of(t[i % 16]))
    }
}
fn sum(b ∈ Array(0..255)) (0..1000002) { loop i = 0, h = 7 { i < len(b) -> again(i + 1, (h * 31 + b[i]) mod 1000003); else -> h } }
export fn main() {
    one = len(os.Args()) mod 2
    loop n = 0 {
        n >= 40 -> ()
        else -> {
            b = utf8_encode(line(array { ` + strings.Join(list, ", ") + ` }, n * one, n % 16))
            io.print_line(int.decimal(len(b)) ++ " " ++ int.decimal(sum(b)))
            again(n + 1)
        }
    }
}
`
	for _, target := range []string{"go", "windows"} {
		if got := ownedRun(t, target, src, ""); strings.TrimSpace(strings.ReplaceAll(got, "\r", "")) != strings.Join(want, "\n") {
			t.Errorf("on %s:\n%.900s\nand it is to be\n%.900s", target, got, strings.Join(want, "\n"))
		}
	}
	one := "export fn g(n ∈ 0..9, c ∈ 65..90) (String) { loop i = 0, s = \"\" { i == n -> s; else -> again(i + 1, s ++ string_of(c)) } }\n"
	says := map[string]string{"go": "utf8.AppendRune(", "windows": "@term.lang.text_char("}
	for target, by := range says {
		if out := emittedFor(t, one, target, ""); !strings.Contains(out, by) {
			t.Errorf("on %s a character is made a text:\n%.1500s", target, out)
		}
	}
	// its text is not made beside it, and what is rarely run is a function of its own
	ofItsOwn := []string{"@term.lang.text_move(", "%v2) cold noinline #0 {"}
	out := emittedFor(t, one, "windows", "")
	if strings.Contains(out, "@term.lang.v_accepts(") {
		t.Errorf("on windows the character's text is made and read by nothing:\n%.1500s", out)
	}
	for _, a := range ofItsOwn {
		if !strings.Contains(out, a) {
			t.Errorf("on windows %q is not said", a)
		}
	}
	if !planted.Due(t) {
		return
	}
	if out := emittedFor(t, one, "windows", "ir.PlantWrittenTextMade"); !strings.Contains(out, "@term.lang.v_accepts(") {
		t.Error("PlantWrittenTextMade: the character's text is not made all the same")
	}
	for i, f := range []string{"ir.PlantTextMovedWithin", "ir.PlantGrowthBesideWrite"} {
		if out := emittedFor(t, one, "windows", f); strings.Contains(out, ofItsOwn[i]) {
			t.Errorf("%s: %q is said all the same", f, ofItsOwn[i])
		}
	}
	for target, by := range says {
		if out := emittedFor(t, one, target, "ir.PlantCharacterMadeAText"); strings.Contains(out, by) {
			t.Errorf("PlantCharacterMadeAText on %s: it is written at the end", target)
		}
	}
	if got := ranWith(t, "../../targets", src); got != strings.Join(want, " ") {
		t.Fatalf("with no fault it prints %.300s", got)
	}
	for _, f := range [][2]string{
		{"c < 128 -> 1; c < 2048 -> 2; c < 65536 -> 3; else -> 4", "c < 128 -> 1; c <= 2048 -> 2; c < 65536 -> 3; else -> 4"},
		{"text_put(e, 192 + llvm.sdiv(c, 64)); text_put(llvm.offset(q, 9 + n), 128 + llvm.srem(c, 64))", "text_put(e, 192 + llvm.sdiv(c, 64)); text_put(llvm.offset(q, 9 + n), 128 + llvm.srem(c, 32))"},
		{"text_put(e, 224 + llvm.sdiv(c, 4096))", "text_put(e, 224 + llvm.sdiv(c, 8192))"},
		{"text_put(e, 240 + llvm.sdiv(c, 262144))", "text_put(e, 240)"},
	} {
		if got := ranWith(t, changedTargets(t, "../llvm/lang", f[0], f[1]), src); got == strings.Join(want, " ") {
			t.Errorf("%q for %q: it prints the same", f[1], f[0])
		}
	}
}
