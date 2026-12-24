package eval_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/presburger"
)

// compile takes a source through the evaluator for a target, and writes the host's file.
func compile(target, src, out, prefix string, checked bool) (units []eval.Unit, err error) {
	return compileWith(target, src, out, prefix, checked, nil)
}

func compileNoting(target, src string, checked bool, note func(string)) error {
	_, err := compileWith(target, src, "", "a", checked, note)
	return err
}

// lastTarget is the target compileWith compiled for last, for a test that reads its registry (ir.Callees).
var lastTarget *emit.Target

// The part of the target the program mentions, and where it is refused on that the whole, whose refusal is the program's, as a compile does (cmd/gen).
func compileWith(target, src, out, prefix string, checked bool, note func(string)) ([]eval.Unit, error) {
	var notes []string
	units, part, err := compileOn(false, target, src, out, prefix, checked, func(s string) { notes = append(notes, s) })
	if err != nil && part {
		notes = nil
		units, _, err = compileOn(true, target, src, out, prefix, checked, func(s string) { notes = append(notes, s) })
	}
	if note != nil {
		for _, s := range notes {
			note(s)
		}
	}
	return units, err
}

func compileOn(whole bool, target, src, out, prefix string, checked bool, note func(string)) (units []eval.Unit, part bool, err error) {
	ir.ProveWhere = filepath.Base(src)
	if os.Getenv("ORO_SAY") != "" {
		ir.ProveSay = func(s string) { fmt.Println(s) }
	}
	if os.Getenv("ORO_TRACE") != "" {
		ir.ProveWhy = func(s string) { fmt.Println(s) }
	}
	layers, err := emit.SearchPath(src, "../targets")
	if err != nil {
		return nil, part, err
	}
	libs := []string{filepath.Dir(src), "../lib"}
	tg, part, err := emit.LoadTargetFor(whole, src, target, layers, libs)
	if err != nil {
		return nil, part, err
	}
	lastTarget = tg
	text, err := os.ReadFile(src)
	if err != nil {
		return nil, part, err
	}
	forms, err := core.ReadModule(string(text), src, core.ModulePath(src, []string{"../lib"}))
	if err != nil {
		return nil, part, err
	}
	r, err := core.LoadResolved(forms, core.SearchPath(libs), tg)
	if err != nil {
		return nil, part, err
	}
	units, err = eval.Compile(tg, r, prefix, checked, note)
	if err != nil || out == "" {
		return units, part, err
	}
	funcs := map[string]string{}
	for _, u := range units {
		funcs[u.Name] = u.Code
	}
	var t string
	switch b, _ := tg.ResolveBackend(); b {
	case "go":
		t = tg.Printed().File("main", funcs)
	case "js":
		t = tg.Printed().JSFile(funcs)
	case "java":
		t = tg.Printed().JavaFile(strings.TrimSuffix(filepath.Base(out), ".java"), funcs)
	}
	return units, part, os.WriteFile(out, []byte(t), 0o644)
}

type tally struct {
	why map[string]int
	ex  map[string]string
}

func (c *tally) add(err error, where string) {
	s := strings.Join(strings.Fields(err.Error()), " ")
	if i := strings.Index(s, ": "); i > 0 && i < 24 {
		s = s[i+2:]
	}
	if n, _ := strconv.Atoi(os.Getenv("ORO_WIDE")); len(s) > 110+n {
		s = s[:110+n]
	}
	c.why[s]++
	c.ex[s] = where
}

func (c *tally) report(t *testing.T) {
	var ks []string
	for k := range c.why {
		ks = append(ks, k)
	}
	sort.Slice(ks, func(i, j int) bool { return c.why[ks[i]] > c.why[ks[j]] })
	for _, k := range ks {
		t.Log(c.why[k], k, "  ", c.ex[k])
	}
}

// guard turns a fault of the evaluator's into its report.
func guard(f func() error) (err error) {
	defer func() {
		if x := recover(); x != nil {
			if os.Getenv("ORO_PANIC") != "" {
				panic(x)
			}
			err = fmt.Errorf("PANIC %v", x)
		}
	}()
	return f()
}

// The random programs of ORO_SEEDS, a directory of p*.oro with each one's answers on 0..9 beside it.
func TestSeeds(t *testing.T) {
	dir := os.Getenv("ORO_SEEDS")
	if dir == "" {
		t.Skip("ORO_SEEDS")
	}
	fs, _ := filepath.Glob(dir + "/p*.oro")
	c := &tally{map[string]int{}, map[string]string{}}
	var js strings.Builder
	js.WriteString("let L = []; console.log = (x) => L.push(String(x));\nconst one = async (k, f) => { const m = await import(f); " +
		"for (let n = 0; n < 10; n++) { L = []; let v; try { v = Object.values(m)[0](n); } catch (e) { v = e.message } " +
		"process.stdout.write(k + '|' + n + '|' + L.join(' ') + ' = ' + String(v) + '\\n'); } };\n")
	ok := 0
	for _, f := range fs {
		base := strings.TrimSuffix(filepath.Base(f), ".oro")
		err := guard(func() error {
			_, err := compile("browser", f, filepath.Join(dir, base+".ev.mjs"), "a", false)
			return err
		})
		if err != nil {
			c.add(err, base)
			continue
		}
		ok++
		fmt.Fprintf(&js, "await one('%s', './%s.ev.mjs');\n", base, base)
	}
	main := filepath.Join(dir, "evmain.mjs")
	if err := os.WriteFile(main, []byte(js.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("node", main).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	got := map[string][]string{}
	for _, l := range strings.Split(string(out), "\n") {
		if p := strings.SplitN(l, "|", 3); len(p) == 3 {
			got[p[0]] = append(got[p[0]], p[2])
		}
	}
	right := 0
	for k, g := range got {
		w, _ := os.ReadFile(filepath.Join(dir, k+".want"))
		want := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(w), "\r", "")), "\n")
		good := len(g) == len(want)
		for i := range g {
			if good && strings.TrimSpace(g[i]) != strings.TrimSpace(want[i]) {
				good = false
				t.Errorf("%s: f(%d) is %q, want %q", k, i, g[i], want[i])
			}
		}
		if good {
			right++
		}
	}
	c.report(t)
	t.Logf("%d of %d accepted, %d right", ok, len(fs), right)
}

// The differential's cases, for Go.
func TestCases(t *testing.T) {
	target := os.Getenv("ORO_CASES")
	if target == "" {
		t.Skip("ORO_CASES")
	}
	uses, print, name := "use go\nuse go/fmt", "fmt.Println", "case.go"
	switch target {
	case "node", "browser":
		uses, print, name = "use js\nuse js/console as console", "console.log", "case.mjs"
	case "java":
		uses, print, name = "use java\nuse java/System as sys", "sys.out_println", "Case.java"
	}
	fs, _ := filepath.Glob("../gauntlet/differential/cases/*.oro")
	c := &tally{map[string]int{}, map[string]string{}}
	root := t.TempDir()
	ok, right, total := 0, 0, 0
	for _, f := range fs {
		b, _ := os.ReadFile(f)
		src := string(b)
		base := strings.TrimSuffix(filepath.Base(f), ".oro")
		if only := os.Getenv("ORO_ONLY"); only != "" && base != only {
			continue
		}
		inputs := strings.Fields("0 1 2 3 5 8 13 21 34")
		expect, skip := "", false
		for _, l := range strings.Split(src, "\n") {
			l = strings.TrimSpace(l)
			if strings.HasPrefix(l, "// inputs:") {
				inputs = strings.Fields(l[10:])
			}
			if strings.HasPrefix(l, "// expect:") {
				expect = strings.TrimSpace(l[10:])
			}
			if strings.HasPrefix(l, "// skip:") && strings.HasPrefix(strings.TrimSpace(l[8:]), target) {
				skip = true
			}
		}
		if !strings.Contains(src, "fn run(") || skip {
			continue
		}
		total++
		main := uses + "\n" + src + "\nexport fn main() {\n"
		for _, n := range inputs {
			main += "    " + print + "(run(" + n + "))\n"
		}
		main += "}\n"
		dir := filepath.Join(root, strings.ReplaceAll(base, "-", "_"))
		os.MkdirAll(dir, 0o755)
		file := filepath.Join(dir, "case.oro")
		os.WriteFile(file, []byte(main), 0o644)
		err := guard(func() error { _, err := compile(target, file, filepath.Join(dir, name), "a", true); return err })
		if err != nil {
			c.add(err, base)
			continue
		}
		ok++
		g, _ := os.ReadFile(filepath.Join(dir, name))
		var run *exec.Cmd
		switch target {
		case "go":
			os.WriteFile(filepath.Join(dir, name), append(g, []byte("\nfunc main() { AMain() }\n")...), 0o644)
			run = exec.Command("go", "run", name)
		case "java":
			os.WriteFile(filepath.Join(dir, "Run.java"), []byte("public class Run { public static void main(String[] a) { Case.aMain(); } }"), 0o644)
			c := exec.Command("javac", "-encoding", "UTF-8", "-d", ".", name, "Run.java")
			c.Dir = dir
			if out, err := c.CombinedOutput(); err != nil {
				t.Errorf("%s: javac: %.600s", base, out)
				if os.Getenv("ORO_ONLY") != "" {
					t.Log(string(g))
				}
				continue
			}
			run = exec.Command("java", "-Dfile.encoding=UTF-8", "-Dstdout.encoding=UTF-8", "-Dsun.stdout.encoding=UTF-8", "-cp", ".", "Run")
		default:
			os.WriteFile(filepath.Join(dir, name), append([]byte("import * as fs from 'node:fs';\n"), append(g, []byte("\naMain()\n")...)...), 0o644)
			run = exec.Command("node", name)
		}
		run.Dir = dir
		out, err := run.CombinedOutput()
		got := strings.Join(strings.Fields(string(out)), " ")
		want := strings.Join(strings.Fields(expect), " ")
		if strings.HasSuffix(want, "abandon") {
			pre := strings.TrimSpace(strings.TrimSuffix(want, "abandon"))
			if strings.HasPrefix(got, pre+" panic") || strings.HasPrefix(got, pre+" file:") || strings.HasPrefix(got, pre+" Exception") {
				right++
				continue
			}
		}
		if err != nil || got != want {
			if len(got) > 400 {
				got = got[:400]
			}
			t.Errorf("%s: %s\n   want %s", base, got, want)
			if os.Getenv("ORO_ONLY") != "" {
				t.Log(string(g))
			}
			continue
		}
		right++
	}
	c.report(t)
	t.Logf("%d of %d accepted, %d right", ok, total, right)
	claims(t)
}

func claims(t *testing.T) {
	t.Logf("claims %+v", ir.ProveTotal)
	t.Log("quick", presburger.QuickN.Get(), "overflow", presburger.QuickOver.Get(), "budget", presburger.QuickOut.Get())
	if os.Getenv("ORO_OPEN") != "" {
		for _, o := range ir.ProveOpen {
			t.Log("open ", o)
		}
	}
}

// Every program of the corpus, for Go: what is refused and why.
func TestCorpus(t *testing.T) {
	target := os.Getenv("ORO_CORPUS")
	if target == "" {
		t.Skip("ORO_CORPUS")
	}
	var fs []string
	for _, g := range []string{"../examples/*.oro", "../examples/*/*.oro", "../docs/book/code/*/*.oro"} {
		m, _ := filepath.Glob(g)
		fs = append(fs, m...)
	}
	c := &tally{map[string]int{}, map[string]string{}}
	ok, n := 0, 0
	var statements int
	for _, f := range fs {
		if strings.HasPrefix(filepath.Base(f), "no-") {
			continue
		}
		n++
		err := guard(func() error {
			us, err := compile(target, f, "", "a", false)
			for _, u := range us {
				u.Func.Walk(func(r *ir.Region) { statements += len(r.Stmts) })
			}
			return err
		})
		if err != nil {
			c.add(err, f[3:])
			if os.Getenv("ORO_WHY") != "" {
				t.Log(f, err)
			}
			continue
		}
		ok++
	}
	c.report(t)
	t.Logf("%d of %d compiled, %d statements", ok, n, statements)
	claims(t)
}
