# A word that is nowhere has no length, and a path that never returns ends its func (2026-12-31)

The merge check of the batch stopped at five tests. Two were faults of programs, and three were witnesses that no longer saw their fault.

## 1. A program that stopped on Windows

`TestATableOwnsWhatWasMovedIn`'s program ended with an access violation:

```oro
var u := array { a, a, "" }
u[2] := ascii(src, n, 7)
```

A new table of texts holds no address before its first store. A store ends the word it replaces, and that was written `release-text(storage(w), len w, 1)`: the length was **loaded before** the release asked whether the word is anywhere
and whose it is. The first store into each place loaded a length at address 0.

This was so in main as well, and did no harm there: Windows' heap takes no length, so nothing read what was loaded and LLVM left the load out. Since the lists of dead regions ([deadlist](deadlist-2026-12-31.md)) the length says which list a
region is of, so the load stays. It was seen only where the table's function is compiled once and its stores are written out; in a loop the first store had been recognised as the fill.

**The algebra**: a release is a function of the storage alone. Its length is a fact of the storage, read by whoever ends it, and only the last owner does. So `release-text` and `release-word` take the storage and the width, and
`lang.text_drop` reads the length once `shares.last` has said yes:

```oro
pub fn text_drop(t ∈ ptr, w ∈ 1..16) (Bool) { if shares.last(t) { release(t, held(t), w) } else { true } }
```

The same stood in what a message holds: a message ended with nobody to take it ends each of its places, and one that its constructor has not is nowhere. A text's and a table's length was loaded there too (`ir/schedule.go`).

The witness is the program above, and the target file with the length read first, which stops it. `TestAWordThatIsNowhereHasNoLength`.

## 2. Go code that Go refuses

```oro
export fn f(n ∈ 0..100) (Int) { if n < 50 { n + 1 } else { gos.Exit(3) } }
```

`missing return`: Go asks a terminating statement at the end of a func with a result, and of the calls only the built-in `panic` is one (the specification, "Terminating statements"). It was so in main for every export that ends in a function into ∅,
`os.Exit`, `log.Fatal`, `T.Fatal`; bodies compiled once made `examples/net/smoke.oro` meet it. A path that never returns ends in `panic("unreachable")` where the func has a result. Java's one such function is a `throw`, which ends a method.
Fault `golang.PlantEndUnsaid`, `TestAPathThatNeverReturnsEndsItsFunc`.

A sweep that only emits does not see this: the compiler said nothing, and `go build` refused. The sweeps of a change to how bodies are shared build now, on Go too.

## 3. Three witnesses

- `TestATableHandedOnIsReadAtOneWidth`: the program is proven at either width since the arms' choice; another takes its place, and with it the verifier's missing question: **a function's answer is held as wide as its header says** (W5 at the print stage,
  `ir.PlantAnsweredWidthUnchecked`).
- `TestWhatAMessageHoldsIsGivenBack`: Windows' heap stops a program that gives a region back twice, and a list takes it again. The rows that expect the stop build with the lists off, each region to the heap at once.
- `TestAClaimForgetsWhatItForgot`: only the second staging of Windows' bodies, gone in this batch, read the operand left over. The rule's law is asked directly, `TestAScratchLeavesAClaimItsOwnOperands`; the program still has to compile.

**A region given back twice is no longer stopped by Windows** where it is 32 KB or less. W11 holds that no program does it, and the judge of runs (`ir/heaprun_test.go`) asks it of each run; the heap had been a third.

## Paid and bought

- **Refusals changed**: none on purpose; the programs Go refused compile.
- **Emitted text**: Windows, one load fewer at each store over a text and at each release of one that others may have; Go, one line in a func that ends in a function into ∅. Every example with a `main` built on three targets: 261 on Go, 225 on each Windows, and each refusal was known.
- **Compile time, run time**: not measured alone; a load moved behind a branch.
- **Code**: `ir/release.go`'s `giveUp` and `taken` in place of two copies of the same five statements.
- **Not built**: the judge of runs has no word that is nowhere, so it does not see a length asked of one.
