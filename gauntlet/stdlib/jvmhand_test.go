package stdlib

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// THE JVM'S HAND DECLARATIONS ARE THE HOST'S (ADR 0022, 0221; fraghost-research §1). A declaration under targets/java at a
// host's path (module java/java/io/PrintStream for java.io.PrintStream) is compared with the JVM survey's reflection of the
// same class (gauntlet/stdlib/jvm.go over jdk/Dump.java). Java overloads a name and the survey numbers the members
// (write, write2, write3), so a hand declaration's symbol is ours and a member's identity is its descriptor: it is matched
// to the survey's declaration calling the same member, `%s.write(%s, %s, %s)`, with as many parameters, and then agrees
// position by position:
//
//   - a host type by its host spelling (`java/java/io.PrintStream` and the survey's `java-io-PrintStream` are both
//     java.io.PrintStream);
//   - an integer range inside the host's (a narrower parameter is a stronger precondition, a narrower result the person's
//     reading of the body, as on Go);
//   - a table by its element's carrier: byte[] holds -128..127 and 0..255 under two readings of one bit pattern
//     (targets/java/java.oro, ADR 0083), so a byte table is either set;
//   - an Option of a reference type at the host's type of it, null its niche (ADR 0164): the hand's stronger reading;
//   - a declaration marked `throws` (ADR 0222) by its call alone, its value against the host's result: the run around it
//     is the target's, and the error is what the host throws.
var jvmHand = []struct {
	file    string            // the survey's file, by the package's path
	modules []string          // the hand modules checked against it
	exempt  map[string]string // "module.name": why the survey lacks it
}{
	{"java/io.oro", []string{"java/java/io/PrintStream"}, nil},
	{"java/nio/file.oro", []string{"java/java/nio/file", "java/java/nio/file/Path", "java/java/nio/file/Files"}, nil},
	{"java/lang.oro", []string{"java/java/lang/System"}, map[string]string{
		"java/java/lang/System.out": "a static FIELD; the survey reflects methods and constructors",
	}},
}

func TestJVMHandDeclarationsAreTheHosts(t *testing.T) {
	s := surveyOf(t, "jvm")
	handTg, err := emit.LoadTarget(filepath.Join(root, "targets", "java"))
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	applied := map[string]bool{}
	for _, e := range jvmHand {
		hostTg, err := jvmSurveyTarget(t, filepath.Join(s.runs[0].emit, filepath.FromSlash(e.file)))
		if err != nil {
			t.Fatalf("the JVM survey's %s: %v", e.file, err)
		}
		for _, m := range e.modules {
			// A MODULE'S SETS AND THEIR AXIOMS: each hand set the host's class of that name, each `axiom T ⊆ S` one of the
			// host's own edges for that class (the survey states every supertype of a class, its closure)
			sets := 0
			for _, err := range jvmSetsAgree(m, handTg, hostTg) {
				t.Error(err)
			}
			for q := range handTg.Types {
				if strings.HasPrefix(q, m+".") && !strings.Contains(strings.TrimPrefix(q, m+"."), ".") {
					sets++
				}
			}
			checked += sets
			hand, host := modulePrims(handTg, m), modulePrims(hostTg, m)
			if len(hand) == 0 && sets > 0 {
				continue // a module of sets alone
			}
			if len(hand) == 0 || len(host) == 0 {
				t.Fatalf("%s: %d declared by hand, %d by the survey: nothing is checked", m, len(hand), len(host))
			}
			for _, err := range jvmAgreeAll(m, hand, host, handTg, hostTg, e.exempt) {
				t.Error(err)
			}
			// A CHECK REFUSES SOMETHING FALSE BEFORE IT IS TRUSTED: each mistake, made in a copy of the hand declarations,
			// is found
			for what, mistake := range jvmMistakes {
				bad := map[string]emit.Prim{}
				for n, p := range hand {
					bad[n] = p
				}
				if !mistake(bad) {
					continue // the mistake has no subject in this module
				}
				applied[what] = true
				if len(jvmAgreeAll(m, bad, host, handTg, hostTg, e.exempt)) == 0 {
					t.Errorf("%s: %s passes the check", m, what)
				}
			}
			checked += len(hand)
		}
	}
	if checked == 0 {
		t.Fatal("no hand declaration checked")
	}
	// THE SETS' CHECK REFUSES A FALSE ONE FIRST: an axiom the host does not state, and a class it lacks, each added to the
	// loaded hand target and taken out again
	fileTg, err := jvmSurveyTarget(t, filepath.Join(s.runs[0].emit, "java", "nio", "file.oro"))
	if err != nil {
		t.Fatal(err)
	}
	const m = "java/java/nio/file"
	q := m + ".NoSuchFileException"
	saved := handTg.Implements[q]
	handTg.Implements[q] = append(append([]string(nil), saved...), m+".Path")
	if len(jvmSetsAgree(m, handTg, fileTg)) == 0 {
		t.Errorf("a false axiom, NoSuchFileException ⊆ Path, passes the check")
	}
	handTg.Implements[q] = saved
	handTg.Types[m+".Bogus"] = "java.nio.file.BogusException"
	if len(jvmSetsAgree(m, handTg, fileTg)) == 0 {
		t.Errorf("a class the host lacks passes the check")
	}
	delete(handTg.Types, m+".Bogus")
	if errs := jvmSetsAgree(m, handTg, fileTg); len(errs) != 0 {
		t.Errorf("restored, the sets should agree: %v", errs)
	}
	for what := range jvmMistakes {
		if !applied[what] {
			t.Errorf("the mistake %q fits no declaration, so the check is never shown to refuse it", what)
		}
	}
}

// jvmSetsAgree: each set a module declares is a host class of the survey's, and each of its axioms an edge the survey states.
func jvmSetsAgree(module string, handTg, hostTg *emit.Target) []error {
	var errs []error
	byHost := map[string]string{} // a host class's qualified name → the survey's set
	for n, h := range hostTg.Types {
		byHost[jvmQualified(h)] = n
	}
	for _, q := range sortedTypes(handTg) {
		local, ok := strings.CutPrefix(q, module+".")
		if !ok || strings.Contains(local, ".") {
			continue
		}
		h := jvmQualified(handTg.Types[q])
		g, ok := byHost[h]
		if !ok {
			errs = append(errs, fmt.Errorf("%s is the host class %s, which the survey has no set for", q, h))
			continue
		}
		for _, sup := range handTg.Implements[q] {
			want := jvmQualified(handTg.Types[sup])
			found := false
			for _, gs := range hostTg.Implements[g] {
				found = found || jvmQualified(hostTg.Types[gs]) == want
			}
			if !found {
				errs = append(errs, fmt.Errorf("axiom %s ⊆ %s: the host's %s is no subtype of %s", q, sup, h, want))
			}
		}
	}
	return errs
}

// jvmQualified is a host class's name with java.lang's implicit import written out: `Exception` is java.lang.Exception.
func jvmQualified(h string) string {
	if h != "" && !strings.Contains(h, ".") && !strings.Contains(h, "[") && h[0] >= 'A' && h[0] <= 'Z' {
		return "java.lang." + h
	}
	return h
}

func sortedTypes(tg *emit.Target) []string {
	var ns []string
	for n := range tg.Types {
		ns = append(ns, n)
	}
	sort.Strings(ns)
	return ns
}

// jvmSurveyTarget is a survey file in a target of its own beside the JVM's base, targets/java/java.oro, which declares the
// language's sets (`bool` is `boolean`): the survey states facts about them (Boolean, the boxed bool, ⊆ Comparable), and a
// file alone declares none.
func jvmSurveyTarget(t *testing.T, file string) (*emit.Target, error) {
	dir := filepath.Join(t.TempDir(), "java")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	for src, dst := range map[string]string{filepath.Join(root, "targets", "java", "java.oro"): "java.oro", file: "survey.oro"} {
		b, err := os.ReadFile(src)
		if err != nil {
			return nil, err
		}
		// the base's sets, not its layers: a `glue` names a layer this temporary root has not (the layer of theories)
		b = regexp.MustCompile(`(?m)^glue .*$`).ReplaceAll(b, nil)
		if err := os.WriteFile(filepath.Join(dir, dst), b, 0o644); err != nil {
			return nil, err
		}
	}
	// and the host's double, whose axiom java.oro states: its set is of the layer's module `java`
	double := "module java {\n    pub set double = host \"double\"\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "double.oro"), []byte(double), 0o644); err != nil {
		return nil, err
	}
	return emit.LoadTarget(dir)
}

// jvmMistakes are false declarations the check must refuse, each applied to the first declaration it fits; false when none.
var jvmMistakes = map[string]func(m map[string]emit.Prim) bool{
	"a member the host lacks": func(m map[string]emit.Prim) bool {
		return first(m, func(n string, p emit.Prim) (emit.Prim, bool) {
			p.Form = strings.Replace(p.Form, "(", "Bogus(", 1)
			p.Call = strings.Replace(p.Call, "(", "Bogus(", 1)
			return p, strings.Contains(p.Form, "(")
		})
	},
	"a parameter wider than the host's": func(m map[string]emit.Prim) bool {
		return first(m, func(n string, p emit.Prim) (emit.Prim, bool) {
			for i, a := range p.Args {
				if strings.HasPrefix(a, "int ") {
					p.Args = append([]string(nil), p.Args...)
					p.Args[i] = "int 0 9223372036854775807"
					return p, true
				}
			}
			return p, false
		})
	},
	"a table where the host takes a string": func(m map[string]emit.Prim) bool {
		return first(m, func(n string, p emit.Prim) (emit.Prim, bool) {
			for i, a := range p.Args {
				if strings.HasPrefix(a, "array ") {
					p.Args = append([]string(nil), p.Args...)
					p.Args[i] = "string"
					return p, true
				}
			}
			return p, false
		})
	},
	"a parameter dropped": func(m map[string]emit.Prim) bool {
		return first(m, func(n string, p emit.Prim) (emit.Prim, bool) {
			if len(p.Args) < 2 {
				return p, false
			}
			p.Args = p.Args[:len(p.Args)-1]
			return p, true
		})
	},
	"a throwing call's value the host does not return": func(m map[string]emit.Prim) bool {
		return first(m, func(n string, p emit.Prim) (emit.Prim, bool) {
			if !p.Throws || len(p.Results) != 2 {
				return p, false
			}
			p.Results = []string{"string", p.Results[1]}
			return p, true
		})
	},
	"a name the survey lacks, not exempt": func(m map[string]emit.Prim) bool {
		for n, p := range m {
			m["bogus"+n] = emit.Prim{Name: p.Name, Kind: p.Kind, Form: "Bogus.member()", Result: p.Result}
			return true
		}
		return false
	},
}

func first(m map[string]emit.Prim, f func(string, emit.Prim) (emit.Prim, bool)) bool {
	var ns []string
	for n := range m {
		ns = append(ns, n)
	}
	sort.Strings(ns)
	for _, n := range ns {
		if p, ok := f(n, m[n]); ok {
			m[n] = p
			return true
		}
	}
	return false
}

// jvmAgreeAll matches each hand declaration to the survey's of the same member and arity, and judges them.
func jvmAgreeAll(module string, hand, host map[string]emit.Prim, handTg, hostTg *emit.Target, exempt map[string]string) []error {
	var errs []error
	var names []string
	for n := range hand {
		names = append(names, n)
	}
	sort.Strings(names)
	for q := range exempt {
		if n, ok := strings.CutPrefix(q, module+"."); ok {
			if _, has := hand[n]; !has {
				errs = append(errs, fmt.Errorf("%s is exempt (%s), and the hand file no longer declares it: the exemption is dead", q, exempt[q]))
			}
		}
	}
	for _, n := range names {
		if _, ok := exempt[module+"."+n]; ok {
			continue
		}
		h := hand[n]
		form := h.Form
		if h.Throws {
			form = h.Call // the call the target's run composes (ADR 0222)
		}
		var why []string
		matched := false
		for _, gn := range sortedKeys(host) {
			g := host[gn]
			if g.Form != form || len(g.Args) != len(h.Args) {
				continue
			}
			err := jvmAgree(h, g, handTg, hostTg)
			if err == nil {
				matched = true
				break
			}
			why = append(why, fmt.Sprintf("%s: %v", gn, err))
		}
		if !matched {
			if len(why) == 0 {
				errs = append(errs, fmt.Errorf("%s.%s calls %q, which the host has no member of %d parameters for", module, n, form, len(h.Args)))
			} else {
				errs = append(errs, fmt.Errorf("%s.%s disagrees with the host's %s", module, n, strings.Join(why, "; ")))
			}
		}
	}
	return errs
}

func sortedKeys(m map[string]emit.Prim) []string {
	var ns []string
	for n := range m {
		ns = append(ns, n)
	}
	sort.Strings(ns)
	return ns
}

func jvmAgree(h, g emit.Prim, handTg, hostTg *emit.Target) error {
	if h.Kind != g.Kind {
		return fmt.Errorf("a %s where the host's is a %s", h.Kind, g.Kind)
	}
	for i := range h.Args {
		if err := jvmSetAgrees(h.Args[i], g.Args[i], handTg, hostTg); err != nil {
			return fmt.Errorf("parameter %d: %v", i+1, err)
		}
	}
	if h.Throws {
		// a value and its error: the value is the host's result, the error what it throws (`error`, Exception)
		if len(h.Results) != 2 || h.Results[1] != "error" {
			return fmt.Errorf("it throws, and its results are %v, not a value and an error", h.Results)
		}
		if err := jvmSetAgrees(h.Results[0], g.Result, handTg, hostTg); err != nil {
			return fmt.Errorf("its value: %v", err)
		}
		return nil
	}
	if err := jvmSetAgrees(h.Result, g.Result, handTg, hostTg); err != nil {
		return fmt.Errorf("its result: %v", err)
	}
	return nil
}

// jvmSetAgrees: a hand set h where the host's is g.
func jvmSetAgrees(h, g string, handTg, hostTg *emit.Target) error {
	hf, gf := strings.Fields(h), strings.Fields(g)
	switch {
	case len(hf) == 0 || len(gf) == 0:
		if h == g {
			return nil
		}
	case hf[0] == "array" && gf[0] == "array":
		he, ge := strings.Join(hf[1:], " "), strings.Join(gf[1:], " ")
		if hc, gc := jvmCarrier(he, handTg), jvmCarrier(ge, hostTg); hc != "" && hc == gc {
			return nil
		}
		return jvmSetAgrees(he, ge, handTg, hostTg)
	case hf[0] == "int" && gf[0] == "int" && len(hf) == 3 && len(gf) == 3:
		hl, _ := strconv.ParseInt(hf[1], 10, 64)
		hh, _ := strconv.ParseInt(hf[2], 10, 64)
		gl, _ := strconv.ParseInt(gf[1], 10, 64)
		gh, _ := strconv.ParseInt(gf[2], 10, 64)
		if gl <= hl && hh <= gh {
			return nil
		}
		return fmt.Errorf("%s is not inside the host's %s", h, g)
	default:
		if hs, gs := jvmSpelling(h, handTg), jvmSpelling(g, hostTg); hs != "" && hs == gs {
			return nil
		}
	}
	return fmt.Errorf("%s where the host's is %s", h, g)
}

// jvmCarrier is the JVM type an element set is held in: an integer range by the target's ladder, else its spelling.
func jvmCarrier(s string, tg *emit.Target) string {
	if strings.HasPrefix(s, "int ") {
		return tg.ValueType(s)
	}
	return jvmSpelling(s, tg)
}

// jvmSpelling is a set's host type: a declared host set's, String for the language's string.
func jvmSpelling(s string, tg *emit.Target) string {
	if s == "string" {
		return "String"
	}
	if t, ok := tg.Types[s]; ok {
		return t
	}
	return ""
}
