package build

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A DEAD REGION SERVES THE NEXT OF ITS CLASS (targets/win32/os.oro, dead; ADR 0324): a region is on one list or is one table's, never both, and one asked for zeroed is zero whatever was in it. 300 texts of
// many lengths are held at once and each is written over 40 times, the one before given back; each is then what was last put there. And tables of what is not zero die beside tables asked for zeroed.
//
// THE PLANTED FAULTS: a list whose head stays when it is given, a region given back that the list forgets to point past, and a dead region taken for a zeroed one.
func TestADeadRegionServesTheNextOfItsClass(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use os
fn word(i ∈ 0..100000) (String) { loop j = 0, s = "" { j >= i * 7919 % 97 -> s ++ decimal(i); else -> again(j + 1, s ++ "ab") } }
fn full(n ∈ 0..5000, x ∈ 0..255) (r ∈ 0..1300000) {
    t = array { x : _ ∈ 0..n - 1 }
    loop i = 0, a = 0 { i >= len(t) -> a; a > 1290000 -> a; else -> again(i + 1, a + t[i]) }
}
fn zeroed(n ∈ 0..5000) (r ∈ 0..1300000) {
    var t := array { 0 : _ ∈ 0..n - 1 }
    if n > 3 { t[n / 2] := 1 } else { () }
    loop i = 0, a = 0 { i >= len(t) -> a; a > 1290000 -> a; else -> again(i + 1, a + t[i]) }
}
export fn main() {
    one = len(os.Args()) mod 2
    var held := array { "" : _ ∈ 0..299 }
    loop i = 0 { i >= 12000 * one -> (); else -> { held[i * 7 % 300] := word(i); again(i + 1) } }
    bad = loop k = 0, bad = 0 {
        k >= 12000 * one -> bad
        k < 11700 -> again(k + 1, bad)
        else -> again(k + 1, if held[k * 7 % 300] == word(k) { bad } else { (bad + 1) mod 100000 })
    }
    io.print_line(decimal(bad))
    dirty = loop i = 0, d = 0 {
        i >= 3000 * one -> d
        else -> { a = full(i % 4000, 200); again(i + 1, if zeroed(i % 4000 + a % 2) <= 1 { d } else { (d + 1) mod 100000 }) }
    }
    io.print_line(decimal(dirty))
}
`
	answers := func(targets, target string) string {
		dir := t.TempDir()
		path, exe := filepath.Join(dir, "p.oro"), filepath.Join(dir, "p.exe")
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := run(targets, path, target, exe, "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		out, err := program(exe).CombinedOutput()
		if err != nil {
			return fmt.Sprint("stopped: ", err)
		}
		return strings.Join(strings.Fields(string(out)), " ")
	}
	for _, target := range []string{"windows", "windows32"} {
		if got := answers("../../targets", target); got != "0 0" {
			t.Errorf("%s: %q; want no text changed and no region dirty, 0 0", target, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, f := range [][2]string{
		{"else { put_head(s, next(h)); h }", "else { h }"},
		{"            put_next(p, head(s))\n", ""},
		{"else { z = winnt.RtlZeroMemory(h, b); h }", "else { h }"},
	} {
		dir := filepath.Join(t.TempDir(), "targets")
		if err := os.CopyFS(dir, os.DirFS("../../targets")); err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(dir, "win32", "os.oro")
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(plantOnce(t, string(text), f[0], f[1])), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := answers(dir, "windows"); got == "0 0" {
			t.Errorf("%q for %q goes unseen", f[1], f[0])
		} else {
			t.Logf("%q for %q: %s", f[1], f[0], got)
		}
	}
}

// A REGION IS GIVEN BACK AS IT WAS ASKED (ADR 0324): the lists hold it under the size its release says, so that size's class is its block's own. The heap knows each block's, and here each release asks it, in
// programs that make and drop many tables. THE PLANTED FAULT is the rule before: a short table in a long one's region, given back as short.
func TestARegionIsGivenBackAsItWasAsked(t *testing.T) {
	planted.Beside(t)
	const listed = "        if b <= 32768 {\n            s = length(b)\n            put_next(p, head(s))"
	asks := func(more ...string) string {
		dir := filepath.Join(t.TempDir(), "targets")
		if err := os.CopyFS(dir, os.DirFS("../../targets")); err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(dir, "win32", "os.oro")
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		text := plantOnce(t, string(b), listed, "        c = heapapi.HeapSize(heapapi.GetProcessHeap(), 0, p)\n"+
			"        d = if b <= max_bytes() { if b <= 32768 && c != heapclass(b) || c < heapclass(b) { llvm.trap() } else { p } } else { p }\n"+listed)
		for i := 0; i < len(more); i += 2 {
			text = plantOnce(t, text, more[i], more[i+1])
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	runs := func(targets, name string, args ...string) error {
		exe := filepath.Join(t.TempDir(), name+".exe")
		if err := run(targets, "../../gauntlet/library/oro/"+name+".oro", "windows", exe, "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		return program(exe, args...).Run()
	}
	dir := asks()
	for _, p := range [][]string{{"csv", "300", "40"}, {"reach", "1000", "3"}, {"relation", "10000", "3"}, {"texts", "200", "3"}, {"format", "200", "3"}, {"parsing", "20", "3"}} {
		if err := runs(dir, p[0], p[1:]...); err != nil {
			t.Errorf("%s: %v; a region was given back at a size that is not its block's", p[0], err)
		}
	}
	if !planted.Due(t) {
		return
	}
	if err := runs(asks("if b <= 32768 { class(b) == class(k) } else { class(b) <= class(k) }", "class(b) <= class(k)"), "reach", "1000", "3"); err == nil {
		t.Error("a short table in a long one's region goes unseen")
	}
}
