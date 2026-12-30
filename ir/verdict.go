package ir

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/hamzamez/oroboros/emit"
)

// A PROOF IS OF A TEXT (theorem.go's rule, of a function staged): that every claim of f holds is a property of what f computes, and what it computes is its text, its claims in it with the equations of the logic's functions
// they speak of, and what the target says of each operation it calls. So it is stored under those once every claim is proven, and a function with the same is, the next time, one whose claims are all assumed. The same program
// compiled again, run, checked or built, proves nothing. A refusal is never stored: it is said again, with its reason. An oracle that runs what is proven asks for the proof itself.

// PlantVerdictWithoutClaims keys a proof by the function's text without its claims: a claim changed is then taken as the one proven (TestAStoredProofIsItsTexts).
var PlantVerdictWithoutClaims bool

// PlantVerdictWithoutHost keys it without what the target says of what it calls (TestAProofsKeyHasItsCalls).
var PlantVerdictWithoutHost bool

// PlantVerdictOfASet keys it by which operations the function has, in no order, as another language's store did (TestTheStoreAnswersAsACompileFromNothing).
var PlantVerdictOfASet bool

// proofKey is what f's proof is stored under, false where nothing is stored.
func proofKey(tg *emit.Target, f *Func, checked bool) (string, bool) {
	if ProveHook != nil || NoCache {
		return "", false
	}
	text := proofText(tg, f) + fmt.Sprintf("\nchecked %v", checked)
	return instanceCacheKey(tg, "proof", f.Name, text, text)
}

// proofText is f with its claims, and what the target says of each operation it calls.
func proofText(tg *emit.Target, f *Func) string {
	g := f
	if PlantVerdictWithoutClaims {
		g = f.Clone()
		EraseClaims(g)
	}
	var b strings.Builder
	text := Print(&Program{Target: tg.Name, Stage: StageA, Funcs: []*Func{g}})
	if PlantVerdictOfASet {
		ls := strings.Fields(regexp.MustCompile(`%\d+|\((int|val|region|yield)[^()]*\)|[()]`).ReplaceAllString(text, " "))
		sort.Strings(ls)
		text = strings.Join(slices.Compact(ls), " ")
	}
	b.WriteString(text)
	if !PlantVerdictWithoutHost {
		names := map[string]bool{}
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				if n := r.Stmts[i].Name; n != "" {
					names[n] = true
				}
			}
		})
		var ns []string
		for n := range names {
			ns = append(ns, n)
		}
		sort.Strings(ns)
		for _, n := range ns { // a program's own, a definition kept or an arrow's, is no part of the target that was loaded, whose digest the key has
			if p, ok := tg.Prims.Get(n); ok {
				fmt.Fprintf(&b, "\n%s %q %q %q %s pure %v where %v ensure %v", n, p.Args, p.Results, p.Result, p.Kind, p.Pure, p.Where, p.Ensures)
			}
		}
	}
	return b.String()
}

// provenBefore is whether a proof is stored under key; what it asked is counted as asked.
func provenBefore(key string) bool {
	b, ok := readCached(key)
	var st ProveStats
	if !ok {
		CacheStats.Misses.Inc()
		return false
	}
	if n, _ := fmt.Sscanf(string(b), "proven %d %d %d %d", &st.Claims, &st.Near, &st.Far, &st.Arrays); n != 4 {
		return false
	}
	CacheStats.Hits.Inc()
	proved(&st)
	return true
}

func storeProof(key string, st *ProveStats) {
	writeCached(key, fmt.Appendf(nil, "proven %d %d %d %d", st.Claims, st.Near, st.Far, st.Arrays))
}

// proved adds to the process's total, which only a test alone reads.
func proved(st *ProveStats) {
	totalMu.Lock()
	ProveTotal.add(st)
	totalMu.Unlock()
}

var totalMu sync.Mutex

func (t *ProveStats) add(st *ProveStats) {
	t.Claims += st.Claims
	t.Near += st.Near
	t.Far += st.Far
	t.Arrays += st.Arrays
	t.Open += st.Open
}
