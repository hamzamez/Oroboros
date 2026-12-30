# 0275 — A compile loads the declarations its program reaches

Date: 2026-12-24
Status: Accepted, built ([declpart](../../gauntlet/results/declpart-2026-12-24.md)). Refines [0263](0263-a-compile-loads-what-its-program-mentions.md), whose unit was the file; its items 4 and 5 stand. Nothing a program can see changes.

## Context

Win32 is 57,000 declarations in 389 files. `winuser` is one file, and `hello` for a window named it, so by files the smallest windows program took 800 ms where it had taken 300. Go's `strings` is 1,300 lines, and `strings.Index` needs some forty.

## Decision

1. **The graph of 0263, on declarations.** A target is T = ⊔ d over its declarations, not its files. In a module that the program's text reaches, each declaration is a node named by one word, and there is an edge d → e where d's text has e's name as a word. D is what is reached from the words of the program, of the library's fragments, of the files always read and of what the compiler asks for by name.
   Whatever a declaration says of the target it says by names, so D is closed, and **finishing T|D is finishing T, at D's names**, as before.
2. **A word stands for every declaration of that name in the modules opened.** So D is more than is needed and never less, and nothing is resolved to find it.
3. **What is said without a word is an edge too**: an axiom of a reached set, the module a module is inside of, a module's `use` by its alias, a second declaration of one C symbol (ADR 0141), the operation a companion spells.
4. **An instance of the target's own theories is stored once for every part.** What every program loads, B, is closed and the same for each program, so an answer whose text names nothing of D \ B is a function of B: it is keyed on B, and on the part otherwise. Under 0263 it was keyed on the part, which is why a part was taken only where it left out a quarter of a megabyte; that rule is gone.
5. **Which file has which modules is written down once a machine**, by path, size and time, so 389 files are listed and not opened.
6. **D is closed upward too, so a refusal on it is the whole's.** With a set it has every axiom that puts that set in another, wherever the axiom stands, and that other set; so A ⊆ C is derived on D as on T, a name unbound on D is bound nowhere, and what D refuses T refuses. A target whose part does not load is refused too: what is wrong in D is wrong in T (hamza, 2026-12-30; until then that one was loaded again whole, which could only hide a D that was not closed) ([partrefusal](../../gauntlet/results/partrefusal-2026-12-24.md)).

## Why not

- **Files split until each is small.** A header is a module because the host's path names it (ADR 0025); splitting `winuser` by what programs happen to use makes the path ours. And the split that is right for one program is wrong for the next.
- **Resolve the names, for the exact set.** It is a second reader of modules, `use` and aliases, which must agree with the first; a superset is found by words, needs no such agreement, and costs some declarations read for nothing.
- **A target compiled once, kept in a binary form.** It makes the load quick and the finishing whole: each compile would still hold 57,000 declarations it does not need, and a finished target is changed by each program (fresh names).
- **A server that keeps the target loaded.** It hides the cost from the second compile, and the first is the one a person meets.
