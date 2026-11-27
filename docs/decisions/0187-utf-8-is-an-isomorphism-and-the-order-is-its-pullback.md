# 0187 — UTF-8 is an isomorphism, and the order on strings is its pullback

Date: 2026-11-27
Status: Accepted. This is the plan's item 5, its second half: ADR 0181 decision 3 and
[order-research.md](../order-research.md). On 2026-11-27 hamza made three calls:
- on the names: "these two operations are going to be key in the language and they have to fit,
  unambiguous, and they say what they mean";
- on the hosts: "this is oroboros, and our libraries can take advantage of the host, like
  parasites";
- on the order of work: "why not start with implementing it in the language, and see if a per-host
  cell speeds is better", then "go ahead".

It renames `utf8_text` (ADR 0112) and amends ADR 0113's keeping and Theorem D′ (ir/final.go).
**Built**: [order-2026-11-27](../../gauntlet/results/order-2026-11-27.md).

## Context

The language had UTF-8's decode, `utf8_text(b)`, the inverse of Σ\*'s encoding on the valid
UTF-8 V, and its domain, `utf8_valid(b)`. It did not have the encoding itself, outside the LLVM
layer's `str.utf8`. ADR 0186 made equality the diagonal. Order is what freq's comparator needs:
ADR 0181 waits on freq's comparator being a pullback.

## The derivation

1. **UTF-8 is an isomorphism of monoids** e : Σ\* ≅ V. It is a homomorphism,
   e(a ++ b) = e(a) ++ e(b); it is injective, each scalar having one encoding; and its image is V.
   So its two directions are one structure, and their names should say:
   - the encoding they belong to: hosts store text differently, which is why `len(s)` is refused;
   - which way each goes;
   - that they undo each other;
   - that the decode is partial, with `utf8_valid` its domain.

   `utf8_encode` and `utf8_decode` say all four. The laws can be read off the names:
   decode(encode(s)) = s, and encode(decode(b)) = b where valid(b).
2. **The lexicographic order on V\* is a total order whenever V's is** (order-research §1). Its
   three-way map κ has its zero at ADR 0186's diagonal.
3. **An encoding computes the order exactly when it is monotone**, which is a stronger condition
   than equality's injectivity.
   - UTF-8 is monotone: a lead byte grows with the scalar, and a longer encoding's lead byte
     exceeds every shorter one's. So Σ\*'s order is B\*'s pulled back along e:
     κ_Σ\*(s, t) = κ_B\*(e(s), e(t)).
   - UTF-16 is not monotone. This was measured: JavaScript's `<` and the JVM's `compareTo` put
     U+1F600 before U+FF61.
4. **The pullback lemma.** For any f, κ ∘ (f × f) is a total preorder, its laws κ's at f's
   images. So freq's comparator, κ of two words' folded bytes, owes κ's laws at three ground
   terms and needs no induction.
5. **A library, not the language**, by the definability criterion. A name belongs in the language
   when it cannot be defined from what the language has, when its definition is measured too
   slow, or when a law it needs cannot be proven from the definition. κ on tables is definable
   (a loop). κ on strings is definable once e is in the language. e itself is not definable,
   because strings are opaque, so e is the one language name.
6. **The parasite.** A library may hold one meaning with a cell per host (`lib/os`), each cell
   the host's own operation where it agrees with the meaning. The meaning comes first, written
   in the language; a cell replaces it on a host only where it is measured faster and checked to
   agree.
7. **A representation crosses a function boundary only as the parameter's.** A kept function
   (ADR 0113) reads a table at its parameter's element width, so it cannot take a byte table at
   an `Array(Int)` parameter, nor a rule, which has no storage. Keeping is a factoring that may
   change no answer or verdict (ADR 0102, P4), so such a call is inlined. A value fixed at two
   widths is two representations of one value, which Theorem D′ must see even where the host
   types agree: on LLVM every table is a `ptr`.

## Decision

1. `utf8_text` is renamed **`utf8_decode`**, and **`utf8_encode(s) ∈ Array(0..255)`** joins Σ_L,
   with `ensure utf8_valid(result)`:
   - Go: `[]byte(s)`;
   - the JVM: `getBytes(UTF_8)`;
   - JavaScript: `TextEncoder`;
   - LLVM: the identity on the representation, `lang.bytes_of`, which is `str.utf8`.

   e of a literal folds to its bytes, since a homomorphism is determined on its generators.
2. **`lib/order`**:
   - `compare(a ∈ Array(Int), b ∈ Array(Int))` ∈ −1..1, the lexicographic order. It is
     `order/lex`'s, written in the language and shared by every target: measured 1.6× faster
     than Go's `slices.Compare`, and within the noise of the JVM's `Arrays.compare`.
   - `compare_strings(s, t)`, whose meaning is `compare(utf8_encode(s), utf8_encode(t))`. Its
     cells are `order/host`'s, each measured against the language's form:

     | host | cell |
     |---|---|
     | Go | `strings.Compare`, UTF-8 being monotone: 12× |
     | the JVM | the code-point term, worst case 3.6× against the form's 11× |
     | JavaScript | a surrogate-free fast path over `<`, else the code-point term: 26× |
     | windows | the meaning itself, a string there being its UTF-8 table |

   The laws are a lemma of `order/lex`'s definition, owed until the logic proves by induction
   (stage 5).
3. freq's `wcmp` is `order.compare(word(u), word(v))`, with `word` a rule over the folded bytes.
   The emitted text is byte-identical on Go, JavaScript and windows, and differs on the JVM only
   in the class name.
4. The checker lets a table of integers stand where a table of integers is wanted exactly when its
   element set is inside the wanted one: Array(A) ⊆ Array(B) iff A ⊆ B. A table's element is stored
   in a word, so `Int` there is the signed word S, and U, a K(ℕ\*) numeral's digit, is not inside it.
   The element claim is the call's (ADR 0170), and the storage is Theorem D′'s.
5. P4 inlines a call to a kept function given a rule, or a table held at another width than its
   parameter's: an argument its producer fixed narrower than the parameter's word. Theorem D′
   refuses a value fixed at two widths where one fix is a kept function's parameter. A language
   operation's `Array(Int)` is any table of integers, read at its class's width, so it is no
   width demand.

## Why not

- **`utf8` and `utf8_text`**: one names a format and not a direction, the other a result sort in
  another vocabulary; the pair does not read as inverses.
- **`bytes` and `text`**: they name no encoding, and `text` is Go's `go.text`, a total lossy
  decode, no inverse.
- **A module `utf8.encode`**: it collides with Go's `unicode/utf8` under its natural alias, and
  it puts language names in a module.
- **`compare` in the language**: it fails every condition of item 5. Its laws assumed instead of
  proven would be an axiom.
- **The hosts' comparisons as the meaning**: UTF-16's is not Σ\*'s order.
- **Cells first**: no host construct is fastest by assertion (ADR 0008). Go's `slices.Compare` lost
  to the loop, and the JVM's `getBytes` won on ASCII.
- **A rule copied to cross a kept boundary**: an allocation the program never wrote, where
  inlining fuses it.

## Consequences

- Strings are ordered on every target. Tables have their lexicographic order. A string's UTF-8 is
  a table, so a string has a length in bytes, and a hash for strings becomes definable when a
  program asks for one.
- freq's sort can owe its law once the lemma is proven. ADR 0181's building order resumes there.
- Found on the way and fixed: a table held at one width read at another by a kept function's
  parameter, a wrong answer, refused by Theorem D′ only after the conflict was seen per value.
