package eval

import "github.com/hamzamez/oroboros/core"

// T ↪ Option(T) (ADR 0282). Option(T) is 'none ∪ 'some(T), and x ↦ 'some(x) is an injection of T into it that a reader sees at once: an argument that is no value of the
// Option and is one of T can stand for nothing but 'some of itself. So `set_textContent(e, "hello")` is `set_textContent(e, 'some("hello"))`, at a host's parameter and at a
// definition's own. It is said of an ARGUMENT, whose set the header writes; an answer says which it is, since a `case` will ask.
//
// It is a function only where T and Option(T) are told apart: where T is itself an Option, 'none is of both, and nothing is put there.

// PlantPlainNoOption puts nothing for the program, as before: a plain value at Option(T) is refused (TestAPlainValueStandsForSomeOfIt).
var PlantPlainNoOption bool

// PlantPlainInAnyOption puts 'some where T is itself an Option too: 'some(3) at Option(Option(Int)) is then 'some('some(3)), and 'none as given
// (TestAPlainValueStandsForSomeOfIt).
var PlantPlainInAnyOption bool

// embedded is an argument at a parameter of set ty: 'some of it where ty is Option(T) and it is a value of T.
func (e *ev) embedded(v Val, ty string) Val {
	el := core.OptionElem(ty)
	if el == "" || PlantPlainNoOption || core.OptionElem(e.prog.denotes(el)) != "" && !PlantPlainInAnyOption {
		return v
	}
	switch w := e.read(v).(type) {
	case absent:
		return v
	case tup:
		if s := w.variantOf(e); s == "" || s == "option" && !PlantPlainInAnyOption {
			return v
		}
	}
	have, want := e.sortOf(v), e.kindOf(e.tg.UnfoldType("", el))
	if made, given := e.hostGiven(v); have == "" && !(given && made != "") {
		return v // its set is not known here, and nothing is put for it
	}
	if have != "" && want != "" && have != want && !(have == "int" && want == "num") && !(have == "record" && want == "tuple") {
		return v // no value of T, and the refusal is of what was written
	}
	return e.apply(e.global(core.SomeName()), []Val{v})
}
