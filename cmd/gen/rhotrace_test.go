package main

import (
	"bufio"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// rho-research §8's measurement: at each integer representation pass's input, is a value's fact the one it had at the rung's
// input? Where it is, one ρ taken there sees what each pass sees. Run with ORO_RHOTRACE=1; it compiles the emission sweep's list.
func TestRhoFactsAcrossThePasses(t *testing.T) {
	if os.Getenv("ORO_RHOTRACE") == "" {
		t.Skip("a measurement: ORO_RHOTRACE=1")
	}
	type key struct{ src, target string }
	var cases []key
	fh, err := os.Open(filepath.Join("..", "..", "gauntlet", "check", "outcomes.txt"))
	if err != nil {
		t.Fatal(err)
	}
	sc := bufio.NewScanner(fh)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) >= 4 && f[0] == "==" && f[3] == "emitted" {
			cases = append(cases, key{f[1], f[2]})
		}
	}
	fh.Close()
	stages := []string{"rung", "double", "words", "pairs", "end"}
	var traced, funcs int
	differ := map[string]int{}     // "a→b" → values whose fact changed between stages a and b, neither in ℤ
	rowChanged := map[string]int{} // of those, the values whose cheapest row (S, U, E, past them) the change moves
	examples := map[string][]string{}
	type at struct{ fact, ty string }
	cur := map[string]map[string]map[ir.V]at{} // function → stage → origin → its fact and type
	ir.RhoTrace = func(stage string, f *ir.Func) {
		m := map[ir.V]at{}
		for v := 0; v < f.NV(); v++ {
			if ty := f.Types[v]; strings.HasPrefix(ty, "int") || ty == "u64" || ty == "big" {
				if o := f.Origin(ir.V(v)); o >= 0 {
					m[o] = at{f.Fact(ir.V(v)), ty}
				}
			}
		}
		if cur[f.Name] == nil {
			cur[f.Name] = map[string]map[ir.V]at{}
		}
		cur[f.Name][stage] = m
	}
	defer func() { ir.RhoTrace = nil }()
	dir := t.TempDir()
	ext := map[string]string{"go": ".go", "java": ".java", "windows": ".ll", "browser": ".js", "node": ".js"}
	for _, c := range cases {
		cur = map[string]map[string]map[ir.V]at{}
		src := filepath.Join("..", "..", filepath.FromSlash(c.src))
		if err := run("../../targets", src, c.target, filepath.Join(dir, "out"+ext[c.target]), "", "../../lib", false, ""); err != nil {
			t.Logf("%s %s: %v", c.src, c.target, firstLine(err.Error()))
		}
		for name, byStage := range cur {
			funcs++
			var prev map[ir.V]at
			prevName := ""
			for _, st := range stages {
				m, ok := byStage[st]
				if !ok {
					continue
				}
				if prev == nil {
					traced += len(m)
				} else {
					for o, a := range m {
						p, ok := prev[o]
						if !ok || p.fact == a.fact || p.ty == "big" || a.ty == "big" {
							continue
						}
						k := prevName + "→" + st
						differ[k]++
						if rowOfFact(p.fact) != rowOfFact(a.fact) {
							rowChanged[k]++
						}
						if len(examples[k]) < 8 {
							examples[k] = append(examples[k], fmt.Sprintf("%s %s %s v%d: %s %s → %s %s", c.src, c.target, name, o, p.ty, p.fact, a.ty, a.fact))
						}
					}
				}
				prev, prevName = m, st
			}
		}
	}
	t.Logf("%d cases, %d functions, %d integer values traced", len(cases), funcs, traced)
	ks := make([]string, 0, len(differ))
	for k := range differ {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		t.Logf("%s: %d values' facts differ, %d of them in their cheapest row", k, differ[k], rowChanged[k])
		for _, e := range examples[k] {
			t.Logf("    %s", e)
		}
	}
}

// rowOfFact is the cheapest integer row whose domain holds a fact as Fact writes it: S, U, E, or past them ("⊥" is S's).
func rowOfFact(fact string) string {
	if fact == "⊥" || fact == "" {
		return "S"
	}
	i := strings.Index(fact, "..")
	lo, okl := new(big.Int).SetString(fact[:i], 10)
	hi, okh := new(big.Int).SetString(fact[i+2:], 10)
	if !okl || !okh {
		return "past"
	}
	in := func(a, b *big.Int) bool { return lo.Cmp(a) >= 0 && hi.Cmp(b) <= 0 }
	p := func(n uint) *big.Int { return new(big.Int).Lsh(big.NewInt(1), n) }
	neg := func(x *big.Int) *big.Int { return new(big.Int).Neg(x) }
	one := big.NewInt(1)
	switch {
	case in(neg(p(63)), new(big.Int).Sub(p(63), one)):
		return "S"
	case in(big.NewInt(0), new(big.Int).Sub(p(64), one)):
		return "U"
	case in(neg(p(127)), new(big.Int).Sub(p(128), one)):
		return "E"
	}
	return "past"
}
