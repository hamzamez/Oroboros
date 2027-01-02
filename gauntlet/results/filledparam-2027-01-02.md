# A table that a host fills is of what the host writes, wherever the table begins (2027-01-02)

**A wrong answer, on main, on every target that lends a host a table.** A table has one storage for all its versions, and a host that writes in it makes no version. So what a host may have stored was joined to what the table holds **where it is made** (`ir/newbuf.go`), and every later reading had it. But a table begins for a function in two other places: where a caller lends it, and where a function it was lent to hands it back. There the header's set was believed after the host had written.

```oro
fn rd(b ∈ Array(0..9) inout) (0..9) where len(b) == 4 {
    (g, r) = gio.ReadFull(strings.NewReader("wxyz"), b)
    ignore(r)
    b[0]                       // 119, and "proven" to be at most 9
}
c[rd(b)]                       // c has ten entries: a panic on Go, a read outside the table on Windows
```

It is refused now: *the body does not establish 0 <= result && result <= 9; its result is [0, 255]*, and likewise what it leaves in the table it is lent, with who wrote it: *its elements are [0, 255], which `go/io`.ReadFull may write in it*.

**How it was found.** A body lent a table is compiled once since ADR 0336, in the batch this belongs to, so the library's `readinto`, which reads a file into what `readall` lends it, became such a function. Its answer was a table of `0..0`: of zeros, as its maker had filled it. A program that reads a file printed the right bytes all the same, since a comparison is not folded by what an interval says. What showed was that one body of `examples/win/words.oro` was opened, in a test that counts them.

## Four mends

1. `hostFilled`: what hosts store is joined where a parameter begins and where a call's answer does, as where a table is made. What a function leaves in a table it is lent was asked already, and is refused by the same sentence.
2. Whether a call writes the table it is given is asked of the function's declaration. It was asked of the value's type, and while a body's sets are sought, what it is lent is typed as what is only read.
3. A host that says it leaves a table's elements where others were puts nothing new there. The first two mends had taken `sort.Ints` for a function that writes any integer, and `fn f(b ∈ Array(0..9) inout) () { sort.Ints(b) }`, right and accepted on main, was refused. **No program of the corpus sorts a table it is lent**, so the sweep said nothing: it was found while writing the refusal's words. The declaration says it, `∀ p : x'[p] ∈ elems(x)`, and the analysis of doubles had asked; now there is one question, `emit.StoresNothingNew`, and its three readers ask that. An element equal to an old one is one of them too, so `slices.Reverse` is among them.
4. Numbers that a body writes in a table it is lent are no part of an object it was given beside it. `readinto(h, b)` is given a file's handle, so `b` was held to be the handle's, and reading it once the file was closed was refused, which opened the body. That refused no program, and made one larger.

## Checked

`TestAHostFillsWhatItIsLent`: given whole, in part, and after another function had it; the same with a set that holds every byte answers 119; and the library's `readinto` is of bytes. A table sorted or turned round is of what it was. `PlantParameterUnfilled`, `PlantWriteOfABufferAlone`, `PlantKeptElementsAreWritten` and `PlantWriterUnsaid` are seen. `PlantLentIsAPart` is seen by `TestABodyLentATableIsCompiledOnce`.

## Witnesses that had stopped seeing their faults

Five tests that a check leaves to the night had nothing to see since other rules began to prove the same things, four of them on main already. A fault nobody sees is a rule nobody checks, so each has a case that depends on its rule alone:

- the two of loops that end (`TestARoundThatGoesOnIsReadBefore`, `TestATableHasOneLength`): the prover has been asked of a loop's end since ADR 0329, and is left out while the size-change theorem's faults are on;
- the host's word said within a function proven whole (`TestARunGoesIntoABody`), with bodies written out;
- a record's table written in place (`TestARecordsTableIsWrittenInPlace`): its rule was thought needless, since no program written for it made a table more without it. Of 477 programs on Go one is refused without it, `examples/containers/desk.oro`, whose queue is then of no known set in its loop; that program is the case.

## Paid and bought

| | |
|---|---|
| bought | no index proven by a set that a host's write has made false |
| compiler | about 90 lines |
| refused now | a function that lets a host write past the set it was lent a table at |
| emitted text | not counted apart from the batch, whose 954 compiles on Go and Windows accept and refuse as main does |
| compile time | none measurable: a lookup for each parameter and each call's answer |
| rules made less general | none |
