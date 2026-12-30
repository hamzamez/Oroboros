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

// provenSaid is what `oro check` prints of a program.
func provenSaid(t *testing.T, src string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old, said := os.Stdout, make(chan string)
	go func() { b, _ := io.ReadAll(r); said <- string(b) }()
	os.Stdout = w
	err = proven(filepath.Join("..", "..", "targets"), p, "go", filepath.Join("..", "..", "lib"), false, false)
	os.Stdout = old
	w.Close()
	out := <-said
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A LOOP NOT PROVEN TO END IS NAMED BY ITS LINE (underwrite-2026-12-23): `loops 1/3 terminate` did not say which. Once a line, though the loop is staged at each call of its
// definition; and one that is proven is not named. THE PLANTED FAULT: ir.PlantLoopUnplaced.
func TestALoopNotProvenToEndIsPlaced(t *testing.T) {
	const src = `fn collatz(n ∈ 1..1000) (Int) {
  loop k = n {
    k == 1 -> k
    k % 2 == 0 -> again(k / 2)
    else -> again((3 * k + 1) % 1000 + 1)
  }
}
export fn g(n ∈ 1..1000) (Int) { collatz(n) + collatz(n / 2 + 1) }
export fn h(n ∈ 1..1000) (Int) { loop i = 0 { i >= n -> i; else -> again(i + 1) } }
`
	const line = "g, line 2: this loop is not proven to end"
	if got := provenSaid(t, src); strings.Count(got, "not proven to end") != 1 || !strings.Contains(got, line) {
		t.Errorf("want one line, %q, got\n%s", line, got)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantLoopUnplaced = true
	defer func() { ir.PlantLoopUnplaced = false }()
	if got := provenSaid(t, src); strings.Contains(got, "not proven to end") {
		t.Errorf("with the fault planted it is named all the same:\n%s", got)
	}
}
