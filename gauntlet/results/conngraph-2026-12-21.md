# The connection graph: a window's owners are a component, 2026-12-21

hamza's item, after reading again what the memory model already has: [window-research](../../docs/window-research.md) §3's graph, specified
on 2026-11-29 and not built (§10), and `feed` by it.

## What was so

A table a host call answers is a **window** into the host's memory (ADR 0191, D2), meaning what a copy would until a call that may write
it (Theorem W), and W18 refuses a read past that call. It was built, and covers the survey's C: `Scanner.Bytes`, `Reader.Peek`, read
before the next call and refused after. What was not built is §3's question, *which calls may write it*, where the owner is reached
through another value: an answer of a call that claims it nothing was taken for anyone's, so a window of it ended at every call.
`xml.CharData`'s bytes are the decoder's, reached through the token `Token(d)` answers, and `feed` copied each text.

## The algebra, as built (`ir/window.go`)

An undirected graph over the function's objects, by union-find: **the objects one call is given meet there**, since any may be
stored in another, except one the call gives back whole and keeps no part of (`ensure x' ↦ _`); **an answer is joined to what its call
was given**, being a part of it or new, unless the call claims it new (`ensure r ↦ _`), when no other name has it; a pure call's answer
likewise. A window's owners are the **component** of the objects its call was given. A call ends the window iff it touches the
component; and the component is anyone's, ending it at every call, where a member came from outside: a parameter, a value yielded,
one stored where another name finds it, an answer of a call given nothing of the function's (`os.Stdin()`), or an element of a table
no member answered or that went to a call that may keep it. An object put into a table counts as stored unless every use of the table
is at a call that keeps none of it, a variadic's list at `fmt.Fprintln(w, "x:", e)`.

## What failed first

- **The union-find's path halving read a root's missing key as `%0`** and joined unrelated components through it: `os.Stdout` was the
  decoder's. Found by printing the component.
- **Three old rules took a value for anyone's that the graph places**: an answer of a call not claimed new, a pure call's answer, and
  an element of a member's own table; each now asks the component, and each keeps its old reading where the graph cannot place it.
- **The declarations lacked true claims**: `xml.NewDecoder` makes a new decoder, and `fmt`'s and `log`'s printing calls keep none of
  their arguments, each go doc's sentence. I wrote one on `bytes.Buffer.Write` too, which it already has by `io.Writer`'s edge, and
  blinded the witness of that inheritance (`TestATableACallMayWrite`), found by `-witnesses`; taken out.
- **Under the planted fault "every answer new"** the graph still joined answers, refusing what the fault is to accept: joined only
  where the fault is off.

## What was measured

`feed` writes each text's bytes into its field's buffer from the window, one copy, as Go by hand does. On the feed of 49 MB, three
windows alternated, least of 5: Go by hand 792 to 795 ms, feed with its copy 789 to 825, by the window 793 to 824, level within the
noise. **The 1–3% recorded in [feed](feed-2026-12-21.md) does not survive measuring the three in one window**, so the copy was not a
measured cost; what is bought is the copy itself, and every declaration of a borrow a later call ends.

## Paid and bought

- **Bought**: a window reached through an answer may be read by any call that cannot reach its owner, which the survey's C and D2's
  objects need; feed by the window; four claims true of their hosts.
- **Compiler**: some 120 lines of `ir/window.go`; one planted fault (`PlantOwnerGraphUnbuilt`), one test.
- **Not built**: the graph's direction (a call given x and y may store either in the other, so it is undirected, which only ends a
  window early, as §3 says).
