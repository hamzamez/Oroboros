package emit

import (
	"bytes"
	"fmt"
	"go/scanner"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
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
				if f.Name == "Interface" || f.Name == "Members" { // of a module, those the target has
					x, y := a.MapIndex(k).Interface().(map[string]bool), map[string]bool{}
					if z := b.MapIndex(k); z.IsValid() {
						y = z.Interface().(map[string]bool)
					}
					for _, n := range otherwiseMarked(tg, k.String(), x, y) {
						bad = append(bad, f.Name+" "+n)
					}
					continue
				}
				if x := a.MapIndex(k); f.Name == "Defs" { // of a module, those the target has
					for j := range x.Len() {
						if e := f.Name + " " + k.String() + " " + claimsPlace.ReplaceAllString(canonText(x.Index(j)), ""); !held[e] && tg.Defs[k.String()][j].Kind != "use" { // a library the whole's claims alone speak of is no `use` of it (spec.go)
							bad = append(bad, e)
						}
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

// otherwiseMarked are the names of a module in one of two sets, the target's and the whole's, and not in the other, of those the target has.
func otherwiseMarked(tg *Target, mod string, its, wholes map[string]bool) (bad []string) {
	for n := range its {
		if !wholes[n] {
			bad = append(bad, mod+"."+n)
		}
	}
	for n := range wholes {
		if tg.Prims.Has(mod+"."+n) && !its[n] {
			bad = append(bad, mod+"."+n)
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
	for m, fs := range tg.Defs {
		for _, f := range fs {
			out["Defs "+m+" "+claimsPlace.ReplaceAllString(canonText(reflect.ValueOf(f)), "")] = true
		}
	}
	for i := 0; i < v.NumField(); i++ {
		if f := v.Type().Field(i); f.IsExported() && v.Field(i).Kind() == reflect.Slice {
			for j := 0; j < v.Field(i).Len(); j++ {
				out[f.Name+" "+canonText(v.Field(i).Index(j))] = true
			}
		}
	}
	return out
}

// A PART OF A TARGET IS THE WHOLE AT ITS NAMES (loadpart-2026-12-22): a target loaded for a program that uses one module, each module in turn, holds nothing the whole has not, and each thing as the whole has it. At night sixty of a target's modules, and in a plain run a quarter of
// them, from a place that moves. Go's are most of them; windows' and the browser's are in the targets they glue. Planted: TestAPartThatIsNotClosedIsSeen.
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

// partLoader loads a target for a program that uses a module and has some words, and says what it read.
func partLoader(t *testing.T, target string) (load func(m string, words ...string) (*Target, *part, error), whole *Target, differ func(*Target) []string) {
	dir := t.TempDir()
	dirs, libs := []string{dir, "../targets"}, []string{dir, "../lib"}
	src := filepath.Join(dir, "p.oro")
	whole, err := loadTargetLayers(target, dirs, libs)
	if err != nil {
		t.Fatal(err)
	}
	held := listed(whole)
	return func(m string, words ...string) (*Target, *part, error) {
		if err := os.WriteFile(src, []byte("use "+m+"\nexport fn main() (Int) { 0 }\n"+strings.Join(words, " ")), 0o644); err != nil {
			t.Fatal(err)
		}
		of := partFor(nil, src, target, dirs, libs)
		tg, err := loadPart(nil, of, target, dirs, libs)
		return tg, of, err
	}, whole, func(tg *Target) []string { return strangers(tg, whole, held) }
}

func partsOf(t *testing.T, target string, glues []string, least int) {
	load, whole, differ := partLoader(t, target)
	members := map[string][]string{} // a module's, those its axioms give it among them
	for n := range whole.Prims.All() {
		m := moduleOf(n)
		members[m] = append(members[m], strings.TrimPrefix(n, m+"."))
	}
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
	n, from, left, asked := planted.Sample(len(mods)), os.Getpid(), 0, 0
	n = min(n, 60) // a night, and others the next: each load opens the target's files again, and every module's took over forty minutes. Every program the check compiles is one more, and a name a part has not is a refusal
	for i := range n {
		m := mods[(from+i*len(mods)/n)%len(mods)]
		// a program says one of its names, or a third of them
		all := members[m]
		sort.Strings(all)
		var words []string
		for j, w := range all {
			if (from+i)%2 == 0 && j%3 == from%3 || j == from%len(all) {
				words = append(words, strings.ReplaceAll(w, "-", "_"))
			}
		}
		tg, of, err := load(m, words...)
		if err != nil {
			t.Errorf("%s, saying %.200v: %v", m, words, err)
			continue
		}
		left += len(of.cut)
		if target == "go" && len(of.cut) < len(mods)/3 {
			t.Errorf("%s: only %d modules are left out", m, len(of.cut))
		}
		for _, w := range words {
			asked++
			if _, ok := tg.Prims.Get(m + "." + strings.ReplaceAll(w, "_", "-")); !ok && whole.Prims.Has(m+"."+strings.ReplaceAll(w, "_", "-")) {
				t.Errorf("%s.%s is said, and the part has it not", m, w)
			}
		}
		if bad := differ(tg); len(bad) > 0 {
			t.Errorf("%s: %d entries are not the whole's: %.900s", m, len(bad), strings.Join(bad[:min(len(bad), 6)], ", "))
		}
	}
	if asked == 0 {
		t.Error("no name was asked")
	}
	t.Logf("%d of %d modules asked, %d names of theirs, %d modules left out of each", n, len(mods), asked, left/max(n, 1))
}

// A FILE OF MODULES SIDE BY SIDE IS READ MODULE BY MODULE (browser-2026-12-24): a page that writes a node's text loads the interfaces above it and not the standard's others, each as the whole target has it. Planted: what an axiom takes from is left out with the rest.
func TestAFileOfModulesIsReadModuleByModule(t *testing.T) {
	load, _, differ := partLoader(t, "browser")
	tg, of, err := load("browser/HTMLInputElement", "value", "textContent", "set_textContent")
	if err != nil {
		t.Fatal(err)
	}
	if bad := differ(tg); len(bad) > 0 {
		t.Errorf("%d entries are not the whole's: %.900s", len(bad), strings.Join(bad[:min(len(bad), 6)], ", "))
	}
	for _, n := range []string{"browser/HTMLInputElement.value", RawName("browser/HTMLInputElement.set-textContent")} { // which takes an Option, and is a definition over the host's (retract.go)
		if _, ok := tg.Prims.Get(n); !ok {
			t.Errorf("%s is not there", n)
		}
	}
	if _, ok := tg.Prims.Get("browser/HTMLCanvasElement.width"); ok || len(of.cut) < 1000 {
		t.Errorf("%d modules are left out, and HTMLCanvasElement's %v", len(of.cut), !ok)
	}
	if !planted.Due(t) {
		return
	}
	PlantAboveUnread = true
	defer func() { PlantAboveUnread = false }()
	if tg, _, err := load("browser/HTMLInputElement", "value", "textContent", "set_textContent"); err == nil && len(differ(tg)) == 0 {
		if _, ok := tg.Prims.Get("browser/HTMLInputElement.set-textContent"); ok {
			t.Error("PlantAboveUnread: an input still has a node's text, so the test cannot fail")
		}
	}
}

func TestAPartThatIsNotClosedIsSeen(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	load, _, differ := partLoader(t, "go")
	if tg, _, err := load("go/net/http", "ListenAndServe", "Client"); err != nil || len(differ(tg)) > 0 {
		t.Fatalf("go/net/http: %v", err)
	}
	PlantPartNotClosed = true
	defer func() { PlantPartNotClosed = false }()
	if tg, _, err := load("go/net/http", "ListenAndServe", "Client"); err == nil && len(differ(tg)) == 0 {
		t.Error("PlantPartNotClosed: go/net/http is still the whole at its names, so the test beside this one cannot fail")
	}
	PlantPartNotClosed = false

	// a module that says a set of the one it is inside of by its bare name
	in := t.TempDir()
	for n, text := range map[string]string{
		"targets/o/o.oro": "repr -2^63..2^63-1 word\n", "targets/o/x.oro": "module o/x {\n    pub set S = fn(i ∈ 0..9) ()\n}\n",
		"targets/o/x/y.oro": "module o/x/y {\n    pub fn f(n ∈ S ordered) () { host stmt \"f(${n})\" }\n}\n", "p.oro": "use o/x/y\nexport fn main() (Int) { y.f(fn(i) { () }); 0 }\n",
	} {
		p := filepath.Join(in, n)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	inside := func() string { // what f takes: the set of functions, or, S unread, a kind of that name
		dirs := []string{filepath.Join(in, "targets")}
		tg, err := loadPart(nil, partFor(nil, filepath.Join(in, "p.oro"), "o", dirs, nil), "o", dirs)
		if err != nil {
			return err.Error()
		}
		p, _ := tg.Prims.Get("o/x/y.f")
		return strings.Join(p.Args, " ")
	}
	if got := inside(); got != "callback o/x.S" {
		t.Errorf("a set of the module it is inside of: f takes %s", got)
	}
	PlantOutsideUnread = true
	if got := inside(); got == "callback o/x.S" {
		t.Error("PlantOutsideUnread: f takes it still, so what a module is inside of is not asked")
	}
	PlantOutsideUnread = false

	// a module that says one through the import of the module it is inside of
	for n, text := range map[string]string{
		"targets/o/w.oro": "module o/w {\n    pub fn g() (Int) { 1 }\n}\n", "targets/o/v.oro": "module o/v {\n    use o/w\n}\n",
		"targets/o/v/u.oro": "module o/v/u {\n    pub fn f() (Int) { w.g() }\n}\n", "q.oro": "use o/v/u\nexport fn main() (Int) { u.f() }\n",
	} {
		p := filepath.Join(in, n)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	through := func() bool {
		for p := range partFor(nil, filepath.Join(in, "q.oro"), "o", []string{filepath.Join(in, "targets")}, nil).without {
			if filepath.Base(p) == "w.oro" {
				return false
			}
		}
		return true
	}
	if !through() {
		t.Error("what a module says through its outer one's import is left out")
	}
	PlantOuterUseUnread = true
	if through() {
		t.Error("PlantOuterUseUnread: it is there still, so the outer import is not asked")
	}
	PlantOuterUseUnread = false

	// a target's module that only a module of the target it glues mentions, as win32's do windows' basetsd
	dir := t.TempDir()
	for n, text := range map[string]string{
		"targets/a/a.oro": "target a\nglue b\n", "targets/a/x.oro": "module a/x {\n    pub fn g() (Int) { 1 }\n}\n",
		"targets/b/b.oro": "target b\n", "targets/b/y.oro": "module b/y {\n    use a/x\n    pub fn f() (Int) { x.g() }\n}\n", "targets/b/z.oro": "module b/z {\n}\n",
		"p.oro": "use b/y\nexport fn main() (Int) { y.f() }\n",
	} {
		p := filepath.Join(dir, n)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := func() (names []string) {
		for p := range partFor(nil, filepath.Join(dir, "p.oro"), "a", []string{filepath.Join(dir, "targets")}, nil).without {
			names = append(names, filepath.Base(p))
		}
		sort.Strings(names)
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
		tg, err := loadPart(nil, partFor(nil, src, target, dirs, libs), target, dirs, libs)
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

// A FILE TAKEN APART BY ITS LINES IS WHAT ITS READER READS (declpart-2026-12-24). Of each file of modules of every target, some declarations are kept and the reader is given what is left: it reads each kept one, on its own line, as it reads it in the whole file, and none that was left out. Planted: PlantDeclarationRunsOn.
func TestAPartsDeclarationsAreTheReaders(t *testing.T) {
	planted.Beside(t)
	var files []*partFile
	filepath.WalkDir("../targets", func(p string, e os.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(p, ".oro") {
			b, _ := os.ReadFile(p)
			if ms, only := modulesAlone(string(b)); only {
				files = append(files, &partFile{path: p, mods: ms})
			}
		}
		return nil
	})
	if len(files) < 300 {
		t.Fatalf("%d files of modules", len(files))
	}
	n, from := planted.Sample(len(files)), os.Getpid()
	kept, all := 0, 0
	for i := range n {
		f := files[(from+i*len(files)/n)%len(files)]
		k, a, bad := partedAsRead(f, from%3)
		kept, all = kept+k, all+a
		for _, e := range bad[:min(len(bad), 3)] {
			t.Errorf("%s: %.400s", f.path, e)
		}
	}
	if kept*2 > all || kept*20 < all {
		t.Errorf("%d declarations of %d were kept: too many or too few to ask anything", kept, all)
	}
	t.Logf("%d files, %d declarations of %d kept", n, kept, all)
	if !planted.Due(t) {
		return
	}
	PlantDeclarationRunsOn = true
	defer func() { PlantDeclarationRunsOn = false }()
	if _, _, bad := partedAsRead(&partFile{path: "../targets/go/strings.oro", mods: []string{"go/strings"}}, 0); len(bad) == 0 {
		t.Error("PlantDeclarationRunsOn: a declaration left out with the one before it is not seen")
	}
}

// claimsPlace is a claim's number (core/claimno.go) and its place among the file's forms: both of the reading, and by neither are two readings told apart.
var claimsPlace = regexp.MustCompile(`\b((Where|Result|Ensure|Takes)?No|At):\d+;`)

// partedAsRead keeps some declarations of a file, one of twelve from the k-th and what those say, and says what its reader then reads otherwise than of the whole.
func partedAsRead(f *partFile, k int) (kept, all int, bad []string) {
	f.of = nil
	f.read()
	want, named := map[string]bool{}, map[string]bool{}
	r := &reached{named: map[string]bool{}, words: map[string]bool{}, asked: map[string]bool{}, waiting: map[string][]*decl{}}
	var chosen []*decl
	i := 0
	for _, p := range slices.Sorted(maps.Keys(f.of)) {
		m := f.of[p]
		m.open = true
		for _, d := range m.decls {
			d.kept = d.name == ""
			if strings.HasPrefix(strings.TrimSpace(f.text[d.from:d.to]), "module ") { // written on one line it is one, its members with it
				wordsOf(f.text[d.from:d.to], func(w string) { named[w] = true })
			}
			if d.name != "" {
				named[d.name] = true
				r.waiting[d.name] = append(r.waiting[d.name], d)
				if i%12 == k {
					chosen = append(chosen, d)
				}
				i++
			}
		}
	}
	for _, d := range chosen {
		r.keep(d)
	}
	r.follow()
	for _, m := range f.of {
		for _, d := range m.decls {
			if d.name != "" {
				all++
				if d.kept {
					kept++
					want[d.name] = true
				}
			}
		}
	}
	read := func(text string, whole bool) map[string]int {
		forms, err := core.ReadTargetFormsIn(core.NewImports(), text, f.path, "t")
		if err != nil {
			bad = append(bad, err.Error())
		}
		out := map[string]int{}
		var walk func(at string, fs []core.TargetForm)
		walk = func(at string, fs []core.TargetForm) {
			for _, g := range fs {
				if m, ok := g.(core.ModuleForm); ok {
					walk(at+"/"+m.Path, m.Items)
					continue
				}
				for _, n := range g.Names() {
					n, _, _ = strings.Cut(n, "~") // a callback's claim, its function's
					if whole && !named[oneSpelling(n)] && !named[core.SetJName(n)] {
						bad = append(bad, n+" is read, and stands in no declaration of its own")
					}
				}
				out[at+" "+claimsPlace.ReplaceAllString(canonText(reflect.ValueOf(g)), "")]++
			}
		}
		walk("", forms)
		return out
	}
	whole, part := read(f.text, true), read(f.said(), false)
	n := 0
	for g, c := range part {
		if whole[g] < c {
			bad = append(bad, "not in the whole: "+g)
		}
		n += c
	}
	if n < kept {
		bad = append(bad, fmt.Sprintf("%d forms are read, and %d declarations were kept", n, kept))
	}
	return kept, all, bad
}
