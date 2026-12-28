package core

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// EVERY NODE THE READER MAKES HAS ITS LINE (frontend-research step 1): walked by reflection over every tree of every program
// of the corpus, each node with a Pos has a line, so a meaning out of the trees can say where. A census of the kinds without
// one is the failure. Planted: PlantLinesUnmarked, and the census is every kind.
func TestEveryNodeHasItsLine(t *testing.T) {
	if n := unlined(t); n > 0 {
		t.Errorf("%d nodes without a line", n)
	}
	if !planted.Due(t) {
		return
	}
	PlantLinesUnmarked = true
	if n := unlined(t); n == 0 {
		t.Error("PlantLinesUnmarked: every node still has a line, so this test cannot see the reader's")
	}
	PlantLinesUnmarked = false
}

// A NODE'S LINE IS ITS FIRST TOKEN'S: each literal of a program written over five lines is on its own.
func TestANodesLineIsItsFirstTokens(t *testing.T) {
	const src = "export fn f(n ∈ 0..9) (Int) {\n    a = n + 1\n    b = a * 2\n    b + a\n}\n"
	ds, err := ReadProgram(src, "", ".", "..")
	if err != nil {
		t.Fatal(err)
	}
	lits := map[string]int{}
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Interface, reflect.Pointer:
			if v.IsNil() {
				return
			}
			if l, ok := v.Interface().(*Lit); ok && l.T != nil {
				lits[l.T.String()] = LineOf(l)
			}
			walk(v.Elem())
		case reflect.Struct:
			if v.Type() == reflect.TypeOf(Term{}) {
				return
			}
			for i := 0; i < v.NumField(); i++ {
				if f := v.Type().Field(i); f.IsExported() || f.Anonymous {
					walk(v.Field(i))
				}
			}
		case reflect.Slice:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i))
			}
		}
	}
	walk(reflect.ValueOf(ds))
	if lits["1"] != 2 || lits["2"] != 3 {
		t.Errorf("the literal 1 is on line 2 and 2 on line 3: read %v", lits)
	}
}

// unlined reads the corpus and counts the nodes without a line, naming their kinds in the log.
func unlined(t *testing.T) int {
	var files []string
	for _, dir := range []string{"../examples", "../lib"} {
		filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
			if err == nil && strings.HasSuffix(p, ".oro") {
				files = append(files, p)
			}
			return nil
		})
	}
	if len(files) < 100 {
		t.Fatalf("%d files: the corpus is not here", len(files))
	}
	missing := map[string]int{}
	where := map[string]string{}
	nodes, read := 0, 0
	var walk func(v reflect.Value, file string)
	walk = func(v reflect.Value, file string) {
		switch v.Kind() {
		case reflect.Interface, reflect.Pointer:
			if v.IsNil() {
				return
			}
			if v.Kind() == reflect.Pointer && v.Type().Elem().Kind() == reflect.Struct {
				if _, ok := v.Interface().(interface{ pos() *Pos }); ok {
					nodes++
					if LineOf(v.Interface()) == 0 {
						k := v.Type().Elem().Name()
						missing[k]++
						where[k] = file
					}
				}
			}
			walk(v.Elem(), file)
		case reflect.Struct:
			if v.Type() == reflect.TypeOf(Term{}) {
				return // a core term inside a literal is no node of the trees
			}
			for i := 0; i < v.NumField(); i++ {
				if v.Type().Field(i).IsExported() || v.Type().Field(i).Anonymous {
					walk(v.Field(i), file)
				}
			}
		case reflect.Slice, reflect.Array:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i), file)
			}
		case reflect.Map:
			for _, k := range v.MapKeys() {
				walk(v.MapIndex(k), file)
			}
		}
	}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		ds, err := ReadProgram(string(src), "", filepath.Dir(f), "..")
		if err != nil {
			continue // a program the reader refuses has no trees to walk; the corpus's refusals are the check's
		}
		read++
		walk(reflect.ValueOf(ds), f)
	}
	var ks []string
	total := 0
	for k := range missing {
		ks = append(ks, k)
		total += missing[k]
	}
	sort.Strings(ks)
	for _, k := range ks {
		t.Logf("%d %s node(s) without a line, e.g. in %s", missing[k], k, where[k])
	}
	t.Logf("%d files read, %d nodes", read, nodes)
	return total
}

// forgetLines clears the line of every term reachable from v, in place: a line is a position, not a meaning, so a test of a meaning
// compares terms without it (the annotated algebra's forgetful map).
func forgetLines(v any) {
	seen := map[uintptr]bool{}
	var walk func(x reflect.Value)
	walk = func(x reflect.Value) {
		switch x.Kind() {
		case reflect.Pointer:
			if x.IsNil() || seen[x.Pointer()] {
				return
			}
			seen[x.Pointer()] = true
			if t, ok := x.Interface().(*Term); ok {
				t.Line = 0
			}
			walk(x.Elem())
		case reflect.Interface:
			if !x.IsNil() {
				walk(x.Elem())
			}
		case reflect.Struct:
			for i := 0; i < x.NumField(); i++ {
				if x.Type().Field(i).IsExported() {
					walk(x.Field(i))
				}
			}
		case reflect.Slice, reflect.Array:
			for i := 0; i < x.Len(); i++ {
				walk(x.Index(i))
			}
		case reflect.Map:
			for _, k := range x.MapKeys() {
				walk(x.MapIndex(k))
			}
		}
	}
	walk(reflect.ValueOf(v))
}
