package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE NEVER GIVEN BACK IS SAID (docs/ownership-research.md): `oro check -v` names each call that may keep a table or a text made here, by its line, also through a function of the program, and says which is met at each
// round; one that is given back, and a constant's text, are not named, and `oro check` alone says nothing, the program being right.
func TestATableNeverGivenBackIsSaid(t *testing.T) {
	const held = `provides windows held {
    pub fn keep(p ∈ Array(0..255)) (r ∈ -2^31..2^31-1) ensure p' == p { host expr call lstrlenA stdcall lib "kernel32" }
    pub fn look(p ∈ Array(0..255)) (r ∈ -2^31..2^31-1) ensure p' == p && p' ↦ _ { host expr call lstrlenA stdcall lib "kernel32" }
    pub fn name(s ∈ String) (r ∈ -2^31..2^31-1) where nulfree(s) { host expr call lstrlenA stdcall lib "kernel32" }
}
`
	const src = `use held
use os
fn through(t ∈ Array(0..255)) (Int) { held.keep(t) }
export fn main() () {
    n = len(os.Args()) mod 10
    ignore(held.look(array { n, 0 }))
    ignore(held.keep(array { n, 1, 0 }))
    ignore(held.name(string_of(65 + n) ++ "a"))
    ignore(held.name("still"))
    ignore(through(array { n, 2, 0 }))
    loop i = 0 { i >= n -> (); else -> { ignore(held.keep(array { i, 0 })); again(i + 1) } }
}
`
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "held"), 0o755); err != nil {
		t.Fatal(err)
	}
	for p, s := range map[string]string{"held/windows.oro": held, "p.oro": src} {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(p)), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	said := func(verbose bool) []string {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		old, all := os.Stdout, make(chan string)
		go func() { b, _ := io.ReadAll(r); all <- string(b) }()
		os.Stdout = w
		err = proven(filepath.Join("..", "..", "targets"), filepath.Join(dir, "p.oro"), "windows", filepath.Join("..", "..", "lib"), verbose, false)
		os.Stdout = old
		w.Close()
		out := <-all
		if err != nil {
			t.Fatal(err)
		}
		var lines []string
		for _, l := range strings.Split(out, "\n") {
			if strings.Contains(l, "never given back") {
				lines = append(lines, strings.TrimSpace(l))
			}
		}
		return lines
	}
	got := said(true)
	want := []string{"line 7", "line 8", "line 3", "line 11"}
	if len(got) != len(want) {
		t.Fatalf("%d are said, want %d:\n%s", len(got), len(want), strings.Join(got, "\n"))
	}
	for i, l := range got {
		if !strings.HasPrefix(l, want[i]+" ") && !strings.HasPrefix(l, want[i]+":") || strings.HasSuffix(l, "one at each round") != (i == 3) || strings.Contains(l, "a text") != (i == 1) {
			t.Errorf("%q, want %s", l, want[i])
		}
	}
	if got := said(false); len(got) != 0 {
		t.Errorf("said without -v: %v", got)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantKeptUnsaid = true
	defer func() { ir.PlantKeptUnsaid = false }()
	if got := said(true); len(got) != 0 {
		t.Errorf("PlantKeptUnsaid: still said: %v", got)
	}
}
