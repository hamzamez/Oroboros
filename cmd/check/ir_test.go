package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/cmd/gen"
	"github.com/hamzamez/oroboros/planted"
)

// THE IR STEP SAYS THE SAME BY MANY READERS (irEach): each program's text is found right or wrong by itself, whatever is read beside it and with whatever target was loaded before it. Three programs are right on two targets, one's code is changed,
// one's text is, and one has none.
func TestTheIRStepSaysTheSameByManyReaders(t *testing.T) {
	t.Chdir("../..")
	work := t.TempDir()
	c := &checker{root: ".", work: work}
	for _, d := range []string{"ir", "emitted"} {
		if err := os.MkdirAll(filepath.Join(work, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{"examples/native/dot.oro", "examples/logic/maximum.oro", "examples/native/search.oro", "examples/logic/sum.oro", "examples/logic/leap.oro"} {
		for _, target := range []string{"go", "browser"} {
			o := outcome{Source: p, Target: target, Emitted: true}
			err := gen.Run(gen.Options{Target: target, Package: "gauntlet", Out: filepath.Join(work, "emitted", emittedName(p, target)), IR: filepath.Join(work, "ir", irName(p, target)), Targets: "targets", Path: "lib", Src: p})
			if err != nil {
				t.Fatalf("%s on %s: %v", p, target, err)
			}
			c.emitted = append(c.emitted, o)
		}
	}
	edit := func(file, old, new string) {
		b, err := os.ReadFile(file)
		if err != nil || !strings.Contains(string(b), old) {
			t.Fatalf("%s holds no %q: %v", file, old, err)
		}
		if err := os.WriteFile(file, []byte(strings.Replace(string(b), old, new, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	edit(filepath.Join(work, "emitted", emittedName("examples/logic/maximum.oro", "go")), "func ", "func  ")
	edit(filepath.Join(work, "ir", irName("examples/native/search.oro", "browser")), "(ir ", "(ir  ")
	if err := os.Remove(filepath.Join(work, "ir", irName("examples/logic/leap.oro", "go"))); err != nil {
		t.Fatal(err)
	}
	found := func() []irFound {
		return c.irEach(&itemMemo{dir: t.TempDir(), used: map[string]bool{}})
	}
	many := found()
	for i, r := range many {
		o := c.emitted[i]
		at := o.Source + " " + o.Target
		want := irFound{irItem: r.irItem, lowered: true}
		switch at {
		case "examples/logic/maximum.oro go":
			want = irFound{unfactored: []string{at + ": the printer writes a different file from the text"}}
		case "examples/native/search.oro browser":
			want = irFound{drift: []string{at}}
		case "examples/logic/leap.oro go":
			want = irFound{missing: []string{at}}
		default:
			if r.Funcs == 0 || r.Stmts == 0 {
				t.Errorf("%s: %d functions, %d operations", at, r.Funcs, r.Stmts)
			}
		}
		if !reflect.DeepEqual(r, want) {
			t.Errorf("%s: %+v; want %+v", at, r, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantOneReader = true
	one := found()
	PlantOneReader = false
	if !reflect.DeepEqual(one, many) {
		t.Errorf("one reader says %+v, and many %+v", one, many)
	}
}
