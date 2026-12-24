package webidl

import (
	"regexp"
	"strings"
)

// Agrees says one of TypeScript's lines of a member takes what the call gives and answers what it does, each set erased to the type a script would write: a number whatever its range, a table a list. The two
// accounts are read off the standards by different hands, so what both say of a call is no mistake of ours in reading one; why is what the last line tried says otherwise.
func (pg *Page) Agrees(c Call, lines []string) (ok bool, why string) {
	for _, l := range lines {
		if why = pg.against(c, l); why == "" {
			return true, ""
		}
	}
	return false, why
}

func (pg *Page) against(c Call, line string) string {
	res, ps := signature(line)
	if strings.HasPrefix(c.Name, "set_") { // an attribute written, its line its type; what is written may be more than what is read, `set x(v: T | string)`
		if len(ps) == 1 {
			res = ps[0]
		}
		if len(c.Sets) == 1 && !pg.is(c.Sets[0], res) {
			return c.Sets[0].J + " is written, and " + res + " TypeScript's"
		}
		return ""
	}
	if name, _, _ := strings.Cut(line, ":"); strings.HasSuffix(name, "?") && !strings.Contains(name, "(") { // a dictionary's, which may be missing
		res += " | undefined"
	}
	rest := ""
	for i, s := range c.Sets {
		t := rest
		if i < len(ps) {
			t = ps[i]
		}
		if t == "" {
			return "it takes fewer in TypeScript's"
		}
		if u, ok := strings.CutPrefix(t, "..."); ok {
			t, rest = u, u
		}
		if !pg.is(s, t) {
			return s.J + s.Wrap + " is given, and " + t + " TypeScript's"
		}
	}
	if c.Res.J != "" && !pg.is(c.Res, res) {
		return c.Res.J + " is answered, and " + res + " TypeScript's"
	}
	if !c.Res.Null && c.Res.Ours != "browser.Value" && pg.has(res, func(a string) bool { return a == "null" || a == "undefined" }) { // one that may be missing, by either account, is said to be
		return c.Res.J + " is answered, and TypeScript's " + res + " may be none"
	}
	return ""
}

// signature is a line's result and its parameters' types, a list's with its three dots.
func signature(line string) (res string, ps []string) {
	res, n, _ := Result(line)
	if res == "" || n == 0 {
		return res, nil
	}
	head := strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(line), ";"), res)
	head = strings.TrimSuffix(strings.TrimSpace(head), ":")
	open := strings.Index(head, "(")
	for depth, i := 0, 0; i < len(head); i++ { // past what the member is generic in, which may hold a parenthesis
		switch head[i] {
		case '<':
			depth++
		case '>':
			if head[i-1] != '=' {
				depth--
			}
		case '(':
			if depth == 0 {
				open, i = i, len(head)
			}
		}
	}
	for _, p := range splitTop(strings.TrimSuffix(strings.TrimSpace(head[open+1:]), ")")) {
		if p = strings.TrimSpace(p); p == "" || strings.HasPrefix(p, "this:") {
			continue
		}
		name, t, _ := strings.Cut(p, ":")
		t = strings.TrimSpace(t)
		if strings.HasPrefix(name, "...") {
			t = "..." + t
		}
		ps = append(ps, t)
	}
	return res, ps
}

var aliased = regexp.MustCompile(`^type \w+(?:<[^=]*>)? = (.*);$`)

// is says a type of TypeScript's has the set's values among its own.
func (pg *Page) is(s Set, t string) bool {
	if s.Opt { // and null
		s.Opt = false
		return pg.is(s, t) && pg.is(Set{Ours: "null"}, t)
	}
	return pg.has(t, func(a string) bool {
		if a == "ChildNode" || a == "ParentNode" { // a mixin's name for what its interfaces are
			a = "Node"
		}
		if a == "any" || a == "unknown" || a == "object" || len(a) == 1 { // or a parameter of the member's own, T
			return true
		}
		if e, ok := strings.CutPrefix(s.Ours, "array "); ok {
			in, list := elements(a)
			return list && (in == "" || pg.is(Set{Ours: e, J: e}, in))
		}
		switch {
		case s.Ours == "null":
			return a == "null"
		case s.Ours == "prod()":
			return a == "void" || a == "undefined"
		case s.Ours == "string" || s.Ours == "js.DOMString":
			return a == "string" || a[0] == '"' || a[0] == '`' || pg.Defs[a] != nil && pg.Defs[a].Kind == "enum"
		case s.Ours == "bool":
			return a == "boolean" || a == "true" || a == "false"
		case s.Ours == "f64" || s.Ours == "js.number" || s.Ours == "const" || strings.HasPrefix(s.Ours, "int "):
			return a == "number" || a != "" && a[0] >= '-' && a[0] <= '9'
		case s.Ours == "browser.Value":
			return true
		case s.Fn:
			return strings.Contains(a, "=>") || pg.function(a)
		case s.Ours == "browser.Record":
			return a == "HeadersInit" || strings.HasPrefix(a, "Record<") || strings.HasPrefix(a, "{") || strings.HasSuffix(a, "[]")
		case strings.HasPrefix(s.Ours, "browser.Promise("):
			return strings.HasPrefix(a, "Promise<") || strings.HasPrefix(a, "PromiseLike<")
		}
		n, _, _ := strings.Cut(strings.TrimSpace(strings.TrimSuffix(a, "& typeof globalThis")), "<")
		for up := n; pg.Defs[up] != nil; up = pg.Defs[up].Parent { // of one below it, where TypeScript says more of an answer
			if "browser."+up == s.Ours {
				return true
			}
		}
		for of := strings.TrimPrefix(s.Ours, "browser."); of != ""; of = pg.Defs[of].Parent { // or of one above it
			if n == of || n == of+"Of" || formerly[n] == of || n == "WindowProxy" && of == "Window" {
				return true
			}
			if pg.Defs[of] == nil {
				break
			}
		}
		if def := pg.Defs[strings.TrimPrefix(s.Ours, "browser.")]; def != nil && def.Kind == "enum" {
			return a == "string" || a[0] == '"'
		}
		return false
	})
}

func (pg *Page) function(a string) bool {
	a, _, _ = strings.Cut(a, "<")
	def := pg.Defs[a]
	return def != nil && strings.HasPrefix(def.Kind, "callback") || strings.HasPrefix(pg.TS.Named[a], "interface ") && def == nil
}

// has says f of one of a type's arms, an alias's read through.
func (pg *Page) has(t string, f func(string) bool) bool {
	t = strings.TrimSpace(t)
	if strings.HasPrefix(t, "(") && strings.HasSuffix(t, ")") && close(t) == len(t)-1 {
		t = t[1 : len(t)-1]
	}
	if arms := splitAt(t, '|'); len(arms) > 1 && !arrow(arms[0]) {
		for _, a := range arms {
			if pg.has(a, f) {
				return true
			}
		}
		return false
	}
	if f(t) {
		return true
	}
	if m := aliased.FindStringSubmatch(pg.TS.Named[t]); m != nil {
		return pg.has(m[1], f)
	}
	return false
}

// elements are what a list's type is of, "" where the type says a list and not of what.
func elements(a string) (string, bool) {
	if e, ok := strings.CutSuffix(a, "[]"); ok {
		return strings.TrimPrefix(e, "readonly "), true
	}
	if n, in, ok := strings.Cut(a, "<"); ok {
		in = strings.TrimSuffix(in, ">")
		switch n {
		case "ReadonlyArray", "Array", "Iterable":
			return in, true
		}
		a = n
	}
	if strings.HasPrefix(a, "[") {
		return "", true
	}
	return "", strings.HasSuffix(a, "Array") || a == "BufferSource" || a == "AllowSharedBufferSource" || a == "ArrayBufferView" || a == "ArrayBuffer"
}

// arrow says a type is a function's, whose bar, `(x: T) => void | null`, is its answer's.
func arrow(t string) bool {
	t = strings.TrimSpace(t)
	i := close(t)
	return i > 0 && strings.HasPrefix(strings.TrimSpace(t[i+1:]), "=>")
}

func close(t string) int {
	depth := 0
	for i := range t {
		switch t[i] {
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return -1
}

func splitAt(s string, at byte) (out []string) {
	depth, lo := 0, 0
	for i := range s {
		switch s[i] {
		case '(', '<', '{', '[':
			depth++
		case ')', '}', ']':
			depth--
		case '>':
			if i > 0 && s[i-1] != '=' {
				depth--
			}
		case at:
			if depth == 0 {
				if lo < i {
					out = append(out, s[lo:i])
				}
				lo = i + 1
			}
		}
	}
	return append(out, s[lo:])
}
