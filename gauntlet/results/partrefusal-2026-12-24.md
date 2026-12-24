# A refusal on a part of the target is the whole's

2026-12-24, on `win2`. A compile loads the declarations its program reaches (ADR 0275). Where the program was refused it was compiled again on the whole target, so that what is said is what the whole says ([ADR 0263](../../docs/decisions/0263-a-compile-loads-what-its-program-mentions.md) item 3). On windows, whose
target has 5,821 drafted functions, that second time was most of the wait: a wrong program took 1.6 s to be refused, a right one a quarter of that. Now the first answer stands.

## Why it may

A part P of a target T is what is reached from the program's names. Two things may make the same text mean less on P.
- **A name P has not.** A name the text reaches is in P by its making, so one that is not bound on P is bound nowhere on T, and its refusal is T's.
- **An inclusion P cannot derive.** A ⊆ C follows on T by a chain of axioms A ⊆ B₁ ⊆ … ⊆ C, some of which may stand in the file of a module the program never names, about a set it never names. So P is closed upward as well: with a set it takes each axiom that puts that set in another, wherever it stands, and the set it is put
  in, and so on. By induction on the chain each of its links is in P, so what T derives between two sets of P, P derives.

What the compiler asks of a declaration reads its own text, the sets that text names, and these inclusions; so on P it is what it is on T.

**The one compile asked again** is one whose target does not load: what is wrong with a target may stand in what was left out.

## What the suites said

`ORO_PART=1` asks each refusal again of the whole and says where the two differ: **none, of the 512 programs of the corpus and its tests' sources, nor in `cmd/gen`'s tests** (25 minutes beside other work). Four of those tests failed, none by a difference of the two: among them
a wrong answer, [wintwo](wintwo-2026-12-24.md) §3, a refusal that called the language's own table the host's, and a test whose program never named the declaration it was about.

`TestAPartHasWhatIsBetween` asks a chain whose middle stands in a module nobody names; `PlantAboveElsewhereUnread` leaves the axioms of other modules unread, and the program is refused that the whole accepts. `TestAProgramIsRefusedByTheWholeTarget` and its fault went with the rule they held.

## Paid and bought

- **Paid**: 67 lines in, 23 out; the index of a target's files (kept on disk, made once a target) has a third field, the axioms. **Emitted text, proofs**: none changed.
- **Bought**: a wrong program refused in 0.17 s where it took 1.6, on windows.
- **Not measured**: Go and the browser, whose whole is smaller; the index's making.
