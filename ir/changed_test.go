package ir

import (
	"fmt"
	"github.com/hamzamez/oroboros/planted"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// A CLAIM CHANGED IS REFUSED OR TRUE (carried-research §5 step 4). A program of the corpus is proven, its claims and what they lean on written by someone; with one number, relation or connective of one of them changed, most are false, and by little, which random ones seldom are. Which are is not asked:
// what is still accepted is run, and each claim in it is to be true at every run, with every value in its interval and every premise of every proof.

// changes are what one part of a claim is changed to.
var changes = map[string][]string{
	"<=": {"<", "==", ">="}, "<": {"<=", "!="}, ">=": {">", "==", "<="}, ">": {">=", "!="}, "==": {"<=", ">=", "!="}, "!=": {"==", "<"},
	"&&": {"||"}, "||": {"&&"}, "⇒": {"&&"}, "∀": {"∃"}, "∃": {"∀"}, "+": {"-"}, "-": {"+"},
}

var claimPart = regexp.MustCompile(`<=|>=|==|!=|&&|\|\||⇒|∀|∃|->|\.\.|[<>]|[-+]|\b\d+\b`)

// claimSpans are where a program's text says a claim: from its word to the end of what it says.
func claimSpans(src string) (out [][2]int) {
	word := regexp.MustCompile(`\b(assert|ensure|invariant|where)\b`)
	code := regexp.MustCompile(`//[^\n]*`).ReplaceAllStringFunc(src, func(c string) string { return strings.Repeat(" ", len(c)) })
	for _, m := range word.FindAllStringIndex(code, -1) {
		depth, end := 0, len(code)
		for i := m[1]; i < len(code); i++ {
			switch c := code[i]; {
			case c == '(' || c == '[':
				depth++
			case c == ')' || c == ']':
				depth--
			case c == '{' && depth == 0, c == ';' && depth == 0, depth < 0:
				end = i
			case c == '\n' && depth == 0 && !regexp.MustCompile(`(&&|\|\||⇒|,|:)\s*$`).MatchString(code[m[1]:i]) && !regexp.MustCompile(`^\s*(&&|\|\||⇒)`).MatchString(code[i:min(i+60, len(code))]):
				end = i
			}
			if end == i {
				break
			}
		}
		out = append(out, [2]int{m[1], end})
	}
	return out
}

// changed is src with one part of one claim changed, and what was.
func changed(r *rand.Rand, src string) (string, string) {
	var parts [][2]int
	for _, s := range claimSpans(src) {
		for _, m := range claimPart.FindAllStringIndex(src[s[0]:s[1]], -1) {
			if p := src[s[0]+m[0] : s[0]+m[1]]; p != "->" && p != ".." {
				parts = append(parts, [2]int{s[0] + m[0], s[0] + m[1]})
			}
		}
	}
	if len(parts) == 0 {
		return "", ""
	}
	at := parts[r.Intn(len(parts))]
	was := src[at[0]:at[1]]
	to := ""
	if n, err := strconv.Atoi(was); err == nil {
		to = strconv.Itoa([]int{n + 1, max(n-1, 0), 2 * n, 0}[r.Intn(4)])
	} else if cs := changes[was]; len(cs) > 0 {
		to = cs[r.Intn(len(cs))]
	}
	if to == was || to == "" {
		return "", ""
	}
	line := 1 + strings.Count(src[:at[0]], "\n")
	return src[:at[0]] + to + src[at[1]:], fmt.Sprintf("line %d, %q to %q", line, was, to)
}

// changedRuns makes n changes to the corpus and runs what is accepted.
func changedRuns(t *testing.T, r *rand.Rand, n int, by time.Time) (tried, accepted, runs, points int, bad []string) {
	t.Helper()
	type seed struct{ name, src string }
	small, err := os.ReadFile("testdata/claims.txt")
	if err != nil {
		t.Fatal(err)
	}
	var seeds, large []seed
	for i, p := range strings.Split(string(small), "\n===\n")[1:] {
		seeds = append(seeds, seed{fmt.Sprintf("claims.txt's %d", i+1), p + "\n"})
	}
	files, _ := filepath.Glob("../examples/logic/*.oro")
	more, _ := filepath.Glob("../gauntlet/differential/cases/*.oro")
	for k, f := range append(files, more...) { // those that claim something
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if k < len(files) || strings.Contains(string(src), "assert ") || strings.Contains(string(src), "invariant ") || strings.Contains(string(src), "ensure ") {
			large = append(large, seed{filepath.Base(f), string(src)})
		}
	}
	if len(seeds) < 50 || len(large) < 10 {
		t.Fatalf("%d small programs and %d large that claim anything", len(seeds), len(large))
	}
	dir := t.TempDir()
	for tried < n && (time.Now().Before(by) || tried < 12) { // a few whatever the machine is doing, or a loaded one sees nothing
		from := seeds // a refusal is the prover's whole effort, seconds for a large program, so the small ones are asked, and one in thirty of the large
		if r.Intn(30) == 0 {
			from = large
		}
		s := from[r.Intn(len(from))]
		text, what := changed(r, s.src)
		if text == "" {
			continue
		}
		tried++
		p := filepath.Join(dir, "p.oro")
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		// what takes long is said while it does: a run ended by its time limit named neither its seed nor its program (guardbounds-2026-12-30)
		late := time.AfterFunc(time.Minute, func() { fmt.Fprintf(os.Stderr, "%s, %s: over a minute\n", s.name, what) })
		o, err := runFacts(t, p, "go", 25, r.Int63())
		late.Stop()
		if err != nil {
			continue
		}
		accepted, runs, points = accepted+1, runs+o.runs, points+o.points
		if len(o.bad) > 0 {
			bad = append(bad, fmt.Sprintf("%s, %s: %s", s.name, what, o.bad[0]))
		}
	}
	return
}

func TestAClaimChangedIsRefusedOrTrue(t *testing.T) {
	n, by := planted.Sample(60), time.Now().Add(90*time.Second)
	if v, _ := strconv.Atoi(os.Getenv("ORO_CHANGED")); v > 0 { // many: ORO_CHANGED=5000
		n, by = v, time.Now().Add(6*time.Minute)
	}
	seed := planted.Seed(t)
	tried, accepted, runs, points, bad := changedRuns(t, rand.New(rand.NewSource(seed)), n, by)
	for i, b := range bad {
		if i < 8 {
			t.Errorf("accepted, and false: %s", b)
		}
	}
	t.Logf("seed %d: %d claims changed, %d accepted, %d runs, %d claims asked", seed, tried, accepted, runs, points)
	if tried < 2 || accepted == tried { // few are tried in the time there is where the machine is busy, and what was tried was asked (csvcut-2026-12-19)
		t.Errorf("of %d changes %d are accepted: the test sees nothing", tried, accepted)
	}
	// the first it found (claims-2026-12-14): one <= of a proven program made ==, accepted while an invariant was its own proof on entry
	p := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(p, []byte("fn up(n ∈ 0..1000) (r ∈ Int) ensure r == n { loop i = 0 invariant i == n { i >= n -> i; else -> again(i + 1) } }\nexport fn f(a ∈ 0..9, b ∈ 0..99) (Int) { up(a) + up(b) }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runFacts(t, p, "go", 25, 1); err == nil {
		t.Error("an invariant i == n of an i from 0 and any n is accepted")
	}
	PlantClaimEnds = true
	o, err := runFacts(t, p, "go", 25, 1)
	PlantClaimEnds = false
	if err != nil || len(o.bad) == 0 {
		t.Errorf("with the fault that let it through, its run is to show it false: %v, %v", err, o.bad)
	}
}
