package build

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A STREAM OF THE PROGRAM'S IS READ BY WINDOWS (docs/com-research.md §7): XmlLite asks the program's own object for its bytes, on each triple, whose conventions of a method differ. A document of several times what the
// reader asks for at once is given in pieces.
func TestAnXMLReaderReadsTheProgramsStream(t *testing.T) {
	t.Parallel()
	long := "<all>" + strings.Repeat("<item n=\"1\">é</item>", 9000) + "</all>"
	for _, target := range []string{"windows", "windows32"} {
		exe := filepath.Join(t.TempDir(), "outline.exe")
		if err := run("../../targets", "../../examples/win/outline.oro", target, exe, "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		for _, c := range [][3]string{
			{"attributes, an empty element, text", "<shop name=\"corner\"><item price=\"3\" fresh=\"yes\">p&amp;r</item><none/></shop>",
				"shop name=\"corner\"\n  item price=\"3\" fresh=\"yes\"\n    \"p&r\"\n  none\n76 bytes\n"},
			{"not well formed", "<a><b></a>", "a\n  b\nline 1, place 9: -1072894405\n"},
			{"nothing", "", "line 1, place 1: -1072894406\n"},
			{"long", long, "all\n" + strings.Repeat("  item n=\"1\"\n    \"é\"\n", 9000) + "189011 bytes\n"},
		} {
			p := program(exe)
			p.Stdin = strings.NewReader(c[1])
			b, err := p.Output()
			if got := strings.ReplaceAll(string(b), "\r", ""); err != nil || got != c[2] {
				t.Errorf("%s, %s: %v, %q; want %q", target, c[0], err, got[:min(len(got), 300)], c[2][:min(len(c[2]), 300)])
			}
		}
	}
}

const ownStream = `use io
use int
use result
use windows/objidl/IPersistFile
use windows/objidlbase/ISequentialStream
use windows/winerror
fn code(r ∈ result.Result(IPersistFile.IPersistFile, Int)) (Int) { case r { result.'ok(_) -> 0; result.'err(e) -> e } }
export fn main() () {
    var next := 7
    var sum := 0
    case ISequentialStream.new(record {
        Read : fn(n) { next := (next + 1) mod 256; if next == 10 { result.'err(winerror.E_ACCESSDENIED) } else { at = next; result.'ok(array { at : _ ∈ 0..(if n < 3 { n } else { 3 })-1 }) } },
        Write : fn(d) { sum := loop i = 0, s = 0 { i >= len(d) -> s mod 65536; else -> again(i + 1, (s + d[i]) mod 65536) }; result.'ok(len(d) mod 2^32) }
    }) {
        'none -> ()
        'some(s) -> {
            var d := array { 1 : _ ∈ 0..9 }
            (n, r) = ISequentialStream.Read(s, d)
            io.print_line(decimal(n) ++ " " ++ decimal(r) ++ " " ++ decimal(d[2]) ++ " " ++ decimal(d[3]))
            (n, r) = ISequentialStream.Read(s, d[0:2])
            io.print_line(decimal(n) ++ " " ++ decimal(r) ++ " " ++ decimal(d[0]) ++ " " ++ decimal(d[2]))
            (n, r) = ISequentialStream.Read(s, d)
            io.print_line(decimal(n) ++ " " ++ decimal(r))
            (n, r) = ISequentialStream.Write(s, array { 100, 200, 250 })
            io.print_line(decimal(n) ++ " " ++ decimal(r))
            io.print_line(decimal(code(IPersistFile.of(s))) ++ " " ++ (case ISequentialStream.of(s) { result.'ok(_) -> "itself"; result.'err(_) -> "another" }))
        }
    }
    io.print_line(decimal(next) ++ " " ++ decimal(sum))
}
`

// AN OBJECT'S METHODS ARE ITS FUNCTIONS, each asked through its table: the bytes and how many, a failure said, a table given whole, an interface it has not, and itself; and the cells they write are main's.
func TestAnObjectWindowsCalls(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"windows", "windows32"} {
		const want = "3 0 8 1 2 0 9 8 0 -2147024891 3 0 -2147467262 itself 10 550"
		if out, err := runOn(t, ownStream, target); err != nil || out != want {
			t.Errorf("%s: %v, %q; want %q", target, err, out, want)
		}
	}
}

// A FUNCTION IS KEPT IN ONE ARM, or in a loop: the cell it writes is where the function finds it after either arm and at every round, and what is read of it after is what is there. The fault makes it so
// from where the function is given, and the arms' cells do not join. Two hundred thousand objects are made and each one's memory given back.
func TestAFunctionIsKeptInOneArm(t *testing.T) {
	planted.Beside(t)
	src := func(c string) string {
		return `use io
use time
use result
use windows/objidlbase/ISequentialStream
export fn main() () {
    var n := 7
    n := if time.unix() < 0 { 1 } else { 40 }
    if time.unix() ` + c + ` {
        s = ISequentialStream.new(record { Read : fn(_) { n := (n + 1) mod 256; result.'ok(array { 1 }) }, Write : fn(_) { result.'ok(0) } })
        case s { 'none -> (); 'some(k) -> { var d := array { 0 }; ignore(ISequentialStream.Read(k, d)) } }
    } else { n := (n + 2) mod 256 }
    io.print_line(decimal(n))
}
`
	}
	for c, want := range map[string]string{"> 0": "41", "< 0": "42"} {
		if out, err := runOn(t, src(c), "windows"); err != nil || out != want {
			t.Errorf("now %s: %v, %q; want %q", c, err, out, want)
		}
	}
	const rounds = `use io
use result
use windows/objidlbase/ISequentialStream
export fn main() () {
    var n := 0
    done = loop i = 0, k = 0 {
        i >= 200000 -> k
        else -> {
            s = ISequentialStream.new(record { Read : fn(_) { n := (n + 1) mod 256; result.'ok(array { 1 }) }, Write : fn(_) { result.'ok(0) } })
            got = case s { 'none -> 0; 'some(s) -> { var d := array { 0 }; (g, _) = ISequentialStream.Read(s, d); if g == 1 { 1 } else { 0 } } }
            again(i + 1, k + got)
        }
    }
    io.print_line(decimal(done) ++ " " ++ decimal(n))
}
`
	if out, err := runOn(t, rounds, "windows"); err != nil || out != "200000 64" {
		t.Errorf("made in a loop: %v, %q", err, out)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantStaticFromAnArm = true
	defer func() { eval.PlantStaticFromAnArm = false }()
	if _, err := buildOnly(t, src("> 0"), "windows"); err == nil {
		t.Error("planted, the arms' cells joined as they stand: accepted, and this test sees nothing")
	}
}
