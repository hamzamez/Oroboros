package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// AN EMITTED FILE CLANG REFUSES FAILS THE ASSEMBLY STEP. THE PLANTED FAULT is
// the text that once went through on comparison alone: `icmp sgt` on doubles
// (llvmf64-2026-11-06), which clang refuses; its correct form, `fcmp ogt`, is
// the control and assembles.
func TestAnEmittedFileIsAssembled(t *testing.T) {
	clang := clangPath()
	if clang == "" {
		t.Skip("no clang")
	}
	const mod = "target triple = \"x86_64-pc-windows-msvc\"\n\n" +
		"define i1 @gt(double %a, double %b) {\nentry:\n  %r = CMP double %a, %b\n  ret i1 %r\n}\n"
	dir := t.TempDir()
	for _, c := range []struct {
		cmp  string
		good bool
	}{{"fcmp ogt", true}, {"icmp sgt", false}} {
		ll := filepath.Join(dir, strings.ReplaceAll(c.cmp, " ", "-")+".ll")
		if err := os.WriteFile(ll, []byte(strings.Replace(mod, "CMP", c.cmp, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		err := assembleOne(clang, ll, ll+".obj")
		if c.good && err != nil {
			t.Errorf("%s: refused: %v", c.cmp, err)
		}
		if !c.good && err == nil {
			t.Errorf("%s on doubles assembled; want clang's refusal", c.cmp)
		}
	}
}

// A SYMBOL AN OBJECT LEAVES FREE IS SEEN (ADR 0194). THE PLANTED FAULT is a
// module whose division no target defines, a signed one at i128, beside one that
// names the triple's own marker and one that names nothing.
func TestAFreeSymbolIsSeen(t *testing.T) {
	clang := clangPath()
	if clang == "" {
		t.Skip("no clang")
	}
	dir := t.TempDir()
	const head = "target triple = \"x86_64-pc-windows-msvc\"\n\n"
	for name, body := range map[string]string{
		"wide":   "define i128 @f(i128 %a) {\n  %r = sdiv i128 %a, 7\n  ret i128 %r\n}\n",
		"double": "define double @f(double %a) {\n  %r = fadd double %a, %a\n  ret double %r\n}\n",
		"none":   "define i64 @f(i64 %a) {\n  %r = add i64 %a, 1\n  ret i64 %r\n}\n",
	} {
		ll := filepath.Join(dir, name+".ll")
		if err := os.WriteFile(ll, []byte(head+body), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := assembleOne(clang, ll, filepath.Join(dir, name+".obj")); err != nil {
			t.Fatal(err)
		}
	}
	free, err := undefinedIn(clang, dir, []string{"wide.obj", "double.obj", "none.obj"})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range free {
		got[f.object] += f.symbol
	}
	if len(got) != 2 || got["wide.obj"] != "__divti3" || got["double.obj"] != "_fltused" {
		t.Errorf("free symbols: %v; want __divti3 in wide and _fltused in double", got)
	}
}

// A CHAPTER WHOSE BLOCK IS NOT WHAT IT QUOTES FAILS THE BOOK STEP. THE PLANTED
// FAULT is a block that says it is examples/hello.oro, with its first line
// changed; the same block quoted right is the control. The step reads the
// checker's exit, so the checker must fail on the fault.
func TestABookBlockIsChecked(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the book's tools")
	}
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	hello, err := os.ReadFile(filepath.Join(root, "examples", "hello.oro"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	chapter := func(name, body string) string {
		p := filepath.Join(dir, name)
		text := "# A chapter\n\n<!-- file examples/hello.oro -->\n```\n" + body + "```\n"
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	run := func(p string) error {
		cmd := exec.Command("go", "run", filepath.FromSlash("docs/book/check.go"), p)
		cmd.Dir = root
		_, err := cmd.CombinedOutput()
		return err
	}
	if err := run(chapter("right.md", string(hello))); err != nil {
		t.Errorf("the block quoted right: %v", err)
	}
	wrong := plantOnce(t, string(hello), "The first Oroboros program", "The second Oroboros program")
	if err := run(chapter("wrong.md", wrong)); err == nil {
		t.Errorf("a block that misquotes its file passed the book's checker")
	}
}
