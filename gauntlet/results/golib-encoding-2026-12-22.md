# Go's slices, maps, cmp, iter, sort and the three JSON packages, 2026-12-22

One worker of eight that were given Go's standard library to finish. The round was stopped before its list was: eight packages are done, and the rest of the list is named at the end.
Every exported name of the eight is declared, or is said not to be with what stops it; `TestEveryNameIsDeclaredOrSaidNotToBe` (gauntlet/stdlib/golib_encoding_test.go) reads Go's own manifest and
asks that of each. Go is 1.27.5.

| package | names | declared before | declared now | not declared |
|---|---|---|---|---|
| slices | 40 | 1 | 33 | 7: five take an `iter.Seq`; Grow and Clip |
| maps | 10 | 0 | 6 | 4: two take a `Seq`, two write the map they are given |
| cmp | 4 | 0 | 4 | |
| sort | 37 | 11 | 34 | 3: Slice, SliceStable, SliceIsSorted |
| iter | 4 | 0 | 0 | 4: `Seq`, `Seq2`, Pull, Pull2 |
| encoding/json | 67 | 29 | 62 | 5: RawMessage and its methods, Options (both jsontext's, declared there), Number.UnmarshalJSONFrom |
| encoding/json/jsontext | 100 | 0 | 93 | 7: five methods that write over their Value, AvailableBuffer, Internal |
| encoding/json/v2 | 35 | 0 | 21 | 14: ten that hold a function of the program's, GetOption, three aliases declared elsewhere |

A name is a function, a method, a type, a variable or a constant of the manifest; a field of a struct is none, and the fields of the error types that a program can read are declared beside.
"Declared" is not "at every type": see the walls.

## The programs

Each is one a Go programmer would write, and each has a test that builds and runs it.

- `examples/num/quantile.oro`: quantiles of the numbers of a file (slices).
- `examples/lines/samelines.oro`: the lines two files share (maps).
- `examples/json/redact.oro`: a JSON stream of any size with the values of named members taken out, a transducer over the tokens (jsontext).
- `examples/json/jlint.oro`: where a JSON file is wrong, by line and column (encoding/json's SyntaxError).

`cmd/build/testdata/golib-encoding/` has four more that call the declarations of each package one after another. `cmd/build/golib_encoding_test.go` and `golib_json_test.go` compute the same with Go and compare
line by line. Of encoding/json only what is new is called there; its older names have their programs already.

## What failed first

- `Value.Format`, `Compact`, `Indent` and `Canonicalize` of jsontext were declared `inout`, and the tour printed wrong bytes: a `jsontext.Value` is a slice, an assignment copies the slice and not the bytes,
  and the host writes over them in place. A host type that holds a slice must not have its writers declared `inout`. `AppendFormat` answers what each of the four does, in a table of its own.
- `AppendFormat` and the two `Reset` were declared variadic over Options. The check reads a variadic by a line of the manifest it cannot read for a generic function or a method with no result. They take one
  Options here, which loses nothing: json/v2's `JoinOptions` makes one of several.
- In a child module of `go/encoding/json`, `Decoder`, `Encoder`, `Token` and `Value` are its parent's names too, so each is written by its path (ADR 0218).

## What the check of declarations reads now

Four forms, each in a commit of its own with its planted fault: an internal package's type by the exported alias that Go's type checker says is that type (`jsontext.Options`); a method that answers a sequence
(`Pointer.Tokens`); a major version's variables and interface methods, by its package clause and its import; a pointer to another package's type (`*jsontext.Encoder`).

## Walls

1. **A sequence as a parameter.** `slices.Collect`, `AppendSeq`, `Sorted`, `SortedFunc`, `SortedStableFunc`, `maps.Collect`, `Insert`, `iter.Pull`, `Pull2`; `Seq` and `Seq2` are never values (golibseq-2026-11-29).
   `seq ∈ fn(yield ∈ fn(v ∈ Word) (Bool)) () ordered` in a declaration is `")" where "{" was expected`.
2. **`less` reads the slice that the host permutes.** `sort.Slice`, `SliceStable`, `SliceIsSorted`. `slices.SortFunc`, whose function is given the elements, is declared.
3. **A map lent to a host that writes it.** `maps.Copy`, `DeleteFunc`: `an in-place result is argument 1, which is no buffer`.
4. **A function the host keeps.** json/v2's `MarshalFunc`, `MarshalToFunc`, `UnmarshalFunc`, `UnmarshalFromFunc`, and the six names that only hold their answers. It is the survey's A, set aside by the plan.
5. **A method the host calls on the program's value.** `sort.Interface`, `json.Marshaler`, `MarshalerTo` of the program's own. The names are declared, and only a host's value can be given at them.
6. **A generic host function, at every type.** Declared, and at the word alone or at a few types:
   - lent a buffer (`slices.Sort`, `Reverse`): ``argument 1 of `go/slices`.Sort is a buffer it is lent, and takes a `var`; a set is none``;
   - given a function (`slices.IndexFunc`, `Values`): the parameter inside the callback's set does not become the argument's, `IR_P does not verify: main: W5: %2 is E and flows into (gt …), which is int`.
     docs/spec/typevalues.md §10 speaks of it. The program should be refused where the declaration is read, not by the verifier;
   - variadic (`slices.Concat`, `cmp.Or`): `static argument is a table, which is no set`;
   - a range as the argument, `slices.Max(0..255)`: `not a set this target declares`.
7. **Room past a slice's end.** `slices.Grow`, `Clip`, `Encoder.AvailableBuffer`. A table has none, and nothing is lost.

## Refusals of right programs

No wrong answer was found.

1. **A fact from `&&` is lost after a call between.** Refused:

   ```oro
   use go/fmt
   use go/math/big
   use go/math/big/Rat
   fn f(a, t) { if Rat.Sign(a) != 0 && Rat.Sign(t) != 0 { fmt.Println(Rat.String(Rat.Quo(Rat.Inv(a), t))); () } else { () } }
   export fn main() { f(Rat.SetInt64(3), Rat.SetInt64(5)) }
   ```

   `Rat.Quo requires sign(SetInt64(5)) != 0, which does not follow here`. With two `if`s, one in the other, it is proven.
2. **W7 takes a `host stmt`'s first argument as consumed**, though the call only reads it: `var b := array { 3, 1, 4 }; b[0] := 9; slices.Values(b, fn(q) { … }); fmt.Println(b[0])` is
   `a buffer is kept here as it was before a later store into it`. `maps.Keys` of a `var` map likewise. A table that is not a `var` passes. (`ir/verify.go`, the case of a host call, `p.Kind == "stmt"`.)
3. **A host's constant in a guard with `||` says nothing.** `k = Token.Kind(t); if k == jsontext.KindTrue || k == jsontext.KindFalse { Token.Bool(t) }` is refused, with the numbers 116 and 102 proven, and with one
   of the two alone proven.
4. (Not seen again on 2026-12-23: accepted.) **A `where` that is false in an arm that cannot run.** The same guard with the token known, `jsontext.Null()`, is ``Bool's `where` is false at a call``.

## Paid and bought

- **Bought**: 253 names of 297 where 41 were declared, four programs, and four forms the check of declarations reads.
- **The compiler and the language**: nothing changed. No program's emission was changed on purpose; the emission step was not run.
- **Rules made less general**: `AppendFormat` and `Reset` take one Options, above; `Token.Float` is asked of a number alone, where Go reads three strings as numbers too.
- **Time**: the whole `TestHandDeclarationsAgreeWithTheHost`, no pattern, 7.0 s; the eight tests of the programs and the tours, 4.3 s together. All pass. The programs' compile time, run time and size, and their
  speed against Go by hand: not measured, owed.
- **Not run**: `cmd/check`, and any package's whole suite.

## What is left

Not begun in the tree: encoding/xml, encoding/gob, encoding/asn1, encoding, encoding/binary's rest, container/heap, hash's rest, hash/maphash's rest, math/big's Float and its rest, math/rand, math/rand/v2's rest, math/cmplx.
Drafts of math/rand, math/rand/v2 and math/big's Float were written and neither checked against the host nor tested; they are not in the tree.
