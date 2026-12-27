package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A NUMBER THAT NAMES A THING IS AN ELEMENT OF A KIND (ADR 0305 item 4): a thread's slot, a DWORD whose none is −1 and of which 0 may be one, and an atom, a WORD whose none is 0. Each is held at C's width, compared
// and given to its host's functions, and is no number to a program: not added to, not made of one, and given back once.
func TestANumberNamesAThing(t *testing.T) {
	planted.Beside(t)
	const decl = `module mv {
    pub set Slot = host "i32"
    pub set Atom = host "i16"
    pub fn slot() (r ∈ Option(Slot)) ensure r ↦ _ { host expr call TlsAlloc stdcall lib "kernel32" niche -1 }
    pub fn slot_put(k ∈ Slot, v ∈ -2^63..2^63-1) (r ∈ -2^31..2^31-1) ensure k' ↦ _ { host expr call TlsSetValue stdcall lib "kernel32" }
    pub fn slot_at(k ∈ Slot) (r ∈ -2^63..2^63-1) ensure k' ↦ _ { host expr call TlsGetValue stdcall lib "kernel32" }
    pub fn slot_end(k ∈ Slot) (r ∈ -2^31..2^31-1) where k ↦ _ { host expr call TlsFree stdcall lib "kernel32" }
    pub fn atom(s ∈ String) (r ∈ Option(Atom)) where nulfree(s) ensure s' ↦ _ && r ↦ _ { host expr call AddAtomA stdcall lib "kernel32" niche NULL }
    pub fn atom_find(s ∈ String) (r ∈ Option(Atom)) where nulfree(s) ensure s' ↦ _ { host expr call FindAtomA stdcall lib "kernel32" niche NULL }
    pub fn atom_end(a ∈ Atom) (r ∈ 0..65535) where a ↦ _ { host expr call DeleteAtom stdcall lib "kernel32" }
    pub set Picture = record { id ∈ Slot, width ∈ -2^31..2^31-1 }
    repr Picture c(id, width)
    pub fn load(w ∈ -2^31..2^31-1) (p ∈ Picture) ensure p.id ↦ _ { host expr call LoadPicture(w) lib "kernel32" }
    pub fn unload(p ∈ Picture) () where p.id ↦ _ { host stmt call UnloadPicture(p) lib "kernel32" }
}
`
	const head = "use mv\nuse io\nuse int\n"
	const src = head + `export fn main() () {
    expect 'some(a) = mv.slot() else "no slot"
    expect 'some(b) = mv.slot() else "no second slot"
    ignore(mv.slot_put(a, 41))
    ignore(mv.slot_put(b, 42))
    io.print_line(int.decimal(mv.slot_at(a)) ++ " " ++ int.decimal(mv.slot_at(b)) ++ (if a == b { " one" } else { " two" }))
    ignore(mv.slot_end(b))
    ignore(mv.slot_end(a))
    expect 'some(x) = mv.atom("oroboros numbers name things") else "no atom"
    io.print_line(case mv.atom_find("oroboros numbers name things") { 'some(y) -> if x == y { "found" } else { "another" }; 'none -> "none" })
    ignore(mv.atom_end(x))
    io.print_line(case mv.atom_find("oroboros numbers name things") { 'some(y) -> if y == y { "there" } else { "?" }; 'none -> "gone" })
}
`
	if got, err := bothTriples(t, decl, src, "windows"); err != nil || got != "41 42 two found gone" {
		t.Errorf("%q, %v", got, err)
	}
	refused := func(body, why string) {
		t.Helper()
		if got, err := bothTriples(t, decl, head+"export fn main() () { "+body+" }\n", "windows"); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: want %q, got %q, %v", body, why, got, err)
		}
	}
	refused(`expect 'some(a) = mv.slot() else "no slot"; io.print_line("kept")`, "mv.slot_end")
	refused(`expect 'some(a) = mv.slot() else "no slot"; io.print_line(int.decimal(a)); ignore(mv.slot_end(a))`, "mv.Slot")
	refused(`expect 'some(a) = mv.slot() else "no slot"; b = a + 1; ignore(mv.slot_end(a)); io.print_line(int.decimal(b))`, "mv.Slot")
	refused(`ignore(mv.slot_at(3))`, "mv.Slot")
	refused(`p = mv.load(3); io.print_line(int.decimal(p.width))`, "mv.load")
	if !planted.Due(t) {
		return
	}
	emit.PlantNumberNoKind = true
	got, err := bothTriples(t, decl, src, "windows")
	emit.PlantNumberNoKind = false
	if err == nil && got == "41 42 two found gone" {
		t.Error("planted, a number that is no kind does what one that is does")
	}
}
