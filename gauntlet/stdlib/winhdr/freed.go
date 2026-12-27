package winhdr

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// WHAT THE HOST ANSWERS IN A BLOCK OF ITS OWN, which a function its page names gives back (winseven-2026-12-26). The block is of the host's type, and a program has the value of it: B = (p, G) is read by ⟦T⟧ : address ⇀ value and freed by G, once, on
// each path where there is one. So F is two things: `F_made`, the prototype, private, whose answer is an address, and F, the target's own, which asks it, reads, and frees. What is read is a function of the type alone:
//
//	a character to its zero     a text
//	n bytes, or n integers      a table of them
//	a record                    its fields, each by its own type (tell)
//	n of one of these           a fold over them, in their order
//
// and what no rule reads, an address whose length nobody says, is not told, and is named where the record is. The reading and the freeing are `held`'s, a person's (targets/win32/held.oro): here is only which is called of what.
//
// A person says, in prose*.tsv: `freed by`, `P G`, that what F answers through P, or itself where P is `-`, is freed by G, `null`, where it is given NULL there, and `also E`, that it is there to free where E too; `good E`, that F did what it is asked where E of its answer r;
// `made`, `P T`, that it is a T where the header has a byte, `many N`, N of them, N an answer, `when Q V`, where parameter Q is V, a declaration F_V each.
// And of a type: `list`, `R N`, that it is the head of N rows at its field R; `text`, `P N`, that its field P is a text of N bytes; `one P`, that its field P is the address of one.

// freed is a block a function answers.
type freed struct {
	i    int    // the parameter it is answered through, or −1
	by   string // what frees it: `mod.G`, and its arguments where it has more, `@` the block
	also string
	null bool   // it is given an address too, and makes the block where that is NULL, as here it is
	at   string // the name its address has
	as   []made
}

// made is what a block holds, where a person says it.
type made struct{ typ, many, param, value string }

// blocks reads a person's sentences of what the function's blocks are.
func (d *decl) blocks() {
	full := d.mod + "." + d.row.Name
	place := func(p, says string) int {
		if p == "-" {
			return -1
		}
		i := d.param(p)
		if i < 0 {
			out("a claim says %s of %s, no parameter of its", says, p)
		}
		return i
	}
	for _, a := range d.m.claimsOf(full, "freed by") {
		a, also, _ := strings.Cut(a, " also ")
		p, by, _ := strings.Cut(a, " ")
		by, null := strings.CutSuffix(by, " null")
		d.freed = append(d.freed, &freed{i: place(p, "freed by"), by: by, also: also, null: null})
	}
	for _, a := range d.m.claimsOf(full, "made") {
		f := strings.Fields(a)
		b := d.block(place(f[0], "made"))
		if b == nil {
			out("a claim says what %s holds, and none who frees it", f[0])
		}
		x := made{typ: f[1]}
		for k := 2; k < len(f); k++ {
			switch {
			case f[k] == "many" && k+1 < len(f):
				x.many, k = f[k+1], k+1
			case f[k] == "when" && k+2 < len(f):
				x.param, x.value, k = f[k+1], f[k+2], k+2
			default:
				out("a claim of what is made is not read: %s", a)
			}
		}
		b.as = append(b.as, x)
	}
	for _, f := range d.freed {
		if f.i >= 0 && len(f.as) == 0 {
			f.as = d.levels(f.i)
		}
	}
}

// levels is what the header says a block holds where another parameter says which: `_When_(level == 1, _Outptr_result_bytebuffer_(*entriesread * sizeof(SHARE_INFO_1)))`, of the parameter, or of the function, `_At_` it.
func (d *decl) levels(i int) (as []made) {
	for n, l := range [][]Ann{d.fn.Params[i].SAL, d.fn.Result.SAL} {
		for _, a := range l {
			g := reLevel.FindStringSubmatch(strings.ReplaceAll(a.Args, " ", ""))
			if a.Name != "_When_" || g == nil || (n == 1) != (g[3] != "") || g[3] != "" && g[3] != d.fn.Params[i].Name || d.param(g[1]) < 0 {
				continue
			}
			as = append(as, made{typ: g[5], many: g[4], param: g[1], value: g[2]})
		}
	}
	return
}

var reLevel = regexp.MustCompile(`^\(*(\w+)\)*(?:&0xffff\))?==(\d+),(?:_At_\((\w+),)?_Outptr_(?:opt_)?result_bytebuffer_\((?:\*(\w+)\*)?sizeof\((\w+)\)\)*$`)

func (d *decl) block(i int) *freed {
	for _, f := range d.freed {
		if f.i == i {
			return f
		}
	}
	return nil
}

// good is when the function did what it was asked, as a term over its answer r: what its page says, or SAL's _Success_, or its type.
func (d *decl) good(res string, rd Dir) string {
	if e, ok := d.m.claim(d.mod+"."+d.row.Name, "good"); ok {
		return regexp.MustCompile(`\br\b`).ReplaceAllString(e, res)
	}
	ret := &d.fn.Result
	switch d.m.classOf(ret.Type).K {
	case cVoid, cPtr:
		return "true"
	}
	if rd.Success != "" {
		return d.success(rd.Success, res)
	}
	for t := ret.Type; t != nil && t.K == KName; t = d.m.R.Types[t.Name] {
		switch t.Name {
		case "HRESULT", "NTSTATUS":
			return res + " >= 0"
		case "BOOL", "BOOLEAN":
			return res + " != 0"
		}
	}
	out("nobody says which of its answers is of a call that did what it was asked")
	return ""
}

// success is SAL's _Success_, `return == 0 || return == 234L`, over the answer's name.
func (d *decl) success(e, res string) string {
	var b strings.Builder
	for _, t := range Lex(nil, e, 0, 0) {
		switch t.S {
		case "return":
			b.WriteString(res)
		case "==", "!=", ">=", "||":
			b.WriteString(" " + t.S + " ")
		default:
			n, err := d.m.eval(t.S)
			if err != nil {
				out("what a call that did what it was asked answers is written %s", e)
			}
			b.WriteString(strconv.Itoa(n))
		}
	}
	if b.String() == res { // `_Success_(return)`, which C asks of a number
		return res + " != 0"
	}
	return b.String()
}

// wrapped is F itself, of the parameters `params` and the domain `where`, over the declaration `name`_made: a declaration for each thing a block may be.
func (d *decl) wrapped(name string, params, where, outs []string, res string, rd Dir) string {
	as := []made{{}}
	for _, f := range d.freed {
		if len(f.as) > 0 && f.as[0].value != "" {
			if len(as) > 1 {
				out("two of its blocks are each one of several things")
			}
			as = f.as
		}
	}
	var b strings.Builder
	var why string
	n := 0
	for _, a := range as {
		var text string
		if w := catch(func() { text = d.wrap(name, a, params, where, outs, res, rd) }); w != "" {
			why = w
			if a.value != "" {
				d.m.note(d.mod, fmt.Sprintf("%s_%s: %s", name, a.value, w))
			}
			continue
		}
		n++
		b.WriteString(text)
	}
	if n == 0 {
		out("%s", why)
	}
	return b.String()
}

func (d *decl) wrap(name string, a made, params, where, outs []string, res string, rd Dir) string {
	good := d.good(res, rd)
	names := func(l []string) (out []string) {
		for _, x := range l {
			n, _, _ := strings.Cut(x, " ∈ ")
			out = append(out, n)
		}
		return
	}
	given, asked := []string{}, names(params)
	for i, p := range params {
		if a.value != "" && asked[i] == d.names[d.must(a.param)] {
			asked[i] = a.value
			continue
		}
		given = append(given, p)
	}
	fold := false
	var sets, vals []string
	for _, o := range outs {
		n, set, _ := strings.Cut(o, " ∈ ")
		var f *freed
		for _, x := range d.freed {
			if x.at == n {
				f = x
			}
		}
		if f == nil {
			sets, vals = append(sets, o), append(vals, n)
			continue
		}
		h := a
		if len(f.as) > 0 && f.as[0].value == "" {
			h = f.as[0]
		} else if len(f.as) == 0 {
			h = made{}
		}
		s, v, many := d.reads(f, h, n, good, outs)
		if many {
			if fold {
				out("two of its blocks are each many")
			}
			fold = true
		}
		sets, vals = append(sets, n+" ∈ "+s), append(vals, v)
		_ = set
	}
	for _, x := range where { // a condition of what is given in its place is the program's no more
		if a.value != "" && regexp.MustCompile(`\b`+d.names[d.must(a.param)]+`\b`).MatchString(x) {
			out("a condition of %s, which is %s here", a.param, a.value)
		}
	}
	if a.value != "" {
		name += "_" + a.value
	}
	if d.m.Hand[d.mod].wrote(name) {
		return ""
	}
	if fold {
		for _, n := range []string{"z", "step"} {
			if d.taken(n) {
				out("a parameter of its is %s", n)
			}
			given = append(given, n)
		}
	}
	made := d.madeName(name, a)
	var b strings.Builder
	b.WriteString("    pub fn " + name + "(" + strings.Join(given, ", ") + ")")
	if !fold {
		b.WriteString(" (" + strings.Join(sets, ", ") + ")")
	}
	if len(where) > 0 {
		b.WriteString(" where " + strings.Join(where, " && "))
	}
	got := names(outs)
	call := made + "(" + strings.Join(asked, ", ") + ")"
	if len(got) == 1 {
		b.WriteString(" { " + got[0] + " = " + call + "; " + vals[0] + " }\n")
	} else {
		b.WriteString(" { (" + strings.Join(got, ", ") + ") = " + call + "; (" + strings.Join(vals, ", ") + ") }\n")
	}
	return b.String()
}

// madeName is the prototype's name: the form's, whatever level it is asked at.
func (d *decl) madeName(name string, a made) string {
	if a.value != "" {
		name = strings.TrimSuffix(name, "_"+a.value)
	}
	return name + "_made"
}

func (d *decl) must(p string) int {
	i := d.param(p)
	if i < 0 {
		out("a claim says when of %s, no parameter of its", p)
	}
	return i
}

// reads is what a block's value is: its set, the term that reads it and frees it, and whether it is many, which a program folds.
func (d *decl) reads(f *freed, h made, at, good string, outs []string) (set, val string, many bool) {
	m := d.m
	var t *Type // what the block holds, one of it
	count, bytes := "", false
	if f.i >= 0 {
		c := m.classOf(d.fn.Params[f.i].Type)
		if c.K != cPtr {
			out("a claim says %s is freed, and it is no address of an address", d.fn.Params[f.i].Name)
		}
		b := m.classOf(c.To)
		for _, a := range d.fn.Params[f.i].SAL {
			if g := reInner.FindStringSubmatch(a.Name); g != nil {
				count, bytes = firstArg(a.Args), g[1] == "bytebuffer" || g[2] == "bcount"
			}
		}
		if b.K != cPtr {
			out("a claim says %s is freed, and what is there is no address", d.fn.Params[f.i].Name)
		}
		t = b.To
	} else {
		c := m.classOf(d.fn.Result.Type)
		if c.K != cPtr {
			out("a claim says its answer is freed, and it is no address")
		}
		t = c.To
	}
	if h.typ != "" && h.typ != "text" && h.typ != "bytes" {
		if t = m.typeOf(h.typ); t == nil {
			out("%s, what a person says it holds, is no type of the headers read", h.typ)
		}
		if m.classOf(t).K == cPtr { // LSA's PLSA_…: what a person names is what is there
			out("%s is an address, and what is there is asked for", h.typ)
		}
		count, bytes = "", false
	}
	if h.many != "" {
		count = "*" + h.many
	}
	free := d.frees(f, h, at)
	when, also := good, "false"
	if f.also != "" {
		also = f.also
	}
	addr := at
	m.ref(d.mod, "held", "")
	one := func(s, read string) (string, string, bool) {
		return "Option(" + s + ")", fmt.Sprintf("held.once(%s, %s, %s, %s, %s)", addr, when, also, read, free), false
	}
	narrow, wide := m.charOf(t)
	if e := m.classOf(t); h.typ == "text" && e.K == cInt && e.Size.S == 1 { // RPC's unsigned char
		narrow = true
	}
	if h.typ == "text" && !narrow && !wide {
		out("a person says it is a text, and it is none")
	}
	if (narrow || wide) && (count == "" || h.typ == "text") && h.typ != "bytes" {
		read := "held.wide"
		if !wide {
			d.letters()
			read = "held.text"
		}
		return one("String", read)
	}
	c := m.classOf(t)
	if c.K == cVoid && h.typ == "bytes" || c.K == cVoid && bytes {
		c = class{K: cInt, Size: word(1)}
	}
	if h.typ == "bytes" && count == "" {
		out("bytes, and nobody says how many")
	}
	n := ""
	if count != "" {
		n = d.many(count, outs)
	}
	if c.K == cInt && c.Size.S == c.Size.S86 && count != "" {
		if k := c.Size.S; k > 1 && !bytes {
			n = strconv.Itoa(k) + " * " + n
		}
		return one("Array(0..255)", "fn(p) { held.table(p, "+n+") }")
	}
	if bytes && h.typ == "" {
		if k := reSizes.FindStringSubmatch(strings.ReplaceAll(count, " ", "")); k == nil {
			out("a table by its bytes")
		} else {
			n = d.many("*"+k[1], outs)
		}
	}
	if c.K == cRec && m.R.Recs[c.Tag] != nil && count == "" {
		if l, ok := m.claim(c.Mod+"."+c.Name, "list"); ok {
			r, c, off, width, past := m.list(d.mod, c, l)
			return "", fmt.Sprintf("held."+map[bool]string{true: "listed", false: "list"}[strings.HasPrefix(past(off), "held.address")]+"(%s, %s, %s, %s, fn(p) { %s }, %s, %s, %s, z, step)", addr, when, also, c, past(off), width, r, free), true
		}
		s, r := m.tell(d.mod, c)
		return one(s, "fn(p) { held.one(p, "+r+") }")
	}
	if count == "" {
		out("one address, or more, and nobody says")
	}
	if c.K == cRec {
		_, r := m.tell(d.mod, c)
		return "", fmt.Sprintf("held.rows(%s, %s, %s, %s, %s, %s, %s, z, step)", addr, when, also, n, m.width(d.mod, c), r, free), true
	}
	if c.K == cPtr { // many addresses, in one block with what is at them
		r := m.at(d.mod, c)
		return "", fmt.Sprintf("held.rows(%s, %s, %s, %s, basetsd.POINTER_BYTES, fn(p) { held.there(p, %s) }, %s, z, step)", addr, when, also, n, r, free), true
	}
	out("it holds what is not read: %s", or(c.Why, or(c.Name, "an address")))
	return
}

var (
	reInner = regexp.MustCompile(`^_Outptr_(?:opt_)?result_((?:byte)?buffer)_(?:all_|to_)?(?:maybenull_)?$|^__deref_(?:opt_)?out_(?:opt_)?([be]count)(?:_full|_part|_all)?(?:_opt)?$`)
	reSizes = regexp.MustCompile(`^\(?\*(\w+)\)?\*sizeof\(\w+\)$`)
)

// at reads what is at an address of a kind that says itself what it is: a text, or one record.
func (m *Model) at(from string, c class) string {
	narrow, wide := m.charOf(c.To)
	switch {
	case narrow:
		return "held.text"
	case wide:
		return "held.wide"
	}
	k := m.classOf(c.To)
	if k.K != cRec || m.R.Recs[k.Tag] == nil {
		out("addresses of what is not read")
	}
	_, r := m.tell(from, k)
	return "fn(a) { held.one(a, " + r + ") }"
}

// typeOf is a type by the name a person writes.
func (m *Model) typeOf(n string) *Type {
	if m.R.Types[n] != nil {
		return &Type{K: KName, Name: n}
	}
	if m.R.Recs["struct "+n] != nil {
		return &Type{K: KTag, Name: "struct " + n}
	}
	return nil
}

// many is how many there are, an expression over what the function answered.
func (d *decl) many(e string, outs []string) string {
	if n, err := d.m.eval(e); err == nil {
		return strconv.Itoa(n)
	}
	deref := strings.TrimPrefix(strings.ReplaceAll(strings.Trim(e, "()"), " ", ""), "*")
	i := d.param(deref)
	if i < 0 {
		out("a count written %s", e)
	}
	n, c := d.names[i], d.cls[i]
	if c.K == cPtr {
		c = d.m.classOf(c.To)
		if s := d.answer(n); slices.ContainsFunc(outs, func(o string) bool { return strings.HasPrefix(o, s+" ∈ ") }) {
			n = s
		} else if !slices.ContainsFunc(d.params, func(p string) bool { return strings.HasPrefix(p, n+" ∈ ") && strings.HasSuffix(p, " inout") }) {
			out("a count the program does not have, %s", e)
		}
	}
	switch {
	case c.K != cInt || c.Size.S > 4 && c.Size.S86 > 4 || c.Size.S != c.Size.S86:
		out("a count of no 32 bits, %s", e)
	case c.Signed:
		return "held.count(" + n + ")"
	}
	return n
}

// stars are how many addresses a type goes through, and whether nothing is said of what is at the last.
func (m *Model) stars(t *Type) (n int, void bool) {
	for c := m.classOf(t); ; c = m.classOf(c.To) {
		if c.K != cPtr && c.K != cHandle {
			return n, c.K == cVoid
		}
		if n++; c.To == nil {
			return n, true
		}
	}
}

// frees is a function that frees a block, G as it is declared private in this module: of an address, or of the address of one.
func (d *decl) frees(f *freed, h made, at string) string {
	g, args, more := strings.Cut(f.by, "(")
	mod, fn, _ := strings.Cut(g, ".")
	if mod == "held" {
		return "fn(p) { ignore(" + g + "(p)) }"
	}
	name := fn
	x := d.m.fd[fn]
	var row Row
	for _, r := range d.m.Fns {
		if r.Name == fn {
			row = r
		}
	}
	if x == nil || x.Fn == nil || row.Facts["dll"] == "" || row.Header != mod {
		out("%s, which frees it, is no function of the headers read", f.by)
	}
	rc := d.m.classOf(x.Fn.Result.Type)
	byRef := false
	made := 0 // the stars of the parameter it was answered through
	if f.i >= 0 {
		made, _ = d.m.stars(d.fn.Params[f.i].Type)
	} else {
		made, _ = d.m.stars(d.fn.Result.Type)
		made++
	}
	if h := d.m.Hand[d.mod]; h == nil || !h.Fns[fn] {
		name = fn + "_block"
		var ps []string
		as := 0
		byRefs := make([]string, len(x.Fn.Params))
		for i, p := range x.Fn.Params {
			n := fmt.Sprintf("a%d", i+1)
			byRefs[i] = n
			switch c := d.m.classOf(p.Type); c.K {
			case cInt:
				ps = append(ps, n+" ∈ "+d.m.intSet(d.mod, c))
				as += max86(c.Size.S86)
			case cPtr, cHandle:
				as += 4
				n1, void := d.m.stars(p.Type)
				if n1 == made || n1 == 2 && void { // it is given what the call was given
					byRef = true
					byRefs[i] = "&" + n
					ps = append(ps, n+" ∈ "+d.m.ref(d.mod, "basetsd", "ULONG_PTR")+" inout")
					break
				}
				ps = append(ps, n+" ∈ ptr")
			default:
				out("%s, which frees it, is given what is not read", fn)
			}
		}
		if e := row.Facts["x86"]; e != strconv.Itoa(as) && e != "c" {
			out("%s, which frees it, is given %d bytes here and %s to the 32-bit library", fn, as, e)
		}
		conv := " " + x.Fn.Conv
		if x.Fn.Conv != "stdcall" {
			conv = ""
		}
		kind, r := "stmt", "()"
		if rc.K == cInt {
			kind, r = "expr", "(r ∈ "+d.m.intSet(d.mod, rc)+")"
		} else if rc.K != cVoid {
			kind, r = "expr", "(r ∈ ptr)"
		}
		call := fn
		if byRef {
			call += "(" + strings.Join(byRefs, ", ") + ")"
		}
		d.m.set(d.mod, name, "    fn "+name+"("+strings.Join(ps, ", ")+") "+r+" { host "+kind+" call "+call+conv+" lib \""+row.Facts["dll"]+"\" }\n")
	}
	with := "p"
	if byRef {
		with = "q"
	}
	if more {
		var as []string
		for _, a := range strings.Split(strings.TrimSuffix(args, ")"), ",") {
			switch a = strings.TrimSpace(a); {
			case a == "@":
				a = map[bool]string{true: "q", false: "p"}[byRef]
			case a[0] >= '0' && a[0] <= '9':
			case h.param != "" && a == h.param: // the level asked for
				a = h.value
			default:
				a = d.many(a, d.outs)
			}
			as = append(as, a)
		}
		with = strings.Join(as, ", ")
	}
	call := name + "(" + with + ")"
	if rc.K != cVoid {
		call = "ignore(" + call + ")"
	}
	if byRef {
		return "fn(_) { var q := " + at + "; " + call + " }"
	}
	return "fn(p) { " + call + " }"
}

// width is how many bytes a record has, on each member.
func (m *Model) width(from string, c class) string {
	z, err := m.SizeOf(&Type{K: KTag, Name: c.Tag})
	if err != nil {
		out("%v", err)
	}
	m.asks(c, fmt.Sprintf("sizeof(%s) == %%d", m.cname(c)), [2]int{z.S, z.S86})
	return m.both(from, [2]int{z.S, z.S86})
}

// both writes a number that has one value on each member: a + b·POINTER_BYTES.
func (m *Model) both(from string, n [2]int) string {
	if n[0] == n[1] {
		return strconv.Itoa(n[0])
	}
	if (n[0]-n[1])%4 != 0 {
		out("a length of %d bytes, and of %d on i686", n[0], n[1])
	}
	b := (n[0] - n[1]) / 4
	s := fmt.Sprintf("%d * %s", b, m.ref(from, "basetsd", "POINTER_BYTES"))
	if b == 1 {
		s = m.ref(from, "basetsd", "POINTER_BYTES")
	}
	if a := n[0] - 8*b; a != 0 {
		s += fmt.Sprintf(" + %d", a)
	}
	return s
}

// Asked is what clang is asked of a length or a place that no layout of ours holds.
type Asked struct {
	Mod, Name, C string // `offsetof(T, F) == %d`
	Is           [2]int // on x86_64 and i686
}

func (m *Model) asks(c class, e string, is [2]int) {
	a := Asked{c.Mod, c.Name, e, is}
	if !slices.Contains(m.Asks, a) {
		m.Asks = append(m.Asks, a)
	}
}

// cname is a record as C names it.
func (m *Model) cname(c class) string {
	if n := m.named[c.Tag]; n != "" {
		return n
	}
	return c.Tag
}

// list is how a head says its rows: what reads one, how many there are, where the first is, and how wide each is.
func (m *Model) list(from string, c class, says string) (read, count string, off [2]int, width string, past func([2]int) string) {
	rows, n, _ := strings.Cut(says, " ")
	rec, l := m.R.Recs[c.Tag], m.layout(c.Tag)
	if m.differs[c.Tag] {
		out("%s: it differs between x86_64 and i686", c.Name)
	}
	if l.err != nil {
		out("%v", l.err)
	}
	fr := slices.IndexFunc(rec.Fields, func(f Param) bool { return f.Name == rows })
	fn := slices.IndexFunc(rec.Fields, func(f Param) bool { return f.Name == n })
	if fr < 0 || fn < 0 {
		out("a claim says %s is a list of %s, and it has no such fields", c.Name, says)
	}
	if k := m.classOf(rec.Fields[fn].Type); k.K != cInt || k.Size.S != 4 {
		out("a list whose count is of no 32 bits")
	}
	m.asks(c, fmt.Sprintf("__builtin_offsetof(%s, %s) == %%d", m.cname(c), n), l.at[fn])
	m.asks(c, fmt.Sprintf("__builtin_offsetof(%s, %s) == %%d", m.cname(c), rows), l.at[fr])
	count = "fn(p) { held.number(held.past(p, " + m.both(from, l.at[fn]) + ")) }"
	k := m.classOf(rec.Fields[fr].Type)
	past = func(at [2]int) string { return "held.past(p, " + m.both(from, at) + ")" }
	if k.K == cPtr {
		past = func(at [2]int) string { return "held.address(held.past(p, " + m.both(from, at) + "))" }
	} else if k.K != cArray {
		out("a list whose rows are at no address and in no table")
	}
	e := m.classOf(k.To)
	switch e.K {
	case cRec:
		_, read = m.tell(from, e)
		return read, count, l.at[fr], m.width(from, e), past
	case cPtr:
		return "fn(p) { held.there(p, " + m.at(from, e) + ") }", count, l.at[fr], m.ref(from, "basetsd", "POINTER_BYTES"), past
	case cHandle:
		if e.Name == "PSID" {
			return "fn(p) { held.there(p, held.sid) }", count, l.at[fr], m.ref(from, "basetsd", "POINTER_BYTES"), past
		}
	case cInt:
		if e.Size.S == 4 && !e.Signed {
			return "held.number", count, l.at[fr], "4", past
		}
	}
	out("a list of %s", or(e.Name, "what is not read"))
	return
}

// blockOwns says a field of a handle's type is an address in the block and no handle: PSID, which a person names a handle where a function takes one.
func (m *Model) blockOwns(t *Type) bool {
	for t != nil && t.K == KName {
		if mod := m.mod[t.Name]; mod != "" {
			if _, ok := m.claim(mod+"."+t.Name, "handle"); ok {
				return true
			}
		}
		if reHandle.MatchString(t.Name) {
			return false
		}
		t = m.R.Types[t.Name]
	}
	if t != nil && t.K == KPtr {
		p := m.classOf(t.To)
		return !(p.K == cRec && m.R.Recs[p.Tag] != nil && m.opaque(p.Tag)) // but DECLARE_HANDLE's
	}
	return false
}

// tells says a record has a field that is an address in its block, or whose record has.
func (m *Model) tells(tag string, deep int) bool {
	c := m.R.Recs[tag]
	if c == nil || deep > 8 {
		return false
	}
	for _, f := range c.Fields {
		k := m.classOf(f.Type)
		for k.K == cArray && k.To != nil {
			k = m.classOf(k.To)
		}
		switch k.K {
		case cPtr, cCOM, cFunc:
			if !reserved(f.Name) || k.K != cPtr {
				return true
			}
		case cHandle:
			if m.blockOwns(f.Type) {
				return true
			}
		case cRec:
			if m.tells(k.Tag, deep+1) {
				return true
			}
		}
		if m.address(tag, f.Name) {
			return true
		}
	}
	return false
}

// tell declares how one record of a block is read, in the module of its header, and is its value's set and the function that reads it, as module `from` names them. A record with no address in it is C's own, copied.
// Another is read as it lies, `T_raw`, whose addresses are integers and which clang holds to the header's, and told as `T_told`: each address the text or the bytes that are there, `'none` where it is NULL, and what is not told is said above it.
func (m *Model) tell(from string, c class) (set, read string) {
	if c.Mod == "" || c.Mod == "c" || !identifier(c.Mod) {
		out("%s: it is of a header that is no module", c.Name)
	}
	read = c.Name + "_read"
	key := c.Mod + "." + c.Name
	if !m.tells(c.Tag, 0) {
		r := m.record(c)
		if r.why != "" {
			out("%s: %s", c.Name, r.why)
		}
		m.set(c.Mod, read, "    fn "+c.Name+"_at(p ∈ ptr) (e ∈ "+c.Name+") { host stmt call RtlMoveMemory(&e, p, size(e)) stdcall lib \"kernel32\" }\n    pub fn "+read+"(p ∈ ptr) ("+c.Name+") { "+c.Name+"_at(p) }\n")
		return m.ref(from, c.Mod, c.Name), m.ref(from, c.Mod, read)
	}
	set = c.Name + "_told"
	why, done := m.told[key]
	if !done {
		m.told[key] = c.Name + ": it holds itself"
		why = catch(func() { m.tellRecord(c) })
		m.told[key] = why
	}
	if why != "" {
		out("%s", why)
	}
	return m.ref(from, c.Mod, set), m.ref(from, c.Mod, read)
}

func (m *Model) tellRecord(c class) {
	l := m.layout(c.Tag)
	switch {
	case m.differs[c.Tag]:
		out("%s: it differs between x86_64 and i686", c.Name)
	case l.err != nil:
		out("%v", l.err)
	}
	raw := class{K: cRec, Mod: c.Mod, Name: c.Name + "_raw", Tag: c.Tag}
	key := raw.Mod + "." + raw.Name
	m.CPath[key], m.CName[key] = map[string]string{}, m.cname(c)
	var fs []tale
	var layout string
	if why := catch(func() {
		fs = m.tale(raw, c, [2]int{0, 0}, "", "", map[string]bool{})
		layout = m.layoutText(raw, lying(fs), l)
	}); why != "" {
		delete(m.CName, key)
		out("%s: %s", c.Name, strings.TrimPrefix(why, c.Name+": "))
	}
	text, val, not := m.told1(c, fs)
	if text == "" {
		delete(m.CName, key)
		out("%s: every field of it is an address of what is not said", c.Name)
	}
	if len(not) > 0 {
		text = "    // " + c.Name + "_told has not " + strings.Join(not, ", ") + ": an address, and nobody said of what\n" + text
	}
	if strings.Contains(val, "held.") {
		m.ref(c.Mod, "held", "")
	}
	text += layout
	text += "    fn " + c.Name + "_at(p ∈ ptr) (e ∈ " + raw.Name + ") { host stmt call RtlMoveMemory(&e, p, size(e)) stdcall lib \"kernel32\" }\n"
	text += "    pub fn " + c.Name + "_read(p ∈ ptr) (" + c.Name + "_told) { e = " + c.Name + "_at(p); " + c.Name + "_tell(e) }\n"
	text += "    pub fn " + c.Name + "_tell(e ∈ " + raw.Name + ") (" + c.Name + "_told) { " + val + " }\n"
	m.set(c.Mod, c.Name+"_told", text)
}

// tale is a field of a record as it lies and as it is told: `leaf` its place, where it is one, set and val what is told of it, or kids where it is a record that has an address in it and none of it is told.
type tale struct {
	leaf
	name, set, val string
	not            string // a field not told, by its path
	kids           []tale // of a record nothing of which is told
}

// lying are the fields in their order, a record's own in its place.
func lying(fs []tale) (ls []leaf) {
	for _, f := range fs {
		if f.kids != nil {
			ls = append(ls, lying(f.kids)...)
			continue
		}
		ls = append(ls, f.leaf)
	}
	return
}

// told1 is the set a record is told in, and its value over e; and the fields not told.
func (m *Model) told1(c class, fs []tale) (text, val string, not []string) {
	var sets, vals []string
	for _, f := range fs {
		set, v := f.set, f.val
		if f.kids != nil { // a record nothing of which is told: its fields lie here
			not = append(not, f.name)
			continue
		}
		if f.not != "" {
			not = append(not, f.not)
		}
		if set == "" {
			continue
		}
		sets, vals = append(sets, f.name+" ∈ "+set), append(vals, f.name+" : "+v)
	}
	if len(sets) == 0 {
		return "", "", not
	}
	return "    pub set " + c.Name + "_told = record { " + strings.Join(sets, ", ") + " }\n", "record { " + strings.Join(vals, ", ") + " }", not
}

// toldOf declares a record's told set, whole, where a record that holds it needs it.
func (m *Model) toldOf(c class) (set, read string, ok bool) {
	ok = catch(func() { set, read = m.tell(c.Mod, c) }) == ""
	return
}

// tale reads the fields of record c, which lies at base in the record `in`, whose own names begin with prefix and which C reaches by path.
func (m *Model) tale(in, c class, base [2]int, prefix, path string, seen map[string]bool) (fs []tale) {
	rec, l := m.R.Recs[c.Tag], m.layout(c.Tag)
	if rec == nil {
		out("no header read defines %s", c.Name)
	}
	if l.err != nil {
		out("%v", l.err)
	}
	full := c.Mod + "." + c.Name
	said := func(says, f string) (string, bool) {
		for _, a := range m.claimsOf(full, says) {
			if n, rest, _ := strings.Cut(a, " "); n == f {
				return rest, true
			}
		}
		return "", false
	}
	sizeField := ""
	if a, ok := m.claim(full, "size"); ok {
		sizeField = a
	}
	paths := m.CPath[in.Mod+"."+in.Name]
	ours := func(ls []leaf) { // the fields a union is read as
		for _, x := range ls {
			n, set, _ := strings.Cut(x.text, " ∈ ")
			fs = append(fs, tale{leaf: x, name: strings.TrimPrefix(n, prefix), set: set, val: "e." + n})
		}
	}
	word := m.ref(in.Mod, "basetsd", "ULONG_PTR")
	for i, f := range rec.Fields {
		at := plusAt(base, l.at[i])
		z, err := m.SizeOf(f.Type)
		if err != nil {
			out("%v", err)
		}
		k := m.classOf(f.Type)
		if f.Name == "" {
			inner := m.R.Recs[k.Tag]
			if k.K != cRec || inner == nil {
				out("it has a field with no name")
			}
			if inner.Union {
				ours(m.union(in, inner, z, at, "raw", seen, "", path))
			} else {
				fs = append(fs, m.tale(in, k, at, prefix, path, seen)...)
			}
			continue
		}
		own := binder(f.Name)
		name := prefix + own
		if seen[name] {
			out("two of its fields are %s", name)
		}
		seen[name] = true
		paths[name] = path + f.Name
		e := "e." + name
		lie := func(set string) leaf { return leaf{name + " ∈ " + set, name, z, at, f.Held} }
		add := func(raw, set, val string) { fs = append(fs, tale{leaf: lie(raw), name: own, set: set, val: val}) }
		hide := func() { fs = append(fs, tale{leaf: lie(word), not: path + f.Name}) }
		switch k.K {
		case cInt:
			set := m.intSet(in.Mod, k)
			if f.Name == sizeField || i == 0 && sizeNamed[f.Name] && z.S == 4 {
				fs = append(fs, tale{leaf: leaf{"", name + " ∈ " + set + " = size", z, at, ""}})
				continue
			}
			if m.address(c.Tag, f.Name) {
				fs = append(fs, tale{leaf: lie(set), not: path + f.Name})
				continue
			}
			add(set, set, e)
		case cHandle:
			if !m.blockOwns(f.Type) {
				set := "Option(" + m.ref(in.Mod, k.Mod, k.Name) + ")"
				add(set, set, e)
			} else if k.Name == "PSID" {
				add(word, "Option(Array(0..255))", "held.sid("+e+")")
			} else {
				hide()
			}
		case cRec:
			u := m.R.Recs[k.Tag]
			if h := m.Hand[k.Mod]; u != nil && u.Union && (h == nil || h.Sets[k.Name] == "") {
				ours(m.union(in, u, z, at, "raw", seen, name, path+f.Name+"."))
				continue
			}
			if m.named[k.Tag] == "" && u != nil && strings.HasPrefix(k.Tag, "struct ") && k.Tag[7] <= '9' {
				out("its field %s is a struct of no name", f.Name)
			}
			if u != nil && m.tells(k.Tag, 0) {
				if set, read, ok := m.toldOf(k); ok {
					base := func(s, end string) string { return strings.TrimSuffix(s, end) }
					if k.Mod != in.Mod {
						m.ref(in.Mod, k.Mod, k.Name+"_raw")
						set = m.ref(in.Mod, k.Mod, k.Name+"_told")
						read = m.ref(in.Mod, k.Mod, k.Name+"_read")
					}
					add(base(set, "_told")+"_raw", set, base(read, "_read")+"_tell("+e+")")
					continue
				}
				kids := m.tale(in, k, at, name+"_", path+f.Name+".", seen)
				fs = append(fs, tale{name: own, kids: kids})
				continue
			}
			r := m.record(k)
			if r.why != "" && u != nil { // a struct that is one table, an IPv6 address: the table
				var ls []leaf
				if l := m.layout(k.Tag); l.err == nil && !m.differs[k.Tag] && catch(func() { ls = m.leaves(in, u, l, at, "raw", map[string]bool{}, path+f.Name+".") }) == "" && len(ls) == 1 && strings.HasSuffix(ls[0].text, " ∈ Array(0..255)") {
					x := ls[0]
					x.text, x.repr = name+" ∈ Array(0..255)", name+x.repr[strings.Index(x.repr, "["):]
					paths[name] = path + f.Name
					fs = append(fs, tale{leaf: x, name: own, set: "Array(0..255)", val: e})
					continue
				}
			}
			if r.why != "" {
				out("its field %s is a %s: %s", f.Name, k.Name, r.why)
			}
			set := m.ref(in.Mod, k.Mod, k.Name)
			add(set, set, e)
		case cArray:
			el := m.classOf(k.To)
			n, err := m.eval(f.Type.arrayLen(m.R))
			if err != nil {
				out("its field %s has %v elements", f.Name, err)
			}
			if i == len(rec.Fields)-1 && n <= 1 {
				out("its last field, %s, is as long as the rest of it", f.Name)
			}
			cell := m.cellOf(el)
			if el.K == cRec && m.mayPoint(el.Tag, 0, true) {
				cell = 0
			}
			if cell == 0 {
				out("its field %s is an array of %s, and only bytes are held inside a record", f.Name, or(el.Name, "what is no byte"))
			}
			fs = append(fs, tale{leaf: leaf{name + " ∈ Array(0..255)", fmt.Sprintf("%s[%d]", name, n*cell), Size{z.S, 1, z.S86, 1}, at, ""}, name: own, set: "Array(0..255)", val: e})
		case cCOM, cFunc:
			hide()
		case cPtr:
			if reserved(f.Name) {
				fs = append(fs, tale{leaf: leaf{"", name + " ∈ ptr = 0", z, at, ""}})
				continue
			}
			set, val := m.there(c, rec, f, k, said, in.Mod, prefix)
			if set == "" {
				hide()
				continue
			}
			add(word, set, val)
		case cFloat:
			set := m.ref(in.Mod, k.Mod, k.Name)
			add(set, set, e)
		default:
			out("its field %s is %s", f.Name, or(k.Why, "of a type not read"))
		}
	}
	return fs
}

// there is what a field that is an address is told as, or nothing where neither the header nor a person says what is there.
func (m *Model) there(c class, rec *Rec, f Param, k class, said func(string, string) (string, bool), from, prefix string) (set, val string) {
	e := "e." + prefix + binder(f.Name)
	count, bytes, z := fieldSize(f.SAL)
	var fd Dir
	fd.Read(k.SAL)
	fd.Read(f.SAL)
	narrow, wide := m.charOf(k.To)
	to := m.classOf(k.To)
	by, text := said("text", f.Name)
	field := func(n string) string { // a count beside it, of 32 bits at most
		for _, x := range rec.Fields {
			if q := m.classOf(x.Type); x.Name == n && q.K == cInt && !q.Signed && q.Size.S <= 4 {
				return "e." + prefix + binder(n)
			}
		}
		return ""
	}
	if narrow || wide {
		switch {
		case text && by != "":
			if v := field(by); v != "" {
				return "Option(String)", map[bool]string{true: "held.units(", false: "held.letters("}[wide] + e + ", " + v + ")"
			}
			return
		case text || count == "" && !fd.ZZ && (fd.Z || z):
			return "Option(String)", map[bool]string{true: "held.wide(", false: "held.text("}[wide] + e + ")"
		}
	}
	if by, ok := said("bytes", f.Name); ok {
		count, bytes = by, true
	}
	if count != "" {
		if v := field(count); v != "" && (to.K == cInt && to.Size.S == to.Size.S86 || to.K == cVoid && bytes) {
			if !bytes && to.Size.S > 1 {
				v = strconv.Itoa(to.Size.S) + " * " + v
			}
			return "Option(Array(0..255))", "held.table(" + e + ", " + v + ")"
		}
		return
	}
	if _, ok := said("one", f.Name); ok && to.K == cRec {
		s, r := m.tell(from, to)
		return "Option(" + s + ")", "held.one(" + e + ", " + r + ")"
	}
	return
}

var reFieldSize = regexp.MustCompile(`^_Field_size_(bytes_)?(?:full_)?(?:opt_)?$`)

// fieldSize is what SAL says of how many a field's address has: `_Field_size_bytes_(cb)`.
func fieldSize(as []Ann) (count string, bytes, z bool) {
	for _, a := range as {
		if a.Name == "_Field_z_" {
			z = true
		}
		if g := reFieldSize.FindStringSubmatch(a.Name); g != nil {
			count, bytes = firstArg(a.Args), g[1] != ""
		}
	}
	return
}

func (m *Model) note(mod, s string) {
	if !slices.Contains(m.notes[mod], s) {
		m.notes[mod] = append(m.notes[mod], s)
	}
}

// TypesSaid are the types a person says a block holds.
func TypesSaid(claims []Claim) map[string]bool {
	asked := map[string]bool{}
	for _, c := range claims {
		if f := strings.Fields(c.Arg); c.Says == "made" && len(f) > 1 {
			asked[f[1]] = true
		}
	}
	return asked
}
