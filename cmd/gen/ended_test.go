package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A REFUSAL NAMES WHAT ENDED THE FACT IT RESTS ON (ADR 0261 item 5; ir/ended.go): the nearest write or call the claim would follow without, and nothing where it would not follow without any.
func TestARefusalNamesWhatEndedItsFact(t *testing.T) {
	planted.Beside(t)
	const (
		head = "export fn f(n ∈ 0..9, m ∈ 0..9) (Int) {\n    var b := array { 0 : _ ∈ 0..9 }\n"
		tail = "\n    b[3]\n}\n"
		ends = "what it rests on ended at "
		// were the store to leave b as it was, b[3] is 1 and the guard says 2: everything follows from that, and the store ended nothing
		absurd = "export fn f(n ∈ 0..9, m ∈ 0..9, p ∈ 0..9) (Int) {\n    var b := array { 0 : _ ∈ 0..9 }\n    b[3] := 1\n    b[n] := m\n    if b[3] == 2 { assert p < 5; () } else { () }" + tail
		making = "fn total(b ∈ Array(0..9) inout) (Int) where len(b) > 1 { b[0] + b[1] }\nexport fn pair(n ∈ 0..1000) (Int) {\n    var t := array { n : _ ∈ 0..1 }\n    total(t)\n}\n"
	)
	for _, c := range []struct{ what, src, by string }{
		{"a store", head + "    b[3] := 7\n    b[n] := m\n    assert b[3] == 7" + tail, "`b[n] := m`, which may write the place it reads"},
		{"the store that did, of three", head + "    b[3] := 7\n    b[n] := m\n    b[4] := 1\n    b[5] := m\n    assert b[3] == 7" + tail, "`b[n] := m`, which"},
		{"a loop's store", head + "    b[3] := 7\n    loop i = 0 { i >= n -> (); else -> { b[i] := m; again(i + 1) } }\n    assert b[3] == 7" + tail, "`b[i] := m`, which"},
		{"a store in an arm", head + "    b[3] := 7\n    if n > m { b[n] := m } else { () }\n    assert b[3] == 7" + tail, "`b[n] := m`, which"},
		{"a function's store", "fn clear(b ∈ Array(0..9) inout, i ∈ 0..9) () where i < len(b) { b[i] := 0 }\n" + head + "    b[3] := 7\n    clear(b, n)\n    assert b[3] == 7" + tail, "`b[i] := 0`, which"},
		{"a store, of every place", head + "    loop i = 0 { i >= 10 -> (); else -> { b[i] := i; again(i + 1) } }\n    b[n] := m\n    assert ∀ k ∈ 0..9 : b[k] == k" + tail, "`b[n] := m`, which"},
		{"a host's call lent the buffer", "use go/crypto/subtle\n" + head + "    b[3] := 7\n    ignore(subtle.ConstantTimeCopy(1, b, array { 9, 9, 9, 9, 9, 9, 9, 9, 9, 9 }))\n    assert b[3] == 7" + tail,
			"`go/crypto/subtle.ConstantTimeCopy(1, …, …)`, which may write what it reads"},
		{"a host's call given the object", "use go/index/suffixarray\nuse go/index/suffixarray/Index\nuse go/io as gio\nexport fn f(i ∈ `go/index/suffixarray`.Index) (Int) {\n    k = Index.size(i)\n    ignore(Index.Write(i, gio.Discard()))\n    assert Index.size(i) == k\n    k\n}\n",
			"`go/index/suffixarray/Index.Write(i, go/io.Discard())`, which may write what it reads"},

		{"never known", head + "    b[3] := m\n    b[n] := m\n    assert b[3] == 7" + tail, ""},
		{"of no memory", head + "    b[n] := m\n    assert n < 9" + tail, ""},
		{"where the write is known to have written", absurd, ""},
		{"a buffer's making", making, ""},
		{"what a store wrote", head + "    b[3] := 7\n    b[3] := m\n    assert b[3] == m && m < 9" + tail, ""},
	} {
		_, err := genGo(t, c.src)
		if err == nil {
			t.Errorf("%s: accepted", c.what)
			continue
		}
		if c.by == "" && strings.Contains(err.Error(), ends) || !strings.Contains(err.Error(), c.by) || c.by != "" && !strings.Contains(err.Error(), ends+c.by) {
			t.Errorf("%s: want %q, got %v", c.what, c.by, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	src := head + "    b[3] := 7\n    b[n] := m\n    assert b[3] == 7" + tail
	ir.PlantEndedUnsaid = true
	_, err := genGo(t, src)
	ir.PlantEndedUnsaid = false
	if err == nil || strings.Contains(err.Error(), ends) {
		t.Errorf("with nothing named: %v", err)
	}
	ir.PlantOwnStoreNamed = true
	_, err = genGo(t, making)
	ir.PlantOwnStoreNamed = false
	if err == nil || !strings.Contains(err.Error(), ends) {
		t.Errorf("with the compiler's own store named: %v", err)
	}
	ir.PlantEndedAbsurd = true
	_, err = genGo(t, absurd)
	ir.PlantEndedAbsurd = false
	if err == nil || !strings.Contains(err.Error(), ends) {
		t.Errorf("with a contradiction taken for a proof: want the store named, got %v", err)
	}
}
