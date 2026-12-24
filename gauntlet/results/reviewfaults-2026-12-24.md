# The two reviews' wrong answers, and what the full check found

2026-12-24. The book's session reviewed the browser's target and Go's. Each fault a program showed is mended here but those of single declarations, which are their own steps.

| the fault | what was so | what is so now |
|---|---|---|
| two "nothing"s above the word (both reviews' 1.1) | an absent entry and a made `'none` were compared by their payloads too: false on windows and the browser, a nil pointer on Go | an injection's payload is compared where both tags have one (`eval/call.go`, `sameInjection`) |
| a product that is −0 (browser 1.2) | `-3 * 0` held as −0 in JavaScript, and a host was shown it | JavaScript's product of integers is `a * b + 0` |
| **a double that is −0** (Go 1.2) | `z == 0` and `math.Signbit(z)`; `math.Atan2(z, -1)` was −π | a host is given `x + 0` where x may be −0 (`ir/onezero.go`, numbers.md §6.3) |
| a number in a host's template (browser 1.3) | `${self}.toFixed(2)` of -5 is `-5.toFixed(2)`, another reading or no program | a signed number and a number before a dot are written in parentheses (`emit.Fill`) |
| `browser.as` of a dictionary (browser 1.5) | `x instanceof ScrollToOptions`, a ReferenceError | `as` asks a `browser.Interface`, the 291 roots the page has by name; anything else is refused |
| `js.pow2(1024)`, `js.not`, the split's three operations | declared inside sets they leave | their domains are what they are |
| `js.isNaN`, `isFinite`, `parseInt` | `Number`'s, under the globals' names | the globals; `Number`'s are in `js/Number` |
| `len(m)` of an integer-keyed map in a loop (browser 3.1) | `Object.keys(m).length`, a listing at each insert: 30,000 inserts in 13 s | a count beside the map: 0.16 s, Node's start in it |

**What the full check found, of this batch's own:**
- **Whether a value can be got out of an object was asked of the declarations a program names.** `sync.Map.Load` unread, a `bytes.Buffer` went into a `sync.Map`, which is refused since two functions at once would then have it. A part of a target now has who gets a value
  out of each kind, found for the whole of it as who takes a kind is (`emit/partindex.go`).
- **A table in a cell was refused at `json.Unmarshal`**: a `where` is asked of what a cell holds, and so was the host's empty interface, which is given the reference.
- Twelve tests asserted what a newer rule had changed, five of them planted faults which a second rule now catches; each is planted with that rule off.

## Paid and bought

- **Emitted text**: `x + 0` in 7 of the corpus's programs with doubles (of 67, on Go, the browser and windows), none on windows; in the gauntlet, JavaScript's smooth alone, whose time is 1.00 to 1.05 times what it was in three runs, inside the noise. Integer products in JavaScript that may be 0 by a negative
  factor have `+ 0`; its cost is not measured.
- **An object or a Map for an integer's map**: per operation, keys near each other, an object 10 to 20 ns, with its count 12 to 13, a Map 30; keys spread over 2³², 220, 235 and 50 to 120. The object stays, a program's maps being tallies; a map of spread keys is up to four times slower than a Map. **Not decided**, and
  measured here alone.
- **Compile time**: not measured apart; the full check's sweep reads 0.91 of the baseline with it.
- **Lines**: `ir/onezero.go` 260, the count beside a map 150, `emit.Fill` 60, the index 50.
- **Refusals changed**: `browser.as` of what has no name; a buffer in a shared map, again.

**Not done.** A table's elements reach a host as they are held, −0 among them (not-built.md, one-zero). A map handed out of the block it is made in is listed for its length outside it. JavaScript's strings that are no text (browser 1.4) are a step of their own.
