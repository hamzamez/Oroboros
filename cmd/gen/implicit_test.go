package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// HOW A KIND'S VALUES END IS ITS MODULE'S TO SAY (ADR 0292, emit/implicit.go): each `implicit` call is one of the two maps, K → () that takes its value or K → K that gives the same one again, of one host object, said once, beside the kind.
func TestHowAKindEndsIsItsModules(t *testing.T) {
	planted.Beside(t)
	const (
		kind = "    pub set K = host \"K__*\"\n    pub fn new() (k ∈ K) ensure k ↦ _ { host expr call KNew stdcall lib \"k32\" }\n"
		end  = "    pub fn end(k ∈ K) () implicit where k ↦ _ { host stmt call KEnd stdcall lib \"k32\" }\n"
		two  = "    pub fn two(k ∈ K) (q ∈ K) implicit ensure q == k && q ↦ _ { host expr call KTwo stdcall lib \"k32\" }\n"
		uses = "use windows/kinds as K\nexport fn f(n ∈ 1..9) (Int) { k = K.new(); n }\n"
	)
	load := func(decl, src string) error {
		dir, layer := t.TempDir(), t.TempDir()
		for path, text := range map[string]string{filepath.Join(layer, "windows", "kinds.oro"): decl, filepath.Join(dir, "p.oro"): src} {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return run(layer+string(os.PathListSeparator)+"../../targets", filepath.Join(dir, "p.oro"), "windows", filepath.Join(dir, "p.ll"), "", "../../lib", false, "")
	}
	m := func(ds ...string) string { return "module windows/kinds {\n" + strings.Join(ds, "") + "}\n" }
	other := "module windows/others {\n    use windows/kinds\n    pub fn done(k ∈ kinds.K) () implicit where k ↦ _ { host stmt call KDone stdcall lib \"k32\" }\n}\n"
	for _, c := range []struct{ what, decl, why string }{
		{"ended", m(kind, end), ""},
		{"ended and had twice", m(kind, end, two), ""},
		{"two endings", m(kind, end, strings.ReplaceAll(strings.ReplaceAll(end, "fn end", "fn stop"), "KEnd", "KStop")), "are both `implicit`"},
		{"had twice and never ended", m(kind, two), "no `implicit` call ends one"},
		{"pure too", m(kind, strings.Replace(end, "implicit", "pure implicit", 1)), "implicit"},
		{"it takes nothing", m(kind, strings.Replace(end, " where k ↦ _", "", 1)), "neither how a"},
		{"it answers", m(kind, "    pub fn end(k ∈ K) (0..2^32-1) implicit where k ↦ _ { host expr call KEnd stdcall lib \"k32\" }\n"), "answers something"},
		{"a clone", m(kind, end, strings.Replace(two, "q == k && ", "", 1)), "neither how a"},
		{"of two things", m(kind, "    pub fn end(k ∈ K, n ∈ 0..2^32-1) () implicit where k ↦ _ { host stmt call KEnd stdcall lib \"k32\" }\n"), "not of one host object alone"},
		{"of a number", m(kind, "    pub fn end(n ∈ 0..2^32-1) () implicit { host stmt call KEnd stdcall lib \"k32\" }\n"), "not of one host object alone"},
		{"another module's", m(kind) + other, "only the module that declares the set may"},
	} {
		if err := load(c.decl, uses); c.why == "" && err != nil || c.why != "" && (err == nil || !strings.Contains(err.Error(), c.why)) {
			t.Errorf("%s: want a refusal saying %q, got %v", c.what, c.why, err)
		}
	}
	// OF A PROGRAM: one owner where nothing makes two, and what the function was only lent
	one := m(kind, end, "    pub fn use(k ∈ K) (0..2^32-1) ensure k' ↦ _ { host expr call KUse stdcall lib \"k32\" }\n    pub fn give(k ∈ K) () where k ↦ _ { host stmt call KGive stdcall lib \"k32\" }\n")
	for _, c := range []struct{ what, src, why string }{
		{"given away", "use windows/kinds as K\nexport fn f(n ∈ 1..9) (Int) { k = K.new(); a = K.use(k); K.give(k); a }\n", ""},
		{"given away and used", "use windows/kinds as K\nexport fn f(n ∈ 1..9) (Int) { k = K.new(); K.give(k); K.use(k) }\n", "has one owner"},
		{"a choice of one used after", "use windows/kinds as K\nexport fn f(n ∈ 1..9) (Int) { k = K.new(); j = K.new(); q = if n > 5 { k } else { j }; K.use(q) + K.use(k) }\n", "has one owner"},
		{"ended and used", "use windows/kinds as K\nexport fn f(n ∈ 1..9) (Int) { k = K.new(); K.end(k); K.use(k) }\n", "is read after"},
		{"ended twice", "use windows/kinds as K\nexport fn f(n ∈ 1..9) (Int) { k = K.new(); K.end(k); K.end(k); n }\n", "given up once"},
		{"in a table", "use windows/kinds as K\nexport fn f(n ∈ 1..9) (Int) { t = alloc(array { K.new() : k ∈ 0..n }); K.use(t[1]) }\n", "not given up on every path"},
		{"another's ended", "use windows/kinds as K\nexport fn f(k ∈ K.K) (Int) { K.end(k); 1 }\n", "its caller's"},
	} {
		if err := load(one, c.src); c.why == "" && err != nil || c.why != "" && (err == nil || !strings.Contains(err.Error(), c.why)) {
			t.Errorf("%s: want a refusal saying %q, got %v", c.what, c.why, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantImplicitAnywhere = true
	err := load(m(kind)+other, uses)
	emit.PlantImplicitAnywhere = false
	if err != nil && strings.Contains(err.Error(), "only the module that declares the set may") {
		t.Errorf("the fault changes nothing: %v", err)
	}
}
