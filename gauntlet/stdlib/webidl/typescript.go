package webidl

import (
	"regexp"
	"slices"
	"strings"
)

// TS is TypeScript's own derivation of the standards, `lib.dom` as @types/web has it: an interface's members by name, each as its lines write it, the parents' and mixins' found through Extends.
type TS struct {
	Members map[string]map[string][]string // of an interface
	Statics map[string]map[string][]string // of its constructor's value: `new`, a static, a constant
	Extends map[string][]string
	Globals map[string][]string // a function or a variable of the page's own
	Named   map[string]string   // each name it declares, with the line that does, an alias whole
}

var (
	tsHead   = regexp.MustCompile(`^interface (\w+)(?:<[^{]*>)?(?: extends ([^{]+))? \{(\})?$`)
	tsVar    = regexp.MustCompile(`^declare var (\w+): \{$`)
	tsName   = regexp.MustCompile(`^(?:type|interface|declare namespace) (\w+)\b`)
	tsAlone  = regexp.MustCompile(`^declare (?:var|function) (\w+)(.*;)$`)
	tsMember = regexp.MustCompile(`^(?:readonly )?(?:get |set )?(?:"([^"]+)"|(\w+))\??[(<:]`)
	tsArgs   = regexp.MustCompile(`<[^<>]*>`)
)

// ReadTS reads index.d.ts, whose every member is a line four spaces in.
func ReadTS(text string) *TS {
	t := &TS{Members: map[string]map[string][]string{}, Statics: map[string]map[string][]string{}, Extends: map[string][]string{}, Globals: map[string][]string{}, Named: map[string]string{}}
	var into map[string][]string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, "\r")
		if m := tsName.FindStringSubmatch(line); m != nil && t.Named[m[1]] == "" {
			t.Named[m[1]] = line
		}
		if m := tsHead.FindStringSubmatch(line); m != nil {
			if t.Members[m[1]] == nil {
				t.Members[m[1]] = map[string][]string{}
			}
			ext := m[2]
			for tsArgs.MatchString(ext) {
				ext = tsArgs.ReplaceAllString(ext, "")
			}
			for _, e := range strings.Split(ext, ",") {
				if e = strings.TrimSpace(e); e != "" && !slices.Contains(t.Extends[m[1]], e) {
					t.Extends[m[1]] = append(t.Extends[m[1]], e)
				}
			}
			if into = t.Members[m[1]]; m[3] != "" {
				into = nil
			}
			continue
		}
		if m := tsVar.FindStringSubmatch(line); m != nil {
			into = map[string][]string{}
			t.Statics[m[1]] = into
			continue
		}
		if strings.HasPrefix(line, "}") {
			into = nil
			continue
		}
		if m := tsAlone.FindStringSubmatch(line); m != nil {
			t.Globals[m[1]] = append(t.Globals[m[1]], m[1]+m[2])
			continue
		}
		body, in := strings.CutPrefix(line, "    ")
		if into == nil || !in || strings.HasPrefix(body, " ") {
			continue
		}
		if m := tsMember.FindStringSubmatch(body); m != nil {
			n := m[1] + m[2]
			into[n] = append(into[n], body)
		}
	}
	return t
}

// Of is a member's lines at an interface, its own or an ancestor's; at the constructor's value where static.
func (t *TS) Of(iface, member string, static bool) []string {
	if static {
		return t.Statics[iface][member]
	}
	if ls := t.Members[iface][member]; len(ls) > 0 {
		return ls
	}
	for _, e := range t.Extends[iface] {
		if ls := t.Of(e, member, false); len(ls) > 0 {
			return ls
		}
	}
	return nil
}

// Result is what a member's line answers, `boolean` of `matches(selectors: string): boolean;`, with the count of its parameters and of those it needs.
func Result(line string) (result string, params, needed int) {
	line = strings.TrimSuffix(strings.TrimSpace(line), ";")
	depth, at, open, close := 0, -1, -1, -1
	for i, r := range line {
		switch r {
		case '(', '<', '{', '[':
			if depth == 0 && r == '(' && open < 0 {
				open = i
			}
			depth++
		case ')', '}', ']':
			if depth--; depth == 0 && r == ')' && open >= 0 && close < 0 {
				close = i
			}
		case '>':
			if i > 0 && line[i-1] != '=' {
				depth--
			}
		case ':':
			if depth == 0 && at < 0 {
				at = i
			}
		}
	}
	if at < 0 {
		return "", 0, 0
	}
	if open >= 0 && close > open && open < at {
		depth = 0
		for _, p := range splitTop(line[open+1 : close]) {
			if p = strings.TrimSpace(p); p == "" || strings.HasPrefix(p, "this:") {
				continue
			}
			params++
			if name, _, _ := strings.Cut(p, ":"); !strings.HasSuffix(name, "?") && !strings.HasPrefix(p, "...") {
				needed++
			}
		}
	}
	return strings.TrimSpace(line[at+1:]), params, needed
}

func splitTop(s string) (out []string) {
	depth, lo := 0, 0
	for i, r := range s {
		switch r {
		case '(', '<', '{', '[':
			depth++
		case ')', '}', ']':
			depth--
		case '>':
			if i > 0 && s[i-1] != '=' {
				depth--
			}
		case ',':
			if depth == 0 {
				out, lo = append(out, s[lo:i]), i+1
			}
		}
	}
	return append(out, s[lo:])
}

// Spelled is a WebIDL type as TypeScript writes a result of it, typedefs read through.
func (d *IDL) Spelled(t Type) string {
	null := ""
	if t.Nullable {
		null = " | null"
	}
	if len(t.Arms) > 0 {
		var parts []string
		for _, a := range t.Arms {
			if s := d.Spelled(a); !slices.Contains(parts, s) {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, " | ") + null
	}
	switch t.Name {
	case "undefined":
		return "void"
	case "boolean":
		return "boolean" + null
	case "DOMString", "USVString", "CSSOMString", "ByteString":
		return "string" + null
	case "byte", "octet", "short", "unsigned short", "long", "unsigned long", "long long", "unsigned long long", "float", "double", "unrestricted float", "unrestricted double":
		return "number" + null
	case "bigint":
		return "bigint" + null
	case "any":
		return "any"
	case "object":
		return "any" + null
	case "sequence", "ObservableArray":
		return d.Spelled(t.Args[0]) + "[]" + null
	case "FrozenArray":
		return "ReadonlyArray<" + d.Spelled(t.Args[0]) + ">" + null
	case "Promise":
		return "Promise<" + d.Spelled(t.Args[0]) + ">"
	}
	if def := d.Defs[t.Name]; def != nil && def.Kind == "typedef" {
		u := def.Type
		u.Nullable = u.Nullable || t.Nullable
		return d.Spelled(u)
	}
	return t.Name + null
}
