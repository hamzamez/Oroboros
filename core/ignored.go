package core

// A BINDER DISCARDED AS WRITTEN IS USED (spec/errors.md §7.2, 𝒰 on the tree). Relevance is decided
// where a binder meets its value, on the λ as written, and `ignore(r)` is r's one use. It is also a
// redex with r abstract: reduction under a λ, of a scope's continuation before the scope is a value,
// makes it the unit, and the λ that meets its value then uses r nowhere. `(n, r) = os.ReadAt(…, b);
// ignore(r)` was refused for not discarding r with ignore (the book's finding 181).
//
// Usage is a fact of the program's text, which no reduction changes, so it is taken before any: a
// binder some `ignore` discards and that is used on every path is marked so, on its naming hint,
// which every term built from the λ shares.

// IgnoredSuffix marks such a binder's hint.
const IgnoredSuffix = "#ignored"
