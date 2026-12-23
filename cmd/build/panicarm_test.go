package build

import "testing"

// GO'S PANIC ANSWERS NOTHING (ADR 0090): its result is ∅, so an arm that ends in one gives the join no value, whatever the join is of. Declared as answering Any it was given `v3 = "none"`,
// a string where the join holds a reflect.Type, which Go refuses (golib3-refl-2026-12-23).
func TestAPanicIsAnArmOfAnything(t *testing.T) {
	t.Parallel()
	const src = "use go\nuse go/reflect\nuse go/reflect/Type\nfn f(s ∈ Option(reflect.Type)) (reflect.Type) { case s { 'some(x) -> x; 'none -> go.panic(\"none\") } }\n" +
		"export fn main() { go.println(Type.Kind(f(reflect.TypeOf(3)))) }\n"
	runOn(t, src, "go")
}
