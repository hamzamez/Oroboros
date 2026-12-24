package winhdr

import (
	"fmt"
	"strconv"
	"strings"
)

// C'S CONSTANT EXPRESSIONS AND ITS LAYOUTS, on both triples: an array's length, a count SAL gives, a struct's size and where its fields are. Everything here is asked of clang again by the check.

// Size is a size and an alignment on x86_64 and on i686.
type Size struct{ S, A, S86, A86 int }

func word(n int) Size { return Size{n, n, n, n} }

var baseSize = map[string]Size{"char": word(1), "signed char": word(1), "unsigned char": word(1), "_Bool": word(1), "short": word(2), "unsigned short": word(2), "int": word(4), "unsigned int": word(4),
	"long": word(4), "unsigned long": word(4), "__int64": word(8), "unsigned __int64": word(8), "float": word(4), "double": word(8), "long double": word(8), "wchar_t": word(2)}

// ptrSized are the typedefs that are a pointer's width, whose text differs between the triples; the value says signed.
var ptrSized = map[string]bool{"INT_PTR": true, "LONG_PTR": true, "UINT_PTR": false, "ULONG_PTR": false, "DWORD_PTR": false, "SIZE_T": false, "SSIZE_T": true, "size_t": false, "uintptr_t": false, "intptr_t": true,
	"ptrdiff_t": true, "__int3264": true}

var ptrSize = Size{8, 8, 4, 4}

type unsized struct{ why string }

func (e unsized) Error() string { return e.why }

// SizeOf is a type's size, or why it has none that is known.
func (m *Model) SizeOf(t *Type) (Size, error) {
	switch t.K {
	case KBase:
		if s, ok := baseSize[t.Name]; ok {
			return s, nil
		}
		return Size{}, unsized{t.Name + " has no size"}
	case KName:
		if _, ok := ptrSized[t.Name]; ok || m.ptrs[t.Name] {
			return ptrSize, nil
		}
		to, ok := m.R.Types[t.Name]
		if !ok {
			return Size{}, unsized{t.Name + " is not defined in what was read"}
		}
		if m.differs[t.Name] {
			return Size{}, unsized{t.Name + " differs between x86_64 and i686"}
		}
		return m.SizeOf(to)
	case KPtr:
		return ptrSize, nil
	case KTag:
		if strings.HasPrefix(t.Name, "enum ") {
			return word(4), nil
		}
		if l := m.layout(t.Name); l.err != nil {
			return Size{}, l.err
		} else {
			return l.size, nil
		}
	case KArray:
		n, err := m.eval(t.Len)
		if err != nil {
			return Size{}, err
		}
		s, err := m.SizeOf(t.To)
		if err != nil {
			return Size{}, err
		}
		return Size{s.S * n, s.A, s.S86 * n, s.A86}, nil
	}
	return Size{}, unsized{"a function has no size"}
}

// show is a tag's name for a person: one the header gave none is said to have none.
func (m *Model) show(tag string) string {
	n := m.tagName(tag)
	if n == "" || n[0] <= '9' {
		return "a struct of no name"
	}
	return n
}

// rlayout is where a record's fields are.
type rlayout struct {
	size Size
	at   [][2]int // of each of Rec.Fields, on x86_64 and on i686
	err  error
}

func alignUp(n, a int) int {
	if a == 0 {
		return n
	}
	return (n + a - 1) / a * a
}

// units puts in place of a record's bit fields the integers that hold them, as Microsoft's compiler lays them: fields side by side whose types have one size share an integer of it while they fit, the first
// in the lowest bits; a field of no width ends one. Each is a field `bits`, `bits2`, …, of its first's type, and Held says which bits are whose.
func (m *Model) units(c *Rec) {
	var out []Param
	n, used, size := 0, 0, 0 // the integers so far; of the last, the bits taken and its own
	for _, f := range c.Fields {
		if f.Bits == "" {
			out, size = append(out, f), 0
			continue
		}
		z, err := m.SizeOf(f.Type)
		w, err2 := m.eval(f.Bits)
		if err != nil || err2 != nil || z.S != z.S86 || w > 8*z.S {
			return // left as it is, and refused where it is laid
		}
		if w == 0 {
			size = 0
			continue
		}
		if size != z.S || used+w > 8*size || c.Union {
			n, used, size = n+1, 0, z.S
			name := "bits"
			if n > 1 {
				name = fmt.Sprintf("bits%d", n)
			}
			out = append(out, Param{Type: f.Type, Name: name})
		}
		if f.Name != "" {
			u, at := &out[len(out)-1], strconv.Itoa(used)
			if w > 1 {
				at += ".." + strconv.Itoa(used+w-1)
			}
			if u.Held != "" {
				u.Held += ", "
			}
			u.Held += f.Name + " " + at
		}
		used += w
	}
	c.Fields = out
}

func (m *Model) layout(tag string) *rlayout {
	if l, ok := m.layouts[tag]; ok {
		return l
	}
	l := &rlayout{err: unsized{m.show(tag) + " holds itself"}}
	m.layouts[tag] = l
	l.err = m.lay(tag, l)
	return l
}

func (m *Model) lay(tag string, l *rlayout) error {
	c := m.R.Recs[tag]
	if c == nil {
		return unsized{m.show(tag) + " is not defined in what was read"}
	}
	if c.Align {
		return unsized{m.show(tag) + " says its own alignment"}
	}
	pack := m.packs[tag]
	cap := func(a, p int) int {
		if p != 0 && p < a {
			return p
		}
		return a
	}
	at, at86 := 0, 0
	s := Size{0, 1, 0, 1}
	for _, f := range c.Fields {
		if f.Bits != "" {
			return unsized{m.show(tag) + " has a field of bits"}
		}
		z, err := m.SizeOf(f.Type)
		if err != nil {
			return err
		}
		a, a86 := cap(z.A, pack[0]), cap(z.A86, pack[1])
		s.A, s.A86 = max(s.A, a), max(s.A86, a86)
		if c.Union {
			l.at = append(l.at, [2]int{0, 0})
			s.S, s.S86 = max(s.S, z.S), max(s.S86, z.S86)
			continue
		}
		at, at86 = alignUp(at, a), alignUp(at86, a86)
		l.at = append(l.at, [2]int{at, at86})
		at, at86 = at+z.S, at86+z.S86
		s.S, s.S86 = at, at86
	}
	s.S, s.S86 = alignUp(s.S, s.A), alignUp(s.S86, s.A86)
	l.size = s
	return nil
}

// eval is a constant expression's value, the same on both triples or an error.
func (m *Model) eval(e string) (n int, err error) {
	defer func() {
		if x := recover(); x != nil {
			if b, ok := x.(badC); ok {
				err = fmt.Errorf("%s in %q", b.why, e)
				return
			}
			panic(x)
		}
	}()
	x := &evaluator{m: m, r: &Reader{Types: m.R.Types, toks: Lex(nil, e, 0, 0)}}
	n = x.bin(0)
	if x.r.tok() != "" {
		x.r.fail("%q", x.r.tok())
	}
	return n, nil
}

type evaluator struct {
	m *Model
	r *Reader
}

var binOps = []map[string]func(a, b int) int{
	{"|": func(a, b int) int { return a | b }},
	{"&": func(a, b int) int { return a & b }},
	{"<<": func(a, b int) int { return a << b }, ">>": func(a, b int) int { return a >> b }},
	{"+": func(a, b int) int { return a + b }, "-": func(a, b int) int { return a - b }},
	{"*": func(a, b int) int { return a * b }, "/": func(a, b int) int { return a / b }, "%": func(a, b int) int { return a % b }},
}

func (x *evaluator) bin(l int) int {
	if l == len(binOps) {
		return x.unary()
	}
	n := x.bin(l + 1)
	for {
		op := x.r.tok()
		f, ok := binOps[l][op]
		if !ok {
			return n
		}
		x.r.i++
		b := x.bin(l + 1)
		if (op == "/" || op == "%") && b == 0 || (op == "<<" || op == ">>") && (b < 0 || b > 62) {
			x.r.fail("a division by zero")
		}
		n = f(n, b)
	}
}

func (x *evaluator) unary() int {
	r := x.r
	t := r.tok()
	switch {
	case t == "-":
		r.i++
		return -x.unary()
	case t == "sizeof":
		r.i++
		r.want("(")
		s := r.specs()
		p := r.declarator(s)
		r.want(")")
		z, err := x.m.SizeOf(p.Type)
		if err != nil {
			r.fail("%v", err)
		}
		if z.S != z.S86 {
			r.fail("a size that differs between the triples")
		}
		return z.S
	case t == "(":
		// a cast, or a group
		if w := r.at(1); w != "" && (baseWords[w] || r.Types[w] != nil) {
			r.balanced()
			return x.unary()
		}
		r.i++
		n := x.bin(0)
		r.want(")")
		return n
	case t != "" && t[0] >= '0' && t[0] <= '9':
		r.i++
		n, ok := CInt(t)
		if !ok {
			r.fail("%q", t)
		}
		return n
	case t != "" && isWord(t):
		if v, ok := x.m.Value[t]; ok {
			n, err := strconv.Atoi(v)
			if err == nil {
				r.i++
				return n
			}
		}
	}
	r.fail("%q", t)
	return 0
}

// CInt reads a C integer literal.
func CInt(t string) (int, bool) {
	s := strings.TrimRight(strings.ToLower(t), "ul")
	s = strings.TrimSuffix(s, "i64")
	s = strings.TrimSuffix(strings.TrimRight(s, "u"), "ui64")
	if len(s) > 1 && s[0] == '0' && s[1] != 'x' {
		s = "0o" + s[1:]
	}
	n, err := strconv.ParseInt(s, 0, 64)
	return int(n), err == nil
}
