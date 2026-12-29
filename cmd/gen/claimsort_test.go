package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A TEXT IN A CLAIM IS NO NUMBER (eval/claimsort.go). To the prover it is a number nobody chose, each proof's own, so an order of texts was proven one way by one theorem and the other way by another, and from the two that 70 is a place of a table of two.
func TestATextInAClaimIsNoNumber(t *testing.T) {
	planted.Beside(t)
	const two = "use io\nuse time\nfn one(n ∈ Nat) () ensure \"a\" < \"b\" { }\nfn two(n ∈ Nat) () ensure \"b\" < \"a\" { }\n" +
		"export fn main() () {\n    n = if time.unix() < 0 { 1 } else { 70 }\n    u = array { 5, 6 }\n    assert one(1)\n    assert two(1)\n    io.print_int(u[n])\n}\n"
	ask := func(claim string) string {
		return "use go/strings\nexport fn h(s ∈ String, t ∈ Array(String)) (Int) where len(t) > 0 { assert " + claim + "; 1 }\n"
	}
	gen := func(src string) string {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
		if err == nil {
			return ""
		}
		return err.Error()
	}
	const takes, beside = "takes numbers, and is given a text", "compares a text with a number"
	for _, c := range []struct{ src, want string }{
		{two, "`<` " + takes},
		{ask(`s < t[0]`), "`<` " + takes},
		{ask(`"a" <= "b"`), "`<=` " + takes},
		{ask(`t[0] + 1 == 1 + t[0]`), "`+` " + takes},
		{ask(`s & 1 == s & 1`), "`&` " + takes},
		{ask(`(if s == "a" { t[0] } else { s }) * 2 == 2`), "`*` " + takes},
		{ask(`strings.ToUpper(s) + 1 == 1 + strings.ToUpper(s)`), "`+` " + takes},
		{ask(`∀ k ∈ 0..len(t) - 1 : t[k] < "zz"`), "`<` " + takes},
		{ask(`s == 1`), beside},
		{ask(`t[0] != 1`), beside},
		{ask(`∃ a ∈ String : a == 1`), beside},
		{ask(`s ∈ 0..5`), beside},
		{ask(`strings.ToUpper(5) == strings.ToUpper(5)`), "is given a number"},
		{"use go\nexport fn h(b ∈ go.bytestring) (Int) { assert b + 1 == 1 + b; 1 }\n", "`+` " + takes},
		{ask(`s == t[0] || s != t[0]`), ""},
		{ask(`(∀ a ∈ String : a == a) && strings.ToUpper(s) == strings.ToUpper(s)`), ""},
		{ask(`strings.Count(s, "a") + 1 > strings.Count(s, "a")`), ""},
		{ask(`"a" != "b"`), ""},
	} {
		if got := gen(c.src); c.want == "" && got != "" || c.want != "" && !strings.Contains(got, c.want) {
			t.Errorf("want %q, got %q of\n%s", c.want, got, c.src)
		}
	}
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&eval.PlantTextIsANumber}, func() {
		if got := gen(two); got != "" {
			t.Errorf("with the fault the two theorems are proven and the program compiles, and got %q", got)
		}
		if got := gen(ask(`t[0] + 1 == 1 + t[0]`)); got != "" {
			t.Errorf("with the fault a text is added to: %q", got)
		}
	})
}
