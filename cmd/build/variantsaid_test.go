package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A VARIANT GIVEN FOR ITS PAYLOAD IS SAID AS ONE (the book's finding 342): CreateWindowExA answers an Option(HWND), and given where an
// HWND is wanted it was "a tuple of 2 is a tuple", its representation's words. It is a value of Option, a variant, and the refusal says
// so and how it is taken apart. PlantVariantSaidAsTuple says it as a tuple again.
func TestAVariantGivenForItsPayloadIsSaid(t *testing.T) {
	planted.Beside(t)
	const src = "use windows/winuser\n\nexport fn main() {\n" +
		"    w = winuser.CreateWindowExA(0, \"STATIC\", \"\", 2^31, 0, 0, 10, 10, 'none, 'none, 'none, 'none)\n" +
		"    ignore(winuser.SetWindowTextA(w, \"hello\"))\n}\n"
	const want = "is a value of Option, a variant, but `windows/windef`.HWND is required here: take it apart with `case … { 'some(x) -> …; 'none -> … }`"
	if _, err := buildOnly(t, src, "windows"); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("an Option given for its HWND: %v; want %q", err, want)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantVariantSaidAsTuple, eval.PlantTupleCounted = true, true
	defer func() { eval.PlantVariantSaidAsTuple, eval.PlantTupleCounted = false, false }()
	if _, err := buildOnly(t, src, "windows"); err == nil || !strings.Contains(err.Error(), "a tuple of 2 is a tuple") {
		t.Errorf("with the variant said as a tuple, the refusal is %v: the test cannot see the fault", err)
	}
}

// A C STRING'S VARIANT IS ITS DECLARATION (the book's finding 343): a table with no 0 at CreateFileA's C-string parameter is refused by
// the `where` of the variant the compiler makes for it (ADR 0168), which the refusal named `CreateFileA#nul1`, a name no program wrote.
// It is named CreateFileA. PlantVariantNamed names the variant again. (`p(i)` is J, a table being a function: the same term as `p[i]`.)
func TestACStringsVariantIsItsDeclaration(t *testing.T) {
	planted.Beside(t)
	const src = "use windows/fileapi\nuse windows/handleapi\n\nexport fn main() {\n" +
		"    case fileapi.CreateFileA(array { 97, 98 }, 2^31, 1, 'none, 3, 128, 'none) {\n" +
		"        'some(h) -> ignore(handleapi.CloseHandle(h))\n        'none -> ()\n    }\n}\n"
	const want = "`windows/fileapi`.CreateFileA's `where` is false at a call: `windows/fileapi`.CreateFileA requires ∃ i ∈ 0..len(p) - 1 : p(i) == 0"
	if _, err := buildOnly(t, src, "windows"); err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "#nul") {
		t.Errorf("a table with no 0 at CreateFileA: %v; want %q", err, want)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantVariantNamed = true
	defer func() { core.PlantVariantNamed = false }()
	if _, err := buildOnly(t, src, "windows"); err == nil || !strings.Contains(err.Error(), "CreateFileA#nul1") {
		t.Errorf("with the variant named, the refusal is %v: the test cannot see the fault", err)
	}
}

// A SEGMENT'S VARIANT IS ITS DECLARATION TOO: b[lo:hi] handed to WriteFile calls WriteFile, whatever variant takes the two ends. PlantVariantNamed names it `WriteFile#seg0`.
func TestASegmentsVariantIsItsDeclaration(t *testing.T) {
	planted.Beside(t)
	for _, n := range []string{"go/sort.Ints#seg0", "go/sort.Ints#seg", "m.f#seg0-1"} {
		if got := core.ShowName(n); strings.Contains(got, "#") {
			t.Errorf("%s is shown as %s", n, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	core.PlantVariantNamed = true
	defer func() { core.PlantVariantNamed = false }()
	if got := core.ShowName("go/sort.Ints#seg0"); !strings.Contains(got, "#seg0") {
		t.Errorf("with the variant named it is shown as %s: the test cannot see the fault", got)
	}
}
