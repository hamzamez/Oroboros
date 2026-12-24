package webidl

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// THE ROWS SAY THE WHOLE OF WHAT A DRAFT IS READ OFF: the draft of the page they say is the draft they were written with, byte for byte, and their rows are they. So the evidence in the repository stands
// for the two archives, which are not in it. ORO_WEBIDL names a folder of drafts and rows to ask, the archives' own (browsergen.go).
func TestTheEvidenceIsTheWholeOfTheDraft(t *testing.T) {
	dir := filepath.Join("..", "browser")
	fs, _ := filepath.Glob(filepath.Join(dir, "*.tsv"))
	rows := map[string]string{}
	for _, f := range fs {
		if b, err := os.ReadFile(f); err != nil {
			t.Fatal(err)
		} else if n := strings.TrimSuffix(filepath.Base(f), ".tsv"); !strings.HasPrefix(n, "prose") && n != "differs" {
			rows[n] = string(b)
		}
	}
	if len(rows) < 100 {
		t.Fatalf("%d files of rows", len(rows))
	}
	pg, err := Evidence(rows)
	if err != nil {
		t.Fatal(err)
	}
	files, again, _, _, _ := pg.Draft()
	for f, s := range rows {
		if again[f] != s {
			t.Errorf("%s.tsv: its page's rows are others:\n%s", f, differs(s, again[f]))
		}
	}
	if d := os.Getenv("ORO_WEBIDL"); d != "" {
		for f, s := range files {
			b, _ := os.ReadFile(filepath.Join(d, f+".oro"))
			if string(b) != s {
				t.Errorf("%s.oro: the archives' draft is another:\n%s", f, differs(string(b), s))
			}
		}
	}
}

func differs(a, b string) string {
	as, bs := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := range as {
		if i >= len(bs) || as[i] != bs[i] {
			other := "nothing"
			if i < len(bs) {
				other = bs[i]
			}
			return as[i] + "\n" + other
		}
	}
	return "more lines"
}

// ONLY AN INTERFACE THE PAGE HAS BY ITS NAME IS ASKED (the browser review of 2026-12-24, 1.5): `x instanceof ScrollToOptions` was a ReferenceError, a dictionary's name and an enumeration's being no name of the page's, nor that of what
// WebGL calls an extension.
func TestOnlyAnInterfaceIsAsked(t *testing.T) {
	var pg Page
	if err := pg.Read("x", `[Exposed=*] interface Up {}; [Exposed=(Window,Worker)] interface Down : Up {}; [Exposed=Worker] interface Far {}; [LegacyNoInterfaceObject, Exposed=Window] interface Old {};
dictionary Options { long top; }; enum Way { "a", "b" };`); err != nil {
		t.Fatal(err)
	}
	drawn := func() string {
		var out []string
		for _, n := range []string{"Up", "Down", "Far", "Old", "Options", "Way"} {
			if pg.Defs[n].named() {
				out = append(out, n)
			}
		}
		return strings.Join(out, " ")
	}
	if got := drawn(); got != "Up Down" {
		t.Errorf("asked of are %q, want Up and Down", got)
	}
	for _, n := range []string{"Up", "Far", "Old"} { // the row says it, and is read back so
		var back Page
		if err := back.Read("x", pg.Defs[n].Text()); err != nil || back.Defs[n].named() != pg.Defs[n].named() {
			t.Errorf("%s: its row %q reads back another: %v", n, pg.Defs[n].Text(), err)
		}
	}
	PlantEverySetNamed = true
	got := drawn()
	PlantEverySetNamed = false
	if got == "Up Down" {
		t.Error("with every set named, a dictionary is to be asked of")
	}
}

// WHAT NEEDS A SECURE CONTEXT SAYS SO (the browser review of 2026-12-24, §2), marked on the member, on the part or the mixin that has it, or on the interface asked by its name; and a list of 32-bit numbers answered is made the typed
// array a table of them is.
func TestWhatNeedsASecureContextSaysSo(t *testing.T) {
	drafted := func() string {
		var pg Page
		if err := pg.Read("x", `[Exposed=Window] interface N { [SecureContext] readonly attribute S one; readonly attribute S always; [SecureContext] DOMString id(); [SecureContext] sequence<unsigned long> list(); sequence<unsigned long> plain(); };
[SecureContext] partial interface N { readonly attribute S two; }; [SecureContext] interface mixin M { readonly attribute S three; }; N includes M;
[Exposed=Window, SecureContext] interface S { constructor(); undefined go(); static boolean can(); const unsigned short K = 7; };`); err != nil {
			t.Fatal(err)
		}
		pg.TS = &TS{Named: map[string]string{}, Members: map[string]map[string][]string{"N": {}, "S": {"go": {"go(): void;"}}},
			Statics: map[string]map[string][]string{"S": {"new": {"new(): S;"}, "can": {"can(): boolean;"}, "K": {"readonly K: 7;"}}}}
		for m, l := range map[string]string{"one": "readonly one: S;", "always": "readonly always: S;", "two": "readonly two: S;", "three": "readonly three: S;", "id": "id(): string;", "list": "list(): number[];", "plain": "plain(): number[];"} {
			pg.TS.Members["N"][m] = []string{l}
		}
		files, _, _, _, _ := pg.Draft()
		return files["x"]
	}
	want := []string{
		`one(self ∈ browser.N) (Option(browser.S)) { host expr "(${self}.one ?? null)" }`,
		`two(self ∈ browser.N) (Option(browser.S)) { host expr "(${self}.two ?? null)" }`,
		`three(self ∈ browser.N) (Option(browser.S)) { host expr "(${self}.three ?? null)" }`,
		`id(self ∈ browser.N) (result.Result(js.DOMString, js.Error)) throws { host expr "${self}.id()" }`,
		`list(self ∈ browser.N) (r ∈ result.Result(Array(0..2^32-1), js.Error)) throws ensure r ↦ _ { host expr "Uint32Array.from(${self}.list())" }`,
		`new() (result.Result(browser.S, js.Error)) throws { host expr "new S()" }`,
		`can() (result.Result(Bool, js.Error)) throws { host expr "S.can()" }`,
		`K() (7..7) pure { host expr "7" }`,
	}
	got := drafted()
	for _, w := range append(want, `always(self ∈ browser.N) (browser.S) { host expr "${self}.always" }`, `go(self ∈ browser.S) () { host stmt "${self}.go()" }`,
		`plain(self ∈ browser.N) (r ∈ Array(0..2^32-1)) ensure r ↦ _ { host expr "Uint32Array.from(${self}.plain())" }`) {
		if !strings.Contains(got, "pub fn "+w+"\n") {
			t.Errorf("no %s in\n%s", w, got)
		}
	}
	PlantNoSecureContext = true
	got = drafted()
	PlantNoSecureContext = false
	for _, w := range want {
		if strings.Contains(got, "pub fn "+w+"\n") {
			t.Errorf("with no [SecureContext] read: %s", w)
		}
	}
}

// WHAT MAY BE LEFT OUT IS ONE DECLARATION (ADR 0280): a member's calls by count are one, its last arguments `optional`; what a sentence says of one count alone, and what takes a list, are declarations of their own.
func TestAnArgumentLeftOutIsOptional(t *testing.T) {
	d := &IDL{}
	err := d.Read("x", "[Exposed=Window] interface N { undefined open(optional DOMString url, optional unsigned long at); undefined say(DOMString a, optional DOMString b); undefined all(DOMString a, optional DOMString b, any... c); }; [Exposed=Window] interface S { constructor(optional DOMString of); };")
	if err != nil {
		t.Fatal(err)
	}
	written := func(apart ...string) string {
		d.Apart = map[string]bool{}
		for _, a := range apart {
			d.Apart[a] = true
		}
		out := ""
		for _, n := range []string{"N", "S"} {
			self := "self"
			if n == "S" {
				self = ""
			}
			for _, g := range groups(d.Members(n)) {
				for _, c := range d.Calls(n, "${self}", g, func(string) bool { return true }) {
					out += strings.SplitN(declaration(c, n, self), " { host", 2)[0] + "\n"
				}
			}
		}
		return out
	}
	has := func(got string, want ...string) {
		t.Helper()
		for _, w := range want {
			if !strings.Contains(got, "pub fn "+w+"\n") {
				t.Errorf("no %s in\n%s", w, got)
			}
		}
	}
	const whole = "open(self ∈ browser.N, url ∈ js.DOMString optional, at ∈ 0..2^32-1 optional) ()"
	has(written(), whole, "say(self ∈ browser.N, a ∈ js.DOMString, b ∈ js.DOMString optional) ()", "new(of ∈ js.DOMString optional) (browser.S)")
	has(written("N.open2"), "open(self ∈ browser.N, url ∈ js.DOMString optional) ()", "open2(self ∈ browser.N, url ∈ js.DOMString, at ∈ 0..2^32-1) ()")
	PlantArgumentsNumbered = true
	got := written()
	PlantArgumentsNumbered = false
	if strings.Contains(got, whole) {
		t.Error("planted, a declaration for each count, and one of all")
	}
}
