# mime/multipart: a word of parts coded by a delimiter, and where its reading is no inverse, 2026-12-12

**What it was.** The third of Go's words of parts, after archive/zip (a map, its directory after it) and archive/tar (a word, each
entry's length before it), by golib's method.

**The algebra** (multipart.oro's header). With a boundary B and δ = CRLF `--` B, a message is each part's header and content, δ
between them and δ `--` at the end. **A code by a delimiter is uniquely read only where no content holds one**:
- where no content holds δ before a space, a tab, a line's end, `--` or the end, read ∘ write is the identity on the word;
- a content that does is cut there, and what follows it is read as the message's. A content starts after a line's end, so `--` B at
  its start ends a δ too;
- δ followed by another character is a longer boundary's, so content.

Go's random boundary of 120 bits makes the side condition hold but by chance; a boundary the program sets is the program's claim.

## Measured: Go the oracle

`gauntlet/stdlib/acceptance/multipart.oro`, and `multipartReference` in golib_test.go.

| law | printed |
|---|---|
| **bytes**: a boundary with a space, quoted in the type | ok multipart/form-data; boundary="next part" |
| two fields and a file (12 bytes) written; a boundary set while a part is open refused; the message equal, byte for byte, to the text written from the format's definition, of 285 bytes | ok err · 12 ok · ok ok · true 285 |
| **inverse**: each part's name, file name and content, in order, then the end | true true true EOF |
| **code**: `x--B⏎y`, `x⏎--By`, `x⏎--C⏎y`, which almost hold δ, each read back with the part after it | true true EOF, three times |
| `x⏎--B⏎y`: cut, and the rest read as a part | false false part |
| `x⏎--B--⏎y`: cut, and the message ended there | false false err |
| `--B⏎y`: cut at its start | false false part |
| `x⏎--B`, its end the next δ's start | false false err |
| **boundary**: every punctuation mark allowed; a space inside; one at the end, none at all, a `;` refused; 70 characters, 71 refused | ok ok err err err ok err |

## What failed first

- My header said a boundary is refused after a part. It is refused from the first part until Close: Go's Close forgets the last part,
  so a later SetBoundary succeeds. The program printed it, and the header and the test say it now.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | the acceptance program alone; no corpus program changed |
| compiler, language lines | none |
| declarations | mime/multipart: Writer, Reader, Part, NewWriter, NewReader, FileContentDisposition, Boundary, SetBoundary, FormDataContentType, CreateFormField, CreateFormFile, WriteField, Close, NextPart, Read, FormName, FileName, the part's Close; no exemption |
| coverage | 1,941 of 2,762 → 1,959 of 2,789 (mime/multipart joins, 18 of 27) |

## Not built

- CreatePart, a part's Header and NextRawPart: net/textproto's MIMEHeader is a map keyed by strings whose values are tables.
- ReadForm, Form, FileHeader, File.
