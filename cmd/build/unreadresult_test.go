package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir/llvm"
	"github.com/hamzamez/oroboros/planted"
)

// A RESULT NOBODY READS IS NOT STORED. An entry of a map is its tag and its payload, and `m[k] == 'none` reads the tag alone, so what the payload would be was not printed, and was stored on windows all the
// same: a value made nowhere, which clang refuses.
func TestAResultNobodyReadsIsNotStored(t *testing.T) {
	const src = `use io
export fn main() {
    var m := map(40)
    m[3] := 4
    m[9] := 5
    ks = keys(m)
    c = loop i = 0, n = 0 { i >= len(ks) -> n; else -> again(i + 1, if m[ks[i]] == 'none || m[ks[i] + 1] != 'none { n } else { n + 1 }) }
    io.print_int(c)
}
`
	for _, target := range []string{"windows", "go"} {
		if got, err := runOn(t, src, target); err != nil || strings.TrimSpace(got) != "2" {
			t.Errorf("%s: %q, want 2: %v", target, got, err)
		}
	}
	// but an index is the loop's to read, whoever else does not: a table of one constant is filled by it
	if got, err := runOn(t, "use io\nexport fn main() { var b := array { 7 : _ ∈ 0..31 }; b[3] := 1; io.print_int(loop s = 0, i = 0 { i < len(b) -> again((s + b[i]) mod 1000, i + 1); else -> s }) }\n", "windows"); err != nil || strings.TrimSpace(got) != "218" {
		t.Errorf("a table of one constant: %q, want 218: %v", got, err)
	}
	if !planted.Due(t) {
		return
	}
	llvm.PlantUnreadResultStored = true
	_, err := runOnMayFail(t, src, "windows")
	llvm.PlantUnreadResultStored = false
	if err == nil {
		t.Error("a result nobody reads was stored where nothing had made it, and the program was built")
	}
}
