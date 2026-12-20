package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/eval"
)

// A TABLE HAS NO ZERO (data.md §4.6, X11; the book's finding 306): a zero exists only where it is derived, 0 in an integer
// set, `none` in an Option, a record's every component's, and a table's empty value is a real answer, as "" is a string's.
// The evaluator gave a program's table the empty table, which is a C struct's field's zero (its bytes', a (pointer, count) of
// zeros) and no other, so `zero(Page)` compiled and answered 0. THE PLANTED FAULT gives every table that zero again.
func TestATableHasNoZero(t *testing.T) {
	const page = "set Page = record { used ∈ 0..4096, payload ∈ Array(0..255) }\n" +
		"export fn n() (0..4096) { p = zero(Page); p.used + len(p.payload) }\n"
	const why = "its component payload ∈ Array(0..255) has no zero (data.md §4.6, X11)"
	if _, err := genGo(t, page); err == nil || !strings.Contains(err.Error(), why) {
		t.Errorf("a record with a table component: want refused with %q, got %v", why, err)
	}
	if _, err := genGo(t, "export fn n() (0..9) { p = zero(record { k ∈ 0..9, o ∈ Option(0..9) }); p.k }\n"); err != nil {
		t.Errorf("a record whose components have zeros: %v", err)
	}
	eval.PlantTableZero = true
	_, err := genGo(t, page)
	eval.PlantTableZero = false
	if err != nil {
		t.Errorf("under the planted fault the table's zero should be the empty table again: %v", err)
	}
}
