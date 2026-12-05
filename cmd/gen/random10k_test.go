package main

import (
	"os"
	"sort"
	"strconv"
	"testing"
)

// STEP 1'S EXIT AT ITS SCALE (rewrite-research §6, assessment-2026-12-02 item 1: "the 10,000 random programs not run"): random
// programs, each checked against what it means on n = 0…9, compiled in batches (the old compiler's sample beside it until 5(e1)
// deleted it). Every wrong answer is listed; refusals are counted by their first words. A measurement: ORO_RANDOM=N (10000) runs
// N seeds from ORO_SEED (or 1).
func TestRandomProgramsAtScale(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("ORO_RANDOM"))
	if n == 0 {
		t.Skip("a measurement: ORO_RANDOM=10000")
	}
	from := int64(1)
	if s := os.Getenv("ORO_SEED"); s != "" {
		from, _ = strconv.ParseInt(s, 10, 64)
	}
	count := func(m map[int64]string, into map[string]int) {
		for _, msg := range m {
			k := msg
			if len(k) > 60 {
				k = k[:60]
			}
			into[k]++
		}
	}
	var refused, wrong int
	why := map[string]int{}
	const batch = 200
	for start := int64(0); start < int64(n); start += batch {
		var seeds []int64
		for k := start; k < start+batch && k < int64(n); k++ {
			seeds = append(seeds, from+k)
		}
		er, ew := runRandom(t, seeds)
		for seed, w := range ew {
			t.Errorf("WRONG, seed %d: %.400s", seed, w)
		}
		refused, wrong = refused+len(er), wrong+len(ew)
		count(er, why)
		t.Logf("%d of %d: %d refused, %d wrong", start+int64(len(seeds)), n, refused, wrong)
	}
	show := func(who string, m map[string]int) {
		var ks []string
		for k := range m {
			ks = append(ks, k)
		}
		sort.Slice(ks, func(i, j int) bool { return m[ks[i]] > m[ks[j]] })
		for i, k := range ks {
			if i == 12 {
				break
			}
			t.Logf("%s refused %d × %s", who, m[k], k)
		}
	}
	show("the evaluator", why)
}
