# A host's statement said it answered something else

2026-12-24. `host stmt` runs a command, which has no value; where its header has a result, that is the argument the command changed (`v = push(v, x)`). A header could promise another set, and nothing asked:

```
module js/Set { pub fn delete(a ∈ Any, b ∈ Any) (Bool) { host stmt "${a}.delete(${b})" } }
```

`console.log(Set.delete(s, 1))` printed the set. It was so in main for `Map.delete` and `Set.delete`; the browser's workers met it, and declared both `host expr`.

**A `host stmt` answers `()`, its first argument's set, `Any` or ∅**; another is refused where it is declared, naming it (`emit/stmtvalue.go`, target-files.md). A method that `throws` is apart: its `Result` is made by the target.

Asked of every declaration of the six targets, about 1,300 statements by hand and the browser's generated, it found five of Windows', which are `void` there and said Bool: `GetLocalTime`'s second, `MoveMemory`, `RtlZeroMemory`, `PostQuitMessage` and `SetMinMaxInfo`. A program that read one was refused by
the verifier (W5), an error of the compiler's own. They answer `()`. `GetLocalTime` keeps its pair, `(t, u)` with u in `()`, so that a program written for it compiles.

Witness: `TestAStatementAnswersWhatItWasGiven` with `emit.PlantStatementAnswersAnything`.

**Asked beside it, and sound**: `Set.size` is `pure` and reads what a later call changes. A read is made before the write that follows it, and `size(m) == size(m)` across a write is refused.

## Paid and bought

| | |
|---|---|
| refusals | a declaration, never a program |
| compiler | 45 lines |
| emitted text | none of the corpus's; five programs of Windows compared on both triples |
| compile time | one walk of the declarations at a load: not measured |
