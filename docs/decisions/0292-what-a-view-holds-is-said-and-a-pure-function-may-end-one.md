# 0292 — What a view holds is said, and a pure function may end one

Date: 2026-12-24
Status: Accepted (hamza, 2026-12-24: "I agree, the pure part we will see what happens it may bite us, or we may need a word for it"). **Item 2 was on trial and is amended by "Settled, 2026-12-25" below**: the word is `implicit`, not `pure` (hamza, 2026-12-25: "yes, go with implicit"). **Item 1 is amended by "Item 1, settled" below**: the right of `↦` says what is held and nothing else, and k carries its device (hamza, 2026-12-25). Built 2026-12-26 ([views](../../gauntlet/results/views-2026-12-26.md)). Extends [0191](0191-what-a-call-is-lent-is-a-formula.md) and [0261](0261-a-call-is-one-triple-and-the-frame-is-its-consequence.md) item 6; amends 0261, by which taking is an effect and a `pure` function takes nothing.

## Context

Three questions had three answers on the way. A sound given to `waveOutWrite` is the host's until `waveOutUnprepareHeader`; a COM object is given back by `Release` when nobody uses it again; a table sent to two processes ends with its last reader. The first two proposals for COM were a line of the target file from which the compiler made `Release`, then two words on a host's type, `ended by F` and `shared by G`.
hamza asked of each whether it was general or a patch, and of the sound, whether what relates its three declarations is their set.

It is one question: *I hold these views; on this path I am to hold none; what may be called to get there?*

## Decision

1. **`p ↦ e` says what p holds**, where `_` alone stood. `ensure k ↦ (w, sound)`: k is new, and in it are the device and the sound, whose share is out until k ends. `where k ↦ (w, _)`: a k made with this w. The set says which kind of thing several declarations share, and the value which one of them, so an address of one lock given with another's handle is refused.
2. **A function that takes a view may be `pure`.** Its triple is {p ↦ _} F {emp}, and pure says what it says of any function: a function of what it is given, and nothing that anyone can watch. So the compiler may call it, as it may call any pure function, wherever a path is to be rid of p: at p's last use.
   - A kind with one such function is **affine**: `fn Release(p ∈ IUnknown) () pure where p ↦ _`, `SysFreeString`, and a table's own release on windows.
   - A kind whose endings are all impure is **linear**, as today: `GlobalUnlock`, `CloseHandle`. The program writes it, and forgetting is refused.
   - **A second owner** is `fn AddRef(p ∈ IUnknown) (q ∈ IUnknown) pure ensure q == p && q ↦ _`. That q *is* p is what tells it from a clone, a new object of equal content, which the compiler may not put in its place. A kind without one has one owner at a time.
3. **Checked where the target loads**: a kind has at most one pure function that ends it and one that shares it. **Of a program**: each owner is ended once on every path and not used after, by W11 and W19 as they are. **Believed**: that nobody can tell, as every `pure` of a host's is.
4. **A call that takes a view or answers a new one is not dropped, merged or made twice**, `pure` though it is: two calls of AddRef are two owners. It is no exception to purity: a view is an argument, no two calls are given the same one, and it is used once.

In linear logic a kind is dropped or copied where a map A → I or A → A ⊗ A is given, and a kind with both, obeying the laws of a commutative comonoid, behaves as an ordinary value (Girard 1987; Benton's linear and non-linear logic, 1994). The laws here: a second owner ended at once is nothing done; it does not matter which of two ends first. A host's count obeys them.

## What should reopen item 2

- A declaration whose author has to choose between two true things: the function does nothing that a program can see, and yet its call may not be moved for another reason (a thread it must run on, a limit it frees). Then *may be called by the compiler* and *pure* are two claims, and the first wants its word.
- A pass that treats pure calls alike and has to ask, in more than one place, whether this one takes a view.
- A reader who takes `pure` beside `where p ↦ _` for a mistake.

## Settled, 2026-12-25: `implicit`

The book session read this before anything was built, and met the first and the third of the three above.

- **A stream over a file** (`SHCreateStreamOnFileEx`). Its last `Release` shuts the file, and until then nobody else may delete it. The compiler should write that call, and a program can tell where it ran. So what an author has to say is not *nobody can tell*. It is the same function for 5,623 interfaces, and nothing says which of them hold a file.
- **A reader of the book** knows a `pure` function that answers `()` as one that does nothing. Of the five things `pure` allows a call (dropped, copied, moved, a symbol of the logic, on any processor), a function that takes a view keeps one, and gains one that no pure function has: the compiler may write it.

**Taken now, whatever the word**, each a narrowing:
1. *Where* is part of the meaning: such a kind is ended **at its last use on every path, and no later**. No pass may move it. Then what the author promises is no longer that nobody can tell.
2. The program may call it too. Its call is then the last use, and is how a thing is held longer.
3. Only the module that declares the set says how its values end. A library that could add an end to another's kind would change every program that uses it.

**The word.** With 1, the two claims are separate: `pure`, *nothing can be watched*, and the one wanted here, *the compiler may write this call*. **The second has its own word, `implicit`, and `pure` stays as it was** (hamza):

```oro
fn Release(p ∈ IUnknown) () implicit where p ↦ _
fn AddRef(p ∈ IUnknown) (q ∈ IUnknown) implicit ensure q == p && q ↦ _
```

Items 2 to 4 of the decision are read with `implicit` where they say `pure`. A function is one or the other, never both; `implicit` is said of a host's declaration, and only where it takes a view or answers a second owner of what it was given.

It is true of the stream, it asks nobody to judge what can be watched, no pass has to ask a pure function whether it takes something, and a function passed where `pure` is owed (`fn(u ∈ T) (()) pure`) cannot be one of these. The book session proposed `quiet`, *nobody can tell when*; with 1 there is no *when* left to be quiet about. The cost is a word, in the declarations of a host alone.

**Item 1, two meanings on one side.** In `k ↦ (w, sound)` the sound is *held*, a share out until k ends, and w only says *which one* k is, which never changes and holds nothing. The reader of `p ↦ (h, _)` for `GlobalLock` is told that h lies in the memory where the program reads its own text. The language can say *which one* by a set made from a value, as `x ∈ elems(a)` is: `k ∈ Queued(w)` and `ensure k ↦ sound`; `p ∈ Locked(h)` and `ensure p ↦ _`.
Not decided. It is asked again by a program written first: a window that plays a sound, k resting in a cell between the message that starts it and the one that says it has ended, where nothing is known of k today but its set.
*Written, 2026-12-25* ([ownership-research.md](../ownership-research.md), "The window that plays a sound"): `where k ↦ (w, _)` cannot be proven of a k that comes out of a cell, so item 1's w is of no use where it was wanted. **Item 1, settled** (hamza, 2026-12-25: "agreed"): k carries its device, a record of the two, and the right of `↦` says what is held and nothing else:

```oro
fn prepare(w, sound) (k) ensure k ↦ sound
fn unprepare(k) where k ↦ _
```

- *Bought*: the window's program works, for any number of devices; no second argument can be wrong; no fact about k has to outlive a cell.
- *Paid*: one word of memory for each k, as in C. A program that calls the host's own functions, given both, is not told of a mismatched pair, nor is one that unlocks another handle's address: the first of the Consequences below falls.

## Why not

- **`ended by F` and `shared by G` on the type**: two words for what F's own header says, and the type and the header could disagree.
- **A trait, Rust's `Drop` and `Clone`**: the same two maps, each found by its name. Here they are found by their triples.
- **The compiler ends everything**: a file's closing can fail and the error is lost, which is Rust's lesson with files; and a lock released later than it was written is another program.
- **`until g` in a header**: it names one function in the header of another, and says nothing on the path where that function fails (0191's "Why not").

## Consequences

- A program writes nothing new. `↦` has a term on its right, and the loader takes a header it refused.
- `GlobalLock` may say `ensure p ↦ (h, _)`, and a program that unlocks another's address is then refused where it was accepted.
- The storage of the language's own tables is the first client, so the rule is tried before a host's kind rests on it.
