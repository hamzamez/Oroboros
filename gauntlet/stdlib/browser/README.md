# What the browser's declarations are read off

`targets/browser` declares every name of the web that two engines have: 1,721 names, 8,763 members (2026-12-24, ADR 0193). This folder is the evidence, a line of each account for every one, and what a person says beside them.

| file | a row |
|---|---|
| `<standard>.tsv` | a name, its WebIDL, its TypeScript: `Node.firstChild`, `readonly attribute Node? firstChild;`, `readonly firstChild: ChildNode \| null;` |
| `typescript.tsv` | a type TypeScript alone gives a name |
| `prose*.tsv` | what a declaration says that its line does not: the declaration and `throws`, `where`, `pure`, `answers` or `promises`; an expression that shows it, or a standard's address; what it gives, or the standard's sentence |
| `unsaid.txt` | a declaration that throws and does not say so, why, and an expression that shows it |
| `throws.js` | the harness that looks for them |
| `differs.tsv` | a member the two accounts say differently: which is right, and why |

**The two archives**, of the npm registry, downloaded on 2026-11-29 with hamza's permission and kept outside the repository: `@webref/idl` 3.88.0 (sha256 d474ce41b947ef9fe96465e4f9db8ec52f43b137537a4822b932b1001426ab8b), the
standards' WebIDL, and `@types/web` 0.0.367 (sha256 4a69fe29fb7f3bbc829a3b34112d1ffcd825522f62ec08c128588e87323a4cc7), TypeScript's own reading of the same standards, which names what two engines have. A member of one account alone is not declared.

## The mapping

WebIDL is an algebra of types and each has a set (`webidl/ours.go`): a WebIDL conversion is total, so what a page may be given is that set and what it answers is of it.

| WebIDL | here |
|---|---|
| `boolean`; `DOMString`, `USVString`, `ByteString` | `Bool`; `String` |
| `octet` … `unsigned long` | the range, `0..255` … `0..2^32-1` |
| `long long`, `unsigned long long` | what a Number holds, `-2^53+1..2^53-1`, `0..2^53-1` |
| `double`, `float` | `F64` |
| an interface, a dictionary | a host set, `browser.Node`; `: Parent` is `axiom Element ⊆ Node`, which gives an element a node's members |
| an enum | a host set below `String`, and a function for each value, `ScrollBehavior.smooth()`; compared with a text as a text is (ADR 0283) |
| `T?`, a dictionary's member that may be missing | `Option(T)`, answered and given: `set_textContent(e, "hello")`, `set_textContent(e, 'none)` (ADR 0282) |
| `any`, `object`, a union answered | `browser.Value`, above every set, asked what it is by `` `browser.as`(browser.HTMLInputElement)(v) ``, and `browser.bytes(v)` whether it is a table of bytes |
| a union given | a declaration an arm, `append`, `append_String` |
| `sequence<T>` | `Array(T)`, copied by the browser: given, `x' == x && x' ↦ _`; written into a dictionary, `x' == x` alone, since that holds the table itself; answered, `r ↦ _`, and made the typed array its set is held in, `Uint32Array.from` |
| `Uint8Array` … | the table whose representation it is, `Array(0..255)`; a `Uint8ClampedArray`, a `Float32Array` and a `Float64Array` are made of one where they are given |
| `[SecureContext]`, on a member, on its partial interface or mixin, or on an interface asked by its name | a page served over plain http has it not, so an attribute answers `Option(T)`, and an operation or a constructor `throws`, a TypeError or a ReferenceError; a constant is its number |
| `[HTMLConstructor]` | not declared: called, it always throws |
| `Promise<T>` | `browser.Promise(T)`, and `Promise.then`, `then2` |
| a callback | an arrow, `ordered`, since a page runs one thing at a time, and kept until something says it is not |
| `iterable`, `maplike`, `setlike` | `forEach`, `values`, `keys`, `get`, `has`, … |

**A name**: a member is itself, `m`; where arguments may be left out, `m` is given the fewest and `m2`, `m3` the count; `m_String` is told from another arm by its set; `set_a` writes an attribute; `new` is a constructor; a static of an
instance's name is `m_static`. The page's own object is a module, `browser/window` and `browser/document`.

**What throws says so** (hamza, 2026-12-24): where the inputs that throw can be stated the declaration asks for the others by a `where`, `volume` for `0 <= value && value <= 1`, and where they cannot it answers a Result, `(result.Result(T, js.Error)) throws`,
since an offset past a text's end or a node that has moved is the page's state, which no `where` can name. Each has its row: `document.querySelector("li[")` and `SyntaxError`, which Chrome is asked, or a standard's address. What is not there over plain http has none, its line saying so. Where the call throws of an
optional argument alone, the row names the count, `HTMLTableElement.insertRow1`, and so the declaration is two: `insertRow(t)`, which cannot throw, and `insertRow1(t, 3)`, which answers a Result.

Of 15,148 functions 859 answer a Result and 102 ask a `where` (2026-12-24).

**What is left unsaid** is `unsaid.txt`, 140 of them, for hamza: a declaration, why, and a call that shows it. The reasons are `tree` (`appendChild` of a node into itself), `name` (`createElement` of what is no name), `state` (a canvas given away, a source started twice), `site` (the window of a frame another site fills), `float` (a number past 2^128 where the browser keeps 32 bits), `memory`,
`kind` (a set wider than the browser's own, given at `browser.Value`), `chrome` (Chrome is not yet what the standard says) and `wall` (the compiler cannot say it yet).

**Who looks for them** is `throws.js`, run by `browserthrows_test.go`: it calls each declaration in Chrome with the values of its sets, the ones at their edges and then at random, an object made by another call of the page's, and writes down what throws. A TypeError of a value outside the declaration's sets is the harness's own fault and never
a finding. What it cannot reach, a device, a person's press, another site, is read in the standard.

**Where the accounts differ the weaker is declared**: what either says may be null may be, and a promise that TypeScript calls nothing, a scroll's, is nothing.

## Checked

`TestTheEvidenceIsTheWholeOfTheDraft` (`webidl/`): the rows give back the declarations, byte for byte. `TestWhatThrowsSaysSo` (`gauntlet/stdlib/browserthrows_test.go`): a sample of the declarations is called at the edges of its sets, by night all of them and at random, and none throws that neither says so nor is in `unsaid.txt`. `TestTheBrowsersDeclarationsAreItsInterfaces` (`gauntlet/stdlib/browser_test.go`): each declaration is its line's, but where `prose.tsv` has
the sentence that says more; each is one of TypeScript's overloads, but where `differs.tsv` says why not; and Chrome, where it is installed, has the member, and has not, on a page served over plain http, what is marked so and no other.

To read newer archives: `go run gauntlet/stdlib/browsergen.go -data DIR -out DRAFT -rows gauntlet/stdlib/browser`, and bring what a person wrote in `targets/browser` over what changed.
