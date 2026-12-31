# 0327 — A page that says nothing is settled by the default and a test

Date: 2026-12-31
Status: Accepted (hamza, 2026-12-31). Adds rule **T** to the evidence of `P' ↦ _` ([ADR 0191](0191-what-a-call-is-lent-is-a-formula.md)). Built with [notkept](../../gauntlet/results/notkept-2026-12-31.md).

## Context

A Win32 declaration says `P' ↦ _` where the call keeps nothing of the table it is given, and the compiler then gives the table back after the call. Nothing proves the sentence, so it has its evidence: the function's page, or a rule. A page that says nothing was evidence of nothing, and what such a function was
given was never given back. `Polygon` in a loop held 1 KB more at each turn.

hamza asked whether we can test it, and then how the people who write for Windows use these functions.

- **Microsoft's default.** Raymond Chen's [ground rules](https://devblogs.microsoft.com/oldnewthing/20060320-13/?p=31853) (2006) say that a function does not use its parameters once it has returned, unless the two sides agreed on it, and that each rule holds "in the absence of indications to the contrary". It is said of system programming, names no function
  of GDI's, and calls itself a rule and not a certainty.
- **Use.** Microsoft's sample of [CreatePolygonRgn](https://learn.microsoft.com/en-us/cpp/mfc/reference/crgn-class) gives it a local array, and Scintilla frees `Polygon`'s points when its function ends. We found nobody who keeps the points for Windows. We found no program of the palette's functions.
- **A doubt.** [GdiFlush](https://learn.microsoft.com/en-us/windows/win32/api/wingdi/nf-wingdi-gdiflush) says that GDI gathers calls and carries them out later, and does not say that the points are copied. The default does not remove it. A test does, for the Windows it runs on.

## Decision

**A function whose page says nothing keeps nothing, where a test of that function agrees.** Both halves are needed.

1. The test is `gauntlet/stdlib/win32/keeps.c`: the table is written over and made unreadable the moment the call answers, before anything flushes, and what was drawn or made must be what the same call makes of a table left alone. A function that keeps its table is planted among them and must be seen.
2. The row says `lends`, `T`. The check refuses a row `T` of a function the test does not ask.
3. **A page that says the table is kept wins** over the default and over any test.
4. Ten functions have it: `Polygon`, `PolylineTo`, `PolyBezier`, `PolyBezierTo`, `PolyDraw`, `CreatePolygonRgn`, `PlgBlt`, `SetDIBColorTable`, `SetPaletteEntries`, `AnimatePalette`. The others whose pages say nothing wait for their own test.

## Why not

- **The default alone, of every silent page**: 162 rows are silent, and some of those functions do keep what they are given, in a service's or a library's object. A false claim lets Windows read memory that is another table's, and no error says so.
- **The test alone**: a test finds a keeper and cannot show that there is none, on another Windows or another kind of device. A printer's device was not tested. The default is why we expect none.
- **Common use as a rule**: it is why we believe the default, and a program that gives a local array may be wrong and never notice.
- **Leaving them silent**: safe, and a program that draws in a loop grows until it ends.
- **Asking Microsoft in public**: worth it where a test and the default disagree. None did.
