package core

import "testing"

// A RULE'S BINDERS ARE NAMED APART FROM WHAT THEY STAND OVER: a name free in a term stays free under them. Hand-built, each a term that
// mentions the name its rule's binder would take.
func TestARulesBindersAreNamedApart(t *testing.T) {
	env := func() *Env {
		return &Env{Defs: map[string]*Term{}, Prim: map[string]bool{"f": true, "g": true, "if": true, "let": true, "+": true},
			Pure: map[string]bool{"f": true, "g": true, "if": true, "+": true, "let": true}, Word: testJS}
	}
	n, read := Name("n"), func(l, x string) *Term { return App(Name(GetName), Str(l), Name(x)) }
	spelled := func(x string, f *Term) *Term { return &Term{Kind: KFn, Params: []string{x}, Kids: f.Kids} }
	cases := []struct {
		what  string
		t     *Term
		want  string
		plant *bool
		wrong string
	}{
		{"a record's field, beside a field read from the version before",
			App(Name("let"), App(Name(RecName), Str("x y"), App(Name("g"), n), Name("r#x")),
				Fn([]string{"r"}, App(Name("f"), read("x", "r"), App(Name("f"), read("x", "r"), read("y", "r"))))),
			"(let (g n) (fn (r#x#2) (f r#x#2 (f r#x#2 r#x))))", &PlantFieldCaptured,
			"(let (g n) (fn (r#x) (f r#x (f r#x r#x))))"},
		{"a let in operator position, whose body mentions its binder's name free",
			App(App(Name("let"), App(Name("g"), n), spelled("c", Fn([]string{"b"}, Fn([]string{"y"},
				App(Name("f"), Name("b"), App(Name("f"), Name("b"), App(Name("f"), Name("c"), Name("y")))))))), n),
			"(let (g n) (fn (c#2) (f c#2 (f c#2 (f c n)))))", &PlantOpenedByHint,
			"(let (g n) (fn (c) (f c (f c (f c n)))))"},
	}
	for _, c := range cases {
		for _, planted := range []bool{false, true} {
			*c.plant = planted
			got, err := Normalize(c.t, env(), DefaultFuel)
			*c.plant = false
			want := c.want
			if planted {
				want = c.wrong
			}
			if err != nil {
				t.Fatalf("%s: %v", c.what, err)
			}
			if got.String() != want {
				t.Errorf("%s (planted %v): %s, want %s", c.what, planted, got, want)
			}
		}
	}
}
