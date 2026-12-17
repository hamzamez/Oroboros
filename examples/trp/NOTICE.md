# TinyRetroPad, translated

The programs in this folder are a translation of **TinyRetroPad** at commit `42f4c6c`, a Windows text editor written in x86
assembly (`trpad.asm`), into Oroboros. TinyRetroPad is licensed under the Apache License, Version 2.0, whose text is
[`LICENSE.TXT`](LICENSE.TXT) here, as TinyRetroPad ships it (its line endings made LF, as every file of this repository's).
**This folder, with the changes made in translating it, is under that license, not under the repository's MIT license.**

The header of `trpad.asm`, as it stands there:

```
; (c) 2026 Plummer's Software, Ltd.
; Based on Dave's Tiny Editor 2.0.9
;  which was
; Based on Dave Plummer's Tiny App
; ---------------------------------------------------------
; Dave's Tiny Editor (DTE)
; Copyright (c) 2026 Matthew M. Power
; Licensed under the Apache License, Version 2.0.
; See LICENSE and NOTICE files in this repository.
```

TinyRetroPad's README credits **Dave's Tiny Editor** (Matt Power), on which it is built, and **`tiny.asm`** of
HelloAssembly (Dave Plummer), its foundation.

## What was changed

The editor was translated from assembly into Oroboros and divided into modules, one file each. Each file's header names the
routines and the lines of `trpad.asm` it translates and says where it differs from them:

| file | `trpad.asm`'s routines |
|---|---|
| `title.oro` | BuildTitle, ApplyTitle |
| `document.oro` | ParseStartupFile, NewFile, SaveFile, MaybeSaveChanges, InsertTimeDate, ToggleWrap |
| `dialogs.oro` | PickOpenFile, PickSaveFile |
| `font.oro` | ChooseFontDlg |
| `find.oro` | DoFindNext, DoReplaceOne, DoReplaceAll, OnFindReplaceMsg |
| `printing.oro` | PrintDoc |
| `status.oro` | UpdateStatus |
| `goto.oro`, `dialogbytes.oro` | GoToProc, GoToDlg, and the Go To dialog's template |
| `menus.oro` | CreateNotepadMenus, ShowContextMenu |
| `file.oro` | LoadStartupFile |
| `window.oro` | PageSetup, RelayoutClient, the window's procedure and its message loop |
| `trp.oro` | MainEntry |

Three files outside this folder follow its routines too, and are under the same license and this notice:
`examples/native/save-win.oro` (SaveFile and LoadStartupFile), `examples/native/status-win.oro` (UpdateStatus), and the
Go To dialog's template in `cmd/build/dialog_test.go`.

This translation is not made or endorsed by TinyRetroPad's authors.
