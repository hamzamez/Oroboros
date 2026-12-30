package ir

import (
	"os"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/tally"
)

// A THEOREM IS PROVEN ONCE A MACHINE (instcache.go's rule, of a verdict): that a definition is proven whole is a function of the compiler, the target
// and the text of every definition it reads, and of nothing in the program that calls it, so it is stored under those. `sort.by`'s proof is two
// seconds, and its callers pay it once. A trial that failed is kept as well: nothing is refused by it, and nobody asks it why. An oracle that runs what is proven
// (ProveHook) is handed the function, so it asks for the proof itself.

// PlantTheoremKeyedByName keys a theorem without its text: an edited definition is then proven by what it was (TestAStoredTheoremIsItsTexts).
var PlantTheoremKeyedByName bool

// PlantTrialFailedForgotten tries again what failed, as before (TestAFailedTrialIsRemembered).
var PlantTrialFailedForgotten bool

// TrialsMade counts the proofs tried or made, and none that was read, for tests.
var TrialsMade tally.N

// Theorem is prove's answer, or what it was of this name and text on this target before. prove says whether it is proven, and whether its failing is a function of the text too, which is then kept: a definition is tried whole so that its copies are not
// proven one by one, and `sort.places` was tried in every program that sorts and failed in each (modular-2026-12-26).
func Theorem(tg *emit.Target, name, text string, prove func() (ok, no bool)) bool {
	if ProveHook != nil {
		ok, _ := prove()
		return ok
	}
	if PlantTheoremKeyedByName {
		text = ""
	}
	// with a fault planted a proof is made each time, or its witness sees it once in the life of a test program, and the next run reads what the first proved (TestAProofWithinAProof); the store's own four are asked of it
	planted := !PlantTheoremKeyedByName && !PlantTrialFailedForgotten && core.ActivePlants() != "" && !strings.Contains(core.ActivePlants(), "eval.PlantMemoKeepsALoss") && !strings.Contains(core.ActivePlants(), "eval.PlantBaseMemberLeft")
	key, ok := instanceCacheKey(tg, "theorem", name, text, text)
	ok = ok && !planted
	if ok {
		if b, ok := readCached(key); ok && (string(b) == "proven" || string(b) == "tried") {
			CacheStats.Hits.Inc()
			return string(b) == "proven"
		}
		CacheStats.Misses.Inc()
	}
	TrialsMade.Inc()
	if held, no := prove(); !held {
		if ok && no && !PlantTrialFailedForgotten {
			writeCached(key, []byte("tried"))
		}
		return false
	}
	if ok {
		writeCached(key, []byte("proven"))
	}
	return true
}

// Keeps is where an answer of a kind is stored, of a name and a text on this target: get gives what is there, nil where nothing is, and put writes it; put is nil where the store cannot answer. As with a theorem nothing is read or written with a fault planted,
// but for the faults of the store's own (own).
func Keeps(tg *emit.Target, kind, name, text string, own ...string) (get func() []byte, put func([]byte)) {
	if on := core.ActivePlants(); on != "" && !slices.Contains(own, on) {
		return nil, nil
	}
	key, ok := instanceCacheKey(tg, kind, name, text, text)
	if !ok {
		return nil, nil
	}
	return func() []byte {
		if b, ok := readCached(key); ok {
			return b
		}
		return nil
	}, func(b []byte) { writeCached(key, b) }
}

// readCached is what is stored under key.
func readCached(key string) ([]byte, bool) {
	trimOne.Do(trimCache)
	b, err := os.ReadFile(cachePath(key))
	return b, err == nil
}
