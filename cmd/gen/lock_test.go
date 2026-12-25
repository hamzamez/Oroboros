package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT ONE CALL GIVES AND ANOTHER TAKES IS GIVEN UP ONCE, ON EVERY PATH, AND NOT READ AFTER (ADR 0261 item 6, W19, ir/taken.go): GlobalLock's `ensure p ↦ _` and GlobalUnlock's `where p ↦ _`. Until it was
// built no rule there was saw an address read after its unlock, since a value of a host's kind does not end.
func TestALockIsGivenUpOnce(t *testing.T) {
	planted.Beside(t)
	const (
		use  = "use windows/minwindef\nuse windows/winbase\n"
		head = "export fn f(h ∈ minwindef.HGLOBAL, k ∈ minwindef.HGLOBAL, n ∈ 0..9) (Int) {\n"
		U    = "ignore(winbase.GlobalUnlock(h, p))"
		R    = "winbase.LockedLength(p)"
		end  = "fn end(h ∈ minwindef.HGLOBAL, p ∈ winbase.Locked) (Int) { r = " + R + "; " + U + "; r }\n"
		once = "given up once"
		path = "is not given up on every path"
		pair = "is not known to be the same one"
	)
	locked := func(body string) string {
		return "case winbase.GlobalLock(h) { 'some(p) -> { " + body + " }; 'none -> 0 }"
	}
	in := func(body string) string { return use + head + body + "\n}\n" }
	cases := []struct{ what, src, why string }{
		{"read, then unlocked", in(locked("m = " + R + "; " + U + "; m")), ""},
		{"read after", in(locked(U + "; " + R)), "is read after"},
		{"unlocked twice", in(locked(U + "; " + U + "; 0")), "is given up again"},
		{"never", in(locked(R)), path},
		{"in one arm", in(locked("if n > 3 { " + U + " } else { () }; 0")), path},
		{"in both arms", in(locked("if n > 3 { " + U + " } else { " + U + " }; 0")), ""},
		{"in an arm, then again", in(locked("if n > 3 { " + U + " } else { () }; " + U + "; 0")), once},
		{"never looked at", in("ignore(winbase.GlobalLock(h)); 0"), path},
		{"of another block", in(locked("ignore(winbase.GlobalUnlock(k, p)); 0")), pair},
		{"read each round", in(locked("m = loop i = 0, a = 0 { i >= n -> a; else -> again(i + 1, (a + " + R + ") mod 100) }; " + U + "; m")), ""},
		{"unlocked each round", in(locked("loop i = 0 { i >= n -> 0; else -> { " + U + "; again(i + 1) } }")), once},
		{"locked and unlocked each round", in("loop i = 0 { i >= n -> 0; else -> { " + locked(U+"; 0") + "; again(i + 1) } }"), ""},
		{"locked each round and kept", in("loop i = 0 { i >= n -> 0; else -> { " + locked(R) + "; again(i + 1) } }"), path},
		{"a loop left early", in(locked("loop i = 0 { i >= n -> { " + U + "; i }; " + R + " == i -> { " + U + "; 100 }; else -> again(i + 1) }")), ""},
		{"a loop left early with it", in(locked("loop i = 0 { i >= n -> { " + U + "; i }; " + R + " == i -> 100; else -> again(i + 1) }")), path},
		{"by a definition", use + end + head + locked("end(h, p)") + "\n}\n", ""},
		{"read after a definition gave it up", use + end + head + locked("m = end(h, p); m mod 7 + "+R+" mod 7") + "\n}\n", "is read after"},
		{"its caller's", use + "export fn f(h ∈ minwindef.HGLOBAL, p ∈ winbase.Locked) (Int) { " + U + "; 0 }\n", "its caller's"},
		{"it leaves", use + "export fn f(h ∈ minwindef.HGLOBAL) (Option(winbase.Locked)) { winbase.GlobalLock(h) }\n", "leaves the function, which does not say so"},
		{"it leaves, and the function says so", use + "export fn f(h ∈ minwindef.HGLOBAL) (r ∈ Option(winbase.Locked)) ensure r ↦ _ { winbase.GlobalLock(h) }\n", ""},
		{"held in a name", in("o = winbase.GlobalLock(h); m = n * 2; case o { 'some(p) -> { " + U + "; m }; 'none -> m }"), ""},
		{"locked or not", in("o = if n > 3 { winbase.GlobalLock(h) } else { 'none }; case o { 'some(p) -> { " + U + "; 1 }; 'none -> 2 }"), ""},
		{"locked or not, and kept", in("o = if n > 3 { winbase.GlobalLock(h) } else { 'none }; case o { 'some(p) -> 1; 'none -> 2 }"), path},
		{"two blocks", in(locked("case winbase.GlobalLock(k) { 'some(q) -> { m = winbase.LockedLength(q); ignore(winbase.GlobalUnlock(k, q)); " + U + "; m }; 'none -> { " + U + "; 0 } }")), ""},
		{"two blocks, crossed", in(locked("case winbase.GlobalLock(k) { 'some(q) -> { ignore(winbase.GlobalUnlock(h, q)); ignore(winbase.GlobalUnlock(k, p)); 1 }; 'none -> { " + U + "; 0 } }")), pair},
		{"in a table's rule", in(locked("t = array { winbase.GlobalUnlock(h, p) : j ∈ 0..n }; len(t)")), "inside a function run more than once"},
	}
	at := map[string]string{}
	for _, c := range cases {
		at[c.what] = c.src
		_, err := genWin(t, c.src)
		switch {
		case c.why == "" && err != nil:
			t.Errorf("%s: refused: %v", c.what, err)
		case c.why != "" && (err == nil || !strings.Contains(err.Error(), c.why)):
			t.Errorf("%s: want a refusal saying %q, got %v", c.what, c.why, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		name string
		p    *bool
		what string
		ok   bool // whether the program is right, and the fault refuses it
	}{
		{"PlantTakenIsRead", &ir.PlantTakenIsRead, "read after", false},
		{"PlantTakenIsKept", &ir.PlantTakenIsKept, "in one arm", false},
		{"PlantTakenIsAnyones", &ir.PlantTakenIsAnyones, "its caller's", false},
		{"PlantTakenOfAnother", &ir.PlantTakenOfAnother, "of another block", false},
		{"PlantNicheKeeps", &ir.PlantNicheKeeps, "it leaves, and the function says so", true},
	} {
		*c.p = true
		_, err := genWin(t, at[c.what])
		*c.p = false
		if (err != nil) != c.ok {
			t.Errorf("with %s, %s: %v, so the test cannot fail", c.name, c.what, err)
		}
	}
}

// WHAT A CALL TAKES is any host's to say, and what a target may say of it is checked where the target is loaded (emit/taken.go).
func TestWhatACallTakes(t *testing.T) {
	planted.Beside(t)
	probe := func(decl string) func(body string) error {
		targets := filepath.Join(t.TempDir(), "targets")
		if err := os.CopyFS(targets, os.DirFS("../../targets")); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(targets, "go", "probe.oro"), []byte(decl), 0o644); err != nil {
			t.Fatal(err)
		}
		return func(body string) error {
			dir := t.TempDir()
			path := filepath.Join(dir, "p.oro")
			if err := os.WriteFile(path, []byte("use go/probe as P\nuse go/bytes\nexport fn f(n ∈ 0..9) (Int) { "+body+" }\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			return run(targets, path, "go", filepath.Join(dir, "p.go"), "", "../../lib", false, "")
		}
	}
	const kinds = "module go/probe {\n    pub set T = host \"*bytes.Buffer\"\n    pub set U = host \"io.Reader\"\n"
	ask := probe(kinds + `    pub fn open() (r ∈ T) ensure r ↦ _ { host expr "new(bytes.Buffer)" import "bytes" }
    pub fn close(t ∈ T) (Int) where t ↦ _ { host expr "${t}.Len()" import "bytes" }
    pub fn size(t ∈ T) (Int) ensure t' ↦ _ { host expr "${t}.Cap()" import "bytes" }
    pub fn part(t ∈ T) (U) pure { host expr "io.Reader(${t})" import "io" }
    pub fn read(u ∈ U) (Int) ensure u' ↦ _ { host expr "func() int { _, _ = ${u}.Read(nil); return 1 }()" import "io" }
    pub fn keep(t ∈ T) (Int) { host expr "${t}.Available()" import "bytes" }
    pub fn put(q ∈ T, u ∈ U) () ensure q' ↦ _ { host stmt "func(*bytes.Buffer, io.Reader) {}(${q}, ${u})" import "io" }
    pub fn later(q ∈ T, f ∈ fn(x ∈ 0..9) () ordered) () ensure q' ↦ _ { host stmt "func(*bytes.Buffer, func(uint8)) {}(${q}, ${f})" import "bytes" }
    pub fn note(k ∈ Int) () { host stmt "println(${k})" }
}
`)
	cases := []struct{ what, body, why string }{
		{"opened, read and closed", "t = P.open(); a = P.size(t); ignore(P.close(t)); a", ""},
		{"a part of it, read before", "t = P.open(); u = P.part(t); a = P.read(u); ignore(P.close(t)); a", ""},
		{"a part of it, read after", "t = P.open(); u = P.part(t); ignore(P.close(t)); P.read(u)", "is read after"},
		{"kept by a call", "t = P.open(); ignore(P.keep(t)); P.close(t)", "may keep a part of it"},
		{"a part of it kept by a call", "t = P.open(); P.put(bytes.NewBufferString(\"\"), P.part(t)); P.close(t)", "may keep a part of it"},
		{"read by a function the host keeps", "t = P.open(); P.later(bytes.NewBufferString(\"\"), fn(x) { P.note(P.size(t)) }); P.close(t)", "is read by a function that `go/probe`.later keeps"},
		{"read before, and the function has what was read", "t = P.open(); a = P.size(t); P.later(bytes.NewBufferString(\"\"), fn(x) { P.note(a) }); P.close(t)", ""},
		{"out of a table", "ts = alloc(array { P.open() : i ∈ 0..n }); P.close(ts[0])", "read out of a table"},
	}
	at := map[string]string{}
	for _, c := range cases {
		at[c.what] = c.body
		err := ask(c.body)
		if (c.why == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s: want %q, got %v", c.what, c.why, err)
		}
	}
	for _, c := range []struct{ decl, why string }{
		{"pub fn close(t ∈ T) (Int) where q ↦ _ { host expr \"${t}.Len()\" import \"bytes\" }", "q is no parameter"},
		{"pub fn close(t ∈ Array(0..255)) (Int) where t ↦ _ { host expr \"cap(${t})\" }", "is no host object"},
		{"pub fn close(t ∈ T) (Int) pure where t ↦ _ { host expr \"${t}.Len()\" import \"bytes\" }", "taking is an effect"},
		{"pub fn close(t ∈ T) (Int) where t ↦ _ ensure t' ↦ _ { host expr \"${t}.Len()\" import \"bytes\" }", "gives it back"},
	} {
		if err := probe(kinds + "    " + c.decl + "\n}\n")("P.close(n)"); err == nil || // a declaration a program names is read, and no other (ADR 0275)
			!strings.Contains(err.Error(), c.why) {
			t.Errorf("%s: want %q, got %v", c.decl, c.why, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		name string
		p    *bool
		what string
	}{{"PlantTakenPart", &ir.PlantTakenPart, "a part of it, read after"}, {"PlantTakenWhenKept", &ir.PlantTakenWhenKept, "kept by a call"}, {"PlantTakenPartKept", &ir.PlantTakenPartKept, "a part of it kept by a call"},
		{"PlantTakenPartKept", &ir.PlantTakenPartKept, "read by a function the host keeps"}} {
		*c.p = true
		err := ask(at[c.what])
		*c.p = false
		if err != nil {
			t.Errorf("with %s, %s: still refused, %v", c.name, c.what, err)
		}
	}
}

// A DEVICE CONTEXT IS GIVEN BACK (ADR 0261, winpairs-2026-12-22): GetDC's `ensure r ↦ _`, ReleaseDC's `where d ↦ _`. A declaration with an `Option` parameter is a definition over its raw call, and who takes a kind
// was sought among the others, so a context never released was accepted; and the two 'none of GetDC('none) and ReleaseDC('none, d), the screen both, were two objects.
func TestADeviceContextIsGivenBack(t *testing.T) {
	planted.Beside(t)
	const dots = "wingdi.GetDeviceCaps('some(d), 88)"
	in := func(w, body string) string {
		return "use windows/winuser\nuse windows/wingdi\nuse windows/windef\nexport fn f(w ∈ windef.HWND) (Int) {\n    case winuser.GetDC(" + w + ") { 'some(d) -> { " + body + " }; 'none -> 0 }\n}\n"
	}
	cases := []struct{ what, src, why string }{
		{"the screen's", in("'none", "n = "+dots+"; ignore(winuser.ReleaseDC('none, d)); n"), ""},
		{"a window's", in("'some(w)", "n = "+dots+"; ignore(winuser.ReleaseDC('some(w), d)); n"), ""},
		{"read after", in("'none", "ignore(winuser.ReleaseDC('none, d)); "+dots), "is read after"},
		{"never", in("'none", dots), "is not given up on every path"},
		{"on one path", in("'none", "n = "+dots+"; if n > 96 { ignore(winuser.ReleaseDC('none, d)); n } else { n }"), "is not given up on every path"},
		{"as a window's", in("'none", "ignore(winuser.ReleaseDC('some(w), d)); 0"), "is not known to be the same one"},
	}
	ask := func(i int) string {
		if _, err := genWin(t, cases[i].src); err != nil {
			return err.Error()
		}
		return ""
	}
	for i, c := range cases {
		if got := ask(i); (c.why == "") != (got == "") || !strings.Contains(got, c.why) {
			t.Errorf("%s: want %q, got %s", c.what, c.why, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantPartWithoutTakers = true // the program that forgets ReleaseDC does not mention it, so a part of the target had none
	if got := ask(3); got != "" {
		t.Errorf("with a part that has no taker, a context never released is refused, so the test cannot fail: %s", got)
	}
	emit.PlantPartWithoutTakers = false
	emit.PlantRawTakesNothing = true
	got := ask(3)
	emit.PlantRawTakesNothing = false
	if got != "" {
		t.Errorf("with a raw call taking nothing, a context never released is refused, so the test cannot fail: %s", got)
	}
	ir.PlantNullsApart = true
	got = ask(0)
	ir.PlantNullsApart = false
	if !strings.Contains(got, "is not known to be the same one") {
		t.Errorf("with each NULL its own object, the screen's own context is to be refused: %s", got)
	}
}
