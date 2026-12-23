package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT A PURE CALL MAKES IS ITS CALLER'S (found joining the library's branches, stdmerge-2026-12-22): `ensure r ↦ _` on a pure call says of its answer what it says of any call's, that no other name has it, so a call it is not
// given to leaves its facts; an argument given back, `ensure x' ↦ _`, is no other's for that. One a call may keep is anyone's, and one a call may write has no fact after it.
// Planted: PlantPureNewAnyones and PlantGivenBackIsKept each refuse the program that is right.
func TestAPureCallsNewObjectIsItsCallers(t *testing.T) {
	planted.Beside(t)
	const reg = `provides go reg {
    pub set L = host "*list.List"
    pub fn mk(n ∈ 0..9) (r ∈ L) pure ensure r ↦ _ && size(r) == n { host expr "func(n int) *list.List { l := list.New(); for range n { l.PushBack(n) }; return l }(${n})" import "container/list" }
    pub fn size(l ∈ L) (0..2^31) pure { host expr "${l}.Len()" }
    pub fn look(n ∈ Int, l ∈ L) () ensure l' ↦ _ { host stmt "func(n int, l *list.List) {}(${n}, ${l})" import "container/list" }
    pub fn keep(n ∈ Int, l ∈ L) () { host stmt "func(n int, l *list.List) {}(${n}, ${l})" import "container/list" }
    pub fn two(l ∈ L) () where reg.size(l) == 2 ensure l' ↦ _ { host stmt "${l}.Init()" }
}
`
	compile := func(body string) error {
		t.Helper()
		_, err := genTree(t, map[string]string{"reg/go.oro": strings.ReplaceAll(reg, "size(r)", "reg.size(r)"), "p.oro": "use reg\nuse go/fmt\nexport fn f() () {\n    " + strings.ReplaceAll(body, "; ", "\n    ") + "\n}\n"})
		return err
	}
	const (
		printed = "a = reg.mk(2); ignore(fmt.Println(1)); reg.two(a)"
		lent    = "a = reg.mk(2); reg.look(1, a); ignore(fmt.Println(1)); reg.two(a)"
		kept    = "a = reg.mk(2); reg.keep(1, a); ignore(fmt.Println(1)); reg.two(a)"
	)
	if err := compile(printed); err != nil {
		t.Errorf("printed between: %v", err)
	}
	for name, body := range map[string]string{"a call may keep it": kept, "a call may write it, and gives it back": lent} {
		if err := compile(body); err == nil || !strings.Contains(err.Error(), "reg.two requires") {
			t.Errorf("%s, its fact asked after: %v", name, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	for name, c := range map[string]struct {
		plant *bool
		body  string
	}{"PlantPureNewAnyones": {&ir.PlantPureNewAnyones, printed}, "PlantGivenBackIsKept": {&ir.PlantGivenBackIsKept, printed}} {
		*c.plant = true
		if compile(c.body) == nil {
			t.Errorf("under %s the program is still accepted: the test is vacuous", name)
		}
		*c.plant = false
	}
}

// A CRASH ENDS NO WINDOW: 0 is initial (ADR 0090), so nothing follows a call into ∅, and a table of the host's read after an `abandon` in the text is read where the crash was not taken. A call that returns ends it.
// Planted: PlantCrashEndsAWindow refuses the program that is right.
func TestACrashEndsNoWindow(t *testing.T) {
	planted.Beside(t)
	const reg = `provides go reg {
    pub set L = host "*bytes.Buffer"
    pub fn made() (r ∈ L) { host expr "bytes.NewBufferString(\"ab\")" import "bytes" }
    pub fn held(l ∈ L) (Array(0..255)) pure { host expr "${l}.Bytes()" }
}
`
	compile := func(between string) error {
		t.Helper()
		_, err := genTree(t, map[string]string{"reg/go.oro": reg, "p.oro": "use reg\nuse go/fmt\nexport fn f() (Int) {\n    w = reg.held(reg.made())\n    n = if len(w) == 2 { w[0] } else { " + between + " }\n    if len(w) == 2 { w[1] + n } else { 0 }\n}\n"})
		return err
	}
	if err := compile(`abandon("short")`); err != nil {
		t.Errorf("a window read after a crash not taken: %v", err)
	}
	if err := compile("ignore(fmt.Println(1))\n    0"); err == nil || !strings.Contains(err.Error(), "is a window") {
		t.Errorf("a window read after a call that returns: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantCrashEndsAWindow = true
	defer func() { ir.PlantCrashEndsAWindow = false }()
	if compile(`abandon("short")`) == nil {
		t.Error("under PlantCrashEndsAWindow the program is still accepted: the test is vacuous")
	}
}

// AN ELEMENT IS ITS TABLE'S OWNER'S (found joining the library's branches): what is read of a table an object was asked for is a part of that object, `File.Decls(f)[i]` of f's, so while f is the function's own a call given nothing
// of it leaves the element's window; round a loop too, where the table is one of several. One given the object ends it, and so does any where the table came from elsewhere.
// Planted: PlantElementUnowned refuses the program that is right.
func TestAnElementIsItsTablesOwners(t *testing.T) {
	planted.Beside(t)
	const reg = `provides go reg {
    pub set T = host "*reg.T"
    pub fn made(n ∈ Int) (r ∈ T) ensure r ↦ _ { host expr "reg.Made(${n})" import "reg" }
    pub fn kids(t ∈ T) (Array(T)) pure { host expr "${t}.Kids" }
    pub fn words(t ∈ T) (Array(0..255)) pure { host expr "${t}.Words" }
    pub fn all() (Array(T)) { host expr "reg.All()" import "reg" }
    pub fn grow(t ∈ T) () { host stmt "${t}.Grow()" }
}
`
	compile := func(table, between string) error {
		t.Helper()
		_, err := genTree(t, map[string]string{"reg/go.oro": reg, "p.oro": "use reg\nuse go/fmt\nexport fn f(b ∈ Bool, xs ∈ Array(reg.T)) (Int) {\n    o = reg.made(1)\n    ks = " + table + "\n    if len(ks) > 0 {\n        w = reg.words(ks[0])\n        " + between +
			"\n        if len(w) > 0 { w[0] } else { 0 }\n    } else { 0 }\n}\n"})
		return err
	}
	const printed = "ignore(fmt.Println(1))"
	for name, table := range map[string]string{"one object's": "reg.kids(o)", "one of two": "if b { reg.kids(o) } else { reg.kids(reg.made(2)) }"} {
		if err := compile(table, printed); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	const either = "if b { reg.kids(o) } else { xs }" // the caller's table, whose elements the caller may have elsewhere
	for name, c := range map[string][2]string{
		"its owner written":           {"reg.kids(o)", "ignore(reg.grow(o))"},
		"anyone's table":              {"reg.all()", printed},
		"one object's or anyone's":    {either, printed},
		"one of two, the other grown": {"if b { reg.kids(o) } else { reg.kids(reg.made(2)) }", "ignore(reg.grow(o))"},
	} {
		if err := compile(c[0], c[1]); err == nil || !strings.Contains(err.Error(), "is a window") {
			t.Errorf("%s: %v", name, err)
		}
	}
	// AN ELEMENT OF ONE OBJECT'S TABLE OR OF ANYONE'S is a way to the first all the same: its component is nobody's, and what is read of the object ends at a call given it
	const grown = `use reg
use go/fmt
export fn f(b ∈ Bool) (Int) {
    o = reg.made(1)
    ks = if b { reg.kids(o) } else { reg.all() }
    w = reg.words(o)
    if len(ks) > 0 { reg.grow(ks[0]) } else { () }
    if len(w) > 0 { w[0] } else { 0 }
}
`
	joined := func() error {
		_, err := genTree(t, map[string]string{"reg/go.oro": reg, "p.oro": grown})
		return err
	}
	if err := joined(); err == nil || !strings.Contains(err.Error(), "is a window") {
		t.Errorf("an element of either table grown: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantEitherUnowned = true
	err := compile(either, printed)
	ir.PlantEitherUnowned = false
	if err != nil {
		t.Errorf("under PlantEitherUnowned one object's or anyone's is refused still: %v", err)
	}
	ir.PlantElementUnowned = true
	defer func() { ir.PlantElementUnowned = false }()
	if compile("reg.kids(o)", printed) == nil {
		t.Error("under PlantElementUnowned the program is still accepted: the test is vacuous")
	}
}

// A LAW IS OF WHAT NEVER CHANGES (a wrong answer, found writing the test above: stdmerge-2026-12-22). `ensure size(r) == n` of a maker of one argument has the shape of an inverse, g(f(x)) = x, as `bytes_of_string(s) == b` has, and was read
// as one: true at any time. Of a list made with 2 elements and written to, `size(a) == 2` was proven, and the program printed 3. It is a promise of the list as it was made, met until a call may write it. A string's law stands.
// Planted: PlantLawOfWhatChanges proves the false claim again.
func TestALawIsOfWhatNeverChanges(t *testing.T) {
	planted.Beside(t)
	const reg = `provides go reg {
    pub set L = host "*list.List"
    pub fn mk(n ∈ 0..9) (r ∈ L) pure ensure reg.size(r) == n { host expr "func(n int) *list.List { l := list.New(); for range n { l.PushBack(n) }; return l }(${n})" import "container/list" }
    pub fn size(l ∈ L) (0..2^31) pure { host expr "${l}.Len()" }
    pub fn push(l ∈ L) () { host stmt "${l}.PushBack(1)" }
    pub fn two(l ∈ L) () where reg.size(l) == 2 ensure l' ↦ _ { host stmt "${l}.Init()" }
}
`
	compile := func(body string) error {
		t.Helper()
		_, err := genTree(t, map[string]string{"reg/go.oro": reg, "p.oro": "use reg\nexport fn f() () {\n    a = reg.mk(2)\n    " + body + "\n}\n"})
		return err
	}
	if err := compile("reg.two(a)"); err != nil {
		t.Errorf("as it was made: %v", err)
	}
	const written = "reg.push(a)\n    reg.two(a)"
	if err := compile(written); err == nil || !strings.Contains(err.Error(), "reg.two requires") {
		t.Errorf("a list's length as it was made, after it was written: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantLawOfWhatChanges = true
	defer func() { emit.PlantLawOfWhatChanges = false }()
	if err := compile(written); err != nil {
		t.Errorf("under PlantLawOfWhatChanges the false claim is still refused, the test vacuous: %v", err)
	}
}
