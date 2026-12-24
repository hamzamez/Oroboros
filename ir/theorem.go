package ir

import (
	"os"

	"github.com/hamzamez/oroboros/emit"
)

// A THEOREM IS PROVEN ONCE A MACHINE (instcache.go's rule, of a verdict): that a definition is proven whole is a function of the compiler, the target
// and the text of every definition it reads, and of nothing in the program that calls it, so it is stored under those. `sort.by`'s proof is two
// seconds, and its callers pay it once. Only a proof is kept: a refusal is said again, with its reason. An oracle that runs what is proven
// (ProveHook) is handed the function, so it asks for the proof itself.

// PlantTheoremKeyedByName keys a theorem without its text: an edited definition is then proven by what it was (TestAStoredTheoremIsItsTexts).
var PlantTheoremKeyedByName bool

// Theorem is prove's answer, or that it was true of this name and text on this target before.
func Theorem(tg *emit.Target, name, text string, prove func() bool) bool {
	if ProveHook != nil {
		return prove()
	}
	if PlantTheoremKeyedByName {
		text = ""
	}
	key, ok := instanceCacheKey(tg, "theorem", name, text, text)
	if ok {
		if b, ok := readCached(key); ok && string(b) == "proven" {
			CacheStats.Hits.Inc()
			return true
		}
		CacheStats.Misses.Inc()
	}
	if !prove() {
		return false
	}
	if ok {
		writeCached(key, []byte("proven"))
	}
	return true
}

// readCached is what is stored under key.
func readCached(key string) ([]byte, bool) {
	trimOne.Do(trimCache)
	b, err := os.ReadFile(cachePath(key))
	return b, err == nil
}
