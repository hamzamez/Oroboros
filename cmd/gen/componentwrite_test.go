package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
)

// onNode compiles src for Node and answers what its first export gives at n = 3.
func onNode(t *testing.T, src string) (string, error) {
	t.Helper()
	dir, err := os.MkdirTemp(".", "surfacetest")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	f := filepath.Join(dir, "p")
	if err := os.WriteFile(f+".oro", []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run("../../targets", f+".oro", "node", f+".mjs", "a", "../../lib", false, ""); err != nil {
		return "", err
	}
	main := "const m = await import('./p.mjs'); process.stdout.write(String(Object.values(m)[0](3)));"
	if err := os.WriteFile(filepath.Join(dir, "main.mjs"), []byte(main), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("node", filepath.Join(dir, "main.mjs")).Output()
	return strings.Join(strings.Fields(string(out)), " "), err
}

// A COMPONENT'S WRITE IS ITS OWN (spec/local.md §2.1; findings 208 and 209): p.l := e evaluates e and writes l in what p
// then holds, the frame rule; several places are written from the state before, their indices with it; a place is written
// once. And an element of a buffer of records is read whole before any of it is written.
func TestAComponentsWriteIsItsOwn(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no node")
	}
	const head = "set P = record { a ∈ 0..1000, b ∈ 0..1000 }\nfn bump(s ∈ P inout, k ∈ 0..9) (0..1000) { s.b := 70 + k; 5 }\n" +
		"export fn f(n ∈ 0..9) (Int) {\n"
	cases := []struct {
		what, body, want string
		plant            *bool
		refused          string // what the fault refuses it with, "" for an answer that is wrong
	}{
		{"what the value's call writes", "var s := record { a : 0, b : 0 }\ns.a := bump(s, n)\ns.a * 100 + s.b", "573", &core.PlantPlaceReadFirst, ""},
		{"what the value's block writes", "var s := record { a : 0, b : 0 }\ns.a := { s.b := n; 5 }\ns.a * 100 + s.b", "503", &core.PlantPlaceReadFirst, ""},
		{"a component of a component", "var s := record { p : record { a : 0, b : 0 }, c : 1 }\ns.p.a := { s.p.b := n; s.c := 4; 5 }\n" +
			"s.p.a * 100 + s.p.b * 10 + s.c", "534", &core.PlantPlaceReadFirst, ""},
		{"two components at once", "var s := record { a : 8, b : 9 }\ns.a, s.b := s.b, s.a + n\ns.a * 100 + s.b", "911", &core.PlantPlaceReadFirst, ""},
		{"an index in the state before", "var i := 0\nvar c := array { 0, 0, 0 }\ni, c[i] := 2, n\nc[0] * 10 + c[2] + i", "32", &core.PlantIndexReadAfter, ""},
		{"a component of an element", "var b := array { record { x : 1, y : 2 } : _ ∈ 0..3 }\nb[1].x := n\nb[1].x * 10 + b[1].y", "32", &emit.PlantProductStoredBare, "not with a scalar"},
		{"two elements swapped", "var b := array { record { x : k, y : 10 * k } : k ∈ 0..3 }\nb[n mod 2], b[2] := b[2], b[n mod 2]\nb[1].y * 10 + b[2].x", "201", &emit.PlantProductStoredBare, "not with a scalar"},
		{"a component read by another's value", "var b := array { record { x : k, y : 10 * k } : k ∈ 0..3 }\nb[1] := record { x : n, y : b[1].x + 1 }\nb[1].x * 10 + b[1].y", "32", &emit.PlantProductStoredBare, "already been handed on"},
		{"a dropped claim of a record written", "var r := record { a : 3, b : 4 }\nr.b := n\nr.b := bump(r, 1)\nr.a * 100 + r.b", "305", &core.PlantHoistedUnread, "does not follow"},
		{"a dropped claim of what a loop left", "var r := record { a : 3, b : 4 }\nloop i = 0 { i >= 3 -> (); else -> { r.a := n mod 97; again(i + 1) } }\nr.a := bump(r, 1)\nr.a", "5", &core.PlantHoistedClaimByLogic, "does not follow"},
		{"a lent record's components", "var s := record { a : 0, b : 0 }\nz = bump(s, n)\nz * 100 + s.b", "573", &core.PlantRecordClaimedWhole, "is not proven"},
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	for _, c := range cases {
		src := head + c.body + "\n}\n"
		if got, err := onNode(t, src); err != nil || got != c.want {
			t.Errorf("%s: %q, %v; want %s", c.what, got, err, c.want)
		}
		*c.plant = true
		got, err := onNode(t, src)
		*c.plant = false
		switch {
		case c.refused == "" && (err != nil || got == c.want):
			t.Errorf("%s: under its fault %q, %v, so the case cannot fail", c.what, got, err)
		case c.refused != "" && (err == nil || !strings.Contains(err.Error(), c.refused)):
			t.Errorf("%s: under its fault %q, %v; want a refusal saying %q", c.what, got, err, c.refused)
		}
	}
	for _, c := range []struct{ body, want string }{
		{"var x := 0\nx, x := 1, 2\nx", "2"},
		{"var s := record { a : 0, b : 0 }\ns.a, s.a := 1, 2\ns.a", "2"},
		{"var s := record { a : 0, b : 0 }\ns, s.a := record { a : 1, b : 2 }, 3\ns.a", "3"},
	} {
		src := head + c.body + "\n}\n"
		if _, err := onNode(t, src); err == nil || !strings.Contains(err.Error(), "is written twice in one assignment") {
			t.Errorf("want a refusal of a place written twice, got %v of\n%s", err, c.body)
		}
		core.PlantPlaceWrittenTwice = true
		got, err := onNode(t, src)
		core.PlantPlaceWrittenTwice = false
		if err != nil || got != c.want {
			t.Errorf("under the fault %q, %v; want %s, the last write alone", got, err, c.want)
		}
	}
	// a component out of its set, in each of the two forms, is refused
	for _, b := range []string{
		"var s := record { a : 0, b : 0 }\nz = bump2(s, n)\nz + s.b",
	} {
		src := "set P = record { a ∈ 0..5, b ∈ 0..5 }\nfn bump2(s ∈ P inout, k ∈ 0..9) (0..5) { s.b := k; 5 }\nexport fn f(n ∈ 0..9) (Int) {\n" + b + "\n}\n"
		if _, err := onNode(t, src); err == nil || !strings.Contains(err.Error(), "s.b ∈ 0..5") {
			t.Errorf("a lent record's component out of its set: %v", err)
		}
	}
}
