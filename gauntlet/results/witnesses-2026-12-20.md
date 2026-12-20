# witnesses: the tests that plant a fault, at the step that may blind them, 2026-12-20

The plan's first item. `go run ./cmd/check -witnesses` runs, of the compiler step's tests, those that plant a fault, every fault planted, and nothing else; it records no verdict.

## Why

A planted fault shows that a test can still fail. What blinds one is seldom its own file: a new rule of an analysis gives the program a second way to the fact the fault takes away. A run from scratch plants the faults of the tests the branch changes and of those naming a fault a changed file declares (`cmd/check/faults.go`); the rest wait for
the night. On the evening of 2026-12-20 four runs from scratch failed so, 25 minutes each: five witnesses blinded by one rule of `ir/interval.go`, the widening's last stop at a loop's guards, none of them in a file the change touched.

## Measured

Replayed at bb74c544, the commit with the rule and before any of the five was mended:

| | |
|---|---|
| the tests that plant, by Go's parser | 709 |
| wall time, every fault planted | 9 min 40 s |
| the five blinded witnesses | all five found |
| and | the inventory's `pow`, a slip of that commit mended later |

The first finder read tests by a pattern and found 610: a test whose body holds a program with a `}` at a line's start was taken to end there, and the fifth witness was missed. The second reads them with Go's parser.

On the tree of today, it found nothing but its own test's sample, which the count of faults switched on without `planted.Due` read as code; mended.

## The rule

A step that changes an analysis, a representation or a printer (`ir/`, `eval/`, `emit/`) runs `check -witnesses` before its run from scratch. It costs ten minutes where a witness gone blind cost twenty-five a time, and it is no substitute for the run from scratch, which judges the rest.

## Paid and bought

- **Bought**: a witness blinded by another file's rule found in ten minutes, before a run from scratch.
- **Compiler**: none. The check: `cmd/check/witnesses.go`, 110 lines, and its test, with a planted fault.
- **Not built**: running it inside the run from scratch, every fault planted there: the night's cost at every merge.
