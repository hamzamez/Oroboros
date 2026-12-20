package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/eval"
)

// AN ENTRY POINT'S ARROW IS REFUSED SAYING SO (eval/entry.go; ADR 0178, the book's finding 321): a host has no function of the language to give, and an export's
// parameter `k ∈ fn(u ∈ 0..9) (Int) pure` was a table's unknown, `k(n)` refused as an indexing. A definition's arrow, called or not, is still given at each call.
func TestAnEntryPointsArrowIsRefusedSayingSo(t *testing.T) {
	const entry = "export fn f(k ∈ fn(u ∈ 0..9) (Int) pure, n ∈ 0..9) (Int) { k(n) }\n"
	const def = "fn g(k ∈ fn(u ∈ 0..9) (Int) pure, n ∈ 0..9) (Int) { k(n) }\n" +
		"fn h(k ∈ fn(u ∈ 0..9) (Int) pure) (Int) { k(1) }\n" +
		"export fn f(n ∈ 0..9) (Int) { g(fn(u ∈ 0..9) (Int) { u * 2 }, n) }\n"
	if _, err := genGo(t, entry); err == nil || !strings.Contains(err.Error(), "f's parameter k is a function, and an entry point's parameters are given by its host") {
		t.Errorf("want the entry point's arrow refused saying so, got %v", err)
	}
	if _, err := genGo(t, def); err != nil {
		t.Errorf("a definition's arrow: %v", err)
	}
	eval.PlantEntryArrowATable = true
	_, err := genGo(t, entry)
	eval.PlantEntryArrowATable = false
	if err == nil || !strings.Contains(err.Error(), "is an indexing") {
		t.Errorf("with the arrow a table's unknown, want the indexing's refusal, got %v", err)
	}
}
