package emit

import (
	"reflect"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// readHost is the primitive the one declaration of src is.
func readHost(src string) (Prim, error) {
	fs, err := core.ReadTargetFormsIn(nil, src, "shape.oro", "")
	if err != nil {
		return Prim{}, err
	}
	return primOf(fs[0].(*core.HostDecl), "shape")
}

// A HOST DECLARATION IS READ ONCE (ADR 0051, 0220), each clause into the primitive's own field.
func TestAHostDeclarationIsReadOnce(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		src  string
		want Prim
	}{
		{`fn Get(c ∈ Int inout) () { host stmt "get(${c})" }`, Prim{Name: "Get", Names: []string{"c"}, Args: []string{"cell int"}, Result: core.UnitType, Kind: "stmt", Form: "get(%s)"}},
		{`fn Now() (Int) { host expr "now()" }`, Prim{Name: "Now", Result: "int", Kind: "expr", Form: "now()"}},
		{`fn Fill(b ∈ Array(0..255) inout) (b' ∈ Array(0..255)) { host expr "fill(${b})" import "m" "n" }`,
			Prim{Name: "Fill", Names: []string{"b"}, Args: []string{"buffer int 0 255"}, Result: "buffer int 0 255", Kind: "expr", Form: "fill(%s)", Import: "m", Externs: []string{"n"}}},
		{`Max ∈ set { 9 } = host "m.Max" import "m"`, Prim{Name: "Max", Result: "int 9 9", Pure: true, Kind: "expr", Form: "m.Max", Import: "m"}},
		{`fn At(buffer ∈ bytestring, i ∈ Int) (Int) pure index { host expr "${buffer}[${i}]" }`,
			Prim{Name: "At", Names: []string{"buffer", "i"}, Args: []string{"bytestring", "int"}, Result: "int", Pure: true, Index: true, Kind: "expr", Form: "%s[%s]"}},
	} {
		got, err := readHost(c.src)
		if err != nil {
			t.Errorf("%s: %v", c.src, err)
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", c.src, got, c.want)
		}
	}
}

// WHAT A DECLARATION MAY NOT SAY is refused where it is read, and never one of two clauses dropped.
func TestAHostDeclarationRefused(t *testing.T) {
	t.Parallel()
	for _, c := range [][2]string{
		{`fn f(x ∈ Int) (Int) where x > 0 where x < 9 { host expr "f(${x})" }`, "gives `where` twice"},
		{`fn f(x ∈ Int) (r ∈ Int) ensure r > 0 ensure r < 9 { host expr "f(${x})" }`, "gives `ensure` twice"},
		{`fn f() (Int) { host expr "f()" import "a" import "b" }`, "a second `import`"},
		{`fn f() (Int) { host "f()" }`, "says no kind"},
		{`fn f() (Int) { host expr import "a" }`, "needs an emission template"},
		{`fn f(E ⊆ go.Value, E ⊆ go.Value) { fn(x ∈ E) (E) { host expr "f(${x})" } }`, "binds E twice"},
		{`fn f(E ∈ go.Value) { fn(x ∈ E) (E) { host expr "f(${x})" } }`, "a static parameter is a name"},
		{`N ∈ set { "a" } = host "m.N"`, "is not an integer literal"},
		{`N ∈ set { 3 } = host expr "m.N"`, "has no kind"},
		{`fn f(x ∈ Int, y ∈ Int, z ∈ Int) (Int) index { host expr "f(${x}, ${y}, ${z})" }`, "marked index"},
		{`fn f(x ∈ Int) (Int) { host expr "f(${x})" comma_ok }`, "`comma_ok` says"},
	} {
		if _, err := readHost(c[0]); err == nil || !strings.Contains(err.Error(), c[1]) {
			t.Errorf("%s: want it refused naming %q, got %v", c[0], c[1], err)
		}
	}
}

// ADR 0070: the header is the caller's view of a borrow. A linear parameter
// with no p' among the results is written in place, and the core's threaded
// result is derived, the buffer first; a result p' is storage handed back. The
// old threaded spelling, and a p' naming no linear parameter, are refused.
func TestHostHeaderIsTheCallersView(t *testing.T) {
	t.Parallel()
	read := func(src string) Prim {
		t.Helper()
		p, err := readHost(src)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		return p
	}
	put := read(`fn Put(a ∈ Array(0..255) inout, b ∈ Int) (n ∈ Int) ensure len(a') == len(a) { host expr "put(${a}, ${b})" }`)
	if !reflect.DeepEqual(put.InPlace, []InPlace{{Result: 0, Arg: 0}}) || len(put.Results) != 2 {
		t.Errorf("a write-borrow threads the buffer first and records it in place, got %v %v", put.Results, put.InPlace)
	}
	if hr := HostResults(put); len(hr) != 1 {
		t.Errorf("the host's own results leave the in-place buffer out, got %v", hr)
	}
	fill := read(`fn Fill(b ∈ Array(0..255) inout, x ∈ Int) (b' ∈ Array(0..255)) { host expr "fill(${b}, ${x})" }`)
	if len(fill.InPlace) != 0 || len(HostResults(fill)) != 1 {
		t.Errorf("a primed result is storage the host hands back, got %v %v", fill.Results, fill.InPlace)
	}
	for _, c := range []struct{ src, why string }{
		{`fn Old(a ∈ Array(0..255) inout) (buffer(0..255) × Int) { host expr "old(${a})" }`, "caller's view"},
		{`fn Odd(a ∈ Array(0..255) inout, q ∈ Int) (q' ∈ Array(0..255)) { host expr "odd(${a}, ${q})" }`, "names no `inout` parameter's storage"},
	} {
		if _, err := readHost(c.src); err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s: want a refusal naming %q, got %v", c.src, c.why, err)
		}
	}
}
