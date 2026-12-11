package golang

import "testing"

// AN UNUSED VALUE IS A STATEMENT (the Go spec's "Expression statements"): a call or a receive stands alone, anything else is
// assigned to the blank identifier. An unread os.Args() printed `os.Args`, which Go refuses (targetforms-2026-12-11);
// PlantDiscardBare is that.
func TestAnUnusedHostValueIsAStatement(t *testing.T) {
	cases := []struct {
		expr string
		n    int
		want string
	}{
		{"os.Args", 1, "_ = os.Args"},
		{"os.Getenv(k)", 1, "os.Getenv(k)"},
		{"(f(x))", 1, "(f(x))"},
		{"<-ch", 1, "<-ch"},
		{"len(s)", 1, "_ = len(s)"},
		{"m[k]", 2, "_, _ = m[k]"},
		{"strconv.Atoi(s)", 2, "strconv.Atoi(s)"},
		{"a + f(b)", 1, "_ = a + f(b)"},
		{"x.(T)", 1, "_ = x.(T)"},
	}
	// THE FAULT FIRST: the bare form fails a case, so the table can fail
	PlantDiscardBare = true
	bare := 0
	for _, c := range cases {
		if discard(c.expr, c.n) != c.want {
			bare++
		}
	}
	PlantDiscardBare = false
	if bare == 0 {
		t.Fatal("with PlantDiscardBare every case still passes: the table witnesses nothing")
	}
	for _, c := range cases {
		if got := discard(c.expr, c.n); got != c.want {
			t.Errorf("discard(%q, %d) = %q, want %q", c.expr, c.n, got, c.want)
		}
	}
}
