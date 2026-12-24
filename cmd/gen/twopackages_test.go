package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// TWO PACKAGES' TYPES OF ONE SPELLING ARE TWO SETS (picture-2026-12-24): `*rand.Rand` is math/rand's and math/rand/v2's, and `*template.Template` text/template's and html/template's; one was given where the other is taken, and what is
// said of the one's methods believed of the other's. os.PathError is fs.PathError, Go's own second name for one type.
func TestTwoPackagesTypesAreTwo(t *testing.T) {
	planted.Beside(t)
	const mixed = "use go/math/rand/Rand as R\nfn g(x ∈ `go/math/rand`.Rand) (Int) { R.Int(x) }\nexport fn f(r ∈ `go/math/rand/v2`.Rand) (Int) { g(r) }\n"
	for _, c := range []struct{ src, want string }{
		{mixed, "is the host's `go/math/rand/v2`.Rand, but `go/math/rand`.Rand is required here"},
		{"use go/text/template/Template as T\nuse go/io\nexport fn f(t ∈ `go/html/template`.Template) (Int) { ignore(T.Execute(t, io.Discard(), 1)); 1 }\n", "but `go/text/template`.Template is required here"},
		{"use go/os\nuse go/io/fs\nfn g(e ∈ fs.PathError) (Int) { 1 }\nexport fn f(e ∈ os.PathError) (Int) { g(e) }\n", ""},
	} {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": c.src})
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s  want %q, got %v", c.src, c.want, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantTypeByItsSpelling = true
	_, err := surfaceGen(t, "go", map[string]string{"p.oro": mixed})
	emit.PlantTypeByItsSpelling = false
	if err != nil {
		t.Errorf("planted, a type by its spelling: the two are told apart all the same, %v", err)
	}
}
