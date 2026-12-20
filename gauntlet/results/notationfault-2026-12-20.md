# A notation's fault is a value, at its place in the file (2026-12-20)

What [ADR 0251](../../docs/decisions/0251-a-notation-is-a-keyword-applied-to-a-block-of-text-while-compiling.md) item 3 decided and [pegplace](pegplace-2026-12-19.md) left unbuilt.

A notation is a partial function of its text, so it answers T + E, a `Result` ([ADR 0040](../../docs/decisions/README.md)). Computed while compiling, the sum is eliminated there: its success is the notation's value, and its failure refuses the
program. The failure holds the byte of the text where the fault is, why, or both, `'err((at, why))`, and **the compiler says where that is in the file**, since it alone knows what the block's reading took away: the opening, the common indentation, the fence.

```oro
g = peg {
    rule a <- b "x"
}
```

| | |
|---|---|
| before | the notation at line 5 refuses its text: peg: a name no `rule` or `token` defines, line 1 of it, at `` `b "x"` `` |
| after | the notation's text is refused at line 5, column 15, `` `b "x"` ``: a name no `rule` or `token` defines |

Any sum with a marked success is read so, an `Option` too. A sum with none is a value as it was. `abandon` in a notation still refuses, in its words.

With it, a text the run makes may be a notation's value, which was refused as not yet.

`peg`'s three faults are values now. The unknown name is found before the grammar is folded, where the fold stopped in the middle.

## Paid and bought

| | |
|---|---|
| language | no new word; a notation's failure has a meaning |
| compile time | 0.1 s of `pegjson`'s 5.4, a second look at its names |
| emitted text, run time | none changed |
| refusals | every notation's fault can say its place; `peg`'s say it |
| lines | 100 of the compiler, `lib/grammar` 10 |

## Witnesses

`TestANotationsFaultIsAtItsPlace`, eleven blocks: on one line and on many, past an indentation, past a letter of two bytes, in a fence, with no place, staged and run (`PlantNotationFaultKept`). `TestPegIsTheCombinatorsGrammar` and `TestAnUnreadBlockIsRead` state `peg`'s.

## Not built

A map as a notation's value.
