package build

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"
	"testing"
)

// examples/text/rxinfo.oro FINDS A PATTERN'S LEAST MATCH as a shortest path in its compiled graph (golib-text-2026-12-22). It is asked of the matcher instead: over the
// letters a and b, the least length of a text Go's regexp matches whole, every text up to a length tried.
func TestRxinfoFindsTheLeastMatch(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "text/rxinfo.oro")
	const longest = 9
	var texts []string
	for n, last := 0, []string{""}; n <= longest; n++ {
		texts = append(texts, last...)
		var next []string
		for _, s := range last {
			next = append(next, s+"a", s+"b")
		}
		last = next
	}
	r := rand.New(rand.NewPCG(7, 11))
	var pattern func(depth int) string
	pattern = func(depth int) string {
		if depth == 0 {
			return []string{"a", "b", "ab", "[ab]", ".", "(?i)A", `[^\x00-\x{10FFFF}]`, ""}[r.IntN(8)]
		}
		x, y := pattern(depth-1), pattern(depth-1)
		return []string{x + y, "(" + x + "|" + y + ")", "(?:" + x + ")*", "(?:" + x + ")+", "(?:" + x + ")?", fmt.Sprintf("(?:%s){%d,%d}", x, r.IntN(3), 2+r.IntN(2))}[r.IntN(6)]
	}
	patterns := []string{"", "a", "aabb", `(foo|quux)-?\d{2,}`, "[^ab]"}
	for range 300 {
		patterns = append(patterns, pattern(1+r.IntN(3)))
	}
	out, says, code := ranOver(t, exe, "", patterns...)
	if code != 0 || says != "" {
		t.Fatalf("status %d, %s", code, says)
	}
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) != len(patterns) {
		t.Fatalf("%d lines for %d patterns", len(lines), len(patterns))
	}
	found, never := 0, 0
	for i, p := range patterns {
		re := regexp.MustCompile(p)
		whole := regexp.MustCompile(`\A(?:` + p + `)\z`)
		want := ""
		for _, s := range texts {
			if whole.MatchString(s) {
				want, found = fmt.Sprint(len(s)), found+1
				break
			}
		}
		f := strings.Split(lines[i], "\t")
		got := strings.TrimPrefix(f[1], "least ")
		if want == "" { // none so short of these letters: longer, never, or of other letters
			if got == "never" {
				never++
			} else if n := 0; !strings.ContainsAny(p, `\^`) || strings.Contains(p, "x{10") {
				if fmt.Sscan(got, &n); n <= longest {
					t.Errorf("%q: least %s, and Go matches no text of a and b of %d or fewer", p, got, longest)
				}
			}
		} else if got != want {
			t.Errorf("%q: least %s, want %s", p, got, want)
		}
		if g := fmt.Sprintf("groups %d", re.NumSubexp()); f[0] != p || f[3] != g {
			t.Errorf("%q: %q, want %s", p, lines[i], g)
		}
		prefix, complete := re.LiteralPrefix()
		if w := fmt.Sprintf("prefix %s%q", map[bool]string{true: "="}[complete], prefix); (prefix != "") != (len(f) > 4) || prefix != "" && f[4] != w {
			t.Errorf("%q: %q, want %s", p, lines[i], w)
		}
	}
	if found < 100 || never < 5 {
		t.Errorf("%d patterns with a match and %d with none: too few to ask", found, never)
	}
	if f := strings.Split(lines[3], "\t"); f[1] != "least 5" {
		t.Errorf("the example's line is %q", lines[3])
	}
	if _, says, code := ranOver(t, exe, "", "a**", "a"); code != 1 || !strings.Contains(says, "invalid nested repetition") {
		t.Errorf("a text that is no pattern: status %d, %q", code, says)
	}
	if _, says, code := ranOver(t, exe, "", "(?:(?:a{10}){10}){9}"); code != 0 || says != "" {
		t.Errorf("a wide pattern: status %d, %q", code, says)
	}
}
