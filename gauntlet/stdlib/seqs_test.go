package stdlib

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// A SEQUENCE IS ITS APPLICATION (assessment-2026-11-28 §4, 1A). Go's iter.Seq[V] is
// the function type (V → Bool) → (), so a host function F : S → Seq[V] is, by the
// exponential law, S × (V → Bool) → (), declared so by hand:
//
//	fn F(s ∈ S, yield ∈ fn(v ∈ V) (Bool) ordered) (Any) { host stmt "pkg.F(${s})(${yield})" }
//
// The survey generates no function of a Seq, so the manifest's line is the host's
// account of it, as of a variadic.
//
// A HOST FUNCTION AS A VALUE IS A CONSTANT OF ITS HOST TYPE (2A): a declaration of
// no argument whose template names the function and whose result is the named
// function type of the manifest with the function's own signature.

// seqSentence is the evidence that a yield is `ordered`: iter.Seq's documentation.
const seqSentence = "When called as seq(yield), seq calls yield(v) for each value v in the sequence, stopping early if yield returns false."

// PlantSeqUnchecked accepts any declaration of a sequence or of a function as a
// value (the mistakes of strings, bytes and bufio).
var PlantSeqUnchecked bool

type goSig struct{ args, results string }

var (
	sigsOnce  sync.Once
	funcSigs  map[string]goSig // "strings.Lines" → its signature's text
	typeFuncs map[string]goSig // "bufio.SplitFunc" → the named function type's
	goHand    *emit.Target
)

func manifestSigs() {
	sigsOnce.Do(func() {
		funcSigs, typeFuncs = map[string]goSig{}, map[string]goSig{}
		goHand, _ = emit.LoadTarget(filepath.Join(root, "targets", "go"))
		out, err := exec.Command("go", "env", "GOROOT").Output()
		if err != nil {
			return
		}
		files, _ := filepath.Glob(filepath.Join(strings.TrimSpace(string(out)), "api", "go1*.txt"))
		fn := regexp.MustCompile(`^pkg ([^, ]+), func (\w+)\(`)
		ty := regexp.MustCompile(`^pkg ([^, ]+), type (\w+) func\(`)
		issue := regexp.MustCompile(` #\d+$`)
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			for _, line := range strings.Split(string(b), "\n") {
				line = issue.ReplaceAllString(strings.TrimSpace(line), "")
				into, m := funcSigs, fn.FindStringSubmatch(line)
				if m == nil {
					into, m = typeFuncs, ty.FindStringSubmatch(line)
				}
				if m == nil {
					continue
				}
				// the signature begins at the match's own last parenthesis
				args, res := splitSig(line[len(m[0])-1:])
				into[m[1]+"."+m[2]] = goSig{args, res}
			}
		}
	})
}

// splitSig splits "(a, b) (c, d)" at the first list's closing parenthesis.
func splitSig(s string) (args, res string) {
	depth := 0
	for i, c := range s {
		switch c {
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				return s[1:i], strings.TrimSpace(s[i+1:])
			}
		}
	}
	return s, ""
}

// topList splits a comma-separated list at its own level.
func topList(s string) []string {
	var out []string
	depth, from := 0, 0
	for i, c := range s {
		switch c {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, strings.TrimSpace(s[from:i]))
				from = i + 1
			}
		}
	}
	if t := strings.TrimSpace(s[from:]); t != "" {
		out = append(out, t)
	}
	return out
}

// isSeq says a declaration is written as a sequence applied to its last argument.
func isSeq(p emit.Prim) bool {
	return len(p.Args) > 0 && strings.HasPrefix(p.Args[len(p.Args)-1], emit.CallbackPrefix) &&
		strings.HasSuffix(numbered(p.Form), fmt.Sprintf(")(%%%d)", len(p.Args)))
}

// numbered spells a template's holes by their numbers: one whose arguments stand
// in order is held with %s for each.
func numbered(form string) string {
	for n := 1; strings.Contains(form, "%s"); n++ {
		form = strings.Replace(form, "%s", fmt.Sprintf("%%%d", n), 1)
	}
	return strings.TrimSpace(form)
}

// agreeSeq checks a sequence's declaration against the manifest: the template the
// function applied to its arguments and then to the yield, the arguments the
// function's, a predicate a callback, and the yield's claim (V) (Bool) `ordered`.
func agreeSeq(module, name string, h emit.Prim, hres func(string) string) error {
	if err, is := agreeMethodSeq(module, name, h, hres); is { // a method's (hostforms_test.go)
		return err
	}
	manifestSigs()
	pkg := strings.TrimPrefix(module, "go/")
	base := pathBase(pkg)
	sig, ok := funcSigs[pkg+"."+name]
	v, seq := strings.CutPrefix(sig.results, "iter.Seq[")
	if !ok || !seq || !strings.HasSuffix(v, "]") {
		return fmt.Errorf("%s is declared as a sequence, and the host's %s.%s answers %q", name, base, name, sig.results)
	}
	if PlantSeqUnchecked {
		return nil
	}
	v = strings.TrimSuffix(v, "]")
	args := topList(sig.args)
	if len(h.Args) != len(args)+1 {
		return fmt.Errorf("%s takes %d argument(s) and a yield by hand, and %d on the host", name, len(h.Args)-1, len(args))
	}
	var holes []string
	for i, a := range args {
		holes = append(holes, fmt.Sprintf("%%%d", i+1))
		if strings.HasPrefix(a, "func(") {
			if !strings.HasPrefix(h.Args[i], emit.CallbackPrefix) {
				return fmt.Errorf("%s: argument %d is a function on the host and %q by hand", name, i+1, h.Args[i])
			}
			continue
		}
		if want := goToHandIn(base, a); hres(h.Args[i]) != want {
			return fmt.Errorf("%s: argument %d is %q by hand and %q on the host", name, i+1, h.Args[i], want)
		}
	}
	if want := fmt.Sprintf("%s.%s(%s)(%%%d)", base, name, strings.Join(holes, ", "), len(h.Args)); numbered(h.Form) != want {
		return fmt.Errorf("%s: the template %q is not %s", name, h.Form, want)
	}
	if h.Kind != "stmt" {
		return fmt.Errorf("%s: a sequence's application has no result, and is declared %s", name, h.Kind)
	}
	q := strings.TrimPrefix(h.Args[len(h.Args)-1], emit.CallbackPrefix)
	d, c, ok := goHand.CallbackDecl(q)
	if !ok || len(d.Params) != 1 || hres(d.Params[0]) != goToHandIn(base, v) || d.Result != "bool" || !c.Ordered {
		return fmt.Errorf("%s: the yield's claim %s is not (v ∈ %s) (Bool) ordered", name, q, goToHandIn(base, v))
	}
	return nil
}

// agreeFuncValue checks a host function declared as a value: the template its
// name, the result's host type a named function type of its own signature.
func agreeFuncValue(module, name string, h emit.Prim, hres func(string) string) error {
	manifestSigs()
	pkg := strings.TrimPrefix(module, "go/")
	base := pathBase(pkg)
	f, ok := funcSigs[pkg+"."+name]
	if !ok {
		return fmt.Errorf("%s is declared as a value, and the host has no function of that name", name)
	}
	if PlantSeqUnchecked {
		return nil
	}
	if h.Form != base+"."+name {
		return fmt.Errorf("%s is a function as a value, and its template is %q, not %s.%s", name, h.Form, base, name)
	}
	ty := hres(resultsOf(h)[0])
	t, ok := typeFuncs[strings.TrimSuffix(pkg, base)+ty]
	if !ok || t != f {
		return fmt.Errorf("%s has the signature (%s) %s, and is declared a %s, whose is (%s) %s", name, f.args, f.results, ty, t.args, t.results)
	}
	return nil
}

// THE RULE CAN REFUSE (its planted fault): Lines applied to another sequence, and
// ScanWords naming another function, are refused; unchecked, both are accepted.
func TestASequenceIsItsApplication(t *testing.T) {
	manifestSigs()
	id := realization(goHand)
	lines, words := goHand.Prims.At("go/strings.Lines"), goHand.Prims.At("go/bufio.ScanWords")
	if err := agreeSeq("go/strings", "Lines", lines, id); err != nil {
		t.Fatal(err)
	}
	if err := agreeFuncValue("go/bufio", "ScanWords", words, id); err != nil {
		t.Fatal(err)
	}
	lines.Form = "strings.FieldsSeq(%s)(%s)"
	words.Form = "bufio.NewScanner"
	if agreeSeq("go/strings", "Lines", lines, id) == nil || agreeFuncValue("go/bufio", "ScanWords", words, id) == nil {
		t.Error("a template naming another function was accepted")
	}
	PlantSeqUnchecked = true
	defer func() { PlantSeqUnchecked = false }()
	if agreeSeq("go/strings", "Lines", lines, id) != nil || agreeFuncValue("go/bufio", "ScanWords", words, id) != nil {
		t.Error("unchecked, a wrong template should be accepted, so the test can fail")
	}
}
