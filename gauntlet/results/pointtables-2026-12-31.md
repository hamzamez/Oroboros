# Windows' functions of many structs take a table of them, 2026-12-31

[ADR 0323](../../docs/decisions/0323-a-table-of-a-c-types-elements-is-cs-array-of-them.md) made a table of records C's array of structs, where a struct's fields are all of one C type. Win32's drafted declarations still asked for bytes. They ask now for what
the header says.

```oro
wingdi.Polygon(dc, array { record { x : 10, y : 10 }, record { x : 50, y : 10 }, record { x : 10, y : 50 } })
```

It was a table of 24 bytes made by the program, and a count, `where cpt >= 0 && 8 * cpt <= len(apt)`.

## The rule

`_In_reads_(n) const T *p`, T a struct every field of which is the same integer or the same float of C's, is `p ∈ Array(T)`. Its length is a count of T's, which is what n is, so where n is read for nothing else `len(p)` stands in its place, as it does for a table of bytes, and `where len(p) <= 2^31-1` is
what is left of it. It is decided off the type's row in the evidence and nothing is listed (`Model.oneType`, `decl.structs`, gauntlet/stdlib/winhdr). The loader asks the same of the declaration again, by the layout, and clang gives each function the loader's signature and each record its layout, on both triples (`TestWin32sDraftsAreClangs`).

**36 functions, 54 with their forms** (a form is the function with an optional table left out):

| struct | functions |
|---|---|
| `POINT` | `CreatePolygonRgn` `Polygon` `Polyline` `PolylineTo` `PolyBezier` `PolyBezierTo` `PolyDraw` `PlgBlt`, `EvaluateProximityToPolygon`, `DwmRenderGesture` |
| `PALETTEENTRY`, `RGBQUAD`, `RGBTRIPLE` | `AnimatePalette` `SetPaletteEntries` `DrawDibChangePalette`; `SetDIBColorTable`; `CheckColorsInGamut` `CMCheckColorsInGamut` |
| Uniscribe's, of one integer each | `ScriptApplyDigitSubstitution` `ScriptApplyLogicalWidth` `ScriptBreak` `ScriptCPtoX` `ScriptGetLogicalWidths` `ScriptItemize` `ScriptJustify` `ScriptXtoCP` |
| TAPI's tones, digits, media, states | `lineGenerateTone` `lineMonitorTones` `lineSetMediaControl` |
| ranges and the rest | `GetFilePatchSignatureA` `…ByBuffer` `…ByHandle` `NormalizeFileForPatchSignature`, `CfUpdatePlaceholder`, `SetEnabledUnicodeRanges`, `RmRegisterResources` (a struct in a struct, of one type still), `SetGestureConfig`, `SetInteractionConfigurationInteractionContext` |

No drafted function reads an array of `RECT` or `SIZE`.

**Left as bytes**, by ADR 0323's "not built":

- **C writes them**, 19 functions: `DPtoLP` `LPtoDP` `MapWindowPoints` `GetPath` `GetPointerDeviceRects`, `GetPaletteEntries` `GetSystemPaletteEntries` `GetEnhMetaFilePaletteEntries` `GetDIBColorTable`, `GetCharABCWidthsFloatA` and `W`, `GetGestureConfig` `GetInteractionConfigurationInteractionContext`, `GetUnicodeRanges`, `HidP_GetUsagesEx`,
  `QueryChangesVirtualDisk`, `ScriptApplyDigitSubstitution` (what it writes), `ScriptBreak` (its answer), `ScriptRecordDigitSubstitution`.
- **structs of several C types**: `GradientFill`'s `TRIVERTEX`, `INPUT_RECORD`, `SOCKADDR_INET`, `DISPLAYCONFIG_PATH_INFO`.
- **counted in bytes**, `_In_reads_bytes_`: what begins there may be more than one kind of record.
- **arrays of integers wider than a byte** (`ExtTextOutW`'s `lpDx`) are bytes still. ADR 0323 allows `Array(INT)` for them, by the same place in the generator. It was not asked here, and it changes more declarations than this did.

## LineDDA

`LineDDA` was left out because its function answers nothing, which a lent function could not. It can since [raylibwalls](raylibwalls-2026-12-29.md), so the generator says `()`. The page says that it "passes the coordinates for each point along the line, except for the line's ending point, to the application-defined callback
function" and "any existing application-defined data", and answers whether it succeeded: `ordered`, `ended` and `ctx`. That is a sentence of the same kind as `CertEnumSystemStore`'s, and no stronger. Five more sets of functions that answer nothing are declared beside it, used by no function yet.

`wsprintfA` stays out. A declaration can take any number of arguments, but this one's format says what each of the others is, and neither SAL nor a `where` can say that. A wrong one reads the stack.

## Tests

| test | says | its fault |
|---|---|---|
| `TestWin32TakesATableOfPoints` (cmd/build) | nine computed points as a region, by both fill modes, five of them as a part, and the path `PolyDraw` draws, each asked at 1,600 places, are Go's own region of the same points; a palette's entries are its bytes. Both windows, of two numbers of arguments | a layout with y before x; one with blue before red |
| `TestWindowsWalksALine` (cmd/build) | `LineDDA`'s points are those it gives Go, in number and order | a point's two numbers exchanged |
| `TestAnArrayOfStructsIsATableOfThem` (gauntlet/stdlib) | what eight declarations say, two of which stay bytes | the header's annotation made `_Inout_updates_`, and `_In_reads_bytes_`; a color's last field of two bytes |

`examples/win/ink.oro` draws its triangle by a table of points and says what it said, on windows and windows32 (820 pixels, as the path of the same corners). The emitted text of eleven other programs of `examples/win` is what it was; `ink`'s is 1 KB shorter.

The book's §27.5 showed the old declaration to say that a program would write bytes. It shows the new one, and keeps its own `region` file for what that line does not say: a count one can get wrong, that the points are given back, and whose the region is. No program of the chapter changed.

## What failed first

- **My comparison of the emitted text** wrote both files to one name and said "same" of everything, of `ink` too, whose old text was a refusal. Run again with `ink` as the one that must differ.
- **A planted fault that was nowhere**: the type's row is named `PALETTEENTRY,PPALETTEENTRY,LPPALETTEENTRY`, so the change found nothing. The test counts what it changed, and said so.
- **Both new tests said `t.Parallel()`** though they plant a fault, which `TestATestBesideOthersSetsNothing` refused. They say `planted.Beside(t)`.

## Paid and bought

| | |
|---|---|
| bought | 36 functions that take what their prototype says, with no count to get wrong; `LineDDA` |
| **memory** | **22 of the 36 do not say that they keep nothing** (`lends.tsv`: *silent*, or no row), so the copy laid out at each call is never given back: `Polygon` of 100 computed points, 100,000 times, holds 105,612 KiB more, about 1,080 bytes a call; `Polyline`, which says it, 0. Points written out are a constant and cost nothing. **A table of bytes made once and given many times cost nothing before, and now costs a copy a call.** I read the pages of `GdiFlush`, `PolyBezier`, *Redrawing in the Update Region* and *Using Filled Shapes* again, and none settles it. Ten of them, `Polygon` among them, were settled by a test the same evening ([notkept](notkept-2026-12-31.md)) |
| run time | one pass over the points a call, a quarter of a microsecond for 1,000 ([ctables](ctables-2026-12-31.md)); not measured again |
| compile time | not measured |
| refusals changed | bytes given to these functions are refused, and the count is no argument: a source that used one must be rewritten. In the repository that was `ink.oro` |
| emitted text | `examples/win/ink.oro` on windows and windows32 |
| lines | the generator 45 more; compiler none; language none |
| rule made less general | none |
