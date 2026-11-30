# 0195 — An argument's error is reported at its call

Date: 2026-11-29
Status: Accepted (hamza, 2026-11-29: "agree to C", on T3). Amends
[0154](0154-a-calls-sort-claim-is-decided-at-the-call.md). **Built** 2026-11-30
([argerror](../../gauntlet/results/argerror-2026-11-30.md)).

## Context

A library's Go cell spelled `host stmt "fmt.Println(${s})"` copies, as text, a call `targets/go` declares and checks.
Written as the call, `{ fmt.Println(s); s }`, it is inlined before the type checker runs, and a message loses *in argument
1 of io.print_line*. That loss is every definition's: windows' `print_line` and Go's `print_int` print the short form now.

## Decision

1. **A call f(a) owes a ∈ S at the call, so an error inside a is that call's**: the mark (#claim-at "S" a "f" "i") ADR 0154
   puts there names f and i, and the checker reports *in argument i of f: …* when a itself does not type, as it does when
   a's type is not S.
2. The mark is found by its position, the let that binds the argument, and not by comparing terms.
3. **`io.print_line` and `io.print` on Go are then `fmt`'s declared calls.** A misspelled host name is refused as ours and
   not by Go in a generated file.

## Why not

- **The text kept**: an unchecked copy.
- **The definition without item 1**: three refusals the book shows lose their place.
- **A test comparing the text to the declaration**: the copy stays, and a program's own definitions keep the short message.

## Consequences

Prototyped (2026-11-29): 26 Go texts change, 25 by value numbers and `caesar` by a pure call computed where it is
written; five chapters, one of whose messages (a record's) needed item 2, which the prototype lacked.
