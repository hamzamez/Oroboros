package gen

import (
	"fmt"
	"math/rand"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// setPlaces are the places a program puts a value, □, each with what it takes: kinds of setValues, or `=e` for the value e alone, where another of its kind owes
// a proof (an index of a table the caller gives) or a conversion (an integer known at run time, as F64).
var setPlaces = []struct{ name, result, body, takes string }{
	{"answer Int", "Int", "□", "int"},
	{"answer 0..9", "0..9", "□", "int"},
	{"answer String", "String", "□", "text"},
	{"answer Bool", "Bool", "□", "truth"},
	{"answer F64", "F64", "□", "int|num"},
	{"answer Array(Int)", "Array(Int)", "□", "tableI"},
	{"answer Array(String)", "Array(String)", "□", "tableS"},
	{"answer pair", "Int, String", "(1, □)", "text"},
	{"+ left", "", "x = □ + 1; 0", "int|num"},
	{"+ right", "", "x = 1 + □; 0", "int|num"},
	{"% ", "", "x = □ % 2; 0", "int"},
	{"neg", "", "x = -□; 0", "int|num"},
	{"<", "", "if □ < 1 { 1 } else { 2 }", "int|num"},
	{"< right", "", "if 1 < □ { 1 } else { 2 }", "int|num"},
	{"== 1", "", "if □ == 1 { 1 } else { 2 }", "int|num"},
	{"== text", "", `if □ == "a" { 1 } else { 2 }`, "text"},
	{"&&", "", "if □ && n > 1 { 1 } else { 2 }", "truth"},
	{"&& right", "", "if n > 1 && □ { 1 } else { 2 }", "truth"},
	{"!", "", "if !□ { 1 } else { 2 }", "truth"},
	{"if", "", "if □ { 1 } else { 2 }", "truth"},
	{"++", "", `if (□ ++ "a") == "b" { 1 } else { 2 }`, "text"},
	{"++ right", "", `if ("a" ++ □) == "b" { 1 } else { 2 }`, "text"},
	{"string_of", "", `if string_of(□) == "b" { 1 } else { 2 }`, "int"},
	{"len", "", "len(□)", "tableI|tableS|map"},
	{"index", "", "if len(ti) > 9 { ti[□] } else { 0 }", "int"},
	{"index of literal", "Int", "array { 1, 2, 3, 4 }[□]", "int"},
	{"indexed", "", "x = □[0]; 0", `pair|=array { 1, 2 }|=array { "a", "b" }|map|fn`},
	{"segment lo", "", "if len(ti) > 9 { len(ti[□:5]) } else { 0 }", "int"},
	{"segment hi", "", "if len(ti) > 9 { len(ti[0:□]) } else { 0 }", "int"},
	{"entry", "", "t = array { 1, □ }; t[n % 2]", "int"},
	{"entry unread", "", "t = array { 1, □ }; len(t)", "int|num"},
	{"entry first", "", "t = array { □, 1 }; t[n % 2]", "int"},
	{"entry of texts", "", `t = array { "a", □ }; if t[n % 2] == "b" { 1 } else { 2 }`, "text"},
	{"rule", "Array(Int)", "array { □ : _ ∈ 0..3 }", "int"},
	{"size", "", "len(array { 0 : _ ∈ 0..□ })", "int"},
	{"store of zeros", "", "var b := array { 0 : _ ∈ 0..3 }; b[n] := □; b[1]", "int"},
	{"store of zeros unread", "", "var b := array { 0 : _ ∈ 0..3 }; b[n] := □; len(b)", "int|num"},
	{"store of zeros at 0", "", "var b := array { 0 : _ ∈ 0..3 }; b[0] := □; b[1]", "int"},
	{"store of texts", "", `var b := array { "" : _ ∈ 0..3 }; b[n] := □; if b[1] == "b" { 1 } else { 2 }`, "text"},
	{"store of truths", "", "var b := array { false : _ ∈ 0..3 }; b[n] := □; if b[1] { 1 } else { 2 }", "truth"},
	{"store of points", "F64", "var b := array { 0.0 : _ ∈ 0..3 }; b[n] := □; b[1]", "int|num"},
	{"store of pairs", "", "var b := array { (0, 0) : _ ∈ 0..3 }; b[n] := □; b[1][0]", "pair"},
	{"store of literal", "", "var b := array { 1, 2, 3, 4 }; b[n] := □; b[1]", "int"},
	{"store of literal known", "", "var b := array { 1, 2, 3, 4 }; b[0] := □; b[0]", "int"},
	{"store of k", "", "var b := array { k : k ∈ 0..3 }; b[n] := □; b[1]", "int"},
	{"store index", "", "var b := array { 0 : _ ∈ 0..3 }; b[□] := 1; b[1]", "int"},
	{"cell", "", "var c := 0; if n > 1 { c := □ }; c", "int"},
	{"cell whole", "", "var c := 0; c := □; 0", "int|num"},
	{"cell of text", "", `var c := ""; if n > 1 { c := □ }; if c == "b" { 1 } else { 2 }`, "text"},
	{"loop start", "", "loop x = □ { x > 3 -> x; else -> again(x + 1) }", "int"},
	{"loop next", "", "loop i = 0, x = 0 { i > 3 -> x; else -> again(i + 1, □) }", "int"},
	{"loop next unread", "", "loop i = 0, x = 0 { i > 3 -> i; else -> again(i + 1, □) }", "int|num"},
	{"arm", "", "if n > 1 { 1 } else { □ }", "int"},
	{"arm of text", "", `if (if n > 1 { "a" } else { □ }) == "b" { 1 } else { 2 }`, "text"},
	{"arm unread", "", "x = if n > 1 { 1 } else { □ }; 0", "int|num"},
	{"map key", "", "m = map { 1000 : 2, □ : 3 }; len(m)", "int"}, // no □ is 1000: a key said twice is refused for that
	{"map value", "", "m = map { 1 : 2, 2 : □ }; len(m)", "int|num"},
	{"insert key text", "", `var m := map(8); m["a"] := 2; m[□] := 3; len(m)`, "text"},
	{"insert key", "", "var m := map(8); m[1] := 1; m[□] := 2; len(m)", "int"},
	{"insert value", "", "var m := map(8); m[1] := 1; m[2] := □; len(m)", "int|num"},
	{"map read", "", "m = map { 1 : 2, 2 : 3 }; case m[□] { 'some(x) -> x; 'none -> 0 }", "int"},
	{"param Int", "", "gi(□)", "int"},
	{"param String", "", "gs(□)", "text"},
	{"param Bool", "", "gb(□)", "truth"},
	{"param F64", "", "gf(□)", "int|num"},
	{"param table", "", "gt(□)", "tableI"},
	{"param table of text", "", "gu(□)", "tableS"},
	{"param map", "", "gm(□)", "map"},
	{"param map unread", "", "gn(□)", ""},
	{"param option", "", "go(□)", "option|int"},
	{"param record", "", "gr(□)", "record"},
	{"param unread", "", "gx(□)", "int"},
	{"payload", "", "case mk(□) { 'full(x) -> x; 'empty -> 0 }", "int"},
	{"payload unread", "", "case mk(□) { 'full(x) -> 1; 'empty -> 0 }", "int"},
	{"field", "", "r = record { a : 1, b : □ }; gr(r)", "int"},
	{"with", "", "r = record { a : 1, b : 2 } with { a : □ }; gr(r)", "int"},
	{"bound claim", "", "x ∈ Int = □; 0", "int"},
	{"bound claim text", "", "x ∈ String = □; 0", "text"},
	{"bound claim table", "", "x ∈ Array(Int) = □; 0", "tableI"},
}

// setValues are values of each kind, written out and known only when the program runs.
var setValues = []struct{ kind, e string }{
	{"int", "3"}, {"int", "n"}, {"num", "0.5"}, {"num", "u"}, {"text", `"a"`}, {"text", "s"}, {"truth", "true"}, {"truth", "(n > 2)"}, {"pair", "(1, 2)"}, {"pair", "(n, n)"}, {"record", "record { a : n, b : 2 }"},
	{"option", "'some(n)"}, {"tableI", "array { 1, 2 }"}, {"tableI", "ti"}, {"tableS", `array { "a", "b" }`}, {"tableS", "ts"}, {"map", "map { 1 : 2 }"}, {"unit", "()"}, {"fn", "fn(x) { x }"},
}

// setHead is the definitions the places call.
const setHead = `set Box = 'empty ∪ 'full(Int)
fn gi(x ∈ Int) (Int) { x }
fn gs(x ∈ String) (Int) { if x == "q" { 1 } else { 0 } }
fn gb(x ∈ Bool) (Int) { if x { 1 } else { 0 } }
fn gf(x ∈ F64) (Int) { if x < 1.0 { 1 } else { 0 } }
fn gt(x ∈ Array(Int)) (Int) { len(x) }
fn gu(x ∈ Array(String)) (Int) { len(x) }
fn gm(x ∈ Map(Int, Int)) (Int) { case x[1] { 'some(y) -> y; 'none -> 0 } }
fn gn(x ∈ Map(String, Int)) (Int) { len(x) }
fn go(x ∈ Option(Int)) (Int) { case x { 'some(y) -> y; 'none -> 0 } }
fn gr(x ∈ record { a ∈ Int, b ∈ Int }) (Int) { x.a + x.b }
fn gx(x ∈ Int) (Int) { 0 }
fn mk(x ∈ Int) (Box) { 'full(x) }
`

// compilersWords are words of the IR and of the evaluator, which no refusal of these is to say.
var compilersWords = regexp.MustCompile(`W\d|verify|p_f|%\d|eval\.|#|panic|runtime|core\.|ir\.`)

// A VALUE OF THE WRONG SET IS REFUSED, IN THE LANGUAGE'S WORDS, WHEREVER IT IS PUT (onekind-2026-12-23): the product of the places a program puts a value and the kinds
// of value, each program accepted or refused as its place's set says, read or not. The product was written because each fault of this kind had been found one at a time,
// by the book: it found a compile without end, a table of pairs answered for one of integers and twice as long, `len(3)` and `3[0]`.
// THE PLANTED FAULTS: PlantTwoKindsTogether, two values of no one set kept together; PlantAnswersKindUnasked, a result of another kind than its header's, where nothing
// reads it; PlantJoinedPayloadsKind, a joined payload's.
func TestAValueOfTheWrongSetIsRefused(t *testing.T) {
	planted.Beside(t)
	type put struct{ name, src, e, takes, kind string }
	var all []put
	for _, p := range setPlaces {
		r := p.result
		if r == "" {
			r = "Int"
		}
		for _, v := range setValues {
			src := setHead + "export fn f(n ∈ 0..3, u ∈ F64, s ∈ String, ti ∈ Array(Int), ts ∈ Array(String)) (" + r + ") { " + strings.ReplaceAll(p.body, "□", v.e) + " }\n"
			all = append(all, put{p.name, src, v.e, p.takes, v.kind})
		}
	}
	rnd := rand.New(rand.NewSource(planted.Seed(t)))
	rnd.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
	var wg sync.WaitGroup
	room := make(chan bool, 4)
	for _, p := range all[:planted.Sample(len(all))] {
		wg.Add(1)
		room <- true
		go func() {
			defer func() { <-room; wg.Done() }()
			takes := false
			for _, k := range strings.Split(p.takes, "|") {
				takes = takes || k == p.kind || k == "="+p.e
			}
			err := func() (err error) {
				defer func() {
					if x := recover(); x != nil {
						err = fmt.Errorf("panic: %v", x)
					}
				}()
				return logicGen(t, p.src)
			}()
			switch {
			case takes && err != nil:
				t.Errorf("%s: %s is refused: %v", p.name, p.e, err)
			case !takes && err == nil:
				t.Errorf("%s: %s, which is of another set, is accepted", p.name, p.e)
			case err != nil && compilersWords.MatchString(err.Error()):
				t.Errorf("%s: %s is refused in the compiler's words: %v", p.name, p.e, err)
			}
		}()
	}
	wg.Wait()
	if !planted.Due(t) {
		return
	}
	const wrong = "export fn f(n ∈ 0..9) (Int) { t = array { (n, n), (n, 1) }; len(t) }\nexport fn g(n ∈ 0..9) (Array(Int)) { array { (n, n), (n, 1) } }"
	logicAsk(t, []logicCase{{"a table of pairs, answered as one of integers", wrong, "g: its answer"}})
	logicPlanted(t, &eval.PlantAnswersKindUnasked, "a result's kind unasked", wrong, "")
	const kept = "export fn f(n ∈ 0..9) (Int) { var c := 0; c := 0.5; n }"
	const mixed = "export fn f(n ∈ 0..9) (Int) { len(3) }"
	logicAsk(t, []logicCase{{"the length of a number", mixed, "is a table's or a map's"}, {"a cell of a number given another", kept, ""}})
	logicPlanted(t, &eval.PlantTwoKindsTogether, "two kinds kept together", mixed, "")
	const joined = "fn h(o ∈ Option(Int)) (Int) { 1 }\nexport fn f(n ∈ 0..9) (Int) { h(if n > 3 { 'some(\"a\") } else { 'none }) }"
	logicAsk(t, []logicCase{{"a joined payload of another set", joined, "Int is required here"}})
	logicPlanted(t, &eval.PlantJoinedPayloadsKind, "a joined payload's kind unasked", joined, "")
}
