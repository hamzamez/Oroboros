# The windows, the drawing and the shell's paths: what a person says of them, 2026-12-24

Stage 2 of [windows-2026-12-24](windows-2026-12-24.md), worker gui: winuser, wingdi, windef, shlwapi, shellapi, commctrl, imm, uxtheme, dwmapi, icm, hidsdi and what
belongs with them. The programs came first, and what they asked for is what is said. No program opens a window, a dialog or the clipboard.

## The programs

Each is `examples/win/NAME.oro`, run on windows and windows32 by `cmd/build/win_NAME_test.go`.

| program | what it does | judged by |
|---|---|---|
| `chart` | numbers as bars, drawn on a bitmap in a memory context, read back point by point and written as a BMP file | Go decodes the file and asks each point |
| `uncovered` | what of a rectangle some others leave uncovered, by regions | every point asked in Go |
| `fold` | lines folded to a width in a font | the widths read from the font's file in Go |
| `monitors` | the monitors, their place, size, colours, rate and scale | the same questions asked from Go |
| `paths` | paths made plain, cut in folder, name and extension, and the way from a folder | Go's `filepath`: Clean, Dir, Base, Ext, Rel |
| `shades` | a colour's hue, light and strength, and darker and lighter ones | the arithmetic Microsoft published, written in Go |

## What they found

**A wrong answer of the compiler's, on every target tried (go, windows, windows32), in main at `7795d0ac` too.** A loop over a buffer of zeros that only
a host call has written is run while compiling, on the zeros. Six bytes are read, and the sum of the buffer is 0:

```oro
var b := array { 0 : _ ∈ 0..9 }
(n, r) = File.Read(f, b)
ignore(r)
s = loop i = 0, s = 0 { i >= 10 -> s; else -> again(i + 1, s + b[i]) }   // 0; it is 405
```

`ORO_CLOSED_LOOPS=0` gives 405, so it is the closed loops of ADR 0250 (`ir/closed.go`). `isClosed` takes a `new` for closed whatever is given it; the decision asks
`hostWritesTo`, and this does not. Any program that hands a zero buffer to a call and
then looks for the first zero is touched: `paths` begins its buffers as copies of the path for this reason alone, and says so.

**GDI's A functions do not take UTF-8.** The manifest's code page is UTF-8 for the rest of Win32, and Microsoft's page of it says GDI does not honour it a process:
gdi32 reads the system's code page. So "a program's text is UTF-8, which is what A takes" (ADR 0091) is false of TextOutA, GetTextExtentPoint32A and a font's name.
`fold` measures ASCII and says "not measured" of the rest. The W forms are the answer, and UTF-16 is a wall.

**Buffers that must hold a string already.** Seven functions of shlwapi (`_Inout_updates_(MAX_PATH)`) and two that append were drafted as taking any 260 bytes. They read
past the buffer where no zero is in it. They are by hand now, `b[len(b)-1] == 0` in the `where`. StrNCatA's count is of the text added and not the buffer's length,
which its SAL says and its page denies: it is `psz1[len(psz1)-1-cchMax] == 0`, room for so many and a zero.

**Nothing could be drawn on what GetDC lends.** ReleaseDC was refused after any drafted function took the context. 32 functions say `hdc' ↦ _` by hand.

## Paid and bought

What is said, by kind: 79 rows of `gauntlet/stdlib/win32/prose_gui.tsv`, and the rest above the drafted line of each header.

| | |
|---|---|
| texts and tables given back (`back`) | 60 functions: shlwapi 43, wingdi 7, winuser 5, shellapi 4, icm 1 |
| a record's own size (`size`) | 13 records |
| direction where SAL is silent (`sal`) | 2: MagGetWindowSource, GetMonitorTechnologyType |
| a function called no more, and its word (`ended`, `ctx`) | EnumDisplayMonitors, ImmEnumInputContext |
| a context given back, by hand | 32: wingdi 26, winuser 6 |
| a `where` made true, by hand | 9 of shlwapi; CreateBitmap and CreateIcon, whose bits are now a table as long as the formula of the page |
| an `ensure` of the answer | CombineRgn, IntersectClipRect, SelectClipRgn, GetClipBox 0..3; GetDoubleClickTime; GetMenuItemCount; RegisterClipboardFormatA; PathGetDriveNumberA |
| new by hand | GetRegionData and its size, GetMonitorInfoA with the struct that has a name, EnumDisplaySettingsA, `windowsx.oro`: GDI's objects by kind, and regions as sets |

Headers' comments: wingdi, winuser, windef, windowsx, shlwapi, imm, shellscalingapi, uxtheme, dwmapi, hidsdi, icm.
The compiler is unchanged. Compile time, run time and code size of the corpus were not measured: owed to the merge's check.

The pages were read by me or by a reader that answered from the page alone; "nothing of the text is kept" is said where the page says what is done with the text and that
the call then answers, and is not said of menus, fonts' names and what registers something for later.

## Walls

- **UTF-16 text**: every text of gdi32 but ASCII, uxtheme's OpenThemeData, HidD's strings.
- **A callback whose C result is void**: "`windows/wingdi`.LINEDDAPROC's result is (), no C type (ADR 0126)". It stops LineDDA; TIMERPROC, WINEVENTPROC and
  SENDASYNCPROC are the same.
- **An address inside a text given**: PathFindExtensionA, PathFindFileNameA, StrStrIA, UrlGetLocationA, 18 of shlwapi.
- **An address held or answered by a callback**: EnumFontFamiliesExA's font, EnumObjects' pen, EnumDesktopsA's name.
- **COM**: Direct2D, Direct3D, DXGI, WIC, the shell's folders: next to nothing of them is called.

## Bugs, a wrong answer aside

1. A part of a table, given to a call that takes an optional pointer after it, is refused: `wingdi.GetTextExtentExPointA(dc, t[0:2], 2, 1000, 'none)` says "an integer
   literal is read as a table or called, and it is Int". With `t` whole it is accepted.
2. `if n <= len(t) && utf8_valid(t[0:n]) { str.text(t[0:n]) }` is refused, "`llvm/str`.text requires utf8_valid(b), which does not follow here"; as two `if`s, one in the
   other, it is accepted.
3. `if n > len(t) { "" } else { if utf8_valid(t[n:len(t)]) { str.text(t[n:len(t)]) } else { "?" } }` is refused: "tabulate size [-32768, 140737488355319]: below 0". The
   size of the copy is judged by its interval, without what the guard says of `n` and `len(t)`.
4. A program refused for `ascii(b, 0, 4)` over a host-written buffer of zeros is told besides "W11: table %43 is asked at 8 bytes an element and given back at 1", which is not the program's fault.
5. A declaration by hand whose set of integers is below the drafted line is refused when the whole target is loaded, "argument dpiType's set MONITOR_DPI_TYPE is no C type
   (ADR 0094)", and accepted when a program loads its module alone. The set written by hand too, it is accepted.

## Not done

- Functions of the generator's or the test's, not mine to change: `back` does not say a context is given back; `sal` can add a direction and not replace one, nor name a
  parameter with no name (FlatSB_GetScrollInfo); a buffer that may be NULL has no form that asks its size, some 60 functions; HGDIOBJ is a kind of its own where C has `void*`;
  GetDIBits, DrawTextA and GetTextExtentExPointA are in no survey and cannot be written by hand.
- GetDpiForMonitor's `dpiX == dpiY` cannot be said: the test resolves no function of shcore.dll, so none is written by hand.
- CreateMenu, CreatePopupMenu, GetMenu and GetSystemMenu answer a handle where NULL is failure. An Option would break TinyRetroPad, so they are left.
- PathAddExtensionA has no limit on its extension, and the inputs of the path functions none of 260 bytes: a String's length is not said in a `where`.
- Nothing by hand for ddeml, dpa_dsa, prsht, usp10, icm's transforms, commctrl's lists, winspool (its DLL is not named `.dll`).
