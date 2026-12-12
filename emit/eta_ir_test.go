package emit_test

import (
	"strings"
	"testing"
)

// entryGo is a program's Go text as the compiler that ships prints it (staged_ir_test.go), or its refusal.
func entryGo(t *testing.T, src string) (string, error) {
	t.Helper()
	return compiledCode(t, "go", src)
}

// etaHead opens f; each case binds (dst, k) and returns.
const etaHead = "use go/encoding/hex\nexport fn f(n ∈ 0..100) (Int) {\n    src = array { 104, 105, 33 }\n"

// η FOR PRODUCTS (tables.md §2.5): a host call with m declared results at a
// producer's exit is the tuple of its results, p = ⟨π₁ p, …, πₘ p⟩. In program
// order (ADR 0052) a borrowing call's value is its result alone, so J writes the
// tuple out, the buffer beside the call's result; the state translation gives
// back the call's continuation (fn (d c) (tuple d c)), which η takes apart: the
// call is made once, and no product is built.
func TestAHostCallsResultsAreAProductByEta(t *testing.T) {
	a, err := compiledCode(t, "go", etaHead+`    (dst, k) = {
        var buf := array { 0 : _ ∈ 0..2 * len(src)-1 }
        c = hex.Encode(buf, src)
        (buf, c)
    }
    if k > 2 { len(dst) } else { 0 }
}`)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(a, "hex.Encode("); n != 1 {
		t.Errorf("the call is made %d times; η evaluates it once:\n%s", n, a)
	}
	if strings.Contains(a, "struct") {
		t.Errorf("a product was built where the host has two results:\n%s", a)
	}
}

// THROUGH EVERY FORM A TAIL PASSES THROUGH: an `if`'s arms and a loop's exits,
// each giving the call's two results or a tuple.
func TestEtaReachesArmsAndLoopExits(t *testing.T) {
	for _, body := range []string{
		`{
        var buf := array { 0 : _ ∈ 0..2 * len(src)-1 }
        if n > 50 { c = hex.Encode(buf, src); (buf, c) } else { (buf, 0) }
    }`,
		`{
        var buf := array { 0 : _ ∈ 0..2 * len(src)-1 }
        if n > 50 { (buf, 0) } else { c = hex.Encode(buf, src); (buf, c) }
    }`,
		`{
        var buf := array { 0 : _ ∈ 0..2 * len(src)-1 }
        loop i = 0 { i >= 2 -> { c = hex.Encode(buf, src); (buf, c) }; else -> again(i + 1) }
    }`,
	} {
		src := etaHead + "    (dst, k) = " + body + "\n    if k > 2 { len(dst) } else { 0 }\n}"
		if _, err := compiledCode(t, "go", src); err != nil {
			t.Errorf("%s: %v", body, err)
		}
	}
}

// A PATTERN OF ANOTHER SIZE, OR AN EXIT OF ONE VALUE, IS REFUSED BY NAME: η
// applies to a call declaring exactly as many results as the pattern has names.
func TestAnExitThatIsNotAnMTupleIsRefused(t *testing.T) {
	// the evaluator's words: a pattern of three names over a value of two components, one value no tuple to take apart
	for _, c := range []struct{ pattern, body, says string }{
		{"(dst, k, j)", `{ var buf := array { 0 : _ ∈ 0..5 }; c = hex.Encode(buf, src); (buf, c) }`, "a pattern of 3 name(s) takes apart a value of 2 components"},
		{"(dst, k)", `{ var buf := array { 0 : _ ∈ 0..5 }; buf }`, "a pattern of 2 names takes apart a product, and"},
	} {
		src := etaHead + "    " + c.pattern + " = " + c.body + "\n    len(dst)\n}"
		_, err := compiledCode(t, "go", src)
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s over %s: %v", c.pattern, c.body, err)
		}
	}
}
