package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/llvm"
	"github.com/hamzamez/oroboros/planted"
)

// setsAHotkey enters an apartment, makes a shortcut in it and sets its key.
const setsAHotkey = `use result
use windows/com
use windows/shobjidl_core/IShellLinkW
use windows/shobjidl_core/ShellLink
export fn main() () {
    case com.enter() {
        result.'err(_) -> ()
        result.'ok(a) -> case ShellLink.new(a) { result.'err(_) -> (); result.'ok(k) -> ignore(IShellLinkW.SetHotkey(k, 7)) }
    }
}
`

// A FUNCTION IS CALLED THROUGH ITS ADDRESS, read at its place in the table: the text reads SetHotkey's, the fourteenth. The fault reads each word at its table's start.
func TestAFunctionIsCalledThroughItsAddress(t *testing.T) {
	const src = setsAHotkey
	at := func() bool {
		ll, err := surfaceGen(t, "windows", map[string]string{"p.oro": src})
		if err != nil {
			t.Fatal(err)
		}
		return strings.Contains(ll, "i64 13\n")
	}
	if !at() {
		t.Error("SetHotkey is not read at the fourteenth place of its table")
	}
	if !planted.Due(t) {
		return
	}
	llvm.PlantTableAtItsStart = true
	defer func() { llvm.PlantTableAtItsStart = false }()
	if at() {
		t.Error("each word read at its table's start, and the place is still there: this test sees nothing")
	}
}

// What a call through an address is refused for, at the load: a parameter there is none of, one that may be nothing, a constant no declaration types, and a library it would not be read from.
func TestACallThroughAnAddressSaysWhatItReads(t *testing.T) {
	t.Parallel()
	for _, c := range [][2]string{
		{`fn f(p ∈ Obj) (r ∈ 0..255) { host expr call q[0][1](p) }`, "reads the function's address from a parameter, and q is none"},
		{`fn f(p ∈ Option(Obj)) (r ∈ 0..255) { host expr call p[0][1](p) }`, "is no address that is always there"},
		{`fn f(p ∈ 0..2^32-1) (r ∈ 0..255) { host expr call p[0][1](p) }`, "is no address that is always there"},
		{`fn f(p ∈ Obj) (r ∈ 0..255) { host expr call p[0][1](p, 3) }`, "a constant among the arguments is typed by the declaration"},
		{`fn f(p ∈ Obj) (r ∈ 0..255) { host expr call p[0][1](p) lib "ole32" }`, "so it is of no library"},
		{`fn f(p ∈ Obj) (r ∈ 0..255) { host expr call p[0][1] }`, "writes its arguments"},
		{`fn f(p ∈ Obj, k ∈ 0..9) (r ∈ 0..255) { host expr call p[k](p) }`, "k a number that is written"},
	} {
		_, err := surfaceGen(t, "windows", map[string]string{"obj/windows.oro": "provides windows obj {\n    pub set Obj = host \"OBJ*\"\n    pub " + c[0] + "\n}\n",
			"p.oro": "use obj\nexport fn main() () { () }\n"})
		if err == nil || !strings.Contains(err.Error(), c[1]) {
			t.Errorf("%s: %v, want %q", c[0], err, c[1])
		}
	}
}

// A TOKEN IS NO ARGUMENT. CoUninitialize takes nothing, and the declaration that ends an apartment has the token of it: `call CoUninitialize()` gives C nothing. Every parameter passed, as where nothing is written of a call's
// arguments, a stdcall function of i686 leaves the stack four bytes off: the first program of COM's crashed there, and ran on x86_64.
func TestATokenIsNoArgument(t *testing.T) {
	none := func() bool {
		ll, err := surfaceGen(t, "windows32", map[string]string{"p.oro": setsAHotkey})
		if err != nil {
			t.Fatal(err)
		}
		return strings.Contains(ll, "void @CoUninitialize()") && !strings.Contains(ll, "@CoUninitialize(ptr")
	}
	if !none() {
		t.Error("CoUninitialize is given an argument, and takes none")
	}
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&emit.PlantNoArgumentsIsAll}, func() {
		if none() {
			t.Error("an empty list read as none written, and nothing is passed: this test sees nothing")
		}
	})
}

// AN OBJECT IS HELD UNTIL ITS HOLDER ENDS. A shortcut holds the apartment it was made in, so the apartment is left after the shortcut's Release on every path, though the program names it last where the shortcut is made. Ended
// at its own last use it is left first, which the check of what is given up refuses, unless that is deaf too: then the text has them the wrong way round.
func TestAnObjectIsHeldUntilItsHolderEnds(t *testing.T) {
	order := func() (string, error) {
		ll, err := surfaceGen(t, "windows", map[string]string{"p.oro": setsAHotkey})
		if err != nil {
			return "", err
		}
		at := strings.Index(ll, "i64 13\n")
		if at < 0 {
			t.Fatal("the call of SetHotkey is not in the text")
		}
		rest, _, _ := strings.Cut(ll[at:], "\n}\n") // main's, and no other function's
		release, left := strings.Index(rest, "i64 2\n"), strings.Index(rest, "@CoUninitialize(")
		if release >= 0 && release < left {
			return "after", nil
		}
		return "before", nil
	}
	if got, err := order(); err != nil || got != "after" {
		t.Errorf("the apartment is left %q the shortcut's end, %v; want after", got, err)
	}
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&ir.PlantHeldForgotten}, func() {
		if _, err := order(); err == nil || !strings.Contains(err.Error(), "before") {
			t.Errorf("the apartment ended at its own last use: %v, want a refusal", err)
		}
	})
	planting(t, []*bool{&ir.PlantHeldForgotten, &ir.PlantHeldEndedFirst}, func() {
		if got, err := order(); err != nil || got != "before" {
			t.Errorf("and nobody to see it: %q, %v; want before", got, err)
		}
	})
}

// WHAT A CALL LEAVES IN A CELL IS NEW WHERE IT SAYS SO, `ensure q ↦ _` of a result written `&q`: it is the program's to end, and not said, it is nobody's, and an ending of it is refused.
func TestWhatACallLeavesIsNewWhereItIsSaid(t *testing.T) {
	t.Parallel()
	const decl = `provides windows thing {
    pub set Thing = host "THING*"
    pub fn make() (q ∈ Option(Thing), r ∈ 0..2^32-1) CLAIM { host expr call Make(&q) stdcall lib "thing" }
    pub fn done(p ∈ Thing) () where p ↦ _ { host stmt call Done(p) stdcall lib "thing" }
}
`
	const src = "use thing\nexport fn main() () { (q, _) = thing.make(); case q { 'none -> (); 'some(k) -> END } }\n"
	for _, c := range [][3]string{
		{"ensure q ↦ _", "thing.done(k)", ""},
		{"", "thing.done(k)", "is its to give up"},
		{"ensure q ↦ _", "()", "is not given up on every path"},
		{"ensure q ↦ _", "{ thing.done(k); thing.done(k) }", "thing.done"},
	} {
		_, err := surfaceGen(t, "windows", map[string]string{"thing/windows.oro": strings.Replace(decl, "CLAIM", c[0], 1), "p.oro": strings.Replace(src, "END", c[1], 1)})
		if c[2] == "" && err != nil || c[2] != "" && (err == nil || !strings.Contains(err.Error(), c[2])) {
			t.Errorf("%q, then %s: %v, want %q", c[0], c[1], err, c[2])
		}
	}
}
