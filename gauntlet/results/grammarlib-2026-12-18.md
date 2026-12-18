# lib/grammar: a parsing expression grammar as a module a program calls

*2026-12-18. The plan's item 1 (ADR 0246, tower-research §3). hamza: "go ahead, follow the algebra where it leads. let me know if you
see a better design".*

## What was built

`lib/grammar.oro`, 180 lines: combinators (`byte`, `anybyte`, `text`, `range`, `class`, `seq`, `alt`, `many`, `many1`, `opt`, `not`,
`call`, `capture`), a grammar (`empty`, `add`), and `parse`, the machine, answering whether the whole input is in the grammar and the
captured rules' events in postorder, each with its position. `examples/json/peg.oro` is JSON by it, 31 lines with its fold; the
JSON grammar of jsongrammar-2026-12-17 was this program with the machine written in it (renamed: a program named `grammar` is found
by `use grammar` before the library).

## The algebra, and where it led

- **A program is a pair, its code and its byte classes**, and concatenation shifts the second's class numbers by the first's count:
  the semidirect product of the two monoids, the class monoid acting on the code by `shifted`. Every combinator is a homomorphism into
  it, and concatenation stays associative.
- **Byte classes are a Boolean algebra.** The choice of two classes is their union (both consume one byte, so the order cannot
  matter), and the repetition of a class is a span, one instruction for the run of bytes in it. Whitespace is one span; a string's
  `[^"\\]` one class of three ranges.
- **The rules' cycles are the calls the program writes.** J names a value only after it is defined, so a rule written as a value is
  substituted where it is used (an equation unfolded) and only a cycle, named before it is defined, is `call(r)`: the order of
  definition is the grammar's topological sort. JSON's value, object and array are calls; its string, number and whitespace values.
- **The rules are a total function on a call's numbers.** A call's payload is in 0..255, and `starts[r]` was unprovable in a generic
  library. Rather than a test, the table is defined at every number: one no rule was added for starts at a `fail`. Nothing clamped.

## What failed first

1. `fn any()` was read as the core's set `any` (Any's spelling) in a header: renamed `anybyte`.
2. `starts[r]` at a call, `r ∈ 0..255` against three rules: the total function above.
3. The compile took 7.8 s, half of it the prover deciding index claims at known indices into tables of known length, thousands of them,
   one for each entry of each class table and each instruction read while the rules' graphs are computed (rulegraph's obligations).
   **A known index into a table of known length is now decided by evaluation** (`eval.inDomain`): true, it owes nothing; false, it is
   owed and refused as before. 7.8 → 3.3 s, and the hand-written machine's grammar 0.64 → 0.49 s. `PlantKnownIndexOwed`.
4. The check's core step: `jshow` wrote a case's wildcard `_ ->` as a tag `'_`, and a tuple pattern's discarded component as `#_`, which
   J does not read (`TestShowTermReadsBackToItsTerm`, on the library's `shifted` and `single`). Written as the program wrote them now;
   `PlantWildcardShownAsTag`, `TestAWildcardIsWrittenAsWritten`.

## Measured

Go, the 200-object document (15 KB), three runs each, one build:

| JSON's parser | run | compile (`gen` built, warm) |
|---|---|---|
| the machine written in the program (payloadsets-2026-12-18) | 39 MB/s | 0.49 s |
| `lib/grammar`, spans and unions of classes | 53 MB/s | 3.3 s |

Correct on the seven documents and the 200 objects (1,601 values, depth 3). Profiled, the library's compile is the rules' graphs (0.64 s
of CPU) and the interval analysis (0.63 s): **compiler**, owed. The run's remaining gap to a hand-written tokenizer is the machine's design
(**not built**): a string's body is still a choice per byte, `many(alt(escape, class))`.

**A design for the next step, raised and not built**: the identity many(alt(a, C)) = span(C) · many(a · span(C)), where no first byte
of a is in C, moves the choice from every byte to every escape; it needs a's first bytes, a static fold over its code, and is sound
only under that disjointness, which the combinator can decide where it is applied.

## Emission

15 outcomes changed: `examples/json/grammar.oro` gone and `examples/json/peg.oro` new on four targets; `lib/grammar.oro` compiled on
four (it exports nothing); `examples/pe/pe.oro` on Go and the JVM renamed values alone, and on windows its two-byte read at offset 0
its own outlined instance, the claims no longer emitted at known indices having changed what the outliner finds alike (run once, its
answers the differential's and eval's). Counts: **6,320 of 6,322** operations proven (6,228 of 6,230), **1,388 of 1,511** loops
(1,380 of 1,503), the library's and its program's.

## Paid and bought

- **Compile time**: the JSON parser by the library 3.3 s (owed); elsewhere the known-index decision only removes work.
- **Run time**: JSON 39 → 53 MB/s by the library.
- **Code size**: the program 31 lines with its fold, against 116 with the machine in it.
- **Proofs**: +92 operations, +8 loops, all proven but the machine's loop (a PEG's termination is undecidable in general).
- **Refusals changed**: none; a known index past its table is refused as before.
- **Compiler and language lines**: eval/claim.go +12, core/jshow.go +17; lib/grammar.oro 180; tests +59.
- **Rule made less general**: none.
- **Owed**: the library's compile time; the span through an alternative (above); a grammar's semantics by the module (a fold the
  program writes today); the book's chapter, through the exchange.
