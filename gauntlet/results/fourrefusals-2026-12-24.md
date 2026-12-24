# Four refusals say what is wrong (2026-12-24)

The book session's findings 365 to 368, met while teaching L208.

| finding | it said | it says |
|---|---|---|
| 365 | shown's parameter `d'some` is declared in 0..9, and a call passes 12 | what `'some` carries in shown's parameter d is declared in 0..9, and a call passes 12 |
| 366 | large's answer: an integer literal is Int, but Option(0..9) is required here | large's header says it answers Option(0..9), and its body answers Int: an answer says which it is, `'some(…)` or `'none` |
| 367 | which has no such member (`browser/ResponseInit` has those it has) | which has no such member: it has headers, status, statusText |
| 368 | run's parameter steps is in Array(Step), and is given a value outside it | … outside it: in entry 2, `'times` carries 70, outside 0..9 |

**What failed first.** 367's list was first made of the declarations the target has. A compile loads the part of its target that the program mentions, so the list was of what the program had named: `header` was answered "it has headers", and `slog.HandlerOptions` was said to have one member of its three. The
list is now kept with the part, of every declaration of a product's module, the ones left out too (`Target.MembersOf`, fault `PlantMembersOfThePart`). A declaration of a module inside another is of the inner one, which the reader of a file's parts did not say.

366 names the caller's line still, where the constant is given.

## Paid and bought

| | |
|---|---|
| refusals | 4 changed, each a payload named one way (`core.ShowParam`, `ShowPart`), in six blocks of chapters 11, 12 and 14 |
| emitted text | none |
| compile time | not measured; a list of names for each product a program's part reaches |
| tests | `TestAPayloadsRefusalIsInTheProgramsWords`; three tests read the new words |
