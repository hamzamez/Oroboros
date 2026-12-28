# The check compiled 62 programs otherwise than for who uses them

2026-12-28. **`cmd/check -timing`, an hour after a baseline was accepted, found 98 outcomes that were not the baseline's, the compiler the same.** It compiles without the two judges that a plain sweep has on, the names of states (`ORO_STATES`) and the runs against made-up hosts (`ORO_RUN`). With the second on, 62 of the runs came to other code, all of programs of 300 statements or more, whose functions are compiled apart ([closed](closed-2026-12-27.md)).

## What it was

A function compiled apart that does not stand under its header is opened: its statements are put at its calls. "Does not stand" was any refusal, and what a run finds came as one. So a run that stopped a function had it opened, and said nothing. **In the check those functions were not compiled as a user's are, and what the runs found of them nobody was told.**

Every one of those stops was the run's own mistake. That is known only now, since nothing had said there were any:

| what the run did | what it should |
|---|---|
| it made up what a function of the program answers, by its type, and what is proven of that answer was then false | **go into the function**, given what the call gives it, and make up nothing |
| it asked what a host ensures of the answer it had made up, where the call stands in a function whose promise was proven once for all its calls | take the host's word there as anywhere |
| it drew a number of the unsigned word below 0 | from 0 to 2⁶⁴ − 1 |
| it had any call change what a declaration's own symbol says of a thing, as `cipher.blocks(b)` | read it as the prover does, of what never changes. An exported function with such a claim was stopped too, in main |
| it had all texts the program writes be one text, of bytes made up | read them |
| **where what is known of a function's answer is false, it ended the run**, as where a host breaks its word | stop: that answer was computed, so what was known of it is wrong |

The last one is no false alarm but a blind spot: a relation between what a function answers and what it is given, `r = len(t)`, said without being asked, was found by no run. It is now.

## What was built

- `ir/hostrun.go`: a run enters a body at its call (`enter`), with its own values, states and reckoning of what has changed. What the body takes as known of what it is given is asked there.
- `ir.Judged`: what a run finds is a fault of the compiler's and none of the program's. It ends the compile, and no body is opened for it.
- `TestARunGoesIntoABody` (cmd/gen), with eight faults: each of the six above, the false relation, and the opening that says nothing.

**Every program is now compiled as its user's is**: of the corpus, 1,275 programs and targets compiled with the judges and without have one text, all 1,275.

## Paid and bought

| | |
|---|---|
| bought | the check asks of the code that is used; 62 runs' functions are judged and not opened |
| compiler | `ir/hostrun.go`, the run into a body; `eval/bodies.go`, that what a run finds is told |
| emitted text | none for a user; the baseline's, 62 runs, at the batch's accept |
| run time, code size, language | nothing |
| compile time | a user's none; the check's, not measured apart |
| made less general | nothing |
