package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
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

// again enters an apartment and asks a shortcut's file for its shortcut again, the object known by its file's interface.
const again = `use result
use windows/com
use windows/objidl/IPersistFile
use windows/shobjidl_core/IShellLinkW
use windows/shobjidl_core/ShellLink
use windows/windef
export fn main() () {
    case com.enter() {
        result.'err(_) -> ()
        result.'ok(a) -> case ShellLink.new(a) {
            result.'err(_) -> ()
            result.'ok(k) -> case IPersistFile.of(k) { result.'err(_) -> (); result.'ok(f) -> case IShellLinkW.of(f) { result.'err(_) -> (); result.'ok(l) -> ignore(IShellLinkW.SetHotkey(l, 7)) } }
        }
    }
}
`

// AN INTERFACE IS ITS BASE, `axiom IShellLinkW ⊆ IUnknown`: an object is given where any is asked for, and a handle that is none is refused. The faults have every two kinds apart, and the cell an IUnknown is left in,
// which has kinds below it, as no cell.
func TestAnInterfaceIsItsBase(t *testing.T) {
	if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": again}); err != nil {
		t.Errorf("a shortcut is an object, and was refused as one: %v", err)
	}
	const window = `use windows/objidl/IPersistFile
use windows/windef
use windows/winuser
export fn main() () { case winuser.GetForegroundWindow() { 'some(w) -> ignore(IPersistFile.of(w)); 'none -> () } }
`
	if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": window}); err == nil || !strings.Contains(err.Error(), "HWND, but") {
		t.Errorf("a window is no object of COM's: %v", err)
	}
	const enum = `use result
use windows/com
use windows/taskschd/ITaskFolder
use windows/taskschd/ITaskFolderCollection
use windows/taskschd/ITaskService
use windows/taskschd/TaskScheduler
export fn main() () {
    case com.enter() {
        result.'err(_) -> ()
        result.'ok(a) -> case TaskScheduler.new(a) {
            result.'err(_) -> ()
            result.'ok(s) -> {
                (f, _) = ITaskService.GetFolder(s, 'none)
                case f { 'none -> (); 'some(f) -> { (c, _) = ITaskFolder.GetFolders(f, 0); case c { 'none -> (); 'some(c) -> ignore(ITaskFolderCollection.get__NewEnum(c)) } } }
            }
        }
    }
}
`
	if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": enum}); err != nil {
		t.Errorf("an IUnknown left through an address: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&eval.PlantHandlesUnordered}, func() {
		if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": again}); err == nil {
			t.Error("planted, no kind below another: a shortcut passes as any object, and this test sees nothing")
		}
	})
	planting(t, []*bool{&emit.PlantOutIsItsKind}, func() {
		if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": enum}); err == nil {
			t.Error("planted, the cell of an IUnknown read as one: the call is as it was, and this test sees nothing")
		}
	})
}

// A VARIANT WITH AN ADDRESS IN IT IS NOT GIVEN: what a method takes is a number or nothing, by its tag, 8 being a text's address (oaidl.oro).
func TestAVariantIsGivenANumber(t *testing.T) {
	t.Parallel()
	ask := func(v string) error {
		_, err := surfaceGen(t, "windows", map[string]string{"p.oro": "use result\nuse windows/com\nuse windows/oaidl\nuse windows/taskschd/ITaskService\nuse windows/taskschd/TaskScheduler\nexport fn main() () {\n" +
			"case com.enter() { result.'err(_) -> (); result.'ok(a) -> case TaskScheduler.new(a) { result.'err(_) -> (); result.'ok(s) -> ignore(ITaskService.Connect(s, " + v + ", oaidl.empty, oaidl.empty, oaidl.empty)) } }\n}\n"})
		return err
	}
	if err := ask("oaidl.int(1)"); err != nil {
		t.Errorf("a number: %v", err)
	}
	if err := ask("record { vt : 8, wReserved1 : 0, wReserved2 : 0, wReserved3 : 0, lo : 1234567, hi : 0 }"); err == nil || !strings.Contains(err.Error(), "serverName") {
		t.Errorf("a number said to be a text's address: %v", err)
	}
}
