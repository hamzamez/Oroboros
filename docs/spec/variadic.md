# Variadic declarations, and `xs...`

Status: built 2026-10-08 ([ADR 0046](../decisions/0046-a-variadic-call-is-its-declaration-applied-to-a-word.md)). Rewritten in J 2026-12-12;
the document in the notation J replaced is in git, at 5982cfeb.

## 1. What a variadic is

A host function `f(fixed…, rest ...T)` is a function of a **list**: f : X × T* → B, where T* = ⋃ₙ Tⁿ is the free monoid on T. Go's
specification says so ("Passing arguments to ... parameters"):

- within f the parameter's value is a `[]T`, and a call with arguments passes "a new slice of type []T … whose successive elements are the
  actual arguments";
- "if the final argument is assignable to a slice type []T and is followed by `...`, it is passed unchanged".

So a call with arguments a₁ … aₙ is f applied to the **word** a₁ ⋯ aₙ, and a call with `xs...` is f applied to a word there already is. Both
are applications of the one function: no overloading, and no second name.

## 2. The declaration

A declaration marks the host function `variadic`, and its last parameter is the list, a table:

```oro
module go/fmt {
    pub fn Println(a ∈ Array(go.Value)) (Any) variadic { host stmt "fmt.Println(${a}...)" import "fmt" }
}

module go/strings {
    pub fn NewReplacer(oldnew ∈ Array(bytestring)) (Replacer) pure variadic where len(oldnew) % 2 == 0 {
        host expr "strings.NewReplacer(${oldnew}...)" import "strings"
    }
}
```

`variadic` is a claim about the operation, beside `pure`. The loader checks its shape: the last parameter is a table and the template
spreads it, `${a}...`; and a template that spreads is declared `variadic`, since a spread is how a host writes such a call. Each
declaration is checked against the host's own signature, `...T` read as `Array(T)` (gauntlet/stdlib/tooling_test.go).

## 3. The call

For a declaration with k fixed parameters:

```
f(x₁, …, xₖ, a₁, …, aₙ)     ⟶  f(x₁, …, xₖ, array { a₁, …, aₙ })     n ≥ 0
f(x₁, …, xₖ, xs...)          ⟶  f(x₁, …, xₖ, xs)
```

```oro
use go/fmt

export fn main() {
    xs = array { 1, 2, 3 }
    fmt.Println(42, "x")
    fmt.Println()
    fmt.Println(xs...)
}
```

- **The word is a table written at the call**, so its elements are in the declared set, as any literal's are at a boundary: `42` and `"x"`
  each enter `go.Value`, Go's `any`.
- **`xs...`, the core's `spread`, passes a table you have.** It stands alone after the fixed arguments. The mark is needed because a table is itself one value:
  a call given `xs` passes one argument.

**Where it happens: at loading, once, where names resolve.** Nothing below learns that variadics exist; the evaluator and the IR see a
table. It is a step nobody must remember, since forgetting it would be a wrong answer and not a refusal.

## 4. What is emitted

The host's own call where the word is written at the call and read only there, `fmt.Println(v1, v2)`: Go's specification builds the slice
from the arguments, so it is the same value, and `-gcflags=-m` shows Go treating the two alike. A table passed whole is `xs...`.

## 5. On each target

| target | what it does |
|---|---|
| Go | the spread `f(xs...)`, and Go's own call for a word written at it |
| JavaScript | rest parameters are an array, `f(...xs)`, written in the declaration, `host expr "${self}.append(...${nodes})"`; a list given at the call is written as its arguments, `console.log("a", n)`, as on Go |
| the JVM | varargs are an array, so the declaration is of one |
| Windows | C's `...` has no list value, so each arity used is a declaration of its own (`wsprintfA` is not declared, a rendering being the language's) |

## 6. Edge cases, and what each says

| written | answer |
|---|---|
| `fmt.Println(1, xs...)` | *"`xs...` is the whole list of a variadic call, so it stands alone after the fixed arguments"* |
| `g(xs...)`, g no variadic | *"`xs...` passes a table as a variadic call's list, and stands only as that call's argument after its fixed ones"* |
| `fmt.Printf()` | *"`go/fmt`.Printf takes 2 argument(s), given 0"*: fewer than its fixed ones |
| `fmt.Println(xs)` | *"array { 1, 2, 3 } is a table, but go.Value is required here"*: without the mark it is one value, and Go's `any` holds no table of the language's |
| `p = fmt.Println; p(1, 2)` | refused, *"an integer literal is Int, but Array(go.Value) is required here"*: the rewrite reads the call's head as written, and a name given to the function is the function of one list |
| `strings.NewReplacer("a", "b", "c")` | *"requires len(oldnew) % 2 == 0, which is false"*: a claim on the word's length is decided at the call |
