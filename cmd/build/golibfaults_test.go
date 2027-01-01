package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/planted"
)

// askedHost runs src beside a fragment, wants its output, and with the fault planted wants anything else.
func askedHost(t *testing.T, frag, src, want string, fault *bool) {
	t.Helper()
	if out, err := runWith(t, frag, src); err != nil || out != want {
		t.Errorf("want %q, got %q, %v", want, out, err)
	}
	if fault == nil || !planted.DueAt(t, 1) {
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
	askedHost(t, hxHead+"pub fn one() (Int) { host expr \"1\" }\n}\n",
		"use io\nexport fn main() { x = 'some(3); n = loop _ = 0 { else -> case x { 'some(_) -> 7; 'none -> 2 } }; io.print_int(n) }\n", "7", &core.PlantUnderscoreBinds)
}

// A FUNCTION'S OWN SETS ARE INSTANCED WITH ITS HOST'S: `on(T)(f ∈ fn() (T))` at Int was given a Go function of no result, which Go refused. PlantClaimUninstanced.
func TestAFunctionsSetsAreInstanced(t *testing.T) {
	askedHost(t, hxHead+"pub fn on(T ⊆ Any) { fn(f ∈ fn() (T) calls 0..1) (T) { host expr \"func(f func() ${T}) ${T} { return f() }(${f})\" } }\n}\n",
		"use hx\nuse io\nexport fn main() { io.print_int(hx.on(Int)(fn() { 3 })) }\n", "3", &emit.PlantClaimUninstanced)
}

// A VALUE OF A SET A CONSTRUCTOR MAKES enters the host's empty interface, as one of any type does: fmt.Println of a unique.Handle stopped at the verifier (W5).
// PlantConstructedUnboxed. And an Option of such a set is a result, where the loader dereferenced nothing.
func TestAConstructedSetEntersABox(t *testing.T) {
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
	// written after, it is refused by what is read of a taken thing too, since an end of a wider set ends each kind in it (drawdelete-2027-01-01)
	if err := genWith(t, frag, strings.Replace(src, "ignore(Buffer.WriteString(c, \"y\")); ", "", 1)); err != nil {
		t.Errorf("with the fault planted it is refused all the same: %v", err)
	}
}

// A HOST'S PARAMETER MAY BE NAMED AS A TYPE FORMER IS, `buffer ∈ X`: it was read as a table of X, where a header was a list.
func TestAHostsParameterNamedAsAFormer(t *testing.T) {
	const frag = hxHead + "pub set X = host \"*int\"\n    pub fn mk() (X) { host expr \"new(int)\" }\n    pub fn at(buffer ∈ X, array ∈ X, cell ∈ Int) (Int) { host expr \"*${buffer} + *${array} + ${cell}\" }\n}\n"
	askedHost(t, frag, "use hx\nuse io\nexport fn main() { io.print_int(hx.at(hx.mk(), hx.mk(), 7)) }\n", "7", nil)
}

// THE ZERO BESIDE AN ERROR IS OF THE FAMILY'S SET: a function answering `result.Result(T, error)` gave its host `*new(/*T?*/)`, which Go refused. PlantZeroOfNoSet.
func TestAFamilysZeroIsOfItsSet(t *testing.T) {
	const frag = hxHead + "use result\n    pub fn of(T ⊆ go.Value) { fn(f ∈ fn() (r ∈ result.Result(T, error))) (r ∈ result.Result(T, error)) { host expr \"func() (${T}, error) { return (${f})() }()\" } }\n}\n"
	askedHost(t, frag, "use hx\nuse go/time\nuse go/fmt\nuse result\nexport fn main() { case hx.of(time.Time)(fn() { time.Parse(\"15:04\", \"x\") }) { result.'ok(_) -> (); result.'err(_) -> ignore(fmt.Print(\"no\")) } }\n", "no", &emit.PlantZeroOfNoSet)
	// a table of a host's objects is no family's T: `func(string) ([]fs.DirEntry, error)`, which refused four programs for a night
	askedHost(t, "", "use go/go/build\nuse go/go/build/Context\nuse go/fmt\nuse go/errors\nuse result\nexport fn main() {\n    c = Context.setReadDir(build.defaultContext(), fn(p) { result.'err(errors.New(\"none\")) })\n    ignore(c)\n    fmt.Println(\"set\")\n}\n", "set", nil)
}

// A LOOP'S VARIABLE THAT BEGINS AT NIL is declared with its type: Go refuses `v := nil`. PlantNilUntyped.
func TestALoopsVariableBeginsAtNil(t *testing.T) {
	askedHost(t, "", "use go/os as gos\nuse go/fmt\nexport fn main() {\n    loop w = 'none, i = 0 {\n        i < 2 -> again('some(gos.Stdout()), i + 1)\n        else -> { case w { 'some(x) -> ignore(fmt.Fprint(x, \"hi\")); 'none -> () }; () }\n    }\n}\n", "hi", &golang.PlantNilUntyped)
}
