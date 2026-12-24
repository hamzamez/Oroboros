# A dictionary is written as a record

2026-12-24. The browser review's last wish ([ADR 0285](../../docs/decisions/0285-a-hosts-product-is-written-as-a-record.md)): `Request.new_String(url, record { method : "POST" })`.

## What was built

- `repr D record` in the companions of the browser's **466 dictionaries**, by the generator's draft and in the files.
- `eval/product.go`: a record given as a D is `new` and the `set_l` of each label. Nothing below the evaluator changed.
- The part of a target a program loads (`emit/partindex.go`, `loadpart.go`): a record's label is a mention of `set_l`, and a product's module is opened where the program writes a record and names the product, or needs a declaration that does.
- Five page programs written so: codecs, feed, player, far, record.

## What failed first

- The program names neither `RequestInit` nor `set_method`, so the part it loaded had neither: *"a record where one value is wanted"*.
- Opening every product whose name was known opened all 466 for any program with a record, since the browser's list of sets, which every program reads, names each. Only what the program or a declaration it needs says counts.
- A refusal listed the members D has, and listed those the part had: one of fourteen. It names the module instead.
- `JsonWebKey` has a member `key_ops` and none called `key`: `set_key_ops` was taken for a way to write `key`.
- A stale test: `TestAFileOfModulesIsReadModuleByModule` asked for `set_textContent` as a host's call, which since ADR 0282 is a definition over one.

## Paid and bought

| | |
|---|---|
| compiler | `eval/product.go`, about 170 lines; 60 in the loader |
| language | no word; one more form of `repr` |
| programs | codecs, feed, player, far and record: 5 modules and 10 lines fewer |
| emitted text | the members in the order of their labels; otherwise the calls written by hand (tested: equal, byte for byte) |
| compile time | owed: to be read off the check |
| proofs, refusals | none changed; six new refusals, each tested |
| rule made less general | none |

**Go's structs of options** are products too, made by `zero` and a `SetL` that answers what it was given: `repr` for six, and `tail` and `relog` written with a record, `tail`'s Go unchanged.

**Not built**: Go's `http.Client`, `http.Server` and others made with some fields given; a member read back from a record given a name is the record's own.
