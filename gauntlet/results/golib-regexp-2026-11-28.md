# golib-regexp: regexp and html

2026-11-28. The Go library's ninth batch, by the method of [golib](golib-2026-11-28.md). Time
limit: the batch, met.

## What was declared

| package | names | declared | its algebra |
|---|---:|---:|---|
| `regexp` | 48 | 42 | a pattern denotes a regular language; Compile is the partial map to the automata that decide it, a sum; RE2 builds no backtracking, so every match is total and linear |
| `html` | 2 | 2 | Escape is the homomorphism of a prefix code, so injective; Unescape is its left inverse, decoding every HTML5 reference, so not injective |

**The match functions.**
- MatchString is the unanchored search.
- Find is the leftmost match, leftmost-first; CompilePOSIX's is leftmost-longest, which the program
  shows on `a|ab`.
- The submatch spans are −1 for a group that took no part.
- Split's parts joined with the matches give the input back.
- QuoteMeta is the section of the inclusion of words into patterns: L(QuoteMeta(s)) = {s}.

**A Regexp is immutable once compiled, so every match is pure.** That holds because Longest, the
one method that changes a Regexp in place, is set aside.

Not declared:
- **MustCompile and MustCompilePOSIX**: they panic on a pattern that does not parse, a property of a
  word that cannot be stated at a parameter.
- **Longest**.
- **UnmarshalText**: the host writes the program's value, a cell.

## What failed first

- **`strings.Reader`'s edges named two of its interfaces**, so it could not be passed as a
  RuneReader. They now name the nine it implements, each checked as a view, as bytes.Reader's were
  in golib-io.
- **`++` is our strings' concatenation.** The pattern built around QuoteMeta's host string is
  joined by `strings.Join` instead.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | none; the five examples using strings emit the same text; the tally programs, which bring their own generated regexp, still pass |
| proofs, refusals changed | none in the corpus |
| compiler lines | none |
| language lines | `regexp.oro` 150, `html.oro` 14, `strings.oro`'s edge |
| programs | `acceptance/regexp.oro`; its reference and regexp's mistakes in `golib_test.go` |
| emitted text changed | none |
| rules made less general | none |
| coverage | 33 packages, 1,313 names, 1,119 declared, 85.2% |
| owed | MustCompile (a precondition on a word); Longest and UnmarshalText (state) |
