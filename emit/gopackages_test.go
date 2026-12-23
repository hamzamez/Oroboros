package emit

import (
	"strings"
	"testing"
)

// A PACKAGE'S NAME IN A GO FILE (gopackages.go): plain where one import has it, by the path's words where two do, and never one the file has already; a reference is read by Go's tokens, so a field, a longer name and a string are left.
func TestAGoFileNamesItsPackagesByPath(t *testing.T) {
	t.Parallel()
	for path, want := range map[string]string{"fmt": "fmt", "math/rand/v2": "rand", "math/rand": "rand", "crypto/rand": "rand", "encoding/json/v2": "json", "x/v": "v", "x/v2x": "v2x"} {
		if got := GoPackageName(path); got != want {
			t.Errorf("%s is the package %s, want %s", path, got, want)
		}
	}
	m := goMarked("math/rand/v2")
	text := m + ".IntN(3) + x.rand.Y + \"" + m + ".\" + cryptorand"
	one := goFileNames(map[string]bool{"math/rand/v2": true, "fmt": true}, map[string]string{"f": text})
	if got, want := one.write(text), strings.Replace(text, m, "rand", 1); got != want || one.spec("math/rand/v2") != `"math/rand/v2"` {
		t.Errorf("alone: %s, import %s; want %s", got, one.spec("math/rand/v2"), want)
	}
	two := goFileNames(map[string]bool{"math/rand/v2": true, "crypto/rand": true}, map[string]string{"f": text})
	if a, b := two.spec("math/rand/v2"), two.spec("crypto/rand"); a != `mathrandv2 "math/rand/v2"` || b != `cryptorand_ "crypto/rand"` {
		t.Errorf("both: %s and %s, the second fresh of the file's own cryptorand", a, b)
	}
	if got := two.write(text); !strings.HasPrefix(got, "mathrandv2.IntN(3) + x.rand.Y + \""+m) {
		t.Errorf("both: %s", got)
	}
}
