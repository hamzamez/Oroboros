# Going over a value's parts, by its set

2026-12-29. **Decided: surface A** (hamza, the same day), and built: [ADR 0317](decisions/0317-a-definition-may-be-by-the-cases-of-its-set.md), [setcase](../gauntlet/results/setcase-2026-12-29.md). §7, a module's own text, is not. Asked for by printing: "the language should have a way to turn any type to a string, and then printing will become just a library."

## 1. What there is today

A definition may ask of its set, and this runs:

```oro
fn shown(S, x ∈ S) (String) {
    if S ⊆ Bool { if x { "true" } else { "false" } }
    else if S ⊆ Int { decimal(x) }
    else if S ⊆ String { "\"" ++ x ++ "\"" }
    else { "?" }
}
```

`shown(3)`, `shown("Ada")` and `shown(3 > 2)` print `3`, `"Ada"` and `true`. The test is answered while compiling, and only the chosen body is in the program ([ADR 0314](decisions/0314-a-condition-may-ask-what-its-set-is-a-part-of.md)).

**What is missing is two things**: to name the parts of a record, a pair, a table or a variant without knowing which record it is, and to ask the same function of each part.

## 2. What it is

The sets of the language are made from a few, by a few ways of making: `Int`, numbers with a point, `Bool`, `String`; pairs, records, variants, tables, maps. So a set is a finite tree, and **a function given for each way of making is
given for every set**. That is the fold over the tree (a catamorphism; for programs over types, *polytypic programming*, Jansson and Jeuring 1997, Hinze 2000). It ends, because a part's set is smaller than the whole's.

`show` is one such function. So are: writing JSON, reading JSON, a CSV line of a record and back, comparing two values, a hash of any key, a random value of a set for a test. Each is written by hand today, once for each record.

## 3. How others do it

| | how | what it costs |
|---|---|---|
| Haskell, Rust | the compiler writes `Show` for a type that says `deriving`; `serde` | a class, an instance for each type, and one only |
| Go | `fmt.Println(x)` looks at the type while the program runs | time and allocation at each print |
| Zig | `inline for` over a type's fields while compiling | nothing; loops over fields are written by hand |
| OCaml, Lean | a program that writes the function | a second language |

Ours is closest to Zig's, since staging already runs what is known while compiling, with a law for what may be written.

## 4. The surface: two ways

### A. A definition by the cases of its set

```oro
pub fn show(S, x ∈ S) (String) {
    case S {
        Int            -> decimal(x)
        Bool           -> if x { "true" } else { "false" }
        String         -> quoted(x)
        Array(T)       -> "array { " ++ join(array { show(T, x[i]) : i ∈ 0..len(x) - 1 }, ", ") ++ " }"
        record { l ∈ T } -> "record { " ++ join(array { l ++ " : " ++ show(T, x.l) : l }, ", ") ++ " }"
        'c(T)          -> "'" ++ c ++ "(" ++ show(T, x) ++ ")"
    }
}
```

`show(record { name : "Ada", age : 36 })` is `record { name : "Ada", age : 36 }`, and the program that is left is

```oro
"record { name : " ++ quoted(x.name) ++ ", age : " ++ decimal(x.age) ++ " }"
```

- `case S` is the `case` there is, of a set. An arm is a way of making, or a set (`0..255 -> …`, read as `S ⊆ 0..255`), and the first that fits is taken.
- `record { l ∈ T }` stands for any record: `l` is each field's name in turn, a text, and `x.l` that field.
- **`show` calls itself, and may, at a part's set only.** No recursion ([ADR 0014](decisions/0014-recursion-is-not-in-the-language.md)) stays: this is unfolded while compiling, one body for each set, and nothing calls itself in the program. A call at a set that
  is no part of S is refused.

The other direction is written the same way, which is what decides for it:

```oro
pub fn read(S, b, at inout) (S) {
    case S {
        Int              -> number(b, at)
        Array(T)         -> …
        record { l ∈ T } -> { open(b, at); r = record { l : { named(b, at, l); read(T, b, at) } }; close(b, at); r }
    }
}
```

### B. One function in the library, given a function for each way of making

```oro
fn show(x) {
    parts.fold(x, record {
        number : fn(n) { decimal(n) },
        text   : fn(s) { quoted(s) },
        truth  : fn(b) { if b { "true" } else { "false" } },
        table  : fn(shown) { "array { " ++ join(shown, ", ") ++ " }" },
        record : fn(shown) { "record { " ++ join(array { shown[k].name ++ " : " ++ shown[k].value : k ∈ 0..len(shown) - 1 }, ", ") ++ " }" },
        tag    : fn(name, shown) { … }
    })
}
```

- No new word: `parts.fold` is a function the compiler knows. What the parts gave is handed over, so nothing calls itself.
- **Two values at once** (compare) **and none** (read, a random value) do not fit: the fold must then answer functions, `record : fn(readers) { fn(b, at) { … } }`, which is right and hard to read.

**I recommend A.** The two have the same power. A has one shape for show, read, compare, hash and random, and uses what a reader knows: `case`, a set, a call. It costs the language a pattern for a record's fields and a kind of call that was
refused; B costs less of the language and more of every reader.

## 5. What `show` writes

**The language's own spelling**, so that the text of a value, pasted in a program, is the value. That is a law, `read(show(x)) == x`, and a test can ask it of random values of random sets, with the compiler as the reader. A text for people, `Ada, 36`, is
what `say { … }` and `format` are for.

A number with a point is its shortest text ([ADR 0274](decisions/0274-a-double-is-written-as-its-shortest-decimal.md)).

## 6. What has no text

A function, a process's address, a handle, a value of the host's. `show` has no arm for them, so a record that holds one is refused where it is shown, and the refusal names the part: *"session.socket is of windows/winsock.SOCKET, and `show` has no case for
it"*. A program that wants something printed there writes its own function with an arm more.

## 7. A module's own text

You asked that a module may give its own: a ratio is `3/4`, not `record { num : 3, den : 4 }`.

It cannot be found by the set's name. A set is what is in it, so a record of two integers is in `Ratio` and in `Point`, and which text it has would depend on something the program does not say. Haskell's answer, one instance for a type, is the
thing you decided against: *the program names its monoid*.

So it is given:

```oro
own = fn(S, x) { case S { ratio.Ratio -> 'some(ratio.text(x)); else -> 'none } }
show.by(own, order)                    // asked of each part first
```

A variant needs none of this, `'metres(15)` says what it is.

## 8. In which order, if A

1. `case S { … }` of sets that are not made of others: `if S ⊆ …` with a better face.
2. Tables, pairs, records, variants as arms, and the call at a part.
3. `lib/next/show.oro`, and `say { … }` out of the book into the library, `{x}` in it shown where it is no text.
4. JSON both ways, then `csv`'s records; compare and hash where a program asks.

## 9. What I need from you

1. **A or B** (§4).
2. **Is `show` the language's own spelling** (§5)?
3. **A module's own text is given and never found** (§7): yes?
