package emit

import (
	"math"
	"math/big"
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// THE BASE IS ITS PARAMETER (ADR 0124; theorylibs-research): K(ℕ*)'s theory (targets/llvm/nat.oro) computes its base
// block from dbits and kd, dm = 2^dbits − 1, bq = 2^(dbits − 2), bh1 = 2^(dbits − 1) − 1, kb = 10^kd, so what remains to be
// right is each windows member's definitions of the three: dbits its triple's word, kd the largest k with 10^k below
// min(B, 2⁶²), and kdd = ⌊dbits·log₁₀ 2⌋ + 1, the decimal digits a digit may hold. Read off each loaded member.
// THE PLANTED CASE is a 32-bit member with β = 10¹⁸, past its digit, which the test must report.
func TestTheBaseIsItsParameter(t *testing.T) {
	t.Parallel()
	check := func(name string, val map[string]int64, word int64) []string {
		var bad []string
		for _, k := range []string{"dbits", "kd", "kdd"} {
			if _, ok := val[k]; !ok {
				return []string{name + ": no " + k}
			}
		}
		w := val["dbits"]
		if w != word {
			bad = append(bad, "dbits is not the triple's word")
		}
		b := new(big.Int).Lsh(big.NewInt(1), uint(w))
		lim := new(big.Int).Lsh(big.NewInt(1), 62)
		if b.Cmp(lim) < 0 {
			lim = b
		}
		beta := new(big.Int).Exp(big.NewInt(10), big.NewInt(val["kd"]), nil)
		next := new(big.Int).Mul(beta, big.NewInt(10))
		if beta.Cmp(lim) >= 0 || next.Cmp(lim) < 0 {
			bad = append(bad, "kd is not the largest k with 10^k below min(B, 2^62)")
		}
		if want := int64(math.Floor(float64(w)*math.Log10(2))) + 1; val["kdd"] != want {
			bad = append(bad, "kdd is not ⌊dbits·log₁₀ 2⌋ + 1")
		}
		for i := range bad {
			bad[i] = name + ": " + bad[i]
		}
		return bad
	}
	for member, word := range map[string]int64{"windows": 64, "windows32": 32} {
		tg, err := LoadTargetLayers(member, []string{filepath.Join("..", "targets")})
		if err != nil {
			t.Fatal(err)
		}
		val := map[string]int64{}
		for _, f := range tg.Defs["big/nat"] {
			if f.Kind == "def" && f.Term != nil && f.Term.Kind == core.KInt {
				val[f.Name] = f.Term.Int
			}
		}
		for _, b := range check(member, val, word) {
			t.Error(b)
		}
	}
	if bad := check("planted", map[string]int64{"dbits": 32, "kd": 18, "kdd": 10}, 32); len(bad) == 0 {
		t.Error("a 32-bit member with β = 10^18 should be reported, so the test reaches its rule")
	}
}
