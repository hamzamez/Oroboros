package main

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
	"github.com/hamzamez/Oroboros/ir/java"
)

// genOn is the file cmd/gen writes for src on target, in this process, so a planted fault reaches it.
func genOn(t *testing.T, src, target, ext string) string {
	t.Helper()
	dir, err := os.MkdirTemp(".", "resultsettest")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "p.oro"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "p."+ext)
	if err := run("../../targets", filepath.Join(dir, "p.oro"), target, out, "", "../../lib", false, ""); err != nil {
		t.Fatalf("%s: %v", target, err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// AN ENTRY POINT'S SIGNATURE IS ρ OF ITS HEADER'S SETS (ADR 0079; the book's finding 305): a result's as a parameter's, so a
// result declared inside 32 bits is the JVM's `int`, as its parameter was, where it was `long`; one declared wider, or not
// declared, is the word; two results are the record of their own types. On LLVM the declared set is the result's `range`, a
// fact its claim proved at the definition (ADR 0072), and the boundary C's word, as wideparam-2026-12-03 has it. THE PLANTED
// FAULTS: the IR forgetting the declared range (the JVM's `long` and LLVM's bare `i64` again), and the JVM's printer typing
// every integer result as the word whatever the IR says.
func TestAnEntryPointsResultIsItsDeclaredSet(t *testing.T) {
	const i32 = "set I32 = -2^31..2^31-1\n"
	cases := []struct{ name, src, want string }{
		{"in-int", i32 + "export fn half(x ∈ I32) (I32) { x / 2 }", `public static int \w+\(int v0\)`},
		{"past-int", "export fn grow(x ∈ 0..1000) (0..2^40) { x * x }", `public static long \w+\(int v0\)`},
		{"unstated", "export fn same(x ∈ 0..1000) { x + 1 }", `public static long \w+\(int v0\)`},
		{"two", i32 + "export fn two(x ∈ 0..1000) (I32, 0..2^40) { (x, x * x * x) }", `public record \w+\(int f0, long f1\)`},
	}
	for _, c := range cases {
		if got := genOn(t, c.src, "java", "java"); !regexp.MustCompile(c.want).MatchString(got) {
			t.Errorf("%s: want %s in\n%s", c.name, c.want, got)
		}
	}
	const in100 = "export fn f(x ∈ 0..1000) (0..100) { x / 10 }"
	llvm := `define range\(i64 0, 101\) i64 @\w+\(`
	for _, tg := range []string{"windows", "windows32"} {
		if got := genOn(t, in100, tg, "ll"); !regexp.MustCompile(llvm).MatchString(got) {
			t.Errorf("%s: want %s in\n%s", tg, llvm, got)
		}
	}

	ir.PlantResultSetUnstated = true
	got, gotLL := genOn(t, i32+"export fn half(x ∈ I32) (I32) { x / 2 }", "java", "java"), genOn(t, in100, "windows", "ll")
	ir.PlantResultSetUnstated = false
	if regexp.MustCompile(cases[0].want).MatchString(got) || regexp.MustCompile(llvm).MatchString(gotLL) {
		t.Errorf("the IR forgetting a result's declared range changed nothing:\n%s\n%s", got, gotLL)
	}
	java.PlantResultWord = true
	got = genOn(t, i32+"export fn half(x ∈ I32) (I32) { x / 2 }", "java", "java")
	java.PlantResultWord = false
	if regexp.MustCompile(cases[0].want).MatchString(got) {
		t.Errorf("the JVM typing every result as the word changed nothing:\n%s", got)
	}
}
