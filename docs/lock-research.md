# A view that ends at a named call: `GlobalLock` to `GlobalUnlock`

2026-12-22. The plan's item 4 ([ADR 0261](decisions/0261-a-call-is-one-triple-and-the-frame-is-its-consequence.md) item 6: "a row of the signature and no new pass; if it needs notation, that is hamza's first"). **Decided by hamza, 2026-12-22: D of §4**, the formulas, and a clipboard program whose test runs in a window station of its own. **Built** ([lock](../gauntlet/results/lock-2026-12-22.md)), and the leak of §4 with it: what is given of a kind some call takes is owed to one, with no marker.

## 1. The two triples

    {emp}     p = GlobalLock(h)   {p ↦ v}      the host lends the block's bytes
    {p ↦ v}   GlobalUnlock(h)     {emp}        and takes them back

Three things are wrong of a program, and each has a name: p read after the unlock (CWE-416), no unlock on some path (the block stays locked), and two unlocks (CWE-415's kin).

## 2. What there is already

- **The end of a table lent by a host** is a consequence, since 2026-11-29. `Scanner.Bytes(s)` says nothing of its answer's memory, so it may be a part of s's, and a read of it after a call that may reach s is refused. Were `GlobalLock(h)` to answer a table, `GlobalUnlock(h)`, which is not pure and is given h, would end it with nothing declared.
- **It cannot answer a table on windows.** A table there is a pointer to its length with its elements after it ([llvm.md](spec/llvm.md)); the block has no length before it. P6 ([pointers-research](pointers-research.md) §7) says what then: the host's memory is a value of a kind of its own, copied where a program wants its bytes, as `CommandLine` is.
- **A value of a kind does not end.** A handle, a `Scanner`, a `CommandLine` is good after any call; a call changes what it holds. So a `Locked` used after its unlock is accepted by every rule there is.

So the row exists for a table and not for an address, and what is to be said is that **p is the permission itself**, and not a name of something the host holds.

## 3. What says it, in the algebra

A permission is used once: `p ↦ v` is taken by one call and not duplicated. That is linearity, which the language has a word for, `linear`, today at a buffer parameter: lent, exclusive and given back. Two things it does not say yet: a **result** that is linear, a permission the caller now has and has to give up
([pointers-research](pointers-research.md) §14.1 calls it the first of the constructs `malloc` and an arena need); and a parameter that is **taken**, linear and not given back.

With both, all three faults are one count, uses of p that take it: none is a leak, two a double unlock, and a read after the one is a read of what is not held. R0 to R4 count a buffer's versions the same way, path by path (W7).

## 4. For hamza

| | the declarations | what it costs |
|---|---|---|
| **D** (recommended) | `fn GlobalLock(h ∈ HGLOBAL) (p ∈ Locked) ensure p ↦ _` and `fn GlobalUnlock(h ∈ HGLOBAL, p ∈ Locked) where p ↦ _` | §1's triples as written, and [ADR 0191](decisions/0191-what-a-call-is-lent-is-a-formula.md) items 1 and 3 already: given by the one, taken by the other, and not given back, since no `p' ↦ _` is said. No new notation; `↦` in a `where`, which j.md has in an `ensure` alone, is to build |
| A | `fn GlobalLock(h ∈ HGLOBAL) (p ∈ Locked linear)` and `fn GlobalUnlock(h ∈ HGLOBAL, p ∈ Locked linear kept)` | no new word: `linear` on a result, and `kept` beside `linear` as it stands beside `inout` (ADR 0191). GlobalUnlock is given p, which C's is not: the declaration drops it. The same two serve `BeginPaint` and `EndPaint`, `GetDC` and `ReleaseDC`, a file and its `Close`, whose double close is a fault today |
| B | `… (p ∈ Locked) until GlobalUnlock(h)` | a formula across two calls, a word new, and rejected once ([ADR 0191](decisions/0191-what-a-call-is-lent-is-a-formula.md), its "Why not") |
| C | nothing: `windows/clipboard.Text(b)`, a function of the target's own that opens, locks, copies into b, unlocks and closes, as `windows/lent` does for what a message lends | nothing is said of the epoch, and the target's author is believed, as of any term in a target. A program that wants more than a copy has no way to it |

**A is D abbreviated** (hamza, 2026-12-22, who asked where the formulas were: the first writing of this table left them out). The modes are sugar for the logic, so D is the declaration, and `linear` on a result and `kept` beside `linear` are at most names D's formulas are given by the desugaring.

**What D does not say is the leak.** `ensure r ↦ _` is written today of what is new, `NewScanner`'s answer among them, and what is new may be dropped. That a lock has to be given up is `relevant`'s claim (ADR 0191 item 1), which marks a variant today and no host kind.

C and D do not exclude each other. C alone gives a clipboard program today; D gives the rule.

**The program's run.** A clipboard reader reads whoever's clipboard is there, and its test would print hamza's or write over it. A window station of the test's own has a clipboard of its own (`CreateWindowStation`), which the test would make and start the program in. That too is to be agreed before it runs on this machine. **Replaced the same day**: Windows refused that station's clipboard in two checks, so the test gives the program the clipboard's three functions from a DLL of its own ([lock](../gauntlet/results/lock-2026-12-22.md)).
