package build

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// elementsMade are bodies over any set S that answer something they were not given: what is proven of them at texts says nothing at 0..5, and each printed the seventh of six names (makeselement-2026-12-29).
func elementsMade() []struct{ what, src string } {
	return []struct{ what, src string }{
		{"ans", `use io
use time
fn f(S, t ∈ Array(S)) (r ∈ S) where len(t) > 0 { t[0] + 1 }
export fn main() () {
    names = array { "a", "b", "c", "d", "e", "f" }
    v = if time.unix() < 0 { 1 } else { 5 }
    t = alloc(array { v : k ∈ 0..3 })
    io.print_line(names[f(0..5, t)])
}
`},
		{"tup", `use io
use time
fn f(S, t ∈ Array(S)) (r ∈ S, n ∈ Int) where len(t) > 0 { (t[0] + 1, 2) }
export fn main() () {
    names = array { "a", "b", "c", "d", "e", "f" }
    v = if time.unix() < 0 { 1 } else { 5 }
    t = alloc(array { v : k ∈ 0..3 })
    (r, n) = f(0..5, t); io.print_line(names[r])
}
`},
		{"rec", `use io
use time
fn f(S, t ∈ Array(S)) (r ∈ record { l ∈ S }) where len(t) > 0 { record { l : t[0] + 1 } }
export fn main() () {
    names = array { "a", "b", "c", "d", "e", "f" }
    v = if time.unix() < 0 { 1 } else { 5 }
    t = alloc(array { v : k ∈ 0..3 })
    r = f(0..5, t); io.print_line(names[r.l])
}
`},
		{"opt", `use io
use time
fn f(S, t ∈ Array(S)) (r ∈ Option(S)) where len(t) > 0 { 'some(t[0] + 1) }
export fn main() () {
    names = array { "a", "b", "c", "d", "e", "f" }
    v = if time.unix() < 0 { 1 } else { 5 }
    t = alloc(array { v : k ∈ 0..3 })
    case f(0..5, t) { 'some(r) -> io.print_line(names[r]); 'none -> io.print_line("none") }
}
`},
		{"loo", `use io
use time
fn f(S, t ∈ Array(S)) (r ∈ S) where len(t) > 0 { loop x = t[0], i = 0 { i < 1 -> again(x + 1, i + 1); else -> x } }
export fn main() () {
    names = array { "a", "b", "c", "d", "e", "f" }
    v = if time.unix() < 0 { 1 } else { 5 }
    t = alloc(array { v : k ∈ 0..3 })
    io.print_line(names[f(0..5, t)])
}
`},
		{"lok", `use io
use time
fn f(S, t ∈ Array(S)) (r ∈ S) where len(t) > 0 { loop x = t[0], i = 0 { i < 1 -> again(6, i + 1); else -> x } }
export fn main() () {
    names = array { "a", "b", "c", "d", "e", "f" }
    v = if time.unix() < 0 { 1 } else { 5 }
    t = alloc(array { v : k ∈ 0..3 })
    io.print_line(names[f(0..5, t)])
}
`},
		{"map", `use io
use time
fn f(S, t ∈ Array(S)) (r ∈ S) where len(t) > 0 { var m := map(4); m[1] := t[0] + 1; case m[1] { 'some(x) -> x; 'none -> t[0] } }
export fn main() () {
    names = array { "a", "b", "c", "d", "e", "f" }
    v = if time.unix() < 0 { 1 } else { 5 }
    t = alloc(array { v : k ∈ 0..3 })
    io.print_line(names[f(0..5, t)])
}
`},
		{"mpk", `use io
use time
fn f(S, t ∈ Array(S)) (r ∈ S) where len(t) > 0 { var m := map(4); m[1] := 6; case m[1] { 'some(x) -> x; 'none -> t[0] } }
export fn main() () {
    names = array { "a", "b", "c", "d", "e", "f" }
    v = if time.unix() < 0 { 1 } else { 5 }
    t = alloc(array { v : k ∈ 0..3 })
    io.print_line(names[f(0..5, t)])
}
`},
		{"op", `use io
use time
fn f(S, t ∈ Array(S)) (r ∈ Option(S)) where len(t) > 0 { y = loop x = t[0], i = 0 { i < 1 -> again(x + 1, i + 1); else -> x }; 'some(y) }
export fn main() () {
    names = array { "a", "b", "c", "d", "e", "f" }
    v = if time.unix() < 0 { 1 } else { 5 }
    t = alloc(array { v : k ∈ 0..3 })
    case f(0..5, t) { 'some(r) -> io.print_line(names[r]); 'none -> io.print_line("none") }
}
`},
		{"rl", `use io
use time
fn f(S, t ∈ Array(S)) (r ∈ Array(S)) where len(t) > 0 ensure len(r) == len(t) { array { loop x = t[0], i = 0 { i < 1 -> again(x + 1, i + 1); else -> x } : k ∈ 0..len(t) - 1 } }
export fn main() () {
    names = array { "a", "b", "c", "d", "e", "f" }
    v = if time.unix() < 0 { 1 } else { 5 }
    t = alloc(array { v : k ∈ 0..3 })
    r = f(0..5, t); io.print_line(names[r[0]])
}
`},
		{"wl", `use io
use time
fn f(S, t ∈ Array(S), c ∈ fn(x ∈ S) (Int) pure) (r ∈ S) where len(t) > 0 { loop x = t[0], i = 0 { i < 1 && c(x) > 0 -> again(x + 1, i + 1); else -> x } }
export fn main() () {
    names = array { "a", "b", "c", "d", "e", "f" }
    v = if time.unix() < 0 { 1 } else { 5 }
    t = alloc(array { v : k ∈ 0..3 })
    io.print_line(names[f(0..5, t, fn(x) { len(utf8_encode(names[x])) })])
}
`},
		{"co", `use io
use time
fn f(S, t ∈ Array(S)) (r ∈ Option(S)) where len(t) > 0 { var m := map(4); m[1] := 6; y = case m[1] { 'some(x) -> x; 'none -> t[0] }; 'some(y) }
export fn main() () {
    names = array { "a", "b", "c", "d", "e", "f" }
    v = if time.unix() < 0 { 1 } else { 5 }
    t = alloc(array { v : k ∈ 0..3 })
    case f(0..5, t) { 'some(r) -> io.print_line(names[r]); 'none -> io.print_line("none") }
}
`},
		{"", `use io
use time
fn f(S, t ∈ Array(S)) (r ∈ S) where len(t) > 0 { t[len(t) - 1] }
export fn main() () {
    names = array { "a", "b", "c", "d", "e", "f" }
    v = if time.unix() < 0 { 1 } else { 5 }
    t = alloc(array { v : k ∈ 0..3 })
    io.print_line(names[f(0..5, t)])
}
`},
		{"", `use io
use time
fn f(S, t ∈ Array(S) inout) () where len(t) > 1 { y = t[0]; t[0] := t[1]; t[1] := y }
export fn main() () {
    names = array { "a", "b", "c", "d", "e", "f" }
    v = if time.unix() < 0 { 1 } else { 5 }
    t = alloc(array { v : k ∈ 0..3 })
    var u := t; f(0..5, u); io.print_line(names[u[0]])
}
`},
	}
}

// A BODY THAT IS OF TEXTS ONLY HANDS THEM ON, and so its proof at texts is one at every set (ADR 0313): that it is of texts is asked in the proof, of what it answers and of each operation, by the typing.
func TestABodyThatMakesAnElementIsProvenAtItsSet(t *testing.T) {
	planted.Beside(t)
	made := map[string]string{}
	for _, c := range elementsMade() {
		if made[c.what] = c.src; c.what == "" {
			answersOn(t, c.src, "f", "go")
			continue
		}
		answersOn(t, c.src, "!f(0..5)", "go")
	}
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantProofsKindUnasked, made["loo"], "!f(0..5)", "go")
	withFault(t, &ir.PlantAskedOfTheGone, made["loo"], "!f(0..5)", "go")
	withFault(t, &eval.PlantProofTrustsTheStaging, made["mpk"], "!f(0..5)", "go")
	withFault(t, &ir.PlantLiteralLeftToTheVerifier, made["lok"], "!f(0..5)", "go")
	withFault(t, &ir.PlantProofOfAnyKind, made["loo"], "!f(0..5)", "go")
}
