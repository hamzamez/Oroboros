package core

import (
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// THE LEXER, spec/j.md §1: maximal munch over the token classes, comments and
// whitespace a gap. A token remembers whether a line break came before it, which
// is what the parser's line rule reads (§1.7).

type tokKind int

const (
	tEOF tokKind = iota
	tIdent
	tQuoted
	tInt
	tFloat
	tString
	tTag
	tPrime
	tSym
	// tBlock is a notation's block (ADR 0251): its text, the line its text begins on (first) and the columns removed (indent)
	tBlock
)

type token struct {
	kind tokKind
	text string // an identifier's or a symbol's spelling, a literal's source, a string's value
	pos  int
	line int
	nl   bool // a line break precedes it
	// a block's: the line of its text's first line, and the indentation removed from each line (its column where it is on one line)
	first, indent int
}

func (t token) String() string {
	if t.kind == tEOF {
		return "the end of the file"
	}
	return fmt.Sprintf("%q", t.text)
}

// symbols, longest first where one is a prefix of another.
var symbols = []string{"...", "<=>", "..", ":=", "==", "!=", "<=", ">=", "=>", "->", "&&", "||", "++",
	"<<", ">>",
	"+", "-", "*", "/", "%", "^", "<", ">", "=", "!", ":", ",", ";", ".", "(", ")", "[", "]", "{", "}",
	"&", "|", "~",
	"∈", "∉", "∪", "∩", "∖", "⊆", "⊂", "×", "∀", "∃", "⇒", "⇔", "⊕", "÷", "↦"}

// ascii are TLA+'s ASCII spellings of the symbols (ADR 0065, 0067).
var ascii = map[string]string{`\in`: "∈", `\notin`: "∉", `\cup`: "∪", `\cap`: "∩", `\subseteq`: "⊆",
	`\subset`: "⊂", `\X`: "×", `\A`: "∀", `\E`: "∃", `\oplus`: "⊕",
	// the real quotient (ADR 0086, numbers.md §3), TeX's spelling as ⊕'s is
	`\div`: "÷",
	// separation logic's points-to (ADR 0084, 0191), TeX's spelling
	`\mapsto`: "↦"}

func lex(src string) ([]token, error) { return lexWith(src, nil) }

// lexWith is lex where notations holds a file's notations as it writes them (ADR 0251, 0258), `grammar.peg` and, asked for, `peg`: each is followed by its arguments, if
// any, in parentheses, and then by its block, `{ … }` whose braces balance or `#ⁿ{ … }#ⁿ`, one token of the text it holds.
func lexWith(src string, notations map[string]bool) ([]token, error) {
	// UTF-8, NFC and no bidirectional control (core-0 §1.1): two identifiers
	// that display alike are one identifier.
	if err := validSource(src); err != nil {
		return nil, err
	}
	var out []token
	line, nl := 1, true
	want, depth, args := "", 0, false // a notation read, the depth of its arguments' parentheses, and whether it has had them
	for i := 0; i < len(src); {
		r, w := utf8.DecodeRuneInString(src[i:])
		if want != "" && depth == 0 && (r == '{' || r == '#') {
			t, end, err := lexBlock(src, i, line)
			if err != nil {
				return nil, fmt.Errorf("line %d: %s's block: %v", line, want, err)
			}
			line += strings.Count(src[i:end], "\n")
			out = append(out, t)
			want, nl, i = "", false, end
			continue
		}
		switch {
		case r == '\n':
			line++
			nl = true
			i++
			continue
		case r == ' ' || r == '\t' || r == '\r':
			i++
			continue
		case strings.HasPrefix(src[i:], "//"):
			for i < len(src) && src[i] != '\n' {
				i++
			}
			continue
		}
		t := token{pos: i, line: line, nl: nl}
		nl = false
		switch {
		case r == '_' || unicode.IsLetter(r):
			j := i
			for j < len(src) {
				c, cw := utf8.DecodeRuneInString(src[j:])
				if c != '_' && !unicode.IsLetter(c) && !unicode.IsDigit(c) && !unicode.IsMark(c) {
					break
				}
				j += cw
			}
			if j < len(src) && src[j] == '?' {
				j++
			}
			t.kind, t.text = tIdent, src[i:j]
			i = j
		case r == '`':
			j := strings.IndexByte(src[i+1:], '`')
			if j < 0 || strings.ContainsRune(src[i+1:i+1+j], '\n') {
				return nil, fmt.Errorf("line %d: a quoted name has no closing backquote", line)
			}
			t.kind, t.text = tQuoted, src[i+1:i+1+j]
			// A `#` IS THE COMPILER'S: a name with one is a generated binder (`#k`), a
			// variant (`F#seg`), a raw call or a NULL, which hygiene and the loader keep
			// from a program by this rule, so it is the reader's to keep (finding 215).
			if strings.Contains(t.text, "#") && !PlantHashQuotable {
				return nil, fmt.Errorf("line %d: `%s` has a `#` in it, which the names the compiler makes have, "+
					"and a program's have not", line, t.text)
			}
			i += j + 2
		case r == '0' && i+2 < len(src) && (src[i+1] == 'x' || src[i+1] == 'X') && isHexDigit(src[i+2]):
			// A HEXADECIMAL LITERAL (ADR 0082 item 6) is the same integer as its
			// decimal spelling, and the token carries the decimal: everything after
			// the lexer reads one spelling of an integer.
			j := i + 2
			for j < len(src) && isHexDigit(src[j]) {
				j++
			}
			if j < len(src) && (src[j] == '_' || unicode.IsLetter(rune(src[j])) || unicode.IsDigit(rune(src[j]))) {
				return nil, fmt.Errorf("line %d: %q is not a hexadecimal literal", line, src[i:j+1])
			}
			v, _ := new(big.Int).SetString(src[i+2:j], 16)
			t.kind, t.text = tInt, v.String()
			i = j
		case r >= '0' && r <= '9':
			j := i
			for j < len(src) && src[j] >= '0' && src[j] <= '9' {
				j++
			}
			t.kind = tInt
			if j+1 < len(src) && src[j] == '.' && src[j+1] >= '0' && src[j+1] <= '9' {
				t.kind = tFloat
				j++
				for j < len(src) && src[j] >= '0' && src[j] <= '9' {
					j++
				}
			}
			if j < len(src) && (src[j] == 'e' || src[j] == 'E') {
				k := j + 1
				if k < len(src) && (src[k] == '+' || src[k] == '-') {
					k++
				}
				if k < len(src) && src[k] >= '0' && src[k] <= '9' {
					t.kind = tFloat
					for j = k; j < len(src) && src[j] >= '0' && src[j] <= '9'; j++ {
					}
				}
			}
			t.text = src[i:j]
			i = j
		case r == '"':
			s, n, err := unquote(src[i:], line)
			if err != nil {
				return nil, err
			}
			t.kind, t.text = tString, s
			i += n
		case r == '\'':
			after, _ := utf8.DecodeRuneInString(src[i+1:])
			prev := rune(0)
			if i > 0 {
				prev, _ = utf8.DecodeLastRuneInString(src[:i])
			}
			if prev == '_' || unicode.IsLetter(prev) || unicode.IsDigit(prev) || prev == '?' {
				t.kind, t.text = tPrime, "'"
				i++
				break
			}
			if after != '_' && !unicode.IsLetter(after) {
				return nil, fmt.Errorf("line %d: a tag is `'` followed by a name", line)
			}
			j := i + 1
			for j < len(src) {
				c, cw := utf8.DecodeRuneInString(src[j:])
				if c != '_' && !unicode.IsLetter(c) && !unicode.IsDigit(c) {
					break
				}
				j += cw
			}
			if j < len(src) && src[j] == '?' {
				j++
			}
			t.kind, t.text = tTag, src[i+1:j]
			i = j
		case r == '∅' || strings.HasPrefix(src[i:], `\emptyset`) && !isWordAt(src, i+len(`\emptyset`)):
			// ∅ IS A NAME, the empty set's (ADR 0090), an operand where a set is.
			t.kind, t.text = tIdent, EmptySet
			if r == '∅' {
				i += w
			} else {
				i += len(`\emptyset`)
			}
		case r == '\\':
			matched := false
			for spell, sym := range ascii {
				if strings.HasPrefix(src[i:], spell) && !isWordAt(src, i+len(spell)) {
					t.kind, t.text = tSym, sym
					i += len(spell)
					matched = true
					break
				}
			}
			if !matched {
				t.kind, t.text = tSym, "∖" // `\` alone is set difference
				i++
			}
		default:
			found := false
			for _, s := range symbols {
				if strings.HasPrefix(src[i:], s) {
					t.kind, t.text = tSym, s
					i += len(s)
					found = true
					break
				}
			}
			if !found {
				return nil, fmt.Errorf("line %d: %q starts no token", line, string(r))
			}
			_ = w
		}
		// A NOTATION'S KEYWORD is followed by its arguments, if any, and then its block: anything else is no notation
		switch {
		case want != "" && t.kind == tSym && t.text == "(" && (depth > 0 || !args):
			depth, args = depth+1, true
		case want != "" && t.kind == tSym && t.text == ")" && depth > 0:
			depth--
		case want != "" && depth == 0:
			return nil, fmt.Errorf("line %d: %s is a notation, followed by its block, `%s { … }`, and here by %s", line, want, want, t)
		case want == "" && t.kind == tIdent:
			want, depth, args = notationAt(out, t, src[i:], notations), 0, false
		}
		out = append(out, t)
	}
	if want != "" {
		return nil, fmt.Errorf("line %d: %s is a notation, followed by its block, and here by the end of the file", line, want)
	}
	out = append(out, token{kind: tEOF, pos: len(src), line: line, nl: true})
	return out, nil
}

// lexBlock reads a notation's block at src[i] (ADR 0251 item 1 and 4): `{` and the text to the brace that balances it, or n `#`,
// `{`, and the text to the first `}` followed by n `#`; it answers the block's token and where it ends. Where the opening ends its
// line and the closing begins one, the text is the lines between, less their common indentation.
func lexBlock(src string, i, line int) (token, int, error) {
	n := 0
	for i+n < len(src) && src[i+n] == '#' {
		n++
	}
	if i+n >= len(src) || src[i+n] != '{' {
		return token{}, 0, fmt.Errorf("a block is `{ … }` or `#{ … }#`")
	}
	start := i + n + 1
	var end, after int
	if n == 0 {
		d := 1
		for end = start; end < len(src); end++ {
			if src[end] == '{' {
				d++
			} else if src[end] == '}' {
				if d--; d == 0 {
					break
				}
			}
		}
		if end >= len(src) {
			return token{}, 0, fmt.Errorf("its braces do not balance by the end of the file: a text whose braces do not is written `#{ … }#`")
		}
		after = end + 1
	} else {
		closer := "}" + strings.Repeat("#", n)
		k := strings.Index(src[start:], closer)
		if k < 0 {
			return token{}, 0, fmt.Errorf("no %s closes it", closer)
		}
		end, after = start+k, start+k+len(closer)
	}
	raw := src[start:end]
	t := token{kind: tBlock, pos: i, line: line, first: line}
	col := start - (strings.LastIndexByte(src[:start], '\n') + 1)
	head, rest, multi := strings.Cut(raw, "\n")
	lastNL := strings.LastIndexByte(raw, '\n')
	if multi && strings.TrimSpace(head) == "" && strings.TrimSpace(raw[lastNL+1:]) == "" {
		// the lines between the opening and the closing, less their common indentation
		body := ""
		if lastNL > len(head) { // more than the opening's and the closing's line break
			body = strings.TrimSuffix(rest[:len(rest)-len(raw[lastNL:])], "\r")
		}
		lines := strings.Split(body, "\n")
		indent := -1
		for _, l := range lines {
			l = strings.TrimSuffix(l, "\r")
			if strings.TrimSpace(l) == "" {
				continue
			}
			k := len(l) - len(strings.TrimLeft(l, " \t"))
			if indent < 0 || k < indent {
				indent = k
			}
		}
		if indent < 0 {
			indent = 0
		}
		for j, l := range lines {
			l = strings.TrimSuffix(l, "\r")
			if len(l) >= indent {
				lines[j] = l[indent:]
			} else {
				lines[j] = strings.TrimLeft(l, " \t")
			}
		}
		t.text, t.first, t.indent = strings.Join(lines, "\n"), line+1, indent
		return t, after, nil
	}
	// a line ends in \n whatever the file's ends are, here as above: a notation that reads lines gave another value where the file was checked out on Windows (the raylib session's 14; Go drops a raw string's returns too)
	t.text, t.indent = strings.ReplaceAll(raw, "\r\n", "\n"), ^col // its first line's alone, said by its complement
	return t, after, nil
}

func isWordAt(src string, i int) bool {
	if i >= len(src) {
		return false
	}
	r, _ := utf8.DecodeRuneInString(src[i:])
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// unquote reads a string literal at the start of s: string-literals.md's six
// escapes, an unknown one an error. It returns the value and the bytes read.
func unquote(s string, line int) (string, int, error) {
	var b strings.Builder
	for i := 1; i < len(s); {
		c := s[i]
		switch {
		case c == '"':
			return b.String(), i + 1, nil
		case c == '\t' || c == '\n' || c == '\r':
			// A token that may contain a raw line terminator makes an unterminated
			// literal indistinguishable from a long one (string-literals.md §4).
			return "", 0, fmt.Errorf("line %d: a string literal may not contain a raw "+
				"tab, newline or carriage return; write \\t, \\n or \\r", line)
		case c == '\\':
			if i+1 >= len(s) {
				return "", 0, fmt.Errorf("line %d: unterminated escape in string literal", line)
			}
			switch s[i+1] {
			case 't':
				b.WriteByte('\t')
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case '\\':
				b.WriteByte('\\')
			case '"':
				b.WriteByte('"')
			case 'u':
				v, n, err := scalarEscape(s[i+2:], line)
				if err != nil {
					return "", 0, err
				}
				b.WriteRune(v)
				i += 2 + n
				continue
			default:
				return "", 0, fmt.Errorf("line %d: \\%c is not an escape. The escapes are "+
					"\\\" \\\\ \\t \\n \\r and \\u{H…} for any scalar value "+
					"(docs/spec/string-literals.md §3)", line, s[i+1])
			}
			i += 2
			continue
		}
		b.WriteByte(c)
		i++
	}
	return "", 0, fmt.Errorf("line %d: a string has no closing quote", line)
}

// scalarEscape reads `{H…}` after `\u`, returning the scalar and the bytes read.
// One to six hexadecimal digits, and the value must be a SCALAR VALUE: Unicode
// excludes the surrogate range D800–DFFF, an artefact of the UTF-16 encoding
// form rather than a character, which is what makes a string's value
// encoding-independent (string-literals.md §1).
func scalarEscape(s string, line int) (rune, int, error) {
	if len(s) == 0 || s[0] != '{' {
		return 0, 0, fmt.Errorf("line %d: \\u must be written \\u{H…} with one to six "+
			"hexadecimal digits", line)
	}
	end := strings.IndexByte(s, '}')
	if end < 0 {
		return 0, 0, fmt.Errorf("line %d: unterminated \\u{…} escape", line)
	}
	digits := s[1:end]
	switch {
	case len(digits) == 0:
		return 0, 0, fmt.Errorf("line %d: \\u{} has no digits", line)
	case len(digits) > 6:
		return 0, 0, fmt.Errorf("line %d: \\u{…} takes at most six hexadecimal "+
			"digits; the largest scalar value is 10FFFF", line)
	}
	v, err := strconv.ParseUint(digits, 16, 32)
	if err != nil {
		return 0, 0, fmt.Errorf("line %d: \\u{%s} is not hexadecimal", line, digits)
	}
	if v > 0x10FFFF {
		return 0, 0, fmt.Errorf("line %d: \\u{%s} is above the largest scalar value, 10FFFF", line, digits)
	}
	if v >= 0xD800 && v <= 0xDFFF {
		return 0, 0, fmt.Errorf("line %d: \\u{%s} is a SURROGATE, which is not a scalar "+
			"value — it exists only inside the UTF-16 encoding form, and a sequence "+
			"containing one has no representation in UTF-8 at all "+
			"(docs/spec/string-literals.md §1)", line, digits)
	}
	return rune(v), end + 1, nil
}

// isHexDigit reports a hexadecimal digit, either case.
func isHexDigit(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

// PlantHashQuotable reads a quoted name holding a `#`, as before (TestAQuotedNameHasNoHash).
var PlantHashQuotable bool

// notationAt is the notation that t, read after out and before rest, writes (ADR 0258), "" for none: `m.k`, m a module the file uses and no part of a longer path, or a bare k the file asked for or declares.
// A name before a `.` is a module's, so `use text (text)` leaves `text.text { … }` written.
func notationAt(out []token, t token, rest string, notations map[string]bool) string {
	n := len(out)
	sym := func(i int, s ...string) bool { return i >= 0 && out[i].kind == tSym && slices.Contains(s, out[i].text) }
	if len(notations) == 0 || strings.HasPrefix(rest, ".") {
		return ""
	}
	if sym(n-1, ".") {
		if n >= 2 && out[n-2].kind == tIdent && !sym(n-3, ".", "/") && notations[out[n-2].text+"."+t.text] {
			return out[n-2].text + "." + t.text
		}
		return ""
	}
	if !notations[t.text] || sym(n-1, "/") || n > 0 && out[n-1].kind == tIdent && out[n-1].text == "notation" {
		return ""
	}
	// on a `use` line a name is a module's, or one that is asked for
	for i := n - 1; i >= 0 && !t.nl; i-- {
		if out[i].nl {
			if out[i].kind == tIdent && out[i].text == "use" {
				return ""
			}
			break
		}
	}
	return t.text
}
