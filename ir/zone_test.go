package ir

import (
	"math/rand"
	"slices"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// THE ENTRIES AN EVALUATION READS ARE THOSE OF THE WHOLE ZONE THAT IT REACHES (zone.go), whatever was put in it and taken out, in the order it was or in another.
func TestTheZoneIsFoundByItsValues(t *testing.T) {
	const n = 70 // values past one word of bits
	same := func(seed int64) bool {
		rng := rand.New(rand.NewSource(seed))
		a := &intervals{fs: make([]fact, n)}
		for range 400 {
			k := [2]V{V(rng.Intn(n)), V(rng.Intn(n))}
			if _, had := a.assumed[k]; had && rng.Intn(3) == 0 {
				a.dropZone(k)
			} else {
				a.putZone(k, exactIV(int64(rng.Intn(9))), had)
			}
			if rng.Intn(20) > 0 {
				continue
			}
			vs := make([]V, n)
			for i, v := range rng.Perm(n) {
				vs[i] = V(v)
			}
			info := &bodyInfo{cone: vs[:5], defs: vs[5:20]}
			pend := vs[15:30] // some are the body's own too
			reads := func(v V) bool { return slices.Contains(vs[:30], v) }
			want := 0
			for k := range a.assumed {
				if reads(k[0]) && reads(k[1]) {
					want++
				}
			}
			got := a.zoneOf(info, pend, reads)
			for i, k := range got {
				_, is := a.assumed[k]
				if !is || !reads(k[0]) || !reads(k[1]) || i > 0 && !(got[i-1][0] < k[0] || got[i-1][0] == k[0] && got[i-1][1] < k[1]) {
					return false
				}
			}
			if len(got) != want {
				return false
			}
		}
		return true
	}
	for seed := range int64(50) {
		if !same(seed) {
			t.Fatalf("seed %d: not the entries the zone has", seed)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantZoneUnindexed = true
	defer func() { PlantZoneUnindexed = false }()
	if same(1) {
		t.Error("PlantZoneUnindexed is not seen")
	}
}
