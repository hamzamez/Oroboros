package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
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
