package main

import (
	"strings"
	"testing"

	"oroboros/emit"
)

// A FACT IS OF ITS OWN VARIABLE (the book's findings 194 and 195): two binders of one spelling, in scopes neither of which
// holds the other, are two variables, and what one is says nothing of the other.
func TestAFactIsOfItsOwnVariable(t *testing.T) {
	for _, c := range []struct {
		name, src, want string
		plant           *bool
	}{
		{"a block's name and its continuation's", `use io
export fn f(x ∈ 0..100, p ∈ Array(0..9)) (Int) where len(p) == 10 {
    (b, r) = {
        var c := array { 0 : i ∈ 0..9 }
        t = x + 1
        ignore(io.print_int(t))
        c[0] := t
        (c, t)
    }
    t = x + 200
    ignore(io.print_int(t))
    b[0] + r + p[t]
}
`, "< len(p) does not follow", &emit.PlantSpineNamesShared},
		{"a block's name and a name its continuation's pattern binds", `use io
export fn f(x ∈ 0..100, p ∈ Array(0..9)) (Int) where len(p) == 10 {
    (b, t) = {
        var c := array { 0 : i ∈ 0..9 }
        t = if x > 9 { 9 } else { x }
        ignore(io.print_int(t))
        c[0] := t
        (c, t + 200)
    }
    b[0] + p[t]
}
`, "does not follow", nil},
		{"an arm's name and a name after the join", `use io
use go/os
export fn f(x ∈ 0..100) (Int) {
    u = if x > 50 { t = x + 1; ignore(io.print_int(t)); ignore(io.print_int(t)); t } else { 7 }
    t = os.Getpid()
    assert ∀ k ∈ 0..x : t > k
    u + (if t > 5 { 1 } else { 0 })
}
`, "does not follow at its point", &emit.PlantNameKeptItsPast},
		{"a name of the value bound and the name it is bound to", `use io
use go/os
export fn f(x ∈ 0..100) (Int) {
    t = if x > 50 { t = x + 1; ignore(io.print_int(t)); ignore(io.print_int(t)); os.Getpid() } else { os.Getpid() }
    assert ∀ k ∈ 0..x : t > k
    if t > 5 { 1 } else { 0 }
}
`, "does not follow at its point", &emit.PlantNameKeptItsPast},
		{"a name of a loop's first value and the loop's variable", `use io
use go/os
export fn f(x ∈ 0..100) (Int) {
    loop t = { t = x + 1; ignore(io.print_int(t)); ignore(io.print_int(t)); os.Getpid() }, i = 0 {
        i > 3 -> { assert ∀ k ∈ 0..x : t > k; t }
        else -> again(os.Getpid(), i + 1)
    }
}
`, "does not follow at its point", &emit.PlantNameKeptItsPast},
	} {
		// the old refinement layer's words, or the evaluator's for an obligation that does not follow
		if _, err := onGo(t, c.src); !says(err, c.want+"|, which does not follow| is false here") { // open, or refuted
			t.Errorf("%s: want it refused, %q, got %v", c.name, c.want, err)
		}
		if c.plant == nil {
			continue
		}
		restore := oldPath() // the old checker's fault: its rule and this witness go at step 5(e1)
		*c.plant = true
		_, err := onGo(t, c.src)
		*c.plant = false
		restore()
		if err != nil {
			t.Errorf("%s: as before it is refused too, so the case cannot fail: %v", c.name, err)
		}
	}
	// and what a name is, it still is: the block's own, read through the pattern
	if _, err := onGo(t, `use io
export fn f(x ∈ 0..100, p ∈ Array(0..9)) (Int) where len(p) == 102 {
    (b, t) = {
        var c := array { 0 : i ∈ 0..9 }
        t = x + 1
        ignore(io.print_int(t))
        c[0] := t
        (c, t)
    }
    b[0] + p[t]
}
`); err != nil {
		t.Errorf("a block's own name handed on: %v", err)
	}
}

// A BLOCK THAT ENDS IN A STORE IS ITS STORE, over the block's own names: what a C string's claim asks of a table whose NUL the
// block stores.
func TestABlocksStoreIsItsName(t *testing.T) {
	src := func(v string) string {
		return `fn holds(t ∈ Array(0..255)) (Int) where ∃ i ∈ 0..len(t) - 1 : t[i] == 0 { len(t) }
export fn f(n ∈ 1..100, p ∈ Array(0..255)) (Int) where len(p) > 100 {
    text = {
        var t := array { p[k] : k ∈ 0..n }
        got = if n > 5 { 5 } else { n }
        t[got] := ` + v + `
        t
    }
    holds(text)
}
`
	}
	if _, err := onGo(t, src("0")); err != nil {
		t.Errorf("a 0 stored inside: %v", err)
	}
	if _, err := onGo(t, src("7")); err == nil || !strings.Contains(err.Error(), "holds requires ∃") {
		t.Errorf("a 7 stored: want it refused, got %v", err)
	}
	defer oldPath()() // the old checker's fault: its rule and this witness go at step 5(e1)
	emit.PlantBlocksStoreUnread = true
	_, err := onGo(t, src("0"))
	emit.PlantBlocksStoreUnread = false
	if err == nil {
		t.Error("with the block's store unread the program is accepted: the case cannot fail")
	}
}
