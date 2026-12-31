# 0324 — A dead region serves the next of its class

Date: 2026-12-31
Status: Accepted (hamza, 2026-12-31). **Reverses one "Why not" of [ADR 0107](0107-a-region-is-answered-by-its-capacity-class.md)**, an allocator of our own in the layer. Built with
[deadlist](../../gauntlet/results/deadlist-2026-12-31.md).

## Context

[ADR 0107](0107-a-region-is-answered-by-its-capacity-class.md) item 3 is a law: *a dead region serves every request of its class*. The compiler uses it where it sees the death and the request together, and hands the region over. Where it
does not see both, the region goes to the process heap and comes back from it, and that is two calls.

ADR 0107 left a list of our own out because "the process heap already keeps one per size, and the classes alone reach the writes' cost". The first half is true and the second was measured on numerals of thousands of digits. On a text of
eleven bytes the two calls take 45 ns and the writes 10. Four million short texts took 530 ms where Go takes 284, and most of it was the heap's.

## Decision

1. **A region of 32 KB or less that dies is put on its class's list**, through its own first word, and the next request of the class takes it from there. The heap is asked where the list is empty. It is the same law, applied by the program as
   it runs, and its proof is ADR 0107's.
2. **Past 32 KB a region is the heap's**, as before ([ADR 0244](0244-one-allocator-the-heap-by-classes.md)): filling it costs far more than the two calls, and the heap can give it back to the system.
3. **A region is given back as it was asked.** The list files it under the size its release states, so that size's class is its block's own, which W15 holds: a table is asked for at its final width ([onceonly](../../gauntlet/results/onceonly-2026-12-31.md)). A shorter table took a longer one's block since December; now it takes only one of its class,
   and past 32 KB a longer one's still. The layer asks its OS, `os.serves(k, b)`.
4. **It is the target's own file**, `targets/win32/os.oro`, in the language: no pass, no runtime, nothing in the core.

## Why not

- **The heap alone**: the measure above.
- **Make the text once, not twice** (`"item " ++ decimal(i)` makes the number's text and then the whole): right, and owed besides. It halves the requests of one shape of program; this makes every request cheap.
- **Every size on a list**: what was once held stays its class's for good, and of large regions that is memory. Up to 32 KB a class holds what was alive in it at once and no more.
- **The size in a word before the table**: any release could then be stated short. It costs a word a table and moves what a host is given; one question in one place does it.
- **A list for each thread**: a program runs on one thread on Windows. The day a function is run on another ([kept-research](../kept-research.md)), the lists are `thread_local`, and a region that dies on another thread is that one's.

## Consequences

- A region that was on a list and is asked for zeroed is zeroed by us; the heap did it for one it had just been given back.
- A write past a region now meets another table of ours, where the heap might have noticed. The proof that there is none is the compiler's (ADR 0084), and the tests that plant one still stop.
- What a program gave back in small regions stays with it until it ends.
