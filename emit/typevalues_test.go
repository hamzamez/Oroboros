package emit_test

import (
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/planted"
)

// TYPES AS STATIC VALUES, step 1 (spec/typevalues.md, ADR 0063): a type is a
// set, a set is a value of the static level, a declaration over sets is
// instantiated by applying it to one, and no set survives staging. Each rule
// has a witness that fails when the rule is broken, planted in the target the
// rule reads.

// asType is the instance at work: errors.AsType applied to the set NumError.
const asType = `use go/strconv as sc
use go/errors
export fn f(e ∈ error) (Bool) {
    case errors.AsType(sc.NumError)(e) { 'some(n) -> true; 'none -> false }
}
`

// normalizeOn compiles src on tg by the compiler that ships (compileUnitsOn), every export's code and its IR_P, or the
// compiler's refusal.
func normalizeOn(t *testing.T, tg *emit.Target, src string) (code string, fs []*ir.Func, err error) {
	t.Helper()
	units, err := compileUnitsOn(t, tg, src)
	for _, u := range units {
		code += u.Code + "\n"
		if u.Func != nil {
			fs = append(fs, u.Func)
		}
	}
	return code, fs, err
}

// AN INSTANCE IS MADE BY APPLICATION (§5): Go's own generic call, its type
// argument spelled by the host, the comma-ok flag read as the option (§7) and
// never E's nil, and the type argument's package imported though the program
// calls nothing in it.
func TestAnInstanceIsMadeByApplication(t *testing.T) {
	tg := goNative(t)
	code, _, err := normalizeOn(t, tg, asType)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`, (\w+) := errors\.AsType\[\*strconv\.NumError\]\(\w+\)`).MatchString(code) {
		t.Errorf("the instance is not Go's errors.AsType[*strconv.NumError] with its flag bound:\n%s", code)
	}
	if strings.Contains(code, "== nil") {
		t.Errorf("the option was read off E's nil, not off the comma-ok flag (spec/typevalues.md §7):\n%s", code)
	}
	if !lastOn.Printed().Imports["strconv"] || !lastOn.Printed().Imports["errors"] {
		t.Errorf("the instance's packages are not imported: %v", lastOn.Printed().Imports)
	}
}

// THE BOUND IS MEMBERSHIP (§5): NumError ⊆ error by the declared edge, string
// in no subset of error. Both directions are planted in the relation the bound
// reads: without the edge the instance is refused, and with a false edge the
// refused one is made.
func TestTheBoundIsMembership(t *testing.T) {
	refusedAt := func(tg *emit.Target, set string) error {
		_, _, err := normalizeOn(t, tg, plantOnce(t, asType, "sc.NumError", set))
		return err // the compiler that ships, on the target as the test has it
	}
	if err := refusedAt(goNative(t), "sc.NumError"); err != nil {
		t.Fatalf("NumError is below error, and AsType at it is refused: %v", err)
	}
	err := refusedAt(goNative(t), "string")
	if err == nil || !strings.Contains(err.Error(), "is not a subset of error") {
		t.Fatalf("AsType at string, which is no subset of error, was not refused for its bound: %v", err)
	}
	// PLANTED: the edge removed. The bound must read it.
	tg := goNative(t)
	delete(tg.Implements, "go/strconv.NumError")
	if refusedAt(tg, "sc.NumError") == nil {
		t.Error("with no (implements go/strconv.NumError error), AsType at NumError was still made")
	}
	// PLANTED: a false edge, string ⊆ error. The refusal must be the bound's.
	tg = goNative(t)
	tg.Implements["string"] = append(tg.Implements["string"], "error")
	if err := refusedAt(tg, "string"); err != nil {
		t.Errorf("with string declared below error, AsType at string is still refused: %v", err)
	}
}

// NO SET SURVIVES STAGING (Law S, §1 and §3), and no declaration over sets
// stays unapplied; the same program without either passes.
func TestNoSetSurvivesStaging(t *testing.T) {
	for src, want := range map[string]string{
		`use go/strconv as sc
use go/fmt
export fn f() { fmt.Println(sc.NumError) }`: "is a set, a static value",
		`use go/errors
use go/fmt
export fn f() { fmt.Println(errors.AsType) }`: "a function is a function, but go.Value is required here",
		`use go/fmt
export fn f() { fmt.Println(error) }`: "is a set, a static value",
	} {
		if _, _, err := normalizeOn(t, goNative(t), src); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s\n  was not refused for %q: %v", src, want, err)
		}
	}
	if _, _, err := normalizeOn(t, goNative(t), `use go/fmt
export fn f() { fmt.Println("error") }`); err != nil {
		t.Errorf("a program holding no set is refused: %v", err)
	}
	// A CLAIM'S SET IS NOT A VALUE: a header names its sets in positions erasure
	// drops (abstract.md §5), so Law S does not refuse them. (examples/os/du.oro
	// found the refusal on `the`, which J does not have, ADR 0062.)
	if _, _, err := normalizeOn(t, goNative(t), `export fn f(n ∈ 0..5) (0..9) { n + 1 }`); err != nil {
		t.Errorf("a set in a claim position was refused as a value: %v", err)
	}
}

// A SET OF THE LANGUAGE'S IS SAID BESIDE A DEFINITION OF ITS NAME WRITTEN SMALL: `fn string` leaves String as it is, and `Array(Int) inout`, `Int inout` and a pair stand beside `fn buffer`, `fn int`, `fn cell` and `fn prod`. A program's own `set string` is its own.
func TestASetOfTheLanguagesIsNoDefinitions(t *testing.T) {
	const src = `fn string(n ∈ Int) (String) { decimal(n) }
fn int(s ∈ String) (Int) { len(utf8_encode(s)) }
fn buffer(b ∈ Array(Int) inout) () { b[0] := 1 }
fn cell(p ∈ Int inout) () { p := p + 1 }
fn prod(n ∈ 0..9) (Int × Int) { (n, n + 1) }
export fn f(n ∈ 0..9) (String) { var b := array { 0 }; buffer(b); var k := 1; cell(k); (x, y) = prod(n); string(int(string(n)) + b[0] + k + x + y) }`
	if _, _, err := normalizeOn(t, goNative(t), src); err != nil {
		t.Errorf("a definition named by a set's word, small: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantLangSetTaken = true
	defer func() { core.PlantLangSetTaken = false }()
	if _, _, err := normalizeOn(t, goNative(t), src); err == nil {
		t.Error("planted, the small word takes the set's: accepted, and this test sees nothing")
	}
}

// A HEADER'S SET IS NAMED BY `set` (§1): a type in a sig that names one of
// the program's values is refused at the sig, and told how a set is named. Accepted, it was an opaque type: refused at the
// first `+`, or printed as an unknown host type in a table (du-2026-10-14).
func TestAProgramsOwnSetIsRefusedAtItsSig(t *testing.T) {
	const want = "a name for a set is defined `set "
	for _, src := range []string{
		`Byte = int(0, 255)
export fn f(x ∈ Byte) (0..256) { x + 1 }`,
		`Byte = int(0, 255)
export fn f(x ∈ 0..9) (Byte) { x + 1 }`,
		`Byte = int(0, 255)
export fn f(x ∈ Array(Byte)) (Int) { len(x) }`,
		`most = 2^62-1
Count = int(0, most)
export fn f(x ∈ Count) (Int) { x }`,
		`module sets {
    export Byte = int(0, 255)
}

module main {
    use sets as s
    export fn f(x ∈ s.Byte) (Int) { x }
}`,
	} {
		if _, _, err := normalizeOn(t, goNative(t), src); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s\n  was not refused for %q: %v", src, want, err)
		}
	}
	// A DEFINITION NAMED IN A VALUE POSITION is no claim: the same constant used
	// as a bound's value passes.
	if _, _, err := normalizeOn(t, goNative(t), `most = 255
export fn f(x ∈ 0..9) (Int) { if x < most { x } else { most } }`); err != nil {
		t.Errorf("a constant used as a value was refused: %v", err)
	}
}

// A STATIC λ (§6): a definition whose parameter is a set, applied to one; β
// gives the set and then the instance is made, with no rule but application.
func TestAStaticLambdaPassesASetOn(t *testing.T) {
	// The rewrite matched nothing from 6a5c112 (2026-10-16, the snippets moved
	// to J) until plantOnce: the test read asType's direct call and passed
	// without a static λ in it.
	src := plantOnce(t, asType, `export fn f(e ∈ error) (Bool) {
    case errors.AsType(sc.NumError)(e) { 'some(n) -> true; 'none -> false }
}`, `fn is_a(E) { fn(e) { case errors.AsType(E)(e) { 'some(n) -> true; 'none -> false } } }
export fn f(e ∈ error) (Bool) { is_a(sc.NumError)(e) }`)
	tg := goNative(t)
	code, _, err := normalizeOn(t, tg, src)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(code, "errors.AsType[*strconv.NumError]") {
		t.Errorf("the static λ did not instantiate AsType at NumError:\n%s", code)
	}
}

// AN INSTANCE IS A FUNCTION OF ITS NAME (§5): a fresh target re-derives exactly
// the primitive reduction made, and the IR's text, read back and printed from a
// fresh target, prints what the in-memory program printed (ADR 0038:
// e_T = e_T ∘ read ∘ print).
func TestAnInstanceIsAFunctionOfItsName(t *testing.T) {
	tg := goNative(t)
	_, fs, err := normalizeOn(t, tg, asType)
	if err != nil {
		t.Fatal(err)
	}
	var inst string
	for n := range tg.Prims.All() {
		if strings.Contains(n, "#[") {
			if inst != "" {
				t.Fatalf("two instances, %s and %s, where the program applies one declaration once", inst, n)
			}
			inst = n
		}
	}
	if inst == "" {
		t.Fatal("staging made no instance")
	}
	fresh := goNative(t)
	if err := fresh.Instances([]string{inst}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(tg.Prims.At(inst), fresh.Prims.At(inst)) {
		t.Errorf("the name re-derives another primitive:\n reduced %+v\n named   %+v", tg.Prims.At(inst), fresh.Prims.At(inst))
	}
	if len(fs) != 1 {
		t.Fatalf("%d functions, want f's one", len(fs))
	}
	f := fs[0]
	want, err := golang.Func(tg, f)
	if err != nil {
		t.Fatal(err)
	}
	read, err := ir.Read(ir.Print(&ir.Program{Target: "go", Stage: ir.StageP, Funcs: []*ir.Func{f.Clone()}}))
	if err != nil {
		t.Fatal(err)
	}
	reader := goNative(t)
	if err := ir.Verify(reader, read); err == nil {
		t.Error("the text verified on a target that has not re-derived its instance: the check is vacuous")
	}
	if err := reader.Instances(read.Calls()); err != nil {
		t.Fatal(err)
	}
	if err := ir.Verify(reader, read); err != nil {
		t.Fatal(err)
	}
	got, err := golang.Func(reader, read.Funcs[0])
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("printed from the text:\n%s\nprinted in memory:\n%s", got, want)
	}
}

// ONE NAMESPACE (§2): a module that declares a name as a type and as a value is
// refused, which is how the hand NumError constructor was found.
func TestOneNamespace(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/t.oro", []byte(`backend go
repr -2^63..2^63-1 word
module m {
    set T = host "int"
    fn T(x ∈ Int) (T) { host expr "${x}" }
}`), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := emit.LoadTarget(dir + "/t.oro")
	if err == nil || !strings.Contains(err.Error(), "as a type and as a value") {
		t.Errorf("a type and a value of one name in one module was not refused: %v", err)
	}
}
