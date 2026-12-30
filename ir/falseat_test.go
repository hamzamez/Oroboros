package ir

import (
	"github.com/hamzamez/oroboros/planted"
	"math/big"
	"regexp"
	"strings"
	"testing"
)

// A REFUSAL SAYS WHERE ITS CLAIM IS FALSE (known.go's falseAt; plan item 5, refusal-model-2026-12-17): where the quick decision
// finds a model of what is known with the goal negated, its values, said in the program's names after the `known:` line,
// falsify the claim. Each program's line is read back and its values put in the claim. The refusal's composition asks the
// prover again (does the conjunct follow alone? its negation?), and each attempt writes the claim's model, so the one said is
// taken where the line is: the first form said a model of the goal itself, `i = 0, len(t) = 1` for `i < len(t)`. THE PLANTED
// FAULTS model the facts without the negated goal, whose values need not falsify anything, and say no values.
func TestARefusalSaysWhereItIsFalse(t *testing.T) {
	planted.Beside(t)
	cases := []struct {
		src   string
		false func(v map[string]*big.Int) bool // the claim false at the values
	}{
		{"fn g(n ∈ 0..20) (Int) where n < 10 { n }\nexport fn f(n ∈ 0..20) (Int) { g(n) }\n",
			func(v map[string]*big.Int) bool {
				return v["n"] != nil && v["n"].Cmp(big.NewInt(10)) >= 0 && v["n"].Cmp(big.NewInt(20)) <= 0
			}},
		{"export fn f(t ∈ Array(Int), i ∈ 0..100) (Int) { if i < len(t) + 2 { t[i] } else { 0 } }\n",
			func(v map[string]*big.Int) bool {
				return v["i"] != nil && v["len(t)"] != nil && v["i"].Cmp(v["len(t)"]) >= 0
			}},
		{"export fn f(t ∈ Array(Int), i ∈ 0..100, j ∈ 0..100) (Int) { k = i + j; if k >= 150 { t[k - 100] } else { 0 } }\n",
			func(v map[string]*big.Int) bool {
				if v["i"] == nil || v["j"] == nil || v["len(t)"] == nil {
					return false
				}
				k := new(big.Int).Add(v["i"], v["j"])
				return k.Cmp(big.NewInt(150)) >= 0 && new(big.Int).Sub(k, big.NewInt(100)).Cmp(v["len(t)"]) >= 0
			}},
	}
	pair := regexp.MustCompile(`([^,=]+?) = (-?\d+)`)
	values := func(src string) (map[string]*big.Int, string) {
		err := CompileWhole(program(t, src), "go")
		if err == nil {
			t.Fatalf("want refused:\n%s", src)
		}
		msg := err.Error()
		i := strings.Index(msg, "false at: ")
		if i < 0 {
			return nil, msg
		}
		line := msg[i+len("false at: "):]
		if j := strings.IndexByte(line, '\n'); j >= 0 {
			line = line[:j]
		}
		v := map[string]*big.Int{}
		for _, m := range pair.FindAllStringSubmatch(line, -1) {
			k, _ := new(big.Int).SetString(m[2], 10)
			v[strings.TrimSpace(m[1])] = k
		}
		return v, msg
	}
	for _, c := range cases {
		v, msg := values(c.src)
		if v == nil || !c.false(v) {
			t.Errorf("want values where the claim is false, got %v:\n%s", v, msg)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantInstanceWithoutGoal = true
	v, _ := values(cases[0].src)
	PlantInstanceWithoutGoal = false
	if v != nil && cases[0].false(v) {
		t.Errorf("with the facts modelled without the negated goal: want values where the claim holds, the test sees %v", v)
	}
	PlantInstanceUnsaid = true
	v, _ = values(cases[0].src)
	PlantInstanceUnsaid = false
	if v != nil {
		t.Errorf("with no values said: the test reads %v", v)
	}
}

// THE VALUES SAY WHAT THEY DO NOT SETTLE (known.go's anyValueOf): a claim that reads a function of the logic is false in the model by a value the function does not have, and "false at: k = 0" was said of a claim that holds there.
func TestARefusalSaysWhoseValueIsFree(t *testing.T) {
	planted.Beside(t)
	const src = `fn sumto(t ∈ Array(Int), n ∈ Nat) (Int) { if n <= 0 { 0 } else { sumto(t, n - 1) + t[n - 1] } }
export fn f(t ∈ Array(0..9), k ∈ 0..9) (r ∈ Int) where k <= len(t) ensure r == sumto(t, k) { 0 }
`
	const summed = "export fn f(n ∈ 0..1000) (r ∈ Int) ensure 2 * r == n * (n - 1) { loop i = 0, s = 0 { i >= n -> s; else -> again(i + 1, s + i) } }\n"
	const over = "export fn f(n ∈ 0..1000) (r ∈ Int) ensure r <= 10 { loop i = 0, s = 0 { i >= n -> s; else -> again(i + 1, s + i) } }\n"
	said := func(src string) string {
		err := CompileWhole(program(t, src), "go")
		if err == nil {
			t.Fatal("want refused")
		}
		_, line, _ := strings.Cut(err.Error(), "false at: ")
		line, _, _ = strings.Cut(line, "\n")
		return line
	}
	if got := said(src); !strings.HasSuffix(got, ", for all that is known of sumto") {
		t.Errorf("the line is %q", got)
	}
	// true, and not proven: the values are of a sum the loop does not give
	if got := said(summed); !strings.HasSuffix(got, ", for all that is known of what the loop gives") {
		t.Errorf("of a loop's result the line is %q", got)
	}
	if got := said(over); strings.Contains(got, "for all") || got == "" { // false, and at a value a run had
		t.Errorf("of a claim a run is false at the line is %q", got)
	}
	if !planted.Due(t) {
		return
	}
	PlantLoopsGiftUnsaid = true
	got := said(summed)
	PlantLoopsGiftUnsaid = false
	if strings.Contains(got, "for all") {
		t.Errorf("with the loop unsaid the line is %q", got)
	}
	PlantFalseAtSymbolUnsaid = true
	defer func() { PlantFalseAtSymbolUnsaid = false }()
	if got := said(src); strings.Contains(got, "sumto") {
		t.Errorf("with the function unsaid the line is %q", got)
	}
}

// THE VALUES SAID ARE MULTIPLIED (known.go's productsAt): each claim here is of a product, and is false at the values its refusal says.
func TestAFalseAtMultiplies(t *testing.T) {
	planted.Beside(t)
	said := func(src string) map[string]int64 {
		err := CompileWhole(program(t, src), "go")
		if err == nil {
			t.Fatalf("want refused:\n%s", src)
		}
		_, line, ok := strings.Cut(err.Error(), "false at: ")
		if !ok {
			return nil
		}
		line, _, _ = strings.Cut(line, "\n")
		v := map[string]int64{}
		for _, m := range regexp.MustCompile(`(\w+) = (-?\d+)`).FindAllStringSubmatch(line, -1) {
			k, _ := new(big.Int).SetString(m[2], 10)
			v[m[1]] = k.Int64()
		}
		return v
	}
	const hill = "fn g(h ∈ 0..20) (r ∈ Int) ensure r <= 99 { h * (20 - h) }\nexport fn f(h ∈ 0..20) (Int) { g(h) }\n"
	if v := said(hill); v == nil || v["h"]*(20-v["h"]) <= 99 {
		t.Errorf("h * (20 - h) <= 99 is said to be false at %v", v)
	}
	const area = "fn g(a ∈ 1..50, b ∈ 1..50) (r ∈ Int) ensure r != 391 { a * b }\nexport fn f(a ∈ 1..50, b ∈ 1..50) (Int) { g(a, b) }\n"
	if v := said(area); v != nil && v["a"]*v["b"] != 391 { // 17 · 23 and no other, which may not be found
		t.Errorf("a * b != 391 is said to be false at %v", v)
	}
	if !planted.Due(t) {
		return
	}
	PlantModelsProductBelieved = true
	defer func() { PlantModelsProductBelieved = false }()
	if v := said(hill); v == nil || v["h"]*(20-v["h"]) > 99 {
		t.Errorf("with the model's product believed, the values said are to be no counterexample, so the witness can fail: %v", v)
	}
}
