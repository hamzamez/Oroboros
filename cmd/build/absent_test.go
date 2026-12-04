package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oroboros/emit"
	"oroboros/eval"
	"oroboros/ir"
	"oroboros/ir/golang"
)

// runFrag builds and runs src for target beside a fragment of its own, hx.
func runFrag(t *testing.T, frag, src, target string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "hx"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "hx", target+".oro"), []byte(frag), 0o644); err != nil {
		t.Fatal(err)
	}
	art := map[string]string{"js": "p.mjs", "java": "classes"}[target]
	if art == "" {
		art = "p.exe"
	}
	p := filepath.Join(dir, "p.oro")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	art = filepath.Join(dir, art)
	if err := run("../../targets", p, target, art, "../../lib", false, false, ""); err != nil {
		return "", err
	}
	cmd := program(art)
	switch target {
	case "js":
		cmd = program("node", art)
	case "java":
		cmd = program("java", "-cp", art, "Main")
	}
	b, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s: running it: %v\n%s", target, err, b)
	}
	return strings.Join(strings.Fields(string(b)), " "), nil
}

// AN ABSENT POINT IS THE ZERO OF THE HOST'S TYPE (ADR 0190 item 2, emit/absent.go):
// Option(error) sent through a host's identity comes back as it went, r ∘ s =
// id, 'none by 'none and an error by itself, on Go, JavaScript and the JVM,
// with the argument a constant and with it chosen at run time. The host's own
// test at the point it was sent says so too. A type whose niche is another
// point has no section by the zero, and is refused; PlantAbsentUnchecked lets
// it through and the 'none comes back 'some. An untyped zero is Go's refusal.
func TestAnAbsentPointIsTheZero(t *testing.T) {
	frag := func(target, test, fail string) string {
		return "provides " + target + " hx {\n" +
			"    fn id(e ∈ Option(error)) (Option(error)) { host expr \"${e}\" }\n" +
			"    fn gone(e ∈ Option(error)) (Bool) { host expr \"(" + test + ")\" }\n" +
			"    fn fail() (error) { host expr " + fail + " }\n}\n"
	}
	const prog = `use io
use hx

fn send(o) { case hx.id(o) { 'some(e) -> { ignore(e); io.print_int(1) }; 'none -> io.print_int(0) } }

fn pick(k) { if k == 1 { 'some(hx.fail()) } else { 'none } }

export fn main() {
    send('none)
    send('some(hx.fail()))
    loop k = 0 { k < 3 -> { send(pick(k)); again(k + 1) }; else -> () }
    io.print_int(if hx.gone('none) { 1 } else { 0 })
    io.print_int(if hx.gone('some(hx.fail())) { 1 } else { 0 })
}
`
	const want = "0 1 0 1 0 1 0"
	goFrag := frag("go", "${e} == nil", `"errors.New(\"x\")" import "errors"`)
	for target, f := range map[string]string{
		"go":   goFrag,
		"js":   frag("js", "${e} === null", `"new Error(\"x\")"`),
		"java": frag("java", "${e} == null", `"new Exception(\"x\")"`),
	} {
		if out, err := runFrag(t, f, prog, target); err != nil || out != want {
			t.Errorf("%s: r ∘ s: %q, %v; want %s", target, out, err, want)
		}
	}
	golang.PlantZeroUntyped = true
	if _, err := runFrag(t, goFrag, prog, "go"); err == nil {
		t.Error("with the zero untyped Go should refuse a template that has no type for it, the fault seen")
	}
	golang.PlantZeroUntyped = false

	// a niche at a point that is not the zero, a code's −1, whose zero is 0
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	const odd = `module go/odd {
    set Code = host "int"
    repr Code niche host expr "%s == -1"
    fn id(c ∈ Option(Code)) (Option(Code)) { host expr "${c}" }
}
`
	if err := os.WriteFile(filepath.Join(dir, "go", "odd.oro"), []byte(odd), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	p, art := filepath.Join(out, "p.oro"), filepath.Join(out, "p.exe")
	const oddProg = "use io\nuse go/odd\n\nexport fn main() {\n    case odd.id('none) { 'some(c) -> { ignore(c); io.print_int(1) }; 'none -> io.print_int(0) }\n}\n"
	if err := os.WriteFile(p, []byte(oddProg), 0o644); err != nil {
		t.Fatal(err)
	}
	layers := dir + string(os.PathListSeparator) + "../../targets"
	if err := run(layers, p, "go", art, "../../lib", false, false, ""); err == nil || !strings.Contains(err.Error(), "is no test for that zero") {
		t.Errorf("a niche at −1: want the refusal of its section, got %v", err)
	}
	emit.PlantAbsentUnchecked = true
	if err := run(layers, p, "go", art, "../../lib", false, false, ""); err != nil {
		t.Errorf("with the point unchecked the declaration should load, the fault seen: %v", err)
	} else if b, err := program(art).Output(); err != nil || strings.TrimSpace(string(b)) != "1" {
		t.Errorf("with the point unchecked 'none should come back 'some, the fault seen: %q, %v", b, err)
	}
	emit.PlantAbsentUnchecked = false
}

// A CALLBACK'S OPTION IS ITS HOST'S POINT (ADR 0190 item 2): a λ over Options is
// given to a host as f̂ = s ∘ f ∘ r, in either direction, and a cell it writes
// is threaded by the claim's `ordered`. The host here applies its function to
// nil and to an error, and reports the result it was given. THE FAULTS: the
// function given uncomposed, refused by the host's claim; a claim's set unread,
// which gave the λ no set; its result undemanded, a 'none the integer 0.
func TestACallbacksOptionIsItsHostsPoint(t *testing.T) {
	const prog = `use io
use go/path/filepath as fp
use go/io/fs
use go/io/fs/DirEntry as de
use result

export fn main() {
    var seen := 0
    var bad := 0
    r = fp.WalkDir("testdata/no-such-dir", fn(p, d, err) {
        seen := if seen < 1000 { seen + 1 } else { seen }
        case err {
            'some(e) -> case d {
                'some(x) -> 'some(e)
                'none -> { bad := 1; ignore(e); 'none }
            }
            'none -> 'none
        }
    })
    io.print_int(seen)
    io.print_int(bad)
    case r { result.'ok(u) -> io.print_int(1); result.'err(e) -> { ignore(e); io.print_int(0) } }
    q = fp.WalkDir("testdata/no-such-dir", fn(p, d, err) { err })
    case q { result.'ok(u) -> io.print_int(1); result.'err(e) -> { ignore(e); io.print_int(0) } }
    s = fp.WalkDir("testdata/no-such-dir", fn(p, d, err) { 'some(fs.SkipAll()) })
    case s { result.'ok(u) -> io.print_int(1); result.'err(e) -> { ignore(e); io.print_int(0) } }
}
`
	if out, err := runOn(t, prog, "go"); err != nil || out != "1 1 1 0 1" {
		t.Errorf("a root that is not there: %q, %v; want 1 1 1 0 1", out, err)
	}
	refused := func(name, src, says string) {
		if _, err := buildAndRunNoExec(t, src, "go"); err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%s: want a refusal saying %q, got %v", name, says, err)
		}
	}
	const head = "use io\nuse go/path/filepath as fp\nuse go/io/fs\nuse result\n\nexport fn main() {\n    r = fp.WalkDir(\"x\", fn(p, d, err) { "
	const tail = " })\n    case r { result.'ok(u) -> io.print_int(1); result.'err(e) -> { ignore(e); io.print_int(0) } }\n}\n"
	refused("an error where an Option is wanted", head+"fs.SkipAll()"+tail, "'some(x) or 'none, written as such")
	refused("an Option of another set", head+"'some(3)"+tail, "error is required here")
	refused("an Option of another variant", head+"result.'ok(())"+tail, "two variants are two sets")
	refused("too few parameters", strings.Replace(head, "fn(p, d, err)", "fn(p, d)", 1)+"'none"+tail, "")
	// the evaluator's faults: a case's eliminator given what it cannot take apart, the arities said alone; the answer unread
	restoreEval := newPath()
	eval.PlantCaseShapeUnsaid = true
	if _, err := buildAndRunNoExec(t, head+"fs.SkipAll()"+tail, "go"); says(err, "written as such") {
		t.Error("with a case's shape unsaid the refusal should not name the variant, the fault seen")
	}
	eval.PlantCaseShapeUnsaid = false
	eval.PlantCallbackAnswerUnread = true
	if _, err := buildAndRunNoExec(t, head+"'some(3)"+tail, "go"); says(err, "error is required here") {
		t.Error("with the answer unread 'some(3) should pass the evaluator, the fault seen")
	}
	eval.PlantCallbackAnswerUnread = false
	restoreEval()

	emit.PlantCallbackUnencoded = true
	if _, err := buildAndRunNoExec(t, prog, "go"); err == nil {
		t.Error("with the function uncomposed the host's claim should refuse it, the fault seen")
	}
	emit.PlantCallbackUnencoded = false
	emit.PlantClaimSetUnread = true
	if _, err := buildAndRunNoExec(t, prog, "go"); err == nil {
		t.Error("with a claim's set unread the function should be given uncomposed, the fault seen")
	}
	emit.PlantClaimSetUnread = false
	restore := oldPath() // the old compiler's fault: its rule and this witness go at step 5(e1)
	ir.PlantClaimResultUndemanded = true
	if _, err := buildAndRunNoExec(t, prog, "go"); err == nil {
		t.Error("with the result undemanded the 'none should be 0 and Go refuse it, the fault seen")
	}
	ir.PlantClaimResultUndemanded = false
	restore()
	// a type named and nothing of its package called
	const named = `use io
use go/path/filepath as fp
use go/io/fs/DirEntry as de
use result

export fn main() {
    var n := 0
    r = fp.WalkDir("absent_test.go", fn(p, d, err) {
        case d { 'some(x) -> { n := if de.IsDir(x) { 1 } else { 2 }; err }; 'none -> err }
    })
    io.print_int(n)
    case r { result.'ok(u) -> io.print_int(1); result.'err(e) -> { ignore(e); io.print_int(0) } }
}
`
	if out, err := runOn(t, named, "go"); err != nil || out != "2 1" {
		t.Errorf("a walk of one file: %q, %v; want 2 1", out, err)
	}
	golang.PlantTypePackageUnimported = true
	if _, err := buildAndRunNoExec(t, named, "go"); err == nil || !strings.Contains(err.Error(), "go build") {
		t.Errorf("with a type's package unimported Go should refuse it, the fault seen: %v", err)
	}
	golang.PlantTypePackageUnimported = false
}

// A BUFFER LENT THROUGH A RETRACTION (emit/retract.go, lendRetracted): WalkDir's
// declaration is a definition over its raw call, and a λ that writes a buffer is
// given to its lending variant, f ↦ s ∘ f ∘ r with the buffer threaded beside.
// Four entries of a directory kept, the walk stopped, and the buffer read after.
func TestALentBufferThroughARetraction(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a/x", "b", "c", "d/y/z"} {
		p := filepath.Join(dir, n)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	src := strings.Replace(`use io
use go/path/filepath as fp
use go/io/fs
use go/io/fs/DirEntry as de
use result

export fn main() {
    var kept := array { 0 : _ ∈ 0..4 }
    var n := 0
    r = fp.WalkDir("ROOT", fn(p, d, err) {
        case d {
            'none -> err
            'some(x) -> if n < 5 { kept[n] := if de.IsDir(x) { 1 } else { 2 }; n := n + 1; err } else { 'some(fs.SkipAll()) }
        }
    })
    case r { result.'ok(u) -> io.print_int(1); result.'err(e) -> { ignore(e); io.print_int(0) } }
    loop i = 0 { i < 5 -> { io.print_int(kept[i]); again(i + 1) }; else -> io.print_int(n) }
}
`, "ROOT", filepath.ToSlash(dir), 1)
	if out, err := runOn(t, src, "go"); err != nil || out != "1 1 1 2 2 2 5" {
		t.Errorf("the first five entries: %q, %v; want 1 1 1 2 2 2 5", out, err)
	}
	emit.PlantNoRetractedLend = true
	if _, err := buildAndRunNoExec(t, src, "go"); !says(err, "R3: the buffer kept|the call cannot be lent one") { // the evaluator lends by the variant's presence
		t.Errorf("with no variant over the raw call the buffer should be refused, the fault seen: %v", err)
	}
	emit.PlantNoRetractedLend = false
}

// A TRAVERSAL AND A STACK FOLD ONE TREE (examples/os/tree.oro and du.oro): the
// host's walk threading the accumulator, and the program's own loop over a stack
// of directories, print the same totals, on a tree made here.
func TestATraversalAndAStackFoldOneTree(t *testing.T) {
	dir, root := t.TempDir(), t.TempDir()
	for i, n := range []string{"a", "b/c", "b/d/e", "b/d/f", "g/h", "skip/i"} {
		p := filepath.Join(root, n)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(strings.Repeat("x", 10*i+1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := func(src string, args ...string) string {
		art := filepath.Join(dir, strings.ReplaceAll(filepath.Base(src), ".oro", ".exe"))
		if err := run("../../targets", src, "go", art, "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		b, err := program(art, args...).Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(b))
	}
	const want = "156 bytes in 6 files and 5 directories"
	if a, b := out("../../examples/os/du.oro", root), out("../../examples/os/tree.oro", root); a != want || b != want {
		t.Errorf("du: %q\ntree: %q\nwant %q", a, b, want)
	}
	if got := out("../../examples/os/tree.oro", root, "skip"); got != "105 bytes in 5 files and 4 directories" {
		t.Errorf("with a directory left: %q", got)
	}
}
