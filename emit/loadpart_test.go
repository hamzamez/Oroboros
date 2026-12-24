package emit

import (
	"bytes"
	"fmt"
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// strangers are what a target holds that the whole has not, or has otherwise: a key of a map, an element of a list (held is the whole's, by canonical text), a field.
func strangers(tg, whole *Target, held map[string]bool) (bad []string) {
	same := func(a, b reflect.Value) bool {
		return reflect.DeepEqual(a.Interface(), b.Interface()) || canonText(a) == canonText(b)
	}
	for n, p := range tg.Prims.All() {
		if q, ok := whole.Prims.Get(n); !ok || !same(reflect.ValueOf(p), reflect.ValueOf(q)) {
			bad = append(bad, "Prims "+n)
		}
	}
	v, w := reflect.ValueOf(tg).Elem(), reflect.ValueOf(whole).Elem()
	for i := 0; i < v.NumField(); i++ {
		f := v.Type().Field(i)
		if !f.IsExported() || f.Name == "Prims" || digestExcluded[f.Name] {
			continue
		}
		switch a, b := v.Field(i), w.Field(i); a.Kind() {
		case reflect.Map:
			for _, k := range a.MapKeys() {
				if f.Name == "Implements" { // the edges between its own sets: one to a set it has not is no edge of its
					for _, e := range missingEdges(tg, whole, k.String()) {
						bad = append(bad, "Implements "+k.String()+" ⊆ "+e)
					}
					continue
				}
				if x := b.MapIndex(k); !x.IsValid() || !same(a.MapIndex(k), x) {
					bad = append(bad, f.Name+" "+fmt.Sprint(k.Interface()))
				}
			}
		case reflect.Slice:
			for j := 0; j < a.Len(); j++ {
				if x := f.Name + " " + canonText(a.Index(j)); !held[x] {
					bad = append(bad, x)
				}
			}
		default:
			if !same(a, b) {
				bad = append(bad, f.Name)
			}
		}
	}
	return bad
}

// missingEdges are the sets above sub in one of the target and the whole and not in the other, of those the target has.
func missingEdges(tg, whole *Target, sub string) (bad []string) {
	for _, e := range tg.Implements[sub] {
		if !slices.Contains(whole.Implements[sub], e) {
			bad = append(bad, e)
		}
	}
	for _, e := range whole.Implements[sub] {
		if tg.hasType(e) && !slices.Contains(tg.Implements[sub], e) {
			bad = append(bad, e)
		}
	}
	return bad
}

func canonText(v reflect.Value) string {
	var b bytes.Buffer
	canon(&b, v, 0)
	return b.String()
}

// listed are the elements of a target's lists.
func listed(tg *Target) map[string]bool {
	out := map[string]bool{}
	v := reflect.ValueOf(tg).Elem()
	for i := 0; i < v.NumField(); i++ {
		if f := v.Type().Field(i); f.IsExported() && v.Field(i).Kind() == reflect.Slice {
			for j := 0; j < v.Field(i).Len(); j++ {
				out[f.Name+" "+canonText(v.Field(i).Index(j))] = true
			}
		}
	}
	return out
}

// A PART OF A TARGET IS THE WHOLE AT ITS NAMES (loadpart-2026-12-22): a target loaded for a program that uses one module, each module in turn, holds nothing the whole has not, and each thing as the whole has it. In a plain run a quarter of the modules, from a
// place that moves with the seed; at night every one. Go's are most of them; windows' and the browser's are in the targets they glue. Planted: TestAPartThatIsNotClosedIsSeen.
func TestAPartOfATargetIsTheWholeAtItsNames(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		target string
		glues  []string
		least  int // of its modules that are files of modules alone
	}{{"go", nil, 100}, {"windows", []string{"win32", "llvm"}, 10}, {"browser", []string{"js"}, 1}} {
		t.Run(c.target, func(t *testing.T) {
			t.Parallel()
			partsOf(t, c.target, c.glues, c.least)
		})
	}
}

// partLoader loads a target for a program that uses a module, and says what was left out.
func partLoader(t *testing.T, target string) (load func(m string) (*Target, []string, error), differ func(*Target) []string) {
	dir := t.TempDir()
	dirs, libs := []string{dir, "../targets"}, []string{dir, "../lib"}
	src := filepath.Join(dir, "p.oro")
	whole, err := loadTargetLayers(target, dirs, libs)
	if err != nil {
		t.Fatal(err)
	}
	held := listed(whole)
	return func(m string) (*Target, []string, error) {
		if err := os.WriteFile(src, []byte("use "+m+"\nexport fn main() (Int) { 0 }\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		out := unmentioned(src, target, dirs, libs)
		tg, err := loadLayersWithout(out, target, dirs, libs)
		return tg, out, err
	}, func(tg *Target) []string { return strangers(tg, whole, held) }
}

func partsOf(t *testing.T, target string, glues []string, least int) {
	load, differ := partLoader(t, target)
	var mods []string
	for _, g := range append([]string{target}, glues...) {
		filepath.WalkDir("../targets/"+g, func(p string, e os.DirEntry, err error) error {
			if err == nil && strings.HasSuffix(p, ".oro") {
				b, _ := os.ReadFile(p)
				if ms, only := modulesAlone(string(b)); only {
					mods = append(mods, ms...)
				}
			}
			return nil
		})
	}
	if len(mods) < least {
		t.Fatalf("%d modules of %s's are files of modules alone: too few to ask", len(mods), target)
	}
	n, from, left := planted.Sample(len(mods)), os.Getpid(), 0
	if len(mods) > 1000 { // the browser's, an interface each and all of one shape
		n = min(n, 60)
	}
	for i := range n {
		m := mods[(from+i*len(mods)/n)%len(mods)]
		tg, out, err := load(m)
		if err != nil {
			t.Errorf("%s: %v", m, err)
			continue
		}
		left += len(out)
		if target == "go" && len(out) < len(mods)/2 {
			t.Errorf("%s: only %d files are left out", m, len(out))
		}
		if bad := differ(tg); len(bad) > 0 {
			t.Errorf("%s: %d entries are not the whole's: %.900s", m, len(bad), strings.Join(bad[:min(len(bad), 6)], ", "))
		}
	}
	t.Logf("%d of %d modules asked, %d files left out of each", n, len(mods), left/max(n, 1))
}

// A FILE OF MODULES SIDE BY SIDE IS READ MODULE BY MODULE (browser-2026-12-24): a page that writes a node's text loads the interfaces above it and not the standard's others, each as the whole target has it. Planted: what an axiom takes from is left out with the rest.
func TestAFileOfModulesIsReadModuleByModule(t *testing.T) {
	load, differ := partLoader(t, "browser")
	tg, out, err := load("browser/HTMLInputElement")
	if err != nil {
		t.Fatal(err)
	}
	if bad := differ(tg); len(bad) > 0 {
		t.Errorf("%d entries are not the whole's: %.900s", len(bad), strings.Join(bad[:min(len(bad), 6)], ", "))
	}
	for _, n := range []string{"browser/HTMLInputElement.value", "browser/HTMLInputElement.set-textContent"} {
		if _, ok := tg.Prims.Get(n); !ok {
			t.Errorf("%s is not there", n)
		}
	}
	if _, ok := tg.Prims.Get("browser/HTMLCanvasElement.width"); ok || len(out) < 1000 {
		t.Errorf("%d modules are left out, and HTMLCanvasElement's %v", len(out), !ok)
	}
	if text := withoutBlocks("module a/B {\n    x\n}\nmodule a/C {\n    y\n}\n", map[string]bool{"a/B": true}); text != "\n\n\nmodule a/C {\n    y\n}\n" {
		t.Errorf("a module left out leaves the lines of the others: %q", text)
	}
	if !planted.Due(t) {
		return
	}
	PlantAboveUnread = true
	defer func() { PlantAboveUnread = false }()
	if tg, _, err := load("browser/HTMLInputElement"); err == nil && len(differ(tg)) == 0 {
		if _, ok := tg.Prims.Get("browser/HTMLInputElement.set-textContent"); ok {
			t.Error("PlantAboveUnread: an input still has a node's text, so the test cannot fail")
		}
	}
}

func TestAPartThatIsNotClosedIsSeen(t *testing.T) {
	if !planted.Due(t) {
		t.Skip("the faults are planted at a merge and at night")
	}
	load, differ := partLoader(t, "go")
	if tg, _, err := load("go/net/http"); err != nil || len(differ(tg)) > 0 {
		t.Fatalf("go/net/http: %v", err)
	}
	PlantPartNotClosed = true
	defer func() { PlantPartNotClosed = false }()
	if tg, _, err := load("go/net/http"); err == nil && len(differ(tg)) == 0 {
		t.Error("PlantPartNotClosed: go/net/http is still the whole at its names, so the test beside this one cannot fail")
	}
	PlantPartNotClosed = false

	if _, _, err := load("go/math/rand/v2"); err != nil {
		t.Errorf("go/math/rand/v2, which says a set of go/math/rand's by its bare name: %v", err)
	}
	PlantOutsideUnread = true
	if _, _, err := load("go/math/rand/v2"); err == nil {
		t.Error("PlantOutsideUnread: go/math/rand/v2 still loads, so what it is inside of is not asked")
	}
	PlantOutsideUnread = false

	// a target's module that only a module of the target it glues mentions, as win32's do windows' basetsd
	dir := t.TempDir()
	for n, text := range map[string]string{
		"targets/a/a.oro": "target a\nglue b\n", "targets/a/x.oro": "module a/x {\n}\n",
		"targets/b/b.oro": "target b\n", "targets/b/y.oro": "module b/y {\n    use a/x\n}\n", "targets/b/z.oro": "module b/z {\n}\n",
		"p.oro": "use b/y\nexport fn main() (Int) { 0 }\n",
	} {
		p := filepath.Join(dir, n)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := func() (names []string) {
		for _, p := range unmentioned(filepath.Join(dir, "p.oro"), "a", []string{filepath.Join(dir, "targets")}, nil) {
			if !strings.Contains(p, blockOf) {
				names = append(names, filepath.Base(p))
			}
		}
		return names
	}
	if got := out(); !slices.Equal(got, []string{"z.oro"}) {
		t.Errorf("left out %v; only z.oro is mentioned by nobody", got)
	}
	PlantPartOfItsOwnName = true
	defer func() { PlantPartOfItsOwnName = false }()
	if got := out(); !slices.Contains(got, "x.oro") {
		t.Errorf("PlantPartOfItsOwnName left out %v: the plant is unseen", got)
	}
}

// WHAT THE COMPILER NAMES IS IN EVERY PART (loadpart-2026-12-22). The compiler asks a target for a module by its path and does with less where there is none, so one left out is no refusal and another program. Its source is read: each string that has the path of a module of a target's own is
// in compilerMentions, and a program that names nothing loads each its target has. Planted: PlantCompilerUnread.
func TestWhatTheCompilerNamesIsInEveryPart(t *testing.T) {
	planted.Beside(t)
	mods := map[string]bool{}
	filepath.WalkDir("../targets", func(p string, e os.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(p, ".oro") {
			b, _ := os.ReadFile(p)
			if ms, only := modulesAlone(string(b)); only {
				for _, m := range ms {
					mods[m] = true
				}
			}
		}
		return nil
	})
	named, files := map[string]string{}, 0
	for _, d := range []string{"core", "emit", "eval", "ir", "cmd/gen", "cmd/build"} {
		filepath.WalkDir("../"+d, func(p string, e os.DirEntry, err error) error {
			if err != nil || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") || strings.HasSuffix(filepath.ToSlash(p), "emit/loadpart.go") {
				return nil
			}
			files++
			src, _ := os.ReadFile(p)
			var s scanner.Scanner
			fset := token.NewFileSet()
			s.Init(fset.AddFile(p, -1, len(src)), src, nil, 0)
			for {
				_, tok, lit := s.Scan()
				if tok == token.EOF {
					return nil
				}
				if tok == token.STRING {
					for _, m := range mentions(lit) {
						if mods[m] {
							named[m] = p
						}
					}
				}
			}
		})
	}
	if files < 200 || named["llvm/isa"] == "" {
		t.Fatalf("%d files read, naming %v: the source is not where it was", files, named)
	}
	for m, p := range named {
		if !slices.Contains(compilerMentions, m) {
			t.Errorf("%s names %s, which compilerMentions has not: a program that does not mention it is written without it", p, m)
		}
	}
	has := func(target string) (n int) {
		dir := t.TempDir()
		src := filepath.Join(dir, "p.oro")
		if err := os.WriteFile(src, []byte("export fn main() (Int) { 0 }\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		dirs, libs := []string{dir, "../targets"}, []string{dir, "../lib"}
		tg, err := loadLayersWithout(unmentioned(src, target, dirs, libs), target, dirs, libs)
		if err != nil {
			t.Fatal(err)
		}
		for n2 := range tg.Prims.All() {
			if slices.Contains(compilerMentions, moduleOf(n2)) {
				n++
			}
		}
		return n
	}
	whole, err := LoadTargetLayers("windows", []string{"../targets"}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	want := 0
	for n := range whole.Prims.All() {
		if slices.Contains(compilerMentions, moduleOf(n)) {
			want++
		}
	}
	if got := has("windows"); got != want || want == 0 {
		t.Errorf("windows' part has %d of the %d operations the compiler may name", got, want)
	}
	if !planted.Due(t) {
		return
	}
	PlantCompilerUnread = true
	defer func() { PlantCompilerUnread = false }()
	if got := has("windows"); got == want {
		t.Error("PlantCompilerUnread leaves nothing out, so this test cannot fail")
	}
}
