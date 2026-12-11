package main

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// α-EQUIVALENCE SEES A RENAMING AND NOTHING ELSE (alpha.go, rho-research §12). A real emitted file of each printer, its value
// numbers permuted at random, is one program with it; two operands swapped behind the same names is not, nor is a string
// literal whose contents look like a name. The fault forgets which name is which, so the swap reads as a renaming.
func TestAlphaSeesASwapBehindARenaming(t *testing.T) {
	dir := filepath.Join("..", "..", "gauntlet", "check", "testdata", "emitted")
	num := regexp.MustCompile(`(%?\bv)([0-9]+)`)
	permute := func(text string, seed uint64) string {
		seen := map[int]bool{}
		for _, m := range num.FindAllStringSubmatch(text, -1) {
			n, _ := strconv.Atoi(m[2])
			seen[n] = true
		}
		var ns []int
		for n := range seen {
			ns = append(ns, n)
		}
		r := rand.New(rand.NewPCG(seed, 1))
		perm := r.Perm(len(ns))
		to := map[int]int{}
		for i, n := range ns {
			to[n] = ns[perm[i]] + 100000 // past every number used, so no renamed name meets an old one
		}
		return num.ReplaceAllStringFunc(text, func(tok string) string {
			m := num.FindStringSubmatch(tok)
			n, _ := strconv.Atoi(m[2])
			return m[1] + strconv.Itoa(to[n])
		})
	}
	// two operands of one subtraction or comparison swapped: `vA - vB` → `vB - vA`, or LLVM's `sub … %vA, %vB`
	swapGo := regexp.MustCompile(`(v[0-9]+) (-|<) (v[0-9]+)`)
	swapLL := regexp.MustCompile(`= (sub (?:nsw |nuw )*i[0-9]+|icmp (?:samesign )?[su]l[te] i[0-9]+) (%v[0-9]+), (%v[0-9]+)`)
	swap := func(name, text string) (string, bool) {
		if strings.HasSuffix(name, ".ll") {
			for _, m := range swapLL.FindAllStringSubmatchIndex(text, -1) {
				if text[m[4]:m[5]] != text[m[6]:m[7]] {
					return text[:m[4]] + text[m[6]:m[7]] + ", " + text[m[4]:m[5]] + text[m[7]:], true
				}
			}
			return text, false
		}
		for _, m := range swapGo.FindAllStringSubmatchIndex(text, -1) {
			if text[m[2]:m[3]] != text[m[6]:m[7]] {
				return text[:m[2]] + text[m[6]:m[7]] + " " + text[m[4]:m[5]] + " " + text[m[2]:m[3]] + text[m[7]:], true
			}
		}
		return text, false
	}
	files := []string{"examples_big_fact.go.go", "examples_big_fact.java.java", "examples_big_fact.browser.mjs",
		"examples_big_fact.windows.ll", "examples_io_freq.go.go", "examples_io_freq.java.java", "examples_json_tree.browser.mjs",
		"examples_io_freq.windows.ll"} // json/tree's JavaScript where freq's was node's, archived (ADR 0223)
	swapped := 0
	for i, f := range files {
		b, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			t.Fatal(err)
		}
		text := string(b)
		renamed := permute(text, uint64(i+1))
		if renamed == text {
			t.Fatalf("%s: the permutation renamed nothing", f)
		}
		if !alphaEqual(f, text, renamed) {
			t.Errorf("%s: a renaming of its value names is not read as one", f)
		}
		if s, ok := swap(f, text); ok {
			swapped++
			if alphaEqual(f, text, permute(s, uint64(i+7))) {
				t.Errorf("%s: two operands swapped behind a renaming read as the same program", f)
			}
		}
	}
	if swapped < 3 {
		t.Fatalf("only %d files had a subtraction to swap, so the swap is hardly witnessed", swapped)
	}
	lit := func(s string) string { return "func F() { v1 := 2; fmt.Println(" + s + ", v1) }" }
	if alphaEqual("x.go", lit(`"v1"`), lit(`"v2"`)) || alphaEqual("x.ll", `@s = constant [3 x i8] c"%d\00"`, `@s = constant [3 x i8] c"%e\00"`) {
		t.Errorf("a string literal's contents were renamed as names")
	}
	// the literal holds an escaped quote and a name-shaped run; the code's v1 renamed to v9 is a renaming, the literal kept
	if !alphaEqual("x.go", `func F() { v1 := 2; fmt.Println("a\"v1", v1) }`, `func F() { v9 := 2; fmt.Println("a\"v1", v9) }`) {
		t.Errorf("an escaped quote ended a literal early")
	}

	PlantAlphaForgetsWhich = true
	defer func() { PlantAlphaForgetsWhich = false }()
	b, _ := os.ReadFile(filepath.Join(dir, files[4]))
	if s, ok := swap(files[4], string(b)); !ok || !alphaEqual(files[4], string(b), s) {
		t.Errorf("PlantAlphaForgetsWhich: the swap is still told apart, so this test cannot see the fault")
	}
}
