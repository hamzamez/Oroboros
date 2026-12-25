package gen

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// NO PROGRAM OF HOST CALLS REACHES THE VERIFIER (reach-2026-12-21): random programs of a fresh seed, Go's declared functions of
// strings, bytes, strconv and unicode/utf8 and the language's text operations put together regardless of type, each refused while it
// is staged, in the program's words, or accepted; never refused by the verifier's own (W5, "does not verify") nor crashed. 150 a run,
// ORO_REACH=n for more; 4,000 found three, all one kind (a value the host made given for a set of the language's), and 2,000 after
// none; its first run from scratch found a fourth, a String and a host's text at ==. The shapes found are drawn first every run; with their rule planted off the harness is to report them, so it can fail.
func TestNoProgramOfHostCallsReachesTheVerifier(t *testing.T) {
	planted.Beside(t)
	n := 150
	if s := os.Getenv("ORO_REACH"); s != "" {
		n, _ = strconv.Atoi(s)
	}
	tg, err := emit.LoadTarget("../../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	mods := map[string]string{"go/strings": "strings", "go/bytes": "bytes", "go/strconv": "strconv", "go/unicode/utf8": "utf8"}
	type fn struct {
		call  string
		arity int
	}
	var fns []fn
	for q, p := range tg.Prims.All() {
		i := strings.LastIndex(q, ".")
		if i < 0 {
			continue
		}
		alias, ok := mods[q[:i]]
		if !ok || len(p.Args) == 0 || len(p.Args) > 3 || p.Variadic || strings.Contains(strings.Join(p.Args, " "), "callback") {
			continue
		}
		fns = append(fns, fn{alias + "." + q[i+1:], len(p.Args)})
	}
	sort.Slice(fns, func(i, j int) bool { return fns[i].call < fns[j].call })
	if len(fns) < 50 {
		t.Fatalf("%d functions drawn from: the search reads too few", len(fns))
	}
	lang := []fn{{"go.text", 1}, {"utf8_encode", 1}, {"len", 1}, {"string_of", 1}, {"#++", 2}, {"#+", 2}, {"#==", 2}}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	var term func(d int) string
	term = func(d int) string {
		if d == 0 || r.Intn(4) == 0 {
			return []string{`"ab"`, `""`, "3", "0", "array { 104, 105 }", "array { }", "s", "t", "k", "args[0]", "true"}[r.Intn(11)]
		}
		f := fns[r.Intn(len(fns))]
		if r.Intn(3) == 0 {
			f = lang[r.Intn(len(lang))]
		}
		if strings.HasPrefix(f.call, "#") {
			return "(" + term(d-1) + " " + f.call[1:] + " " + term(d-1) + ")"
		}
		as := make([]string, f.arity)
		for i := range as {
			as[i] = term(d - 1)
		}
		return f.call + "(" + strings.Join(as, ", ") + ")"
	}
	found := []string{"utf8.FullRune(args[0])", "bytes.NewReader(bytes.NewReader(array { }))", "go.text(bytes.ToUpper(t))", "utf8_encode(args[0])",
		"(s == go.value(args[0]))",                                                  // found by this test's first run from scratch: a String and a host's value at ==
		"(args[0] == (s == \"ab\"))",                                                // found by a run of 2026-12-24: a host's text and a truth value
		"(go.value(args[0]) == strings.ToLower(s))",                                 // found by a run of 2026-12-21: the same, the String a host call's answer
		"(s ++ if k == 1 { args[0] } else { strings.ToLower(s) })",                  // found by a page, 2026-12-24: the join of the two
		"(s == args[0])", "(args[0] == strings.ToLower(s))", "(args[0] == args[0])"} // the host's text and ours, compared since 2026-12-24
	dir, err := os.MkdirTemp(".", "reachtest")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	reached := func(e string) string {
		src := "use go\nuse go/os\nuse go/fmt\nuse go/strings\nuse go/bytes\nuse go/strconv\nuse go/unicode/utf8\n\n" +
			"export fn main() {\n    args = os.Args()\n    s = \"xy\"\n    t = array { 1, 2 }\n    k = len(args)\n" +
			"    if len(args) > 0 { ignore(fmt.Println(" + e + ")) } else { () }\n}\n"
		p := filepath.Join(dir, "p.oro")
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		var err error
		func() {
			defer func() {
				if x := recover(); x != nil {
					err = fmt.Errorf("a crash: %v", x)
				}
			}()
			err = run("../../targets", p, "go", filepath.Join(dir, "p.go"), "", "../../lib", false, "")
		}()
		if err != nil && (strings.Contains(err.Error(), "does not verify") || strings.Contains(err.Error(), "a crash")) {
			return firstLine(err.Error())
		}
		return ""
	}
	counts := map[string]int{}
	for i := 0; i < n+len(found); i++ {
		e := ""
		if i < len(found) {
			e = found[i]
		} else {
			e = term(3)
		}
		if why := reached(e); why != "" {
			t.Errorf("seed %d: %s reaches the verifier: %s", seed, e, why)
			counts["reached"]++
		} else {
			counts["refused or accepted"]++
		}
	}
	t.Logf("seed %d, %d programs over %d functions: %v", seed, n+len(found), len(fns), counts)
	if planted.Due(t) {
		for _, c := range []struct {
			plant *bool
			e     string
		}{{&eval.PlantHostMadeAtHostsAlone, found[1]}, {&eval.PlantHostTextEqualsString, found[4]}, {&eval.PlantHostBesideAnySort, found[5]}, {&eval.PlantHostTextBesideHostString, found[6]}, {&eval.PlantJoinOfTwoTextsForgotten, found[7]}} {
			*c.plant, ir.PlantKindsLeftToTheVerifier, eval.PlantKindLeftUnasked = true, true, true // the rule of every value's kind, asked of the IR, sees some of these too
			why := reached(c.e)
			*c.plant, ir.PlantKindsLeftToTheVerifier, eval.PlantKindLeftUnasked = false, false, false
			if why == "" {
				t.Errorf("with its rule planted off, %s reaches nothing: the search cannot see the verifier", c.e)
			}
		}
	}
}
