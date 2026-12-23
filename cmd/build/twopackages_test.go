package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// TWO PACKAGES OF ONE NAME IN ONE PROGRAM (goimports-2026-12-22, found declaring the rest of Go's library): math/rand/v2 and crypto/rand are both `rand`, and a program of both was written with the name declared twice, which Go refuses.
// Each is named by its path where the file has both, and a text that spells the name is left as it is. Built and run: 32 bytes filled by the one, and a draw below 1 by the other.
func TestTwoPackagesOfOneName(t *testing.T) {
	planted.Beside(t)
	const src = `use go/fmt
use go/math/rand/v2 as mrand
use go/crypto/rand as crand

export fn main() {
    var b := array { 0 : k ∈ 0..31 }
    ignore(crand.Read(b))
    ignore(fmt.Println("rand.IntN, cryptorand.Read:", mrand.IntN(1), len(b)))
}
`
	const want = "rand.IntN, cryptorand.Read: 0 32"
	if got, err := buildAndRun(t, src, "go", ""); err != nil || strings.TrimSpace(got) != want {
		t.Errorf("got %q, %v; want %q", got, err, want)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantOneNameTwoPackages = true
	defer func() { emit.PlantOneNameTwoPackages = false }()
	if _, err := buildAndRun(t, src, "go", ""); err == nil || !strings.Contains(err.Error(), "go build") {
		t.Errorf("PlantOneNameTwoPackages: want `go build` to refuse rand declared twice, got %v", err)
	}
}
