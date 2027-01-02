# A table handed on that nobody made (2027-01-02)

**A wrong answer, in main.** `examples/win/tasks.oro` lists what runs. Compiled by the batch it printed its heading and stopped with an access violation, at process 0, which has no owner. Main's compiler listed all 309, since it wrote these functions out. The check's `TestTheTasksAreTasklists` found it.

An `Option` of a table is a tag and a table. Where the tag is `'none` the table is the empty one that lies in the program's image, which is nobody's. Who is answered one ends it by the release that asks whose it is (`PlantZeroGivenBack`, [zeroanswer](../../cmd/build/zeroanswer_test.go)), as the function says that it does not make its answer on every path. But a function that only handed on what another had answered said that it had made it, since what a call answers was taken for made. So its caller gave the image to the heap:

```oro
fn some(n ∈ 0..9) (Option(Array(0..255))) { if n == 1 { 'none } else { … 'some(b) } }
fn again_(n ∈ 0..9) (Option(Array(0..255))) { ignore(print.print_str("asked")); some(n) }
```

Main's compiler stops on this too, where both are compiled once.

**The rule.** What a function answers is made by it where each way out gives what it made itself, or what a function that made it answered. It is a least claim carried along the calls, so it holds any number of calls away (`relCtx.unmade`, read by `shared` and `answersMade`, which were two readings of one question).

It touches the LLVM layer alone: Go, the browser and the JVM give nothing back.

`TestAnAnsweredZeroIsNobodysTwoCallsAway`, three calls deep, on Go and both windows; `PlantZeroHandedOnIsMade` is seen.

## What else the check found

- **`TestWhatAProofTakesAsKnownIsSo`** drew tables of up to six elements for a function whose callers all give sixteen, which the batch compiles once and main wrote out. The proof was right and the arguments were not. The test now draws the lengths that the callers promise, and reports any other assumption that is false. Three seeds over every file: none.
- **`TestBounceInABrowser`** put its own frame clock in the page after the game had asked for its first frame. The game asks at once since it takes its frames as messages.
- **`TestTheReportIsPrinted`** quoted a note that has a line in it now, and **`TestEveryCorpusFileReadsInJ`** read the Android target's file as a program.

**Why the rounds before it did not.** Their tests were chosen by the compiler's files that had changed. Three of these five are of programs whose text or whose code had. A round is to run each test that names an example whose emitted code changed.

## Paid and bought

| | |
|---|---|
| bought | no image given to the heap, any number of calls from where it was answered |
| compiler | 25 lines, one reading in place of two |
| run time | such a table's end asks one word more |
| rules made less general | none |
