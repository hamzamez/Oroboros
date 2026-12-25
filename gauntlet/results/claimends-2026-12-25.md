# Every claim written is asked, or the compiler says which was not: 2026-12-25

Step 3 of [ADR 0294](../../docs/decisions/0294-a-thing-that-changes-has-a-name-for-each-state.md), item 1 of the plan. Twelve of the entries of
[wrong-answers](../../docs/wrong-answers.md) are a claim owed and asked of nobody, and nobody was told.

## 1. What it is

The syntax gives each claim a number, and an instance of it ends in one of five ways.

**The numbers** (`core/claimno.go`) are a walk of the declarations' trees. It knows nothing of the evaluator and shares no code with its claiming. The list of what a claim is written on is the
grammar's (spec/j.md §2.4 to §2.10): a header's parameters, `where`, result, `ensure` and `receive`, a definition's and a λ's alike; the set on a name bound in a body, a loop's variable or a constant; an `assert`;
an `invariant`; an `out S`. A pattern's `x ∈ S` is a test and no claim. A host's operation has no tree in the program, so its arguments' sets, its `where` and what its functions answer are
numbered where it is called.

**The ends** (`eval/ledger.go`): proven, asked at run time under `-checked`, believed on the host's word, refused, which ends the compile, and not reached, said by the choice that left the arm
out, by the crash before it, or because nothing calls the definition. At the end of a compile that succeeds, a number with no end is `internal: a claim was asked of nobody, and whether it holds
is not known (ADR 0294)`, with the definition, the line, the claim and which part of it.

- **A claim of a set has a part for each part of the set**, its kind and its range apart. What had been forgotten was often one part: a map's keys, the elements of a record's table.
- **An end is written by what decides, where it decides**, never by what meant to ask: beside the comparison of two kinds, and by the prover when it has proven. So a rule switched off, a
  statement pruned and a question put before its answer could be known each leave the number open.
- **An answer from a memo is an instance.** A definition proven whole by an earlier compile has asked what its body claims, and nothing of what its callers owe. A proof that lost a claim is
  stored for nobody.
- **What is staged and thrown away asked nothing.** A loop's body is staged at its first values and again when a variable is seen to change. The ledger keeps a journal and is taken back with the
  code.

## 2. How the number travels

It stands on the claim's own mark: in the unused integer of the first leaf of a binder's mark, and on the header's record of its sets. In the IR it is a pointer in memory from the statement to its end.
No printer of a term, of the IR or of a target reads any of these, so no text changes, and equality of terms does not read them, so no memo's key changes. A stage that drops the mark, or makes it again without its
number, leaves the number open, and it is told: the walk's list is what is asked of, and not what arrived (`PlantBinderNumberDropped`).

What it does not say: that **each** call's instance was asked. One with an end is enough for a number.

## 3. The twelve

Nine are of this form, and each planted again alone is told, with the claim's name and line (`TestEveryClaimWrittenIsAsked`; the lent function's answer in `cmd/build`,
`TestALentFunctionsAnswerIsDecided`): an export's own claim, a result beside a buffer handed back, an assertion pruned, a map's keys, an `out S` believed, a record's table, the answer of a function lent
a buffer, the host's object for another's, a false claim asked first within another definition.

Three are not, and no rule was bent for them:

- **a failure dropped, and a failure held and lost**: that a value of a `relevant` set is used on every path (ADR 0043) is a rule of use. Nobody writes it as a claim, so it has no number.
- **a `host stmt` that answers another set**: the host's word is believed, as all its text is. The declaration contradicted its own body, which the loader judges.

## 4. What it found

Eleven wrong answers, each a false program that compiled. Each has its test with its fault planted, and an entry in [wrong-answers](../../docs/wrong-answers.md):

| | the program | the cause |
|---|---|---|
| 1 | `fn bump(x ∈ 0..5 inout)` given a cell of 500 | what the body leaves in the cell was asked, not what it finds |
| 2 | a map given a number, or a record of other kinds, for a map of records | kinds were asked of one column |
| 3 | `invariant i == 9` of an i from 5, behind a `where` proven first | a proof within a proof made the outer forget that it was one |
| 4 | `c ÷ 100` of c up to 10⁶ answered as a hundredth up to 1 | what says a set claims something knew the integers' ranges alone |
| 5 | a cell set to `i ÷ 2` given for an integer | only the typing of the whole knows its kind, and it was not asked again |
| 6 | `out set { t ∈ Array(0..5) : len(t) <= 4 && t[0] == 7 }` | the length was read, and the rest neither asked nor refused |
| 7 | `f ∈ browser.Event` given a function | a host's set has no kind the evaluator knows |
| 8 | numbers for an `Array(String)` whose length alone is read, and `'some("a")` for an `Array(Option(Int))` | a rule's kind was asked where a table was made, or where its elements are of one kind |
| 9 | a nearer layer's `max_len() (0..100) { 500 }` | the last header written, the base's, was read for the nearer's |
| 10 | a target's definition said to answer its module's `CODE`, 0..9, that answers 100 or a text | the name was read as the program's are, and was no set |
| 11 | `invariant s <= 60 * i`, false, in what a notation's block calls | the block is run while compiling, its value kept and its code dropped before the prover sees it |

A twelfth is no claim's. The same run held a Boolean in a table as no integer, so every one was read back false: a block that marks what it has seen, `seen[b[i] % 4] := true`, answered as if it had seen
nothing (`TestANotationsTableOfTruths`).

The run of a notation's block now decides each claim it meets, at the values it has (`ir/askrun.go`), and the kinds of what it made, and refuses what it cannot decide.

Asking the first of them of a cell the host may change needed one thing more: the set found for such a cell (slotset) gave up after sixteen steps where its function writes many numbers. Past
sixteen it now goes by the numbers a value is compared with, which alone stop it. Programs that were refused for it are accepted.

## 5. What failed first

- **An end written in code thrown away** paid the claim of the number with a fraction (5). Hence the journal. It then told of a sort's comparator, whose arrow had been counted as called by code that was taken back: what is called is in the journal too.
- **A definition proven by an earlier compile** first paid for its callers' arguments too.
- **A read of the cell for the claim moved the program's own reads**: `bounce` and `metronome` changed their text on the browser. A load made for a claim is now no load of the program's.
- **What the compiler tries and takes back** paid claims at four more places: a call of constants run for its value, a part of a program tried, a first look at what a function the host keeps touches, an assumption with no reading. One showed only where a proof was remembered: `io.print_int(7)` beside another call, on windows, from the second compile on.
- **A host's operation has two names** where a table given to it is a part of a buffer: `vault` on windows32 was told of what the proof of its definition had asked under the other. It is counted where the proof called it.
- **A program staged again with its definitions kept** (factor.go) owes nothing the second time, and was told of what it had not asked again.
- **The second way to compile, tried where the first is refused**, hid a lost claim: the program compiled, its text another. A lost claim is no refusal, and is now told at once.

## 6. Paid and bought

| | |
|---|---|
| compile time | the least of seven compiles each, serially, on a busy machine: weblog 2,178 ms before and 2,182 after, total 185 and 185, freq 1,326 and 1,332. The medians of weblog, 3,245 and 3,805, are the machine's. `-timing` is owed |
| emitted text | none: 2,180 pairs of a program and a target (Go, windows, the browser, the JVM) compiled, their text, outcome and refusals the baseline's; and 283 for windows32 and windows-v3 the same as before the change |
| IR text | not compared here; no printer reads a number or an end, and the merge's check compares it |
| proofs | the same counts in every outcome compared |
| refusals changed | the eleven above, a table of texts read in a notation's block, which is now said where a Boolean had been found in its place, and one correct program accepted (a cell's climb) |
| lines | `core/claimno.go` 376, `eval/ledger.go` 832, `ir/askrun.go` 275, in all 2,583 lines added and 118 taken out of the compiler; the language gains none |
| rules less general | none; a table known only at run time in a set of numbers with fractions is refused as not proven, where nothing was asked before |

What a compile writes down, on Go: weblog 387 ends, of 59 host operations with 86 claims between them besides its own; total 34 ends, of 2; freq 102, of 11.

## 7. What was not built

- That each call's instance was asked.
- A tally of the five ends for a reader: `oro check -v` does not print it.
- `eval/unasked.go` is kept: it speaks of a definition that claims nothing and is not called, which no number is of.
