# 0267 — A function whose calls may overlap holds only what is shared

Date: 2026-12-22
Status: Accepted (hamza, 2026-12-22: "yes I agree to all"), on [kept-research](../kept-research.md) §8, whose items B and C were first two new words. Built on Go ([sharedcell](../../gauntlet/results/sharedcell-2026-12-23.md), item 6 [orderreport](../../gauntlet/results/orderreport-2026-12-23.md)). Answers the questions of [0081](0081-concurrency-is-typed-processes.md) its first program needs; widens
[0192](0192-a-visitors-calls-are-its-answer.md) item 2.

## Context

`http.HandleFunc` cannot be declared: nothing says that a host may apply a function on several threads at once. Written with no care, a counter of 100,000 steps by 100 goroutines ended at 36,735 to 77,421, and at 4,040 to 9,677 with its read and its write each under the lock and not the two together.

Write I for the state a function touches, {P} f {Q} for one call. Calls one after another are {I ∗ P} f {I ∗ Q}, I handed from each to the next. Of calls that may overlap nobody hands it on, and f's proof may keep only what can be duplicated (Iris's □); I stands behind a lock, whose name can be duplicated though I cannot.

## Decision

1. **Calls may overlap unless the arrow is `ordered`.** `ordered` promises one after another, of a function called during the call and of one `kept`; *during the call* is the lack of `kept`, and no longer `ordered`'s to say. `calls K` stands beside both: a function applied once may use up what it is given.
2. **`Shared` is a set**: the values the right to use which may be duplicated, and is the same in every process. Derived of the language's values (a number, a text, a frozen table; a product whose parts are); of a host's type it is `axiom T ⊆ Shared`, with the host's sentence as evidence. An operation that needs the object alone says `where self ↦ _`.
3. **A function whose calls may overlap captures only what is in `Shared`.** A cell or a map of `main`'s is not; behind a lock it is, and the compiler puts the lock around a definition the cell is lent to, `hit(n)`. A read or a write of it in the function itself is refused: between the two another call may come. No word is added for a process.
4. **What a step owes** (kept-research §5): the cell's set holds after it, its loops are proven to end, it waits for nothing, itself included, and no fact of the cell outlives it.
5. **`abandon` ends its process**: the lock is given back and nothing stored. A program of one process ends, as today.
6. **`oro check` says whether the order of the calls can change what a program prints**, and refuses nothing for it.

**Added 2026-12-24** ([roundtripper](../../gauntlet/results/roundtripper-2026-12-24.md)): *a permission is had from somewhere.* What a call needs alone (item 2) may be a host call's answer only where the call says the answer is new, `ensure r ↦ _`, as `{emp} F() {r ↦ v}` gives it; `http.DefaultClient()` says no such thing, and a handler that set its timeout was a race.
An entry point's own parameter is not asked, its caller being the host's.

## Why not

- **`kept concurrent`**, the first proposal: the wrong polarity. Forgotten, it is a race; `ordered` forgotten refuses a program (0191 item 2, 0261 item 1).
- **`shared`, a mark of a type**: a second way to say an inclusion, and unable to say of Go's Regexp "except for configuration methods".
- **`process counter { … }`**: it would say what lending says. Wanted when a process has a mailbox of its own, of which this is then the case that only answers.
- **`os.Exit` at an `abandon`**: one bad request would take the server down.

## Consequences

- Five declarations gain `ordered`: `flag`'s four and `addEventListener`.
- `axiom … ⊆ Shared` is believed, where every other axiom is checked by the host's compiler: its evidence is a sentence of the host's documents, held as `pure`'s is.
- A full mailbox, typed ports and a supervisor's intensity (0081's other three) wait for a program that needs one.
- What would prove it wrong: a step that has to wait, a cache filled on a miss. That program is written before mailboxes.
