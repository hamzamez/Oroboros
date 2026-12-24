package core

import (
	"strings"
	"testing"
)

// THREE READINGS OF A TARGET FILE the survey generators found when they began
// writing J (jswitch5b, step 5b.3), each a declaration no hand file had made.
func TestJReadsWhatTheGeneratorsWrite(t *testing.T) {
	read := func(src, target string) string {
		t.Helper()
		fs, err := ReadTargetFormsIn(nil, src, "x.oro", target)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if m, ok := fs[0].(ModuleForm); ok {
			fs = m.Items
		}
		if d, ok := fs[0].(*HostDecl); ok {
			return d.Name + " " + d.Result.String() + " " + d.Body.Template
		}
		return fs[0].(Datum).T.String()
	}
	// A QUOTED NAME IS THE NAME ITSELF: text/scanner's constant `Int` is not the
	// language's set, which `Int` unquoted is (σ_J, ADR 0067 item 3).
	if got := read("module m {\n    `Int` ∈ set { -3 } = host \"scanner.Int\"\n}\n", ""); !strings.Contains(got, "Int (int -3 -3)") {
		t.Errorf("a quoted constant was read as the set: %s", got)
	}
	if got := read("module m {\n    Int ∈ set { -3 } = host \"scanner.Int\"\n}\n", ""); !strings.Contains(got, "int (int -3 -3)") {
		t.Errorf("the control: unquoted, the name is the set's: %s", got)
	}
	// A quoted name is one operand of a model's form: `underlying `a_b` -1..1`
	// does not subtract.
	if got := read("underlying `elf-R_386` -1..1\n", ""); !strings.Contains(got, "(underlying elf-R_386 (int -1 1))") {
		t.Errorf("a quoted operand took the next one as a difference: %s", got)
	}
	// A QUOTED SPLICE NAMES ITS PARAMETER: `${`scope_id`}` is the hole of the
	// binder `scope_id`, as the binder is quoted.
	if got := read("module m {\n    fn f(`scope_id` ∈ Int) (Int) { host expr \"F(${`scope_id`})\" }\n}\n", ""); !strings.Contains(got, "F(%s)") {
		t.Errorf("a quoted splice was left unfilled: %s", got)
	}
	// PAST THE NINTH OPERAND an x86 hole is braced: `%10` is operand 1 and `0`.
	var ps, holes []string
	for _, n := range strings.Split("abcdefghij", "") {
		ps = append(ps, n+" ∈ Int")
		holes = append(holes, "${"+n+"}")
	}
	src := "module m {\n    fn f(" + strings.Join(ps, ", ") + ") (Int) { host stmt \"" + strings.Join(holes, " ") + "\" }\n}\n"
	if got := read(src, "windows"); !strings.Contains(got, "%9 %{10}") {
		t.Errorf("the tenth operand's hole: %s", got)
	}
}

// σ_J IS INJECTIVE ON THE LANGUAGE'S SETS: the name `Int` is quoted, since `Int`
// unquoted is the set `int` (ADR 0067 item 3), and the two would spell alike.
func TestSpellQuotesALanguageSetsSpelling(t *testing.T) {
	for n, want := range map[string]string{"Int": "`Int`", "Bool": "`Bool`", "int": "int", "Index": "Index"} {
		if got := Spell(n); got != want {
			t.Errorf("Spell(%q) = %s, want %s", n, got, want)
		}
	}
}

// `pub` MARKS A MODULE'S MEMBER (ADR 0078 for targets): a declaration outside every module is the target's realization,
// no program's to name, so `pub` there is refused; inside a module it is read, and an item marked twice is not.
func TestPubMarksAModulesMember(t *testing.T) {
	if _, err := ReadTargetFormsIn(nil, "pub fn f() (Int) { host expr \"1\" }\n", "x.oro", "go"); err == nil ||
		!strings.Contains(err.Error(), "module's member") {
		t.Errorf("pub outside a module: want it refused, got %v", err)
	}
	forms, err := ReadTargetFormsIn(nil, "module m {\n    pub fn f() (Int) { host expr \"1\" }\n    fn g() (Int) { host expr \"2\" }\n}\n", "x.oro", "go")
	if err != nil {
		t.Fatal(err)
	}
	var marked []string
	for _, f := range forms[0].(ModuleForm).Items {
		if d, ok := f.(Datum); ok && hostWord(d.T) == "pub" {
			for _, n := range d.T.Kids[1:] {
				marked = append(marked, n.Name)
			}
		}
	}
	if len(marked) != 1 || marked[0] != "f" {
		t.Errorf("want f in m's interface and g not: %v", marked)
	}
	starts, err := TargetItemStarts("module m {\n    pub fn f() (Int) { host expr \"1\" }\n    fn g() (Int) { host expr \"2\" }\n}\n", "go", ".", ".")
	if err != nil || len(starts) != 1 {
		t.Errorf("the migration's offsets: want g alone, got %v, %v", starts, err)
	}
}
