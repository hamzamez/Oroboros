# What the browser's declarations are read off

`targets/browser` declares every name of the web that two engines have: 1,721 names, 8,763 members (2026-12-24, ADR 0193). This folder is the evidence, a line of each account for every one, and what a person says beside them.

| file | a row |
|---|---|
| `<standard>.tsv` | a name, its WebIDL, its TypeScript: `Node.firstChild`, `readonly attribute Node? firstChild;`, `readonly firstChild: ChildNode \| null;` |
| `typescript.tsv` | a type TypeScript alone gives a name |
| `prose*.tsv` | what a declaration says that its line does not: the declaration and `throws`, `pure`, `answers` or `promises`; an expression that shows it; what it gives |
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

**What throws** is said by a person, but for what is not there over plain http: `(result.Result(T, js.Error)) throws`, with its row, `document.querySelector("li[")` and `SyntaxError`, which Chrome is asked. It is said of what a right program can meet, a text that is no selector, a store that is full, a permission not given. What only a wrong program meets, an index past the end or a node put inside itself, is a `where`
where the language can say it, and otherwise a sentence in the module's comment: undeclared, it stops the program, as a panic does.

**Where the accounts differ the weaker is declared**: what either says may be null may be, and a promise that TypeScript calls nothing, a scroll's, is nothing.

## Checked

`TestTheEvidenceIsTheWholeOfTheDraft` (`webidl/`): the rows give back the declarations, byte for byte. `TestTheBrowsersDeclarationsAreItsInterfaces` (`gauntlet/stdlib/browser_test.go`): each declaration is its line's, but where `prose.tsv` has
the sentence that says more; each is one of TypeScript's overloads, but where `differs.tsv` says why not; and Chrome, where it is installed, has the member, and has not, on a page served over plain http, what is marked so and no other.

To read newer archives: `go run gauntlet/stdlib/browsergen.go -data DIR -out DRAFT -rows gauntlet/stdlib/browser`, and bring what a person wrote in `targets/browser` over what changed.
