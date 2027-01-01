# How much is left to save by carrying facts (2027-01-01)

Middle-research's step 7 was to have each fact worked out once and carried through the passes, and was to end when a function is decided once and "Windows' one in ten is under 5%". Before building it I counted what it could save.

80 programs, each compiled once for Go and once for Windows by main's compiler (`5e86d383f`), nothing stored, each analysis timed; other work ran beside it, so these are shares and not times.

| | Go | Windows |
|---|---:|---:|
| analyses made | 1,813 | 7,523 |
| of the whole compiles' time | 1.8% | 6.6% |
| of it, the decision, all its times | 1.5% | 4.3% |
| the sets a call is given | 0.2% | 0.7% |
| storage used again, and its check | 0 | 0.8% |
| realizations | 0.05% | 0.3% |

It was one in ten on Windows when the step was written. What took it down was built since: a function nothing has changed keeps its facts, an inner loop's analysis goes on from where it was, a table of facts is kept by its number.

**So it is not built.** Each of some twenty passes would owe the facts of what it writes, each a new place to be wrong, for less than 7% of a first compile where nothing at all were left. A later compile of the same program does none of this. The decision made again after a pass is also what finds a pass that broke something.

What a first compile does spend its time on is proving and giving memory back ([solvergarbage](solvergarbage-2027-01-01.md)).

## Paid and bought

- **Bought**: a step of the plan ended, for an hour and not for a week.
- **Paid**: nothing in the compiler. The counting lines were put in a copy and taken out.
- **Not counted**: programs beyond the 80; the facts carried from a definition to its callers, which is step 8's.
