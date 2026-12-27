# 0306 — What a call gives, it gives where it succeeded

Date: 2026-12-27
Status: Accepted. That forgetting `CloseHandle` is refused is hamza's (2026-12-27: "I agree"); the condition is what it needed of the declarations. Built ([handles](../../gauntlet/results/handles-2026-12-27.md)). Extends [0261](0261-a-call-is-one-triple-and-the-frame-is-its-consequence.md), [0292](0292-what-a-view-holds-is-said-and-a-pure-function-may-end-one.md) item 2 and [0305](0305-a-c-struct-owns-what-its-parts-own.md).

## Context

`CloseHandle` ends a handle, and when a file is closed can be seen from outside, so by 0292 item 2 the program writes the closing and forgetting it is refused. For that, each call that gives a handle has to say so. `CreateFile` answers the handle, or -1, which is `'none`, and an `'none` owes nothing. But `OpenProcessToken` answers whether it succeeded and leaves the handle in a cell:

    (h, r) = processthreadsapi.OpenProcessToken(p, 8)
    if r == 0 { return_early() } else { …; CloseHandle(h) }

With `ensure h ↦ _` the first arm is a leak, though nothing was given there; without it, no leak is ever seen, and what is closed is not known to be the program's.

## What it is

A call is a triple, and its post-condition is a formula over what it answers. C's convention is that the answer says whether there is anything:

    {emp}   (h, r) = OpenProcessToken(p, a)   {r ≠ 0 ⇒ h ↦ _}

which is separation logic's ordinary conditional post-condition (Reynolds 2002; for allocation that may fail, malloc's `{emp} x = malloc(n) {x = 0 ∧ emp ∨ x ↦ _}`), and the same law an `Option` has already: given under `'some`, nothing under `'none`. The condition is a set of integers S, r ∈ S, a finite union of intervals. A path knows of r what its tests said, an interval at a time; where that and S have nothing in common, what holds is `emp`.

## Decision

1. **A claim of what a call leaves in a cell may stand under a condition on its answer**, `ensure (r != 0 ⇒ h ↦ _)`, and several under one, `(r != 0 ⇒ p.hProcess ↦ _ && p.hThread ↦ _)`. The condition is the answer compared with a number, or several of those with `&&` and `||`. It is a form of a claim that was there, and only a host's declaration has it: no word, and nothing a program writes.
2. **On a path that knows the call failed, nothing is owed**; and giving it up there is refused, since nothing was given: Windows leaves the cell as it was, and closing that is closing something else.
3. **On every other path it is owed**, the one that did not ask included: `case h { 'some(x) -> CloseHandle(x); 'none -> () }` with no look at r is right, h being `'none` where the call failed.
4. **A struct a call writes in place gives its parts too**, `ensure (r != 0 ⇒ e'.hProcess ↦ _)`: e' is e as the call leaves it (0140).
5. **A condition over anything else is refused**: a parameter, an answer that is no integer, a condition that is never.

As it is built (`emit/givenwhen.go`, `ir/taken.go`): the step that gives what was read out of the cell (0305) is told the answer too, and the machine that walks the paths keeps what is known of it as intervals, from the choices it already reads.

## Why not

- **The cell is an Option, so say it without a condition.** `h ↦ _` on every path, and a program that saw r = 0 must still take h apart to find `'none`. Every C program written tests r, and each would be refused at its first line.
- **The answer and the cell made one Option**, `OpenProcessToken(…) (h ∈ Option(HANDLE))`. It is what a library should answer, and `next/files` does. A declaration says the function as it is (0022): r is a number with a meaning of its own, and `GetLastError` is asked only where it is 0.
- **Any formula for a condition.** The prover could be asked on each path whether φ holds. Nothing in 11,713 declarations has asked for more than a comparison, a set of integers is decided by its intervals, and the machine that walks the paths asks no prover today.
- **A lint, off by default**, as C's analyzers have for SAL's `_Success_`. A rule that may be off is not one a declaration can rest on.
- **`implicit`, so that the compiler writes `CloseHandle`** (0292). When a file is closed can be seen: another program opens it, or cannot. What can be seen is written.

## Consequences

- A program that forgets a handle is refused, on Windows. Of ours one did, on one path in 204 programs that reach a handle, and `CreateProcess`'s two were closed everywhere.
- A handle a declaration does not say it gives cannot be closed: `GetStdHandle`'s, `GetCurrentProcess`'s. `CreateIoCompletionPort` answers the port it was given where it was given one, and `DuplicateHandle` makes one that is the target process's, so neither says that it gives; `CreateIoCompletionPort_null` and `DuplicateHandle_own`, with no such case, do.
- HRESULT's functions say `r >= 0 ⇒`, those of Win32's error codes `r == 0 ⇒`.
