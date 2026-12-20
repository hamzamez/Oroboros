package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/core"
	"github.com/hamzamez/Oroboros/eval"
)

// A UNION, AN INTERSECTION AND A DIFFERENCE OF RANGES at a header and at a binder (core/setalg.go): the normal form of a finite union of
// intervals, a range or a separation. Each refusal's premise is the value outside the set it names.

func genSets(t *testing.T, src string) (string, error) {
	t.Helper()
	return surfaceGen(t, "go", map[string]string{"p.oro": src})
}

func TestAUnionOfRangesIsASet(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"a parameter, assumed", "set S = 0..9 ∪ 20..29\nexport fn f(a ∈ S) (Int) { if a > 9 { assert a >= 20; a } else { a } }\n", ""},
		{"a parameter, owed", "set S = 0..9 ∪ 20..29\nfn g(a ∈ S) (Int) { a }\nexport fn f(a ∈ 0..10) (Int) { g(a) }\n",
			"g requires 0 <= a && a <= 9 || 20 <= a && a <= 29"},
		{"a result", "export fn f(a ∈ 0..9) (0..9 ∖ 5..6) { if a == 5 || a == 6 { 0 } else { a } }\n", ""},
		{"a result left out", "export fn f(a ∈ 0..9) (0..9 ∖ 5..6) { a }\n", "does not establish its `ensure`"},
		{"an intersection, one range", "export fn f(a ∈ 0..9 ∩ 5..29) (5..9) { a }\n", ""},
		{"adjoining ranges, one range", "fn g(a ∈ 0..3 ∪ 4..9) (0..9) { a }\nexport fn f(a ∈ 0..9) (Int) { g(a) }\n", ""},
		{"the integers but 0", "export fn f(a ∈ 0..9, b ∈ (0..) ∖ 0..0) (Int) { a / b }\n", ""},
		{"nested", "export fn f(a ∈ (0..9 ∪ 20..29) ∖ (5..24)) (Int) { if a > 4 { assert a >= 25; a } else { a } }\n", ""},
		{"empty", "export fn f(a ∈ 0..3 ∩ 5..9) (Int) { a }\n", "is empty"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := genSets(t, c.src)
			if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
				t.Fatalf("want %q, got %v", c.want, err)
			}
			core.PlantSetAlgebraUnread = true
			defer func() { core.PlantSetAlgebraUnread = false }()
			_, err = genSets(t, c.src)
			if c.want == "" && err == nil || c.want != "" && err != nil && strings.Contains(err.Error(), c.want) {
				t.Fatalf("unread, the same answer: %v", err)
			}
		})
	}
}

// TestABindersSetIsOwed: `x ∈ S = e` claims e ∈ S whatever S is. A union's claim, a separation's and an unknown name's were dropped.
func TestABindersSetIsOwed(t *testing.T) {
	dropped, unbound := &core.PlantBinderSetDropped, &eval.PlantBinderSetUnbound
	for _, c := range []struct {
		name, body, want string
		plant            *bool
	}{
		{"a union", "x ∈ 0..3 ∪ 5..9 = a; x", "the claim x is in its set is not proven", dropped},
		{"an intersection", "x ∈ 0..3 ∩ 0..9 = a; x", "the claim x ∈ 0..3 is not proven", dropped},
		{"a separation", "x ∈ set { n ∈ 0..9 : n != 4 } = a; x", "the claim x is in its set is not proven: x != 4", dropped},
		{"a separation's base", "x ∈ set { n ∈ 0..5 : n != 14 } = a; x", "the claim x ∈ 0..5 is not proven", dropped},
		{"no set", "x ∈ Nosuch = a; x", "names Nosuch, which is no set", unbound},
		{"a table of no set", "x ∈ Array(Nosuch) = array { a }; x[0]", "names Nosuch, which is no set", unbound},
	} {
		t.Run(c.name, func(t *testing.T) {
			src := "export fn f(a ∈ 0..9) (Int) { " + c.body + " }\n"
			if _, err := genSets(t, src); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want %q, got %v", c.want, err)
			}
			*c.plant = true
			defer func() { *c.plant = false }()
			if _, err := genSets(t, src); err != nil && strings.Contains(err.Error(), c.want) {
				t.Fatalf("with the fault the same refusal: %v", err)
			}
		})
	}
	// and a true one is proven, and known after
	if _, err := genSets(t, "export fn f(a ∈ 5..9) (Int) { x ∈ 0..3 ∪ 5..9 = a; assert x != 4; 10 / (x - 4) }\n"); err != nil {
		t.Fatal(err)
	}
}
