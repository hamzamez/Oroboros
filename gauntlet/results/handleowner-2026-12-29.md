# What a body takes under a tag, and a leak that was accepted

2026-12-29. [closedwin](closedwin-2026-12-27.md) left who owns a handle a body answers or is given, some 24 openings in its sweep. Most of that was built the same day ([bodyowner](bodyowner-2026-12-27.md)): what a body answers and gives, what it takes, what it holds. This is what was left of it, and a wrong answer found on the way.

## What was left

The 131 programs of `examples/` that use a module of Windows, each with every body apart (`ORO_CLOSED=1`): 49 bodies were opened, and **one program, `traced`, opened bodies for a handle**. It opened seven, for one cause:

    fn named(h) { case h { 'none -> "…"; 'some(f) -> { … ignore(handleapi.CloseHandle(f)); … } } }

An `Option` given to a body is two values, its tag and its slot, and the body closes the slot where the tag says there is one. What a body *gives* could be said under a tag. What it *takes* could not.

## The algebra

A body's signature has one more fact, of a parameter h and another, t:

    {t ∈ S ⇒ h ↦ _}   named(t, h)   {emp}

- **S is found.** The body's paths are walked once with nothing said of t. Those that give h up know some of t, T; those that keep it know some, N. Where T ∩ N = ∅, S is T: every path on which t is in T gives h up. Where they meet, no number tells the two apart, and the body is opened as before.
- **It is not believed.** The body is then asked its claim, by the rule that asks every other: where t is in S, every path gives h up once, and no path gives it up where t may be outside S.
- **A call reads it.** Where t is known there, by its value or as the tag h was itself given under, h is gone or it is not. Where what is known of t is partly in S, the two parts are walked each by itself. Where nothing is known of t the call is refused, and the body opened.
- **It is the least fixed point over the calls**: a body that hands h and t on to one that takes them so is found to take them so, callees first. What is said only grows, one fact a parameter, so it ends.

An `Option` is the case the corpus has. A number that says whether to close, `last(c, x)`, is the same fact.

## A wrong answer: a handle that nobody closes, accepted

In main too, since bodyowner. This small one shows it with `ORO_CLOSED=1`; a program of 300 statements or more is compiled so by itself:

```oro
use io
use time
use windows/fileapi
use windows/processthreadsapi
use windows/winnt
fn opened(p ∈ String, n ∈ 0..9) (winnt.HANDLE) {
    k = loop i = 0 invariant 0 <= i && i <= n { i >= n -> i; else -> again(i + 1) }
    case fileapi.CreateFileA(p, 2^31, 7, 'none, 3, 128, 'none) { 'some(h) -> h; 'none -> processthreadsapi.ExitProcess(k + 1) }
}
fn twice(q ∈ String, n ∈ 0..9) (winnt.HANDLE) where nulfree(q) {
    k = loop i = 0 invariant 0 <= i && i <= n { i >= n -> i; else -> again(i + 1) }
    io.print_int(k)
    opened(q, k)
}
export fn main() {
    n = if time.unix() < 0 { 3 } else { 5 }
    h = twice(if n == 3 { "a" } else { "nul" }, n)
    io.print_int(fileapi.GetFileType(h))          // and h is never closed
}
```

Written out it is refused. With its bodies apart it compiled. `opened` was found to give what it answers, which put a claim in its text; then it was opened, for `nulfree(p)`, and its text went into `twice`, claim and all. `twice` answers that handle, and the claim in its text was read as its own word that it says so. Nobody had told `main`.

Two things are mended, and each would do alone:
- **what was found of a body is of the body as a function**, and stays behind when its statements are put at a call;
- **what a body says is what its callers are told**, and nothing else in its text.

A third was beside it: a claim found after another body had been put in was made of the answer's old name, so a body that was right was opened for nothing.

## The two compiles say one thing

| | |
|---|---|
| the 131 programs, bodies apart, before and after | all accepted both times; the text of 130 byte for byte the same |
| `traced` and five changes of it: the file never closed, closed twice, read after, closed on one path only, read before | apart and written out: one verdict each, and the refusal is the same sentence |
| the 87 of them that call something Windows ends, every body apart and none | all accepted both ways |
| 20 programs on Go and 17 in the browser, as compiled by default and with every body apart, before and after | the same text, byte for byte; one is refused in the browser both times |
| random programs of one to three bodies given an object or an `Option` of one | 348 drawn: one verdict each. 150 are right, and 122 of those stand with every body apart; 198 are wrong |

The tests, in `cmd/gen/bodyhandles_test.go`, are of a library of made-up objects, so nothing is opened when they run:
- `TestABodyTakesUnderATag`: three programs stand with every body apart; ten that never end the object, end it twice or read it after are refused apart and written out. Faults: no tag found (the body is opened); a caller that takes the object to be gone whatever the tag (a leak accepted); the claim of the body unasked (a leak accepted); a tag guessed where paths differ, and the check of it left out (two ends accepted).
- `TestABodyTellsWhatItsTextSays`: the wrong answer above, and a body whose claim went with it into its caller.
- `TestBodiesApartEndWhatTheyAreGivenAlike`: the random programs, more with `ORO_KNOBS=2000`. Its faults are seen by seeds that are kept.

## What failed first

- **The search could not fail.** With two of the faults on it found nothing: a caller that hears nothing of its bodies *refuses*, the program is compiled written out, and the verdict is right. Only a fault that makes a caller believe too much is seen, and the programs drawn never gave a body a number for which it keeps the object. They do now.
- **A comparison of nothing**: the first twenty programs given to the browser are Go's, and both compilers refused all of them. The seventeen above are others.
- **The wrong answer's first witness proved nothing**: the body it was to have opened stood, for the numbers its one caller gives are apart. It is given two numbers of which one is larger, which no set of either says.
- The guard that a body says only what its callers are told was thought to be the whole of the mend, and is seen by no program while the other stands. The test plants both.

## Paid and bought

| | |
|---|---|
| bought | `traced` compiled with its seven bodies apart, 366 statements where 566 were written out; openings of the 131 programs, every body apart, 49 to 42 |
| a wrong answer | a handle that nobody closes, refused |
| emitted text | `traced` alone, on Windows: **4,814 lines of LLVM to 5,715, 142,606 bytes to 174,724**. It is more, and not for the handle: `follow` joins texts by ten calls of `lang.cat` where the factoring made it, and by none as a body, where each is written out: 1,286 lines and 2,849 |
| compile time | the 131 programs, 547 s and 599 s of single runs, under different loads, and `traced` 3.4 s before and 1.7, 1.7 and 5.6 s after: the machine was in use and nothing follows. Owed |
| run time | owed. `traced` was not run |
| proofs, refusals | no verdict changed over the 131 programs; the program above is refused |
| the compiler | some 230 lines: `ir/bodygives.go` 126, `ir/taken.go` 47, `emit/givenwhen.go` 26, the rest a few each |
| the language | nothing |
| a rule made less general | none |

## Not built

- **A truth that says whether**, `if last { close(x) }` with `last ∈ Bool` given while running: only a number is a tag.
- **Two numbers that say it together**, and a tag of which the caller knows nothing: the body is opened.
- An object of the program's state, or one held in a table, given under a tag: refused in the body's caller, and the body opened.
- **A text joined in a body is written out at each place**, where the old factoring shares it. It is why `traced` grew.
