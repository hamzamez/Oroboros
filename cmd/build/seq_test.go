package main

import (
	"testing"

	"oroboros/ir"
)

// A CALLBACK'S TABLE PARAMETER IS A BOUNDARY (golibseq-2026-11-29): its claim's
// set is the host's promise (ADR 0053 item 4), which fixes the elements'
// representation (Theorem D′) and states their set. Each piece of a
// SplitSeq is read as Go's string of its bytes. Planted:
// the parameter in no class of its own, and its elements are a table's nothing
// declares.
func TestACallbacksTableIsABoundary(t *testing.T) {
	const src = `use go
use go/bytes
use go/fmt
export fn main() {
    t = array { 97, 10, 98, 44, 99 }
    bytes.SplitSeq(t, array { 44 }, fn(v) { fmt.Println(go.string_of_bytes(v)); true })
    fmt.Println("end")
}
`
	const want = "a b c end"
	got, err := runOn(t, src, "go")
	if err != nil || got != want {
		t.Fatalf("the pieces of SplitSeq are %q, %v; want %q", got, err, want)
	}
	ir.PlantCallbackTableUnfixed = true
	defer func() { ir.PlantCallbackTableUnfixed = false }()
	if got, err := runOn(t, src, "go"); err == nil && got == want {
		t.Error("with the parameter in no class the program still answers, so the test cannot fail")
	} else {
		t.Logf("planted: %q, %v", got, err)
	}
}
