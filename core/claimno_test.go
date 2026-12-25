package core

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// numberedIn is each claim of a program that has a number, by its line and what it is on, each number once.
func numberedIn(src, path string) (out []string, byKind map[ClaimKind]int, err error) {
	fs, err := ReadEntry(src, path)
	if err != nil {
		return nil, nil, err
	}
	byKind, seen := map[ClaimKind]int{}, map[int64]bool{}
	for _, f := range fs {
		for _, w := range f.Claims {
			if w.No == 0 || seen[w.No] {
				continue
			}
			seen[w.No] = true
			byKind[w.Kind]++
			out = append(out, fmt.Sprintf("%d %s: %s", w.Line, w.Def, w.Says()))
		}
	}
	return out, byKind, nil
}

// EVERY CLAIM WRITTEN HAS A NUMBER, given by the syntax alone (ADR 0294; claimno.go): each place the grammar lets a claim stand, one to a line; and in every program of the repository as
// many assertions, invariants and `out` sets as the words are written, counted by the lexer, which knows no tree.
func TestEveryClaimWrittenHasANumber(t *testing.T) {
	const src = `cap ∈ 0..9 = 7
fn f(
    x ∈ 0..9,
    b ∈ Array(0..255) inout,
    g ∈ fn(u ∈ 0..9) (0..9) pure,
    untyped,
)
    (r ∈ 0..9)
    where x < len(b)
    ensure r <= x
{
    n ∈ 0..9 = x
    assert n < 10
    h = fn(m ∈ 0..3) (0..4) {
        m + 1
    }
    loop i = 0 invariant i <= n {
        i >= n -> h(1)
        else -> again(i + 1)
    }
}
fn p(s ∈ 0..9) () receive 0..5 {
    ()
}
`
	want := []string{"1 cap: the claim on cap", "2 f: the set of its parameter x", "2 f: the set of its parameter b", "2 f: the set of its parameter g", "2 f: its result's set", "9 f: its `where`",
		"10 f: its `ensure`", "12 f: the claim on n", "13 f: an `assert`", "14 f: the set of its parameter m", "14 f: its result's set", "17 f: a loop's `invariant`",
		"22 p: the set of its parameter s", "22 p: its result's set", "22 p: its `receive`"}
	ask := func() []string {
		got, _, err := numberedIn(src, "p.oro")
		if err != nil {
			t.Fatal(err)
		}
		slices.Sort(got)
		return got
	}
	slices.Sort(want)
	if got := ask(); !slices.Equal(got, want) {
		t.Errorf("the claims numbered are\n%s\nand those written\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	words := map[string]ClaimKind{"assert": ClaimOfAssert, "invariant": ClaimOfInvariant, "out": ClaimOfOut}
	files, found := 0, 0
	for _, path := range corpusFiles(t) {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		s, slash := string(b), filepath.ToSlash(path)
		if strings.Contains(slash, "/targets/") || strings.HasSuffix(slash, "emit/lang-facts.oro") || IsFragment(s) {
			continue
		}
		toks, err := lex(s)
		if err != nil {
			continue
		}
		_, kinds, err := numberedIn(s, path)
		if err != nil {
			continue
		}
		files++
		for w, k := range words {
			n := 0
			for i, tk := range toks {
				if tk.kind != tIdent || tk.text != w {
					continue
				}
				if next := toks[i+1]; k == ClaimOfOut && !(next.kind == tIdent && !next.nl && next.text != "inout") { // a variable of that name
					continue
				}
				n++
			}
			if found += n; n != kinds[k] {
				t.Errorf("%s writes %d × `%s`, and %d of them have a number", slash, n, w, kinds[k])
			}
		}
	}
	if files < 200 || found < 100 {
		t.Errorf("%d programs and %d words: the corpus has more", files, found)
	}
	if !planted.Due(t) {
		return
	}
	PlantClaimsUnnumbered = true
	defer func() { PlantClaimsUnnumbered = false }()
	if got := ask(); len(got) != 0 {
		t.Errorf("with no claim numbered, this test counts %d", len(got))
	}
}
