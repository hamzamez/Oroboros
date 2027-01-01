package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir/java"
	"github.com/hamzamez/oroboros/planted"
)

const shownSets = `use next/show
use next/json
set Shape = 'dot ∪ 'circle(Int) ∪ 'named(String × Bool)
set Person = record { name ∈ String, born ∈ 1900..2100, mail ∈ Option(String), seen ∈ Array(0..9 × Bool) }
`

// ANY VALUE HAS A TEXT, the one a program writes it with (lib/next/show.oro, ADR 0317), the same on each target.
func TestAnyValueIsShownAsItIsWritten(t *testing.T) {
	planted.Beside(t)
	const src = "use io\n" + shownSets + `
export fn main() () {
    io.print_line(show.text(0 - 3))
    io.print_line(show.text(record { on : true, name : "A \"d\"\\a\n", seen : array { (1, 2), (3, 4) } }))
    io.print_line(show.text(Array(Shape), array { 'dot, 'circle(4), 'named(("b", false)) }))
    io.print_line(show.text(Array(Int), array { }))
    io.print_line(show.text((1, "é", Shape.'dot == Shape.'dot)))
    io.print_line(show.text(Option(Int), 'none))
}
`
	want := strings.Join([]string{"-3", `record { name : "A \"d\"\\a\n", on : true, seen : array { (1, 2), (3, 4) } }`, `array { 'dot, 'circle(4), 'named(("b", false)) }`, "array { }", `(1, "é", true)`, "'none"}, " ")
	src2 := strings.Replace(src, "Shape.'dot == Shape.'dot", "3 > 2", 1)
	answersOn(t, src2, want, "go", "windows", "java")
	if !planted.Due(t) {
		return
	}
	eval.PlantPartsReversed = true
	defer func() { eval.PlantPartsReversed = false }()
	if got, _ := answeredOn(t, src2, want, "go"); strings.Contains(got, "record { name") {
		t.Errorf("with the fields from the last: %q", got)
	}
}

// WHAT IS WRITTEN AS JSON IS READ (lib/next/json.oro): each text is of the set or is not, and one that is says the value.
func TestAValueIsReadFromTheJsonItIsWrittenAs(t *testing.T) {
	planted.Beside(t)
	const src = "use io\n" + shownSets + `
fn said(s ∈ String) (String) { case json.read(Person, s) { 'some(p) -> json.text(Person, p); 'none -> "none" } }
fn of_ints(s ∈ String) (String) { case json.read(Array(0..99), s) { 'some(t) -> json.text(Array(0..99), t); 'none -> "none" } }
export fn main() () {
    texts = array {
        " {\"name\": \"Zo\\\"\\u00e9\\n\", \"x\": [1,{\"born\": 3}], \"born\": 1990, \"seen\": [[1, true], [2,false]]} ",
        "{\"name\": \"Zoé\", \"mail\": \"a@b\", \"born\": 1990, \"seen\": []}",
        "{\"name\": \"Zoé\", \"born\": 19900, \"seen\": []}",
        "{\"name\": \"Zoé\", \"born\": \"1990\", \"seen\": []}",
        "{\"name\": \"Zoé\", \"seen\": []}",
        "{\"name\": \"Zoé\", \"born\": 1990, \"seen\": [[1]]}",
        "{\"name\": \"Zoé\", \"born\": 1990, \"seen\": []"
    }
    loop i = 0 { i >= len(texts) -> (); else -> { io.print_line(said(texts[i])); again(i + 1) } }
    more = array { "[1, 2,99]", "[]", "[1,100]", "[1.0]", "[-1]", "[01]", "[[1]]", "7" }
    loop i = 0 { i >= len(more) -> (); else -> { io.print_line(of_ints(more[i])); again(i + 1) } }
}
`
	want := strings.Join([]string{`{"born":1990,"mail":null,"name":"Zo\"é\n","seen":[[1,true],[2,false]]}`, `{"born":1990,"mail":"a@b","name":"Zoé","seen":[]}`, "none", "none", "none", "none", "none",
		"[1,2,99]", "[]", "none", "none", "none", "none", "none", "none"}, " ")
	answersOn(t, src, want, "go", "windows")
}

// A VARIANT IS WRITTEN AS JSON AND READ: a constructor alone is a string, its name, and one that holds something an object of one member. A name of another, one that holds where it stands alone, two members and a value outside the
// set it holds are none of the set.
func TestAVariantIsReadFromJson(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use next/json
set Shape = 'dot ∪ 'circle(0..100) ∪ 'box(record { w ∈ 0..100, h ∈ 0..100 }) ∪ 'named(String)
fn said(s ∈ String) (String) { case json.read(Array(Shape), s) { 'some(t) -> json.text(Array(Shape), t); 'none -> "none" } }
export fn main() () {
    texts = array {
        "[\"dot\", {\"circle\" : 4}, {\"box\":{\"w\":2,\"h\":3}}, {\"named\":\"dot\"}]",
        "[{\"circle\":400}]", "[\"circle\"]", "[{\"dot\":1}]", "[{\"circle\":4,\"dot\":1}]", "[{}]", "[\"square\"]", "[7]", "[{\"box\":{\"w\":2}}]"
    }
    loop i = 0 { i >= len(texts) -> (); else -> { io.print_line(said(texts[i])); again(i + 1) } }
}
`
	want := `["dot",{"circle":4},{"box":{"h":3,"w":2}},{"named":"dot"}]` + strings.Repeat(" none", 8)
	answersOn(t, src, want, "go", "windows", "java")
	if !planted.Due(t) {
		return
	}
	eval.PlantFirstTagNamed = true
	defer func() { eval.PlantFirstTagNamed = false }()
	if got, ok := answeredOn(t, src, want, "go"); ok {
		t.Errorf("with any text the first constructor's name: %q", got)
	}
}

// A NUMBER WITH A POINT IS WRITTEN AS ITS SET SAYS IT, D(k, T) with its k places, a fraction with its denominator, a double by the fewest digits that say it, and from JSON it is read by those places.
func TestAnArmOfNumbersWithAPoint(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use next/show
use next/json
set Item = record { price ∈ D(2, 0..1000), at ∈ D(3, -90..90) }
fn doubles(s ∈ String) (String) { case json.read(Array(F64), s) { 'some(t) -> json.text(Array(F64), t); 'none -> "none" } }
fn said(s ∈ String) (String) { case json.read(Item, s) { 'some(p) -> json.text(Item, p); 'none -> "none" } }
export fn main() () {
    io.print_line(show.text(D(2, 0..1000), 12.5))
    io.print_line(show.text(fixed(60, 0..360), round(fixed(60, 0..360), 7 ÷ 60)))
    io.print_line(show.text(Array(F64), array { round(F64, 0.1), round(F64, 2.5) }))
    texts = array { "{\"price\": 12.5, \"at\": -36.75}", "{\"price\": 12.555, \"at\": 1}", "{\"price\": 1000.01, \"at\": 1}", "{\"price\": 1000, \"at\": -90.000}", "{\"price\": \"3\", \"at\": 1}" }
    loop i = 0 { i >= len(texts) -> (); else -> { io.print_line(said(texts[i])); again(i + 1) } }
    io.print_line(doubles("[0.1, -2.5E3,1e-7 , 12345678901234567890, 0]"))
    io.print_line(doubles("[1, 1e999]"))
}
`
	want := `12.50 7 ÷ 60 array { 0.1, 2.5 } {"at":-36.750,"price":12.50} none none {"at":-90.000,"price":1000.00} none [0.1,-2500,1e-7,12345678901234567000,0] none`
	answersOn(t, src, want, "go", "windows", "java")
	if !planted.Due(t) {
		return
	}
	java.PlantFillIndexWide = true
	if got, ok := answeredOn(t, src, want, "java"); ok || !strings.Contains(got, "javac") {
		t.Errorf("with a table's place a long: %q", got)
	}
	java.PlantFillIndexWide = false
	eval.PlantAnyGridHasPlaces = true
	if got, ok := answeredOn(t, src, want, "go"); ok {
		t.Errorf("with the sixtieths written in places: %q", got)
	}
	eval.PlantAnyGridHasPlaces = false
	core.PlantGridNoArgument = true
	if got, ok := answeredOn(t, src, want, "go"); ok || !strings.Contains(got, "is not bound") {
		t.Errorf("with a grid no set at a call: %q", got)
	}
	core.PlantGridNoArgument = false
	core.PlantRoundedAtNoSet = true
	defer func() { core.PlantRoundedAtNoSet = false }()
	if got, ok := answeredOn(t, src, want, "go"); ok || !strings.Contains(got, "names S, which is no set") {
		t.Errorf("with a rounding onto the set as the definition names it: %q", got)
	}
}
