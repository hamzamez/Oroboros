package core

import "strings"

// A TAG IS A NAME OF ITS OWN KIND (ADR 0059: a quoted symbol; specj-2026-12-12). The symbols a program writes are of two sorts, names and
// tags, and a binder binds a name: bv(t) ∩ Tags = ∅. D erased the quote, so `'blue` was the name `blue`, and a parameter of that name
// took it: `fn pick(blue ∈ C) (C) { 'blue }` gave back its argument, a wrong answer since the surface had tags. So a constructor is spelled
// in the core as it is in J, `'ok`, `result.'ok`, which no binder, definition or unquoted reference is.

// TagSym is a constructor's name in the core, of its spelling: `result.ok` ↦ `result.'ok`.
func TagSym(n string) string {
	if PlantTagIsAName {
		return n
	}
	i := strings.LastIndexByte(n, '.') + 1
	if strings.HasPrefix(n[i:], "'") {
		return n
	}
	return n[:i] + "'" + n[i:]
}

// TagWord is TagSym's inverse, a spelling without its quote.
func TagWord(n string) string {
	i := strings.LastIndexByte(n, '.') + 1
	return n[:i] + strings.TrimPrefix(n[i:], "'")
}

// PlantTagIsAName spells a tag as a name again, which a binder of that name captures (TestNoBinderTakesATag).
var PlantTagIsAName bool

// SomeName and NoneName are the language's option's constructors, and their tags' names.
func SomeName() string { return TagSym("some") }
func NoneName() string { return TagSym("none") }
func SomeTag() string  { return TagSym("some") + "#tag" }
func NoneTag() string  { return TagSym("none") + "#tag" }
