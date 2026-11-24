package emit

import (
	"strings"
	"testing"

	"oroboros/core"
)

// THE LINK LINE IS DATA, and a program that calls no primitive naming a `lib`
// gets the target's own line: kernel32 and nothing else, no C runtime
// (docs/spec/llvm.md §2). The literal is copied rather than derived, because a
// test that computes its expectation from the code under test cannot fail.
func TestALinkLineWithNoLibsIsTheOldConstant(t *testing.T) {
	tg, err := LoadTarget("../targets/windows")
	if err != nil {
		t.Fatal(err)
	}
	const old = `"!LLD!" -nologo -subsystem:console -entry:main -manifest:embed -manifestinput:main.manifest "-libpath:!UM!" main.obj kernel32.lib -out:main.exe || exit /b 1`
	got, err := buildScript(tg.Triple, tg.Link, map[string]bool{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, old+"\n") {
		t.Fatalf("a program using no lib does not get the target's own link line:\n%s", got)
	}
	if strings.Contains(got, "{{LIBS}}") {
		t.Fatalf("the placeholder survived:\n%s", got)
	}
}

// A used library joins the line after the target's own, sorted, once — and a
// library the target already links is not repeated, in any spelling, because
// Windows library names are case-insensitive.
func TestUsedLibrariesJoinTheLineSortedAndOnce(t *testing.T) {
	link := []string{"kernel32", "msvcrt"}
	used := map[string]bool{"user32": true, "advapi32": true, "KERNEL32": true}
	got, _ := buildScript("", link, used, false)
	want := "main.obj kernel32.lib msvcrt.lib advapi32.lib user32.lib -out:main.exe"
	if !strings.Contains(got, want) {
		t.Fatalf("want %q in:\n%s", want, got)
	}
	// And it is a function of its input: map order must not reach the output.
	for i := 0; i < 20; i++ {
		if again, _ := buildScript("", link, used, false); again != got {
			t.Fatal("two calls with the same input built different scripts")
		}
	}
}

// THE TOOLCHAIN IS A FUNCTION OF THE TRIPLE (ADR 0167): each windows member's
// script names its ISA's import libraries and no compiler's environment, and a
// triple whose ISA has none is refused, not linked against another's.
func TestTheToolchainIsAFunctionOfTheTriple(t *testing.T) {
	for _, c := range []struct{ dir, arch string }{{"../targets/windows", "x64"}, {"../targets/windows32", "x86"}} {
		tg, err := LoadTarget(c.dir)
		if err != nil {
			t.Fatal(err)
		}
		got, err := buildScript(tg.Triple, tg.Link, map[string]bool{}, tg.Runtime != "")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, `\um\`+c.arch+`\kernel32.lib`) || !strings.Contains(got, "--target="+tg.Triple+" ") {
			t.Fatalf("%s: the script does not name %s's libraries and its triple:\n%s", c.dir, c.arch, got)
		}
		if strings.Contains(strings.ToLower(got), "vcvars") || strings.Contains(got, "Visual Studio") {
			t.Fatalf("%s: the script still enters MSVC's environment:\n%s", c.dir, got)
		}
	}
	if _, err := buildScript("riscv64-unknown-windows", []string{"kernel32"}, nil, false); err == nil ||
		!strings.Contains(err.Error(), "ADR 0167") {
		t.Fatalf("a triple with no known libraries was built: %v", err)
	}
}

// `(lib "…")` parses onto the primitive and `(link …)` onto the target, and a
// `lib` with no string is refused rather than silently dropped.
func TestLibAndLinkParse(t *testing.T) {
	parse := func(src string) (*Target, error) {
		terms, err := core.ReadTarget(src, "t", ".", ".")
		if err != nil {
			return nil, err
		}
		return parseTarget(terms[0], "t.oro")
	}
	tg, err := parse(`backend llvm
link "kernel32" "ucrt"
link "vcruntime"
fn f(a ∈ Int) (Int) { host expr "call F" import "F" lib "user32" }`)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(tg.Link, " "); got != "kernel32 ucrt vcruntime" {
		t.Fatalf("link = %q", got)
	}
	if p := tg.Prims["f"]; p.Lib != "user32" || p.Import != "F" {
		t.Fatalf("prim f: lib %q import %q", p.Lib, p.Import)
	}
	if _, err := parse(`fn f(a ∈ Int) (Int) { host expr "call F" lib user32 }`); err == nil {
		t.Fatal("(lib user32) with a bare name was accepted")
	}
	if _, err := parse(`link`); err == nil {
		t.Fatal("(link) naming nothing was accepted")
	}
}
