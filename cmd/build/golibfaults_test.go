package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// askedHost runs src beside a fragment, wants its output, and with the fault planted wants anything else.
func askedHost(t *testing.T, frag, src, want string, fault *bool) {
	t.Helper()
	if out, err := runWith(t, frag, src); err != nil || out != want {
		t.Errorf("want %q, got %q, %v", want, out, err)
	}
	if fault == nil || !planted.Due(t) {
		return
	}
	*fault = true
	defer func() { *fault = false }()
	if err := genWith(t, frag, src); err == nil {
		t.Error("with the fault planted it is the same, so this test cannot see the rule")
	}
}

// genWith builds a program beside a fragment, and answers why it does not.
func genWith(t *testing.T, frag, src string) error {
	_, err := runWith(t, frag, src)
	return err
}

const hxHead = "provides go hx {\n    use go\n    "

// A PATTERN'S `_` IS ITS OWN: under a `loop _` it was taken for the loop's variable, `'some(#0.0)`, and refused as no pattern. PlantUnderscoreBinds.
func TestAPatternsUnderscoreIsItsOwn(t *testing.T) {
	planted.Beside(t)
	askedHost(t, hxHead+"pub fn one() (Int) { host expr \"1\" }\n}\n",
		"use io\nexport fn main() { x = 'some(3); n = loop _ = 0 { else -> case x { 'some(_) -> 7; 'none -> 2 } }; io.print_int(n) }\n", "7", &core.PlantUnderscoreBinds)
}

// A FUNCTION'S OWN SETS ARE INSTANCED WITH ITS HOST'S: `on(T)(f ∈ fn() (T))` at Int was given a Go function of no result, which Go refused. PlantClaimUninstanced.
func TestAFunctionsSetsAreInstanced(t *testing.T) {
	planted.Beside(t)
	askedHost(t, hxHead+"pub fn on(T ⊆ Any) { fn(f ∈ fn() (T) calls 0..1) (T) { host expr \"func(f func() ${T}) ${T} { return f() }(${f})\" } }\n}\n",
		"use hx\nuse io\nexport fn main() { io.print_int(hx.on(Int)(fn() { 3 })) }\n", "3", &emit.PlantClaimUninstanced)
}

// A VALUE OF A SET A CONSTRUCTOR MAKES enters the host's empty interface, as one of any type does: fmt.Println of a unique.Handle stopped at the verifier (W5).
// PlantConstructedUnboxed. And an Option of such a set is a result, where the loader dereferenced nothing.
func TestAConstructedSetEntersABox(t *testing.T) {
	planted.Beside(t)
	const frag = hxHead + "pub set X(T) = host \"[]${T}\"\n    pub fn mk(T ⊆ Any) { fn(v ∈ T) (Option(X(T))) { host expr \"[]${T}{${v}}, true\" comma_ok } }\n}\n"
	askedHost(t, frag, "use go\nuse go/fmt\nuse hx\nexport fn main() { case hx.mk(Int)(3) { 'some(x) -> fmt.Println(x); 'none -> () } }\n", "[3]", &emit.PlantConstructedUnboxed)
}

// WHAT IS ANY OBJECT AT ALL IS NOT TAKEN (ADR 0261): `keep(b ∈ go.Value) where b ↦ _` was accepted, and the object given to it written after. PlantBoxTaken.
func TestABoxIsNotTaken(t *testing.T) {
	planted.Beside(t)
	const frag = hxHead + "pub fn keep(b ∈ go.Value) () where b ↦ _ { host stmt \"_ = ${b}\" }\n}\n"
	const src = "use hx\nuse go/bytes\nuse go/bytes/Buffer\nuse io\nexport fn main() { c = bytes.NewBufferString(\"\"); hx.keep(c); ignore(Buffer.WriteString(c, \"y\")); io.print_int(1) }\n"
	if err := genWith(t, frag, src); err == nil || !strings.Contains(err.Error(), "any object at all") {
		t.Errorf("want the declaration refused, got %v", err)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantBoxTaken = true
	defer func() { emit.PlantBoxTaken = false }()
	if err := genWith(t, frag, src); err != nil {
		t.Errorf("with the fault planted it is refused all the same: %v", err)
	}
}
