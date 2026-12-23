package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

const orderHead = `use go
use go/fmt
use go/log
use go/log/Logger
use go/regexp
use go/regexp/Regexp
use go/os as gos
use go/net/http
use result
fn hit(n ∈ 0..2^62 inout) (0..2^62) { if n < 2^62 { n := n + 1 }; n }
fn get(n ∈ 0..2^62 inout) (0..2^62) { n }
fn reset(n ∈ 0..2^62 inout) () { n := 0 }
fn some(n ∈ 0..2^62 inout, k ∈ Nat) () { if k > 3 { abandon("no") } else { n := 5 } }
`

// orderSaid is what `oro check` says of the order of a program's calls.
func orderSaid(t *testing.T, src string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(p, []byte(orderHead+src), 0o644); err != nil {
		t.Fatal(err)
	}
	targets, lib := filepath.Join("..", "..", "targets"), []string{filepath.Join("..", "..", "lib")}
	tg, err := emit.LoadTargetLayers("go", []string{targets}, lib)
	if err != nil {
		t.Fatal(err)
	}
	forms, err := core.ReadCompiled(orderHead+src, p, nil)
	if err != nil {
		t.Fatal(err)
	}
	r, err := core.LoadResolved(forms, core.SearchPath(lib), tg)
	if err != nil {
		t.Fatal(err)
	}
	us, err := eval.Compile(tg, r, "gen", false, nil)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, u := range us {
		if o := ir.OrderOf(tg, u.Func); o != nil {
			out = append(out, o.Text()...)
		}
	}
	return strings.Join(out, "\n")
}

// WHERE THE ORDER OF CALLS THAT MAY OVERLAP CAN MATTER IS SAID, AND WHERE IT CANNOT IS SAID TOO (ADR 0267 item 6): two actions of two calls that are not apart, Bernstein's condition of 1966, with the place, and none that are.
func TestTheOrderOfOverlappingCallsIsSaid(t *testing.T) {
	const nothing = "share nothing that one of them writes"
	for _, c := range []struct {
		name, src string
		want, not []string
	}{
		{"a count", `export fn main() { var n := 0; http.HandleFunc("/", fn(w, r) { ignore(fmt.Fprintf(w, "%d", hit(n))) }) }`,
			[]string{"line 14: hit(n) reads and writes n", "not followed, what a host does outside the program: `go/fmt`.Fprintf"}, []string{nothing, "main's"}},
		{"no function", `export fn main() { var n := 0; fmt.Println(hit(n)) }`, nil, nil},
		{"a place only read", `export fn main() { var n := 7; http.HandleFunc("/", fn(w, r) { ignore(fmt.Fprintf(w, "%d", get(n))) }); fmt.Println(get(n)) }`, []string{nothing}, []string{"get(n)"}},
		{"written alone", `export fn main() { var n := 7; http.HandleFunc("/", fn(w, r) { reset(n) }) }`, []string{"reset(n) writes n"}, []string{nothing, "reads"}},
		{"written by main, before", `export fn main() { var n := 7; reset(n); http.HandleFunc("/", fn(w, r) { ignore(fmt.Fprintf(w, "%d", get(n))) }) }`, []string{nothing}, []string{"reset"}},
		{"and after", `export fn main() { var n := 7; http.HandleFunc("/", fn(w, r) { ignore(fmt.Fprintf(w, "%d", get(n))) }); reset(n) }`, []string{"get(n) reads n", "main's reset(n) writes n"}, []string{nothing}},
		{"and in a round after", `export fn main() { var n := 7; loop i = 0 { i < 2 -> { reset(n); http.HandleFunc("/a", fn(w, r) { ignore(fmt.Fprintf(w, "%d", get(n))) }); again(i + 1) }; else -> () } }`, []string{"main's reset(n) writes n"}, []string{nothing}},
		{"two functions, a place each", "export fn main() { var n := 0; var m := 0; http.HandleFunc(\"/n\", fn(w, r) { ignore(hit(n)) })\nhttp.HandleFunc(\"/m\", fn(w, r) { ignore(fmt.Fprintf(w, \"%d\", get(m))) }) }", []string{"hit(n) reads and writes n"}, []string{"get(m)", " m\n"}},
		{"two functions, one place", "export fn main() { var n := 0; http.HandleFunc(\"/n\", fn(w, r) { reset(n) })\nhttp.HandleFunc(\"/m\", fn(w, r) { ignore(fmt.Fprintf(w, \"%d\", get(n))) }) }", []string{"line 14: reset(n) writes n", "line 15: get(n) reads n"}, nil},
		{"a step that may crash, once", `export fn main() { var n := 0; http.HandleFunc("/", fn(w, r) { some(n, len(gos.Args())) }) }`, []string{"writes n"}, []string{"abandon,", ", abandon", "program: abandon"}},
		{"a logger they share", `export fn main() { l = log.New(gos.Stderr(), "", 0); http.HandleFunc("/", fn(w, r) { Logger.Println(l, "x") }) }`, []string{"Println reads and writes one `go/log`.Logger they share"}, []string{nothing, "not followed"}},
		{"a pattern they share", `export fn main() { case regexp.Compile("a+") { result.'err(_) -> (); result.'ok(re) -> http.HandleFunc("/", fn(w, r) { if Regexp.MatchString(re, "a") { ignore(fmt.Fprintf(w, "a")) } else { () } }) } }`, []string{nothing}, nil},
	} {
		got := orderSaid(t, c.src+"\n")
		if len(c.want) == 0 && c.not == nil && got != "" {
			t.Errorf("%s: %s, want nothing", c.name, got)
		}
		for _, w := range c.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: want %q, got\n%s", c.name, w, got)
			}
		}
		for _, w := range c.not {
			if strings.Contains(got, w) {
				t.Errorf("%s: want no %q, got\n%s", c.name, w, got)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantStoreIsALoad = true
	got := orderSaid(t, `export fn main() { var n := 0; http.HandleFunc("/", fn(w, r) { ignore(hit(n)) }) }`+"\n")
	ir.PlantStoreIsALoad = false
	if !strings.Contains(got, nothing) {
		t.Errorf("a store read as a load: want the count said to be shared by nobody, got\n%s", got)
	}
	ir.PlantLoadIsSeen = true
	got = orderSaid(t, `export fn main() { var n := 0; http.HandleFunc("/", fn(w, r) { reset(n) }) }`+"\n")
	ir.PlantLoadIsSeen = false
	if !strings.Contains(got, "reads and writes n") {
		t.Errorf("a load nobody reads kept: want it said, got\n%s", got)
	}
}
