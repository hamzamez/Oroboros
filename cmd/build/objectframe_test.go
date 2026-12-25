package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT IS KNOWN OF AN OBJECT OUTLIVES A CALL THAT CANNOT REACH IT (ir/epoch.go, ADR 0261 item 2): the frame rule, by the connection graph a window's end is asked of. Each way a call may reach one is a case, false and refused: given it; given another it was given with, which
// may have kept it; given a table built of it; and any call, where any name may have it. The table it was made of and keeps is written by none, refused before the claim is asked (ADR 0191), which is why the graph is of objects alone. The declarations are the test's own, each of a host's operation as Go has it, saying what the case needs said.
func TestAnObjectsFactOutlivesACallThatCannotReachIt(t *testing.T) {
	planted.Beside(t)
	targets := filepath.Join(t.TempDir(), "targets")
	if err := os.CopyFS(targets, os.DirFS("../../targets")); err != nil {
		t.Fatal(err)
	}
	const decl = `module go/probe {
    pub set T = host "*bytes.Buffer"
    pub fn new() (r ∈ T) ensure r ↦ _ { host expr "new(bytes.Buffer)" import "bytes" }
    pub fn shared() (T) { host expr "new(bytes.Buffer)" import "bytes" }
    pub fn find(t ∈ Array(0..255)) (T) ensure t' == t && t' ↦ _ { host expr "bytes.NewBuffer(${t})" import "bytes" }
    pub fn view(self ∈ T) (Array(0..255)) { host expr "${self}.Bytes()" import "bytes" }
    pub fn of(t ∈ Array(0..255)) (r ∈ T) ensure r ↦ _ && t' == t { host expr "bytes.NewBuffer(${t})" import "bytes" }
    pub fn size(self ∈ T) (0..2^63-1) pure { host expr "${self}.Len()" import "bytes" }
    pub fn bytes(n ∈ 0..2^20) (r ∈ Array(0..255)) ensure r ↦ _ { host expr "make([]byte, ${n})" }
    pub fn put(self ∈ T, n ∈ 0..255) (Int) { host expr "func() int { ${self}.WriteByte(byte(${n})); return 1 }()" import "bytes" }
    pub fn tie(self ∈ T, u ∈ T) (Int) { host expr "func() int { ${self}.ReadFrom(${u}); return 1 }()" import "bytes" }
    pub fn all(us ∈ Array(T)) (Int) ensure us' ↦ _ { host expr "cap(append([]*bytes.Buffer{}, ${us}[0]))" import "bytes" }
}
`
	if err := os.WriteFile(filepath.Join(targets, "go", "probe.oro"), []byte(decl), 0o644); err != nil {
		t.Fatal(err)
	}
	const one = "export fn main() { x = P.new(); y = P.new(); a = P.size(x); "
	const same = "; assert P.size(x) == a; io.print_int(a) }"
	cases := []struct {
		name, body string
		holds      bool
	}{
		{"nothing between", one + "ignore(P.size(y))" + same, true},
		{"another written", one + "ignore(P.put(y, 3))" + same, true},
		{"another written in a loop", one + "loop i = 0 { i >= 9 -> (); else -> { ignore(P.put(y, i)); assert P.size(x) == a; again(i + 1) } }" + same, true},
		{"a line printed", one + "ignore(io.print_int(3))" + same, true},
		{"itself written", one + "ignore(P.put(x, 3))" + same, false},
		{"itself written in one arm", one + "if P.size(y) > 3 { ignore(P.put(x, 3)) } else { () }" + same, false},
		{"another it was given with", one + "ignore(P.tie(y, x)); a = P.size(x); ignore(P.put(y, 3))" + same, false},
		{"a table built of it", one + "ignore(P.all(array { x, y }))" + same, false},
		{"the window it was made of", "export fn main() { y = P.new(); x = P.of(P.view(y)); a = P.size(x); ignore(P.put(y, 3))" + same, false},
		{"the buffer it was made over", "export fn main() { var b := array { 0 : k ∈ 0..7 }; x = P.of(b); a = P.size(x); b[1] := 3" + same, false},
		{"anyone's", "export fn main() { x = P.shared(); y = P.new(); a = P.size(x); ignore(P.put(y, 3))" + same, false},
		{"anyone's, found by a table", "export fn main() { x = P.find(P.bytes(3)); y = P.new(); a = P.size(x); ignore(P.put(P.shared(), 3))" + same, false},
		{"another written by each entry", one + "t = array { { ignore(P.put(y, j)); assert P.size(x) == a; j } : j ∈ 0..4 }; ignore(t)" + same, true},
		{"itself written by the entry before", one + "t = array { { assert P.size(x) == a; ignore(P.put(x, j)); j } : j ∈ 0..4 }; io.print_int(t[4]) }", false},
		{"a view the entry before wrote", "export fn main() { x = P.of(array { 97, 98 }); v = P.view(x); " +
			"if len(v) > 0 { t = array { { c = v[0]; ignore(P.put(x, j)); c } : j ∈ 0..4 }; ignore(io.print_int(t[4])) } else { () } }", false},
		{"a fresh cell: a host keeps a table, and a call fills a cell others may then reach", "use go\nuse go/bytes\nuse go/errors\nuse go/encoding/gob\nuse go/encoding/gob/Encoder\nuse go/encoding/gob/Decoder\n" +
			"export fn main() { b = bytes.NewBufferString(\"\"); w = gob.NewEncoder(b); ignore(Encoder.Encode(w, go.ints(array { 5, 300 }))); r = gob.NewDecoder(b); " +
			"(z, e) = Decoder.Decode(r, out go.Bytes); ignore(e); ignore(z); ignore(io.print_int(1)) }", true},
		{"a window: kept by a pure call, and a line printed after", "use go/fmt\nuse go/crypto/x509/pkix\nuse go/reflect\nuse go/reflect/StructField\nuse go/reflect/StructTag\nuse go/reflect/Type\nfn told(f) {\n    kept = StructTag.Lookup(StructField.Tag(f), \"asn1\")\n    case kept { 'some(v) -> ignore(fmt.Println(\"asn1\", v)); 'none -> () }\n}\nfn fields(t) {\n    if Type.Kind(t) != reflect.Struct { () } else {\n        all = reflect.VisibleFields(t)\n        loop i = 0 { i < len(all) -> { told(Type.FieldByIndex(t, StructField.Index(all[i]))); again(i + 1) }; else -> () }\n    }\n}\nexport fn main() { fields(reflect.TypeFor(pkix.Extension)()) }", true},
	}
	ask := func(body string) error {
		dir := t.TempDir()
		path := filepath.Join(dir, "p.oro")
		if err := os.WriteFile(path, []byte("use io\nuse go/probe as P\n"+body+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return run(targets, path, "go", filepath.Join(dir, "p.exe"), "../../lib", false, false, "")
	}
	refused := func(err error) bool { // by the compiler, which a build of the text by Go after it is not
		return err != nil && (strings.Contains(err.Error(), "does not follow") || strings.Contains(err.Error(), "ADR 0191") || strings.Contains(err.Error(), "keeps the table it is given") || strings.Contains(err.Error(), "has changed (s"))
	}
	for _, c := range cases {
		err := ask(c.body)
		if c.holds && err != nil {
			t.Errorf("%s: %v", c.name, err)
		}
		if !c.holds && !refused(err) {
			t.Errorf("%s: false, and %v", c.name, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, p := range []struct {
		fault string
		on    *bool
		holds bool // the cases that see it: it refuses one that holds, or accepts one that does not
		only  string
	}{{"PlantOneEpoch", &ir.PlantOneEpoch, true, ""}, {"PlantOwnerInATable", &ir.PlantOwnerInATable, false, ""},
		{"PlantObjectOfATable", &ir.PlantObjectOfATable, false, ""}, {"PlantZeroHolds", &ir.PlantZeroHolds, true, "a fresh cell"}, {"PlantOthersWindowRead", &ir.PlantOthersWindowRead, true, "a window"}, {"PlantRuleIsOnce", &ir.PlantRuleIsOnce, false, ""}} {
		*p.on = true
		seen := false
		for _, c := range cases {
			if c.holds == p.holds && !seen && strings.HasPrefix(c.name, p.only) {
				seen = refused(ask(c.body)) == c.holds
			}
		}
		*p.on = false
		if !seen {
			t.Errorf("%s: unseen", p.fault)
		}
	}
}
