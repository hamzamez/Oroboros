package build

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// draftOf builds src as a draft, and gives what it owes, as it is said, and how to run it.
func draftOf(t *testing.T, src, target string) (said string, again func(args ...string) (string, bool), err error) {
	t.Helper()
	dir := t.TempDir()
	path, art := filepath.Join(dir, "p.oro"), filepath.Join(dir, "p.exe")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	var notes bytes.Buffer
	err = Run(Options{Targets: "../../targets", Path: "../../lib", Src: path, Target: target, Out: art, Draft: true, Notes: &notes})
	return notes.String(), func(args ...string) (string, bool) {
		b, err := program(art, args...).Output()
		return strings.TrimSpace(string(b)), err != nil
	}, err
}

// WHAT A DRAFT LEAVES IS SAID, AND NOTHING TAKES IT AS KNOWN (ADR 0321; eval/draft.go). total is of the logic, so no run decides a claim of it, and the compiler does not prove these. An index that the body of `at` proves of its `where` is asked again at a
// call whose `where` was left, and stops the program where it is outside; a theorem that is not proven says nothing where it is used.
func TestADraftTakesNothingLeftAsKnown(t *testing.T) {
	planted.Beside(t)
	const (
		head  = "use io\nuse os\nfn total(n ∈ Nat) (r ∈ Int) { if n == 0 { 0 } else { total(n - 1) + n } }\n"
		at    = head + "fn at(t ∈ Array(Int), n ∈ 0..50, k ∈ Nat) (Int) where k <= total(n) && total(n) < len(t) { t[k] }\n" + "export fn main() {\n    c = len(os.Args()) mod 10\n    t = array { 3 * i + c : i ∈ 0..6 + c }\n    io.print_int(at(t, c, 13 * c - 13) + at(t, c, 0))\n}\n"
		least = "fn least(n ∈ Nat) () ensure total(n) <= n * n { }\nfn of(n ∈ 0..9) (Int) where total(n) <= n * n { n }\n"
		used  = head + least + "export fn main() {\n    c = len(os.Args()) mod 10\n    assert least(c)\n    io.print_int(of(c))\n}\n"
	)
	for _, target := range []string{"go", "windows"} {
		said, again, err := draftOf(t, at, target)
		if err != nil || !strings.Contains(said, "a draft: 2 claim(s) are run where they stand, 1 are not checked") || !strings.Contains(said, "not checked: line 8: at requires k <= total(n) && total(n) < len(t)") {
			t.Fatalf("%s: %v, said %s", target, err, said)
		}
		if out, stopped := again(); stopped || out != "2" { // the program's own name is an argument: c is 1, and so is the first of a table of eight
			t.Errorf("%s: %q, stopped %v; want 2", target, out, stopped)
		}
		if out, stopped := again("a"); !stopped { // thirteen of nine
			t.Errorf("%s: %q past the table's end; want it to stop", target, out)
		}
	}
	said, again, err := draftOf(t, used, "go")
	if err != nil || strings.Count(said, "not checked: ") != 2 || !strings.Contains(said, "least is not proven") {
		t.Fatalf("a theorem left: %v, said %s", err, said)
	}
	if out, stopped := again(); stopped || out != "1" {
		t.Errorf("a theorem left: %q, stopped %v; want 1", out, stopped)
	}
	for _, c := range []struct{ what, src, says string }{
		{"a theorem seen to be false", strings.Replace(used, "() ensure total(n) <=", "() ensure total(n) >=", 1), "does not establish"},
		{"an index that is false", strings.Replace(at, "13 * c - 13", "8 + c", 1), "at requires k <= total(n), which does not follow"},
	} {
		if _, _, err := draftOf(t, c.src, "go"); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v; want %q", c.what, err, c.says)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, p := range []struct {
		name string
		at   *bool
	}{{"PlantLeftIsKnown", &eval.PlantLeftIsKnown}, {"PlantLeftCallBelieved", &eval.PlantLeftCallBelieved}} {
		*p.at = true
		_, again, err := draftOf(t, at, "windows")
		*p.at = false
		if err != nil {
			t.Errorf("%s: %v", p.name, err)
		} else if out, stopped := again("a"); stopped {
			t.Errorf("%s: %q: this test cannot see it", p.name, out)
		}
	}
	eval.PlantTheoremLeftIsUsed = true
	said, _, err = draftOf(t, used, "go")
	eval.PlantTheoremLeftIsUsed = false
	if err != nil || strings.Count(said, "not checked: ") != 1 {
		t.Errorf("PlantTheoremLeftIsUsed: %v, said %s: this test cannot see it", err, said)
	}
}

// A DRAFT IS THE PROGRAM WHERE IT IS PROVEN (eval/draft.go): the same code, and no word of what it owes. Begun as under -checked, a loop that carries a function is no loop to run while compiling, and is refused.
func TestADraftIsTheProgramWhereItIsProven(t *testing.T) {
	planted.Beside(t)
	const src = "use io\nuse os\nfn total(t ∈ Array(0..9)) (r ∈ Int) where len(t) <= 40 { loop i = 0, s = 0 invariant 0 <= s && s <= 9 * i { i >= len(t) -> s; else -> again(i + 1, s + t[i]) } }\n" +
		"export fn main() {\n    c = len(os.Args()) mod 10\n    io.print_int(total(alloc(array { k mod 10 : k ∈ 0..c + 20 })))\n    h = loop i = 0, g = fn(k) { (k + c) mod 1000 } { i >= 2 -> g; else -> again(i + 1, fn(k) { (g(k) + c) mod 1000 }) }\n    io.print_int(h(5))\n}\n"
	dir := t.TempDir()
	path := filepath.Join(dir, "p.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	written := func(draft bool) (text, notes string, err error) {
		var said bytes.Buffer
		out := filepath.Join(dir, "p.ir")
		err = Run(Options{Targets: "../../targets", Path: "../../lib", Src: path, Target: "go", Out: filepath.Join(dir, "p.exe"), IR: out, Draft: draft, Notes: &said})
		if err != nil {
			return "", said.String(), err
		}
		b, err := os.ReadFile(out)
		return string(b), said.String(), err
	}
	want, _, err := written(false)
	if err != nil {
		t.Fatal(err)
	}
	got, said, err := written(true)
	if err != nil || got != want || !strings.Contains(said, "a draft: every claim is proven") {
		t.Errorf("a draft of a proven program: %v, the same code %v, said %s", err, got == want, said)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantDraftBegunChecked = true
	got, _, err = written(true)
	eval.PlantDraftBegunChecked = false
	if err == nil {
		t.Error("begun as under -checked it is the same: this test cannot see it")
	}
}

// A LOOP DOES WITHOUT WHAT A DRAFT LEFT OF ITS INVARIANT (eval/draft.go, leavesInvariant): the loop took it as known at its head, before it was asked, so the program is staged again without it. What the index rested on is then asked where it is read,
// and stops the program past the table's end; the part of the invariant that a run can decide is run.
func TestADraftLeavesAnInvariant(t *testing.T) {
	planted.Beside(t)
	const src = "use io\nuse os\nfn total(n ∈ Nat) (r ∈ Int) { if n == 0 { 0 } else { total(n - 1) + n } }\n" +
		"export fn main() {\n    c = len(os.Args()) mod 10\n    t = array { 3 * i + c : i ∈ 0..6 + c }\n    k = (13 * c - 13) mod 100\n" +
		"    s = loop i = 0, s = 0 invariant k <= total(c) && total(c) < len(t) && s <= 1000 * i { i >= 2 -> s; else -> again(i + 1, (s + t[k]) mod 1000) }\n    io.print_int(s)\n}\n"
	for _, target := range []string{"go", "windows"} {
		said, again, err := draftOf(t, src, target)
		if err != nil || strings.Count(said, "a loop's invariant is not proven, and its loop does without it: ") != 2 || !strings.Contains(said, "its loop does without it: k <= total(c): it speaks of total") {
			t.Fatalf("%s: %v, said %s", target, err, said)
		}
		if out, stopped := again(); stopped || out != "2" { // c is 1, and k is 0: twice the first entry
			t.Errorf("%s: %q, stopped %v; want 2", target, out, stopped)
		}
		if out, stopped := again("a"); !stopped { // the thirteenth of nine
			t.Errorf("%s: %q past the table's end; want it to stop", target, out)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantUnheldStated = true
	_, again, err := draftOf(t, src, "windows")
	eval.PlantUnheldStated = false
	if err != nil {
		t.Errorf("stated still: %v", err)
	} else if out, stopped := again("a"); stopped {
		t.Errorf("stated still: %q, and it stops: this test cannot see it", out)
	}
}

// A DRAFT SEEKS A PROOF ONCE: what its first compile does not prove is known to be open in the second.
func TestADraftSeeksOnce(t *testing.T) {
	const src = "use io\nuse os\nfn low(t ∈ Array(0..99) inout, n ∈ 0..9) (r ∈ Int) where len(t) == 10 ensure t[n] <= 8 {\n    loop i = 0 { i >= 10 -> (); else -> { t[i] := i; again(i + 1) } }\n    0\n}\n" +
		"export fn main() {\n    c = len(os.Args()) mod 10\n    var b := array { 0 : _ ∈ 0..9 }\n    io.print_int(low(b, c))\n    assert ∀ i ∈ 0..9 : b[i] != 20 + c\n    ()\n}\n"
	asked := func() int {
		ir.NoCache = true
		defer func(was bool) { ir.NoCache = was }(false)
		ir.HardTries.Zero()
		if said, again, err := draftOf(t, src, "go"); err != nil || strings.Contains(said, "every claim is proven") {
			t.Fatalf("%v, said %s", err, said)
		} else if out, stopped := again(); stopped || out != "0" {
			t.Fatalf("%q, stopped %v; want 0", out, stopped)
		}
		return ir.HardTries.Get()
	}
	once := asked()
	if !planted.Due(t) {
		return
	}
	eval.PlantDraftSeeksTwice = true
	twice := asked()
	eval.PlantDraftSeeksTwice = false
	if twice <= once {
		t.Errorf("%d long attempts, and %d where what is open is sought again: want fewer", once, twice)
	}
}

// WHAT IS PROVEN OF A CLAIM A DRAFT LEFT IS LEFT TOO, AND NAMED (the book's findings 414, 415 and 417): twice's promise follows from total's, which nothing proves, so both are not checked, each at its function and line, of a function
// the program calls and of one it exports. A claim that rests on nothing left stays proven. Under -checked, a claim that no run decides is refused once.
func TestADraftNamesWhatRestsOnWhatItLeft(t *testing.T) {
	planted.Beside(t)
	const (
		sum = "use io\nuse os\nfn sum(t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { 0 } else { sum(t, n - 1) + t[n - 1] } }\n" +
			"fn total(t ∈ Array(0..100)) (r ∈ Int) where len(t) <= 1000 ensure r == sum(t, len(t)) {\n    loop i = 0, s = 0 invariant i <= len(t) { i >= len(t) -> s; else -> again(i + 1, s + t[i]) }\n}\n"
		twice = "fn twice(t ∈ Array(0..100)) (r ∈ Int) where len(t) <= 1000 ensure r == 2 * sum(t, len(t)) { 2 * total(t) }\n"
		apart = "fn apart(t ∈ Array(0..100)) (r ∈ Int) where len(t) <= 1000 ensure r == 2 * len(t) { r = total(t); 2 * len(t) + 0 * r }\n"
		main  = "export fn main() {\n    c = len(os.Args()) mod 10\n    t = array { i + c : i ∈ 0..3 }\n    io.print_int(twice(t) + apart(t))\n}\n"
	)
	const of1, of2 = "not checked: total, line 5: the body does not establish its `ensure`, r == sum(t, len(t))", "not checked: twice, line 7: the body does not establish its `ensure`, r == 2 * sum(t, len(t))"
	named := func(src string) string {
		said, again, err := draftOf(t, src, "go")
		if err != nil {
			return err.Error()
		}
		if out, stopped := again(); stopped || out != "28" && strings.Contains(src, "print_int(t") {
			t.Errorf("it gives %q, stopped %v", out, stopped)
		}
		return said
	}
	exported := sum + "export " + twice + "export fn main() { }\n"
	for _, src := range []string{sum + twice + apart + main, exported} {
		if said := named(src); strings.Count(said, "not checked: ") != 2 || !strings.Contains(said, of1) || !strings.Contains(said, of2) {
			t.Errorf("want total's claim and twice's, got\n%s", said)
		}
	}
	twiceSaid := func() int {
		path := filepath.Join(t.TempDir(), "p.oro")
		if err := os.WriteFile(path, []byte(sum+twice+apart+main), 0o644); err != nil {
			t.Fatal(err)
		}
		err := Run(Options{Targets: "../../targets", Path: "../../lib", Src: path, Target: "go", Out: path + ".exe", Checked: true, Notes: new(bytes.Buffer)})
		var r *eval.Refused
		if !errors.As(err, &r) {
			t.Fatalf("under -checked: %v", err)
		}
		n := 0
		for _, s := range append(r.Others(), r.Error()) {
			n += strings.Count(s, "total, line 5: the body does not establish")
		}
		return n
	}
	if n := twiceSaid(); n != 1 {
		t.Errorf("under -checked total's claim is refused %d times; want once", n)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantUnpaidIsKnown = true
	if said := named(exported); strings.Contains(said, of2) {
		t.Errorf("PlantUnpaidIsKnown: twice's claim is named, and this test cannot see it:\n%s", said)
	}
	eval.PlantUnpaidIsKnown = false
	eval.PlantCannotRunApart = true
	if n := twiceSaid(); n != 2 {
		t.Errorf("PlantCannotRunApart: refused %d times; want twice", n)
	}
	eval.PlantCannotRunApart = false
}

// A FUNCTION WRITTEN AND NOT YET CALLED (eval/ledger.go, uncalled) is what a program half written holds. Its claim is each call's, and it has none: a draft names it, and -checked has nothing to run. The compiler said that it had lost it.
// One that is false is refused in both, as where the function is called.
func TestADraftOfAFunctionNothingCalls(t *testing.T) {
	planted.Beside(t)
	const src = "use io\nfn sum(t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { 0 } else { sum(t, n - 1) + t[n - 1] } }\n" +
		"fn total(t ∈ Array(0..100)) (r ∈ Int) where len(t) <= 1000 ensure r == sum(t, len(t)) {\n    loop i = 0, s = 0 invariant i <= len(t) { i >= len(t) -> s; else -> again(i + 1, s + t[i]) }\n}\n" +
		"export fn main() { io.print_int(1) }\n"
	falsely := strings.Replace(src, "fn total(", "fn past(n ∈ 0..9) (r ∈ Int) ensure r <= 5 { n }\nfn total(", 1)
	checked := func(src string) string {
		path := filepath.Join(t.TempDir(), "p.oro")
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := Run(Options{Targets: "../../targets", Path: "../../lib", Src: path, Target: "go", Out: path + ".exe", Checked: true, Notes: new(bytes.Buffer)}); err != nil {
			return err.Error()
		}
		return "built"
	}
	if said, _, err := draftOf(t, src, "go"); err != nil || !strings.Contains(said, "not checked: total, line 4: the body does not establish its `ensure`, r == sum(t, len(t)): nothing calls it") {
		t.Errorf("%v, said %s", err, said)
	}
	if got := checked(src); got != "built" {
		t.Errorf("under -checked: %s", got)
	}
	const why = "past, line 3: the body does not establish its `ensure`, r <= 5"
	if _, _, err := draftOf(t, falsely, "go"); err == nil || !strings.Contains(err.Error(), why) {
		t.Errorf("a false one: %v; want %q", err, why)
	}
	if got := checked(falsely); !strings.Contains(got, why) {
		t.Errorf("a false one under -checked: %s; want %q", got, why)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantUncalledAskedOfNobody = true
	if said, _, err := draftOf(t, src, "go"); err == nil && strings.Contains(said, "nothing calls it") {
		t.Errorf("PlantUncalledAskedOfNobody: it is named still:\n%s", said)
	}
	eval.PlantUncalledAskedOfNobody = false
}
