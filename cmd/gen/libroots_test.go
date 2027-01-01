package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT IS PROVEN OF ONE LIBRARY IS NOT TAKEN OF ANOTHER (libroots-2027-01-01). A program's folder is a library too, and where it holds two that each declare one package, the texts a load reads are the same whichever of them is asked first: what the first
// one promised was proven and kept, and a program that reads the second, which promises less, was accepted by it. PLANTED: the key says the texts and not where each is.
func TestTheStoreKnowsWhichLibraryIsRead(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	d := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		p := filepath.Join(d, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for name, says := range map[string]string{"less": "", "more": " ensure 0 <= r && r <= a + 1"} {
		write(name+"/hx/go.oro", "provides go hx {\n    pub fn near(a ∈ F64) (r ∈ F64) pure"+says+" { host expr \"${a} * 1.0\" }\n}\n")
	}
	write("p.oro", "use hx\nset Small = set { x ∈ F64 : 0 <= x && x <= 100 }\nset Few = set { x ∈ F64 : 0 <= x && x <= 101 }\nexport fn f(a ∈ Small) (Few) { hx.near(a) }\n")
	compile := func(lib string) error {
		return Run(Options{Target: "go", Name: "t", Package: "main", Out: filepath.Join(d, "o.go"), Targets: "../../targets", Src: filepath.Join(d, "p.oro"),
			Path: strings.Join([]string{d, filepath.Join(d, lib), "../../lib"}, string(filepath.ListSeparator))})
	}
	after := func() error { // the one that promises less, after the other
		t.Helper()
		t.Setenv("ORO_CACHE_DIR", t.TempDir())
		if err := compile("more"); err != nil {
			t.Fatalf("what promises enough is refused: %v", err)
		}
		return compile("less")
	}
	if err := after(); err == nil || !strings.Contains(err.Error(), "not proven") {
		t.Errorf("a library that promises less is taken for the one before it: %v", err)
	}
	emit.PlantFragmentsInNoOrder = true
	err := after()
	emit.PlantFragmentsInNoOrder = false
	if err != nil {
		t.Errorf("PlantFragmentsInNoOrder: the two are told apart still, so the test cannot fail: %v", err)
	}
}
