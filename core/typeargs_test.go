package core

import (
	"reflect"
	"testing"
)

// TYPE ARGUMENTS ON VARIANT TYPES (spec/data.md §5.5.3–§5.5.5).
//
// A declaration `(variant (F T…) (c P)…)` is a type constructor F : Typeⁿ → Type,
// an instance is the substitution σ = [A⃗/T⃗] applied to every payload, and it
// is identified APPLICATIVELY by the declaration and its arguments. Arguments
// are never inferred: inside a program reduction erases every variant, and at a
// boundary the signature writes them, which is the only place one is needed.

func TestAnAppliedTypeHasOneCanonicalSpelling(t *testing.T) {
	for src, want := range map[string]string{
		"(result int string)":         "result(int, string)",
		"(result (option int) int)":   "result(option(int), int)",
		"(result (int 0 255) string)": "result(int 0 255, string)",
		"(int int)":                   "", // `int` is the type language's own head
		"(result (buffer int) int)":   "", // ADR 0020 rule 6
	} {
		term, err := ParseTerm(src)
		if err != nil {
			t.Fatal(err)
		}
		if got := TypeTerm(term); got != want {
			t.Errorf("%s spells %q, want %q", src, got, want)
		}
	}
	// THE AMBIGUITY WITNESS: `(p string)` is a named parameter wherever a
	// parameter list is read, so TypeName, which reads parameter lists, must not
	// take it for `p` applied to `string`. Admitting it there renamed every
	// named parameter and broke every refinement keyed by one.
	if term, _ := ParseTerm("(p string)"); TypeName(term) != "" {
		t.Errorf("TypeName read the named parameter (p string) as an applied type")
	}
	head, args, ok := Applied("result(option(int), int 0 255)")
	if !ok || head != "result" || !reflect.DeepEqual(args, []string{"option(int)", "int 0 255"}) {
		t.Errorf("an argument may itself be applied or contain spaces: %q %q %v", head, args, ok)
	}
	if _, _, ok := Applied("prod(int, int)"); ok {
		t.Error("a tuple is not an applied variant type")
	}
}
