# The fifteenth stage: a double at a call, and dates and numbers as a country writes them

2026-12-27, branch `win-fifteen`. `oleauto.h` was the header with the most functions left out, and the largest cause had been gone for three days: a `float` or a `double` crosses a C call since [float](float-2026-12-24.md) (ADR 0291), and the generator still refused both. 122 functions more are declared, 8,029 for 7,907, and a text that Automation leaves, a BSTR, is ended by the compiler.

## The count

Functions left out of a header, the UTF-16 form of one that has another not counted:

| header | left out | |
|---|---|---|
| `oleauto` | 196 | 87 a floating-point number |
| `rpcndr` | 174 | an RPC stub's |
| `dhcpsapi` | 162 | a server's administration |
| `imagehlp` | 120 | a debugger's reading of an executable |
| `winldap` | 114 | a network |
| `tapi` | 106 | telephones |
| `d3dkmthk` | 99 | a driver's |

Of the seven only `oleauto` serves an ordinary console program: it reads and writes dates, numbers and amounts of money as the person of a country does, which nothing in the library does. It has 107 left out now. `winsix` still files the cause under "the language"; it was that then.

## The programs

| program | what it does |
|---|---|
| `examples/win/dated.oro LOCALE TEXT...` | reads each date as the country writes it, or `#` and a spreadsheet's number, and prints the day, the time, the day of the week and of the year, the country's own writing, and the days from the one before |
| `examples/win/amounts.oro LOCALE AMOUNT...` | reads each amount as the country writes it, and prints it, its share, the sum and the mean, in decimals of 28 digits |

Both read their arguments and nothing else of the machine.

## What was declared, and on what grounds

- **`float` and `double`**, by the generator: given, answered, left at an address, and in a record. `minwindef.FLOAT`, `wtypes.DATE` and `wtypesbase.DOUBLE` are LLVM's two. About 90 of the functions are `oleauto`'s, and the rest are `wingdi`'s transforms, `d2d1`, `mfapi`, `uiautomationcore` and others. Two new files, `d2d1_3` and `dcommon`.
- **A BSTR is `bstr.Text`**, a line by hand in `wtypes.oro`. There were two kinds for one thing, and what a function left could not be read or ended.
- **What gives one and what ends it**: 23 functions `gives`, `SysFreeString` `takes`, 7 functions `lent`, by eight parameters.

**A sentence of the header**: the directions and what `SysFreeString` ends (SAL: `_Frees_ptr_opt_`); that three texts are read for the call; the flags; that `VarBstrCmp`'s answer is a success.

**A rule of COM's**: what a call leaves is new and the caller's; what goes in stays the caller's.

**My reading**: that `VarR4FromCy`, `VarR8FromCy` and `VarR8FromI1` write their last parameter, on which the header has no SAL and their siblings have `_Out_`, and each row says so; and that a call that failed left NULL, which the generator's rule rests on (`endsItself`) and three failing calls on each target are run for.

`gives` of a BSTR has no condition, where every other `gives` of a function that answers a code has `r >= 0 ⇒`. The first finding below is why.

## What failed first

- `amounts` counted shares in doubles behind a clamp. They are decimals now, and the clamp is gone. Its comment said that no part of a sum is lost; `VarDecAdd` rounds to 28 digits, and it says that.
- Two planted cases of `TestWhatADraftDoesNotSay` were wrong: taking the claim away leaves the function out, and does not leave it without its sentence. The fault is planted in the target instead.
- The first form of the dates' test took a day's part from a count of seconds before 1970, which rounds the other way: the test was wrong by a day, and the program was right.

## Two right programs refused

**1. An end the compiler writes, and a gift with a condition** (ADR 0292 and 0306). `held/windows.oro`:
```oro
provides windows held {
    use windows/bstr
    set I = -2^31..2^31-1
    pub fn VarMonthName(n ∈ I, a ∈ I, f ∈ 0..2^32-1) (t ∈ Option(bstr.Text), r ∈ I) ensure (r >= 0 ⇒ t ↦ _) { host expr call VarMonthName(n, a, f, &t) stdcall lib "oleaut32" }
}
```
and
```oro
use held
use windows/bstr
use win/print
export fn main() {
    (t, r) = held.VarMonthName(3, 0, 0)
    if r < 0 { () } else { case t { 'some(b) -> ignore(print.print_str(bstr.read(b))); 'none -> () } }
}
```
is refused: "`windows/bstr`.free takes what held.VarMonthName gives where that call says it did not succeed, and gave nothing: give it up where it did (ADR 0306)". The program wrote no `free`. The compiler wrote it on the failed path and then refused it. With `ensure t ↦ _` it builds and prints `March`. The cause was not looked for in the compiler.

**2. The length of a segment is not even, on `windows`**:
```oro
use io
use os
fn even(b ∈ Array(0..255)) (Int) where len(b) % 2 == 0 { len(b) }
fn made(n ∈ Nat) (w ∈ Array(0..255)) ensure len(w) >= 2 && len(w) % 2 == 0 && w[len(w)-1] == 0 && w[len(w)-2] == 0 {
    if n > 1000 { array { 0, 0 } } else { var b := array { 0 : _ ∈ 0..2 * n + 1 }; b[2 * n] := 0; b[2 * n + 1] := 0; b }
}
export fn main() {
    w = made(len(os.Args()))
    io.print_int(even(w[2:len(w)]))
}
```
is refused: "even requires len(b) % 2 == 0, which does not follow here". `go` accepts it; `windows` accepts it without `&& w[len(w)-2] == 0`, and accepts `even(w)`. The cause was not found. What it costs: the text `stringapiset.wide` makes cannot be cut and given on, so `dated` cuts first.

No wrong answer was found.

## What the tests hold them to

`cmd/build/win32fifteen_test.go`, on both targets:
- 160 dates drawn between 1900 and 9998, in four countries, half of them as a spreadsheet's number: each line is what Go's `time` says; one text in two countries; four that are no date; the three statuses;
- 240 amounts drawn, each sum Go's of integers; 2^96-1 and one more; an amount in brackets;
- a double and a float given, answered in a register, at an address and in a record, against Go's;
- half a million texts hold no more than 4 MiB more, and the text's bytes counted are Go's. Planted, the sentence taken out of `oleauto`, on `windows`: more than 8 MiB more;
- a BSTR ended twice, read after its end, and given to `CloseHandle`: refused, each with its reason. Ended once by the program, or left to the compiler: accepted;
- three calls that fail leave no text.

Run too, and passed: the evidence, the drafts, the hand modules, the callbacks' sentences, the kinds' ends, the prototypes, clang's layouts, `TestWhatIsLentMayBeTakenAway`; `emit`'s layouts; `com_test.go`'s three; `TestEachHandleHasItsOwnEnd`; `cmd/check`'s two of planted faults and comments; `planted`.

**`TestPublishedCountsAreTheCounts` fails, for the counts moved**, of the flat API: callable with the structs the target declares 5,607, 45.1%, for 5,596, 45.0%; with every struct 6,029 for 6,024, both 48.4%; callable and it links 4,864, 39.1%, for 4,853, 39.0%. The survey still counts 31 functions refused for floating point; it was not changed.

## Paid and bought

| | |
|---|---|
| compile time, run time | not measured, owed |
| code size | `dated` 26,112 bytes on `windows` and 28,160 on `windows32`; `amounts` 20,480 and 22,016 |
| proofs | every one: `dated` 127 of 127 operations and 15 of 15 loops, `amounts` 101 and 7 |
| compiler, language | none |
| generator | 30 lines more, 11 fewer |
| declarations | functions drafted 7,907 → 8,029, records 1,321 → 1,332. By hand: one set, 36 lines of evidence, 3 rows of `lends.tsv` |
| programs, tests | 154 lines; 290 lines |
| refusals | new: a BSTR of `oleauto`'s ended twice or used after; a `BSTR` given where it is not a `bstr.Text` |
| emitted text | `windows`, of seven programs compared with the base's targets (`chart`, `schedule`, `displays`, `money`, `sums`, `logons`, `shares`): the same bytes. The rest not compared; two programs are new to the baseline |
| rule made less general | the generator's: a gift with a code has a condition, but for a kind the compiler ends |

## Not built

- `VARIANT`'s functions, 32, and `SAFEARRAY`'s, 26: an address in a union, and a record as long as its last field says.
- `VarParseNumFromStr` and `VarNumFromParseNum`: a count inside the record.
- `SysReAllocString`, `SysReAllocStringLen`: a handle written again through a pointer. `SysAddRefString` and `SysReleaseString` say nothing of who owns.
- Tables of `float`: `GetCharWidthFloat`, `MFConvertToFP16Array` and its other. Four bytes an entry, which the language has not.
- `D2D1ConvertColorSpace`, a struct by value.
- `long double`, still refused.
- Dates of the Hijri and Thai calendars: declared by their flags, and never run.
- Of the 122, 15 are run, by the programs and the tests. The others are held by clang and their prototypes.
