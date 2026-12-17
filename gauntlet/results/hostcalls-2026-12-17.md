# The run with storage reaches a host's calls (2026-12-17)

The plan's fourth item. The run with storage (`ir/heaprun_test.go`, ownership-research §4 step 2) runs the IR that ownership
leaves over a heap. A cell read once given back, or given back twice, is a fault; one still full at the end and held by no one is
a leak. It ended at the first call it did not know. On the whole corpus (163 programs, `ORO_OWNED_ALL`), 408 runs reached their
end, and these ended before it:

| what ended it | runs |
|---|---|
| `windows/processenv.GetStdHandle`, every print's first call | 160 |
| `utf8-valid` | 39 |
| a handle's null, `#null:windows/windef:HWND` | 16 |
| `llvm.eq-bool` | 8 |
| budgets (a table of 200,000; the step budget), a trap | 41 |

So no program that prints was run past its first print, and nothing it allocated after was ever asked.

## The algebra

A host function is not the program's: what the language knows of it is its declaration, a set for each parameter and for the
result (ADR 0022, 0094). Within that set the host is nondeterministic, so **a run that takes any element of the result's set
is a run the program can make**, and a fault or a leak found on it is the program's. What storage asks of a call is what it does
with what it is given (ownership-research §1):
- each table it is given is read there, so it must be alive (a fault otherwise);
- a cell it writes keeps a value of its set (as it was);
- the result is an element of its set.

The run takes 1 where the set holds it (most calls' success, so the run goes on as the program means it to), else the set's low
end, and a handle that is not null. The language's own operations met there are given their meaning: `utf8-valid` is the
bytes' validity, `nulfree` that there is no zero byte, `llvm.eq-bool` equality, a handle's `#null:` the null pointer, a
`#niche:` test false (the model's results are successes). A coercion between a text and its table is the identity by its form
(`getelementptr i8, %1, i64 0`), whatever ownership reads of it.

## Measured

The whole corpus with storage, before and after:

| | runs to their end | programs that leak | the test's time |
|---|---|---|---|
| before | 408 | 0 | 140 s |
| after | 599 | 0 | 583 s |
| after, one budget a run | 593 | 0 | 161 s |

The runs go further, and so cost more, and one cost was the interpreter's: its step budget was each call's, so a run that calls
a function each turn (a print, once the host's calls were modelled) had none, and one check's sample of 12 ran 429 s. **A run
with storage has one budget now, its calls' together** (2,000,000 regions, ten calls' worth): the whole corpus in 161 s, 45 runs
ending at the budget. The check samples 12 of the 163 programs. What still ends a run: the step budget (16),
tables of 200,000 and 1,000,000 (16, the interpreter's own bound), `#niche:…CreateWindowExA` (16, before the niche's model),
`nulfree` (8, before its model) and one trap.

## Witness

`TestARunWithStorageReachesItsHostsCalls`: a program that prints a number of any size each turn. Every run reaches its end with
every cell given back, and the answers agree with math/big. With the model off, every run ends at its first print. **The planted
fault** `PlantStringEscapes` releases no text made at run time; the runs, now reaching their ends, find the rendered texts lost.
Before this model the same fault left nothing to see, since the run never got past the print.

## Paid and bought

- **The check:** the corpus test's sample goes further and costs more, bounded by the run's one budget. The new test is 54 s,
  its planted half daily.
- **Compiler lines:** none. The harness, `ir/heaprun_test.go`, +60; the test +60.
- **Not built:** a host's own storage. A table a host hands back (a read file, a decoded string) is the host's region, not the
  heap's, and no program in the corpus that is run meets one; a host that keeps a table past its call (ADR 0069's lending)
  is the run's to model when a program does.
