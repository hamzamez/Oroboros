# The page: DOM, HTML and CSS, by programs

2026-12-24. The browser's declarations were drafted off WebIDL ([browser-2026-12-24](browser-2026-12-24.md)). This is what a person says beside them for the page's own standards: DOM, HTML and its elements, events, CSSOM and the CSS families, geometry, animations, observers.

## The programs

Eight pages in `examples/page/`, each run in Chrome by `cmd/build/page_dom_test.go`, which says what is right.

| program | what it is | what it uses |
|---|---|---|
| `todo` | a list kept as elements | a form's submit, one listener for every item, `closest` |
| `signup` | a form checked as it is typed | `ValidityState`, `setCustomValidity`, `aria-invalid` |
| `sorted` | a table sorted by its heads | `sort.by` over the rows' texts and numbers, `aria-sort` |
| `drawer` | a drawer that follows the pointer | pointer events, capture, a style written |
| `feed` | a list that grows as it is scrolled | `IntersectionObserver`, a fragment |
| `words` | what is typed, marked in the page | `TreeWalker`, `Range.surroundContents` |
| `rules` | a style sheet written by hand | `insertRule`, which throws, `cssRules`, `deleteRule` |
| `tabs` | tabs that the address knows | `pushState`, `popstate`, the arrows |

## What they found

- **A pointer may be between two pixels.** UI Events says `clientX` is an integer and the draft believed it. Chrome answers 10.5. A program would have had a proof about a number that is none. `clientX`, `clientY`, `screenX` and `screenY` answer F64 now.
- A listener cannot be taken back, and nothing says so (below, a wrong answer).
- A cell read in one kept function and written in another loses its set, unless each of them states it.
- A frame is not drawn in the page's hurried time once Chrome has loaded it. `feed`'s test holds the load by an image that does not come.

## Two searches

The programs reach few of the declarations, so Chrome was asked of all of them. These were scratch scripts and are not kept.

1. **Is what a property answers in the set it is said to be in?** Objects were made: every tag, every event that can be built, every kind of rule, ranges, animations, observers' entries. Each property without an argument was read, 22,674 readings over 221 interfaces. None was outside its set but `ElementInternals`' five and `XPathResult`'s four, which throw where they do not apply. The four of `MouseEvent` were known by then.
2. **What throws?** Calls and writes were tried with small arguments, right and wrong, over most of the interfaces. Those of `History`, `Location`, `Navigation`, the window and the second half of `Document`, which leave or break the page, were tried by hand, one expression each, where a text is parsed. This found the list below, and the 88 properties whose JavaScript is wrong. What each call answered was compared with its set as well: no difference.

Not reached: what only a person, a file or a device gives.

## The claims

95 rows in `browser/prose_dom.tsv`, all shown by Chrome, none taken from a standard's text.

| file | throws | pure | answers |
|---|---|---|---|
| dom | 33 | 1 | |
| document, the same members | 12 | | |
| window | 3 | | |
| html | 8 | | |
| html_elements | 2 | 1 | |
| cssom | 8 | 3 | |
| css_typed_om | 5 | | |
| css_font_loading | 12 | | |
| css_animations | 1 | | |
| geometry | 2 | | |
| pointerevents | | | 4 |

- **Throws** is said of a text parsed: a selector, an XPath, a rule, a value, a transform, a font, a URL. And of a pointer that is gone, a picker that a person did not ask for, and a range that cuts an element.
- **A name is not a text parsed.** A tag's, a token's, a property's name is the program's own word. Where it is none, the program is wrong, and it stops. `setAttribute` was declared the other way before this work, and stays.
- **`where`**: a length that is not negative, an input's size above 0, a table's row from -1. An end above cannot be said, since a length is state.
- Two more throw and have no row: `CSSNumericValue.parse` and `DOMMatrix.new1` (below).
- Functions called before a call answers: `forEach` alone, which the draft had.
- 22 files have their algebra at their top, with what is not said and why.

## Walls

- **An element of the program's own.** `customElements.define` wants a class. A function given is written as an arrow, and an arrow is no constructor: it throws always.
- **A `where` on a double.** `where 0 <= value && value <= 1` on `value ∈ F64` makes the parameter an integer of 0..1, and `set_volume(a, 0.5)` is refused: *"a float literal is N, but 0..1 is required here"*. So `HTMLMediaElement.set_volume` says nothing.
- **A set on a cell.** A cell read by a kept function as a value has no set, though every write is in it: *"show's parameter out is in 0..200, which is not proven here"*. It is lent to a function that states the set instead.
- `sort.by` with a comparator that chooses its order at run time is not proven an order. Four calls, one in each arm, are.

## Wrong

- **`removeEventListener` removes nothing.** `f = fn(e) {…}; addEventListener(b, "click", f); removeEventListener(b, "click", f)` is built, and the two are two functions in the JavaScript. The page goes on calling the first. A function of the language has no identity, so the declaration cannot be right. `MediaQueryList.removeListener` too.
- **88 properties of three interfaces**, `CSSFontFaceDescriptors`, `CSSPageDescriptors` and `CSSPositionTryDescriptors`, have a hyphen in their name and are written `${self}.font-family`. A read is a subtraction, `d.font - family`, and is built; a write does not parse.

## The check

- A clause `variadic` between `throws` and `ensure` hides a declaration from `answersOf`. `CSSNumericValue.toSum` throws and could not be said to. `ensure … variadic` is read, and `StylePropertyMap.set_Strings` is written so.
- A static or a constructor of a set below another that has one of the same name is taken for its parent's: `DOMMatrix.new1`, `CSSNumericValue.parse`. Neither is compared, and a row about it is refused as *"said of no declaration"*. Both are declared as throwing.
- **On a busy machine `inChrome` fails now and then**: *"WaitDelay expired before I/O complete"*. Chrome has ended and a child of its still holds the pipe after five seconds. `todo`'s test failed so twice and `words`'s once, in three runs of all nine together with a full check beside them; the same two alone passed after it, twice.

## Missing from the draft

`DOMStringMap`'s members, so `dataset` can be had and not read; `NodeFilter`'s constants; a `CustomElementConstructor` that can be one.

## Paid and bought

| | |
|---|---|
| compiler, language | none |
| programs | 8, 705 lines, and one test file |
| rows | 95 |
| refusals changed | a program that calls one of the 88 that throw must say what it does then |
| compile time | not measured |

The emission baseline does not have the eight programs yet.
