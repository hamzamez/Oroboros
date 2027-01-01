package winhdr

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// decl is a function being drafted.
type decl struct {
	instead map[int]bool // the parameters a person said the SAL of in the header\'s place
	m       *Model
	mod     string
	row     Row
	fn      *Fn
	names   []string // a parameter's, by its place
	dirs    []Dir
	cls     []class
	forced  map[int]bool // cells a count reads, given though SAL lets them be left out
	folded  map[int]int  // a count that is len(its table)

	params, args, where, ensure, outs []string
	plain                             bool
	bytes86                           int
	buffer                            bool

	strOpt []string // strings that may be left out
	recOpt []int    // records and cells that may be
	tabOpt []int    // tables that may be

	form  string       // what a form's name has after the function's
	gone  map[int]bool // the tables a form leaves out, NULL where they stood
	freed []*freed     // the blocks of the host's it answers (freed.go)

	none map[int]bool // the tables no program can make, which may be NULL and whose count was to be their length
}

// unfold is a table that is NULL in every form, its count then a parameter and 0.
type unfold int

// parameters drafts each parameter, or answers the table whose count must be given for itself.
func (d *decl) parameters() (t int) {
	t = -1
	defer func() {
		if r := recover(); r != nil {
			u, ok := r.(unfold)
			if !ok {
				panic(r)
			}
			t = int(u)
		}
	}()
	for i := range d.cls {
		d.parameter(i)
	}
	return
}

// Draft drafts every function. What it says is then in Files and Left.
func (m *Model) Draft() {
	have := map[string]bool{}
	for _, r := range m.Fns {
		have[r.Name] = true
	}
	var twins, first, methods []Row
	for _, r := range m.Fns {
		if m.left[r.Header] == nil {
			m.left[r.Header] = map[string]string{}
		}
		if h := m.Hand[r.Header]; h != nil && h.Fns[r.Name] {
			continue
		}
		if r.Kind == "method" {
			methods = append(methods, r)
			continue
		}
		if a, ok := strings.CutSuffix(r.Name, "W"); ok && have[a+"A"] {
			twins = append(twins, r)
			continue
		}
		first = append(first, r)
	}
	m.draftAll(first)
	// THE W OF AN A THAT IS DECLARED says nothing more, but in gdi32, whose A functions do not take the UTF-8 a program's manifest promises (ADR 0091), be it a text, a character's number or a name in a record; and where a
	// page says as much of one, or that A takes less: `apart`
	done := map[string]bool{}
	for mod, h := range m.Hand {
		for f := range h.Fns {
			done[mod+"."+f] = true
		}
	}
	for mod, fs := range m.ok {
		for _, f := range fs {
			done[mod+"."+f] = true
		}
	}
	var alone []Row
	for _, r := range twins {
		_, apart := m.claim(r.Header+"."+r.Name, "apart") // `code page`, or `less`
		if done[r.Header+"."+strings.TrimSuffix(r.Name, "W")+"A"] && !apart && r.Facts["dll"] != "gdi32" {
			m.left[r.Header][r.Name] = whyTwin
			continue
		}
		alone = append(alone, r)
	}
	m.draftAll(alone)
	m.draftAll(methods)
	m.heads()
}

// draftAll drafts functions together: what one gives a record to hold is known before any is written.
func (m *Model) draftAll(rows []Row) {
	var ds []*decl
	for _, r := range rows {
		d := &decl{m: m, mod: r.Header, row: r, forced: map[int]bool{}, folded: map[int]int{}}
		if why := catch(d.read); why != "" {
			m.left[r.Header][r.Name] = why
			continue
		}
		ds = append(ds, d)
	}
	for _, d := range ds {
		for i, c := range d.cls {
			p := c
			if c.K == cPtr {
				p = m.classOf(c.To)
			}
			if p.K == cRec && !(c.K == cPtr && !d.dirs[i].In) {
				m.use(p.Tag)
			}
		}
	}
	for _, d := range ds {
		var text string
		if why := catch(func() { text = d.draft() }); why != "" {
			m.left[d.mod][d.row.Name] = why
			continue
		}
		if a, ok := strings.CutSuffix(d.row.Name, "A"); ok && d.row.Facts["dll"] == "gdi32" && m.fd[a+"W"] != nil && gdiText.MatchString(d.row.Text) {
			text = "    // its text is read in the system's code page and not as UTF-8, or written so: " + a + "W has any\n" + text
		}
		m.fns[d.mod] = append(m.fns[d.mod], text)
		m.ok[d.mod] = append(m.ok[d.mod], d.row.Name)
	}
}

// gdiText finds a text among the parameters of one of gdi32's A functions.
var gdiText = regexp.MustCompile(`\bLPC?STR\b`)

const whyFails = "it answers a handle, and nobody says what it answers where it fails"

const whyTwin = "the UTF-16 form of a function whose other form, A, is declared: a program's text is UTF-8, which is what A takes in it (ADR 0091)"

// read takes the prototype apart.
func (d *decl) read() {
	x := d.m.fd[d.row.symbol()]
	no := d.row.Facts["no"]
	if ds, ok := strings.CutPrefix(no, "it is in several DLLs, "); ok { // a person says which, by its page
		if a, ok := d.m.claim(d.mod+"."+d.row.Name, "dll"); ok && slices.ContainsFunc(strings.Split(ds, " and "), func(f string) bool { return libOf(f) == a }) {
			no = ""
		}
	}
	switch {
	case x == nil || x.Fn == nil:
		out("its prototype is not read")
	case no != "":
		out("%s", no)
	case !isModule(d.mod):
		out("its header's name is no module's")
	case d.row.Facts["x86"] == "none":
		out("only x86_64 has it, and a module here is of both")
	}
	if n := d.row.Facts["other"]; n != "" {
		out("its %s is not the one another header has by that name", n)
	}
	if a, ok := d.m.claim(d.mod+"."+d.row.Name, "left"); ok { // a person read why
		out("%s", a)
	}
	d.fn = x.Fn
	if d.fn.Variadic {
		out("it takes any number of arguments")
	}
	d.kinds()
	taken := map[string]bool{}
	said := map[int][]Ann{}   // SAL a person says where the header has none: `lppe _Inout_`
	instead := map[int]bool{} // and SAL a person says in the header's place
	for _, says := range []string{"sal", "is"} {
		for _, a := range d.m.claimsOf(d.mod+"."+d.row.Name, says) {
			n, sal, _ := strings.Cut(a, " ")
			i := d.param(n)
			if i < 0 {
				out("a claim of SAL is of %s, no parameter of its", n)
			}
			r := &Reader{Types: map[string]*Type{}, toks: Lex(nil, sal, 0, 0)}
			for r.tok() != "" {
				said[i] = append(said[i], r.annotation())
			}
			instead[i] = says == "is"
		}
	}
	d.instead = instead
	d.blocks()
	for i, p := range d.fn.Params {
		n := binder(p.Name)
		if n == "" {
			n = fmt.Sprintf("a%d", i+1)
		}
		for taken[n] {
			n += "_"
		}
		taken[n] = true
		d.names = append(d.names, n)
		c := d.m.classOf(p.Type)
		var dir, td Dir
		if !instead[i] {
			dir.Read(p.SAL)
			td.Read(c.SAL)
		}
		dir.Read(said[i])
		explicit := dir.In || dir.Out
		dir.Z, dir.ZZ, dir.Opt = dir.Z || td.Z, dir.ZZ || td.ZZ, dir.Opt || td.Opt
		if !explicit {
			dir.In, dir.Out = td.In, td.Out
		}
		dir.Other = append(dir.Other, td.Other...)
		if c.K == cArray { // `const FLOAT Color[4]`, which C passes as an address: of as many as it says, and not of one
			if !dir.Counted && !instead[i] {
				dir.Counted, dir.Count = true, c.Len
			}
			c = class{K: cPtr, To: c.To}
		}
		if c.table != nil && (dir.Counted || instead[i]) {
			c = *c.table
		}
		if c.K == cPtr && !dir.In && !dir.Out && isConst(d.m, c.To) {
			dir.In = true
		}
		d.dirs, d.cls = append(d.dirs, dir), append(d.cls, d.object(c))
	}
	// what the counts read
	uses := map[int]int{}
	tables := map[int]int{}
	for i, dir := range d.dirs {
		if !dir.Counted {
			continue
		}
		for _, t := range Lex(nil, dir.Count, 0, 0) {
			if k := d.param(t.S); k >= 0 {
				uses[k]++
				if d.cls[k].K == cPtr {
					d.forced[k] = true
				}
			}
		}
		if to := d.cls[i].To; to != nil && !dir.Bytes {
			if p := d.m.classOf(to); d.cell(p) > 1 && !d.structs(dir, p) { // its count is of values, and its length of bytes
				continue
			}
		}
		if k := d.param(dir.Count); k >= 0 && d.cls[k].K == cInt && d.cls[k].Size.S == d.cls[k].Size.S86 && !d.dirs[k].Reserved && d.dirs[k].Lo == "" {
			tables[k] = i
		}
	}
	for k, i := range tables {
		if uses[k] == 1 {
			d.folded[k] = i
		}
	}
}

// kinds puts a kind of its own where the header says HANDLE and a person that a function of its own ends it: `kind P K`, of the answer where P is `-`, and of what P points at where it points at one. K is a name of the module's, or `mod.K`.
func (d *decl) kinds() {
	said := d.m.claimsOf(d.mod+"."+d.row.Name, "kind")
	if len(said) == 0 {
		return
	}
	fn := *d.fn
	fn.Params, d.fn = slices.Clone(fn.Params), &fn
	for _, a := range said {
		p, k, _ := strings.Cut(a, " ")
		mod, name := kindOf(d.mod, k)
		d.m.ownKind(mod, name)
		at := &fn.Result
		if p != "-" {
			i := d.param(p)
			if i < 0 {
				out("a claim says what kind %s is of, no parameter of its", p)
			}
			at = &fn.Params[i]
		}
		is := &Type{K: KName, Name: ofKind + mod + "." + name}
		switch c := d.m.classOf(at.Type); {
		case c.K == cHandle:
			at.Type = is
		case c.K == cPtr && d.m.classOf(c.To).K == cHandle:
			at.Type = &Type{K: KPtr, To: is}
		default:
			out("a claim says %s is of a kind, and it is no handle", p)
		}
	}
}

// kindOf reads the name of a kind, one of module mod's own or `mod.K`.
func kindOf(mod, k string) (string, string) {
	if of, name, far := strings.Cut(k, "."); far {
		return of, name
	}
	return mod, k
}

// ownKind declares a kind of handle, and what a person says it is one of, `K sub S`: a change notification is something to wait for, and no HANDLE. S's functions take it, and K's ender takes nothing else that is an S.
func (m *Model) ownKind(mod, name string) {
	text := "    pub set " + name + " = host \"" + name + "__*\"\n"
	for _, s := range m.claimsOf(mod+"."+name, "sub") {
		of, sup := kindOf(mod, s)
		if m.Hand[of] == nil || m.Hand[of].Sets[sup] == "" {
			m.handle(of, sup, sup+"__*")
		}
		if of != mod {
			sup = "`windows/" + of + "`." + sup
		}
		text += "    axiom " + name + " ⊆ " + sup + "\n"
	}
	m.set(mod, name, text)
}

func isConst(m *Model, t *Type) bool {
	for t != nil {
		if t.Const {
			return true
		}
		if t.K != KName {
			return false
		}
		t = m.R.Types[t.Name]
	}
	return false
}

func (d *decl) param(n string) int {
	if k, err := strconv.Atoi(strings.TrimPrefix(n, "#")); err == nil && n[0] == '#' && k <= len(d.fn.Params) { // one the header does not name, by its place
		return k - 1
	}
	for i, p := range d.fn.Params {
		if p.Name == n && n != "" {
			return i
		}
	}
	return -1
}

func (d *decl) arg(a string)           { d.args = append(d.args, a) }
func (d *decl) add(name, set string)   { d.params = append(d.params, name+" ∈ "+set) }
func (d *decl) say(f string, a ...any) { d.where = append(d.where, fmt.Sprintf(f, a...)) }

func max86(n int) int { return alignUp(n, 4) }

// without is the function's declaration with NULL where some of its tables stood.
func (d *decl) without(form string, gone ...int) string {
	if d.m.Hand[d.mod].wrote(d.row.Name + form) {
		return ""
	}
	e := &decl{m: d.m, mod: d.mod, row: d.row, fn: d.fn, names: d.names, dirs: d.dirs, cls: d.cls, forced: d.forced, folded: d.folded, form: form, gone: map[int]bool{}, freed: d.freed}
	for _, i := range gone {
		e.gone[i] = true
	}
	return e.draft()
}

// draft is the function's declaration, and its forms with what may be left out.
func (d *decl) draft() string {
	d.plain = true
	ret := &d.fn.Result
	rc := d.m.classOf(ret.Type)
	if t := d.parameters(); t >= 0 {
		e := &decl{m: d.m, mod: d.mod, row: d.row, fn: d.fn, names: d.names, dirs: d.dirs, cls: d.cls, forced: d.forced, folded: map[int]int{}, form: d.form, gone: d.gone, none: map[int]bool{t: true}, freed: d.freed}
		for k, of := range d.folded {
			if of != t {
				e.folded[k] = of
			}
		}
		for i := range d.none {
			e.none[i] = true
		}
		return e.draft()
	}
	// a result
	res := "r"
	for d.param(res) >= 0 {
		res += "_"
	}
	var rd Dir
	rd.Read(rc.SAL)
	rd.Read(ret.SAL)
	kind, niche := "expr", ""
	outs := append([]string(nil), d.outs...)
	full := d.mod + "." + d.row.Name
	switch rc.K {
	case cVoid:
		kind = "stmt"
	case cInt:
		outs = append(outs, res+" ∈ "+d.m.intSet(d.mod, rc))
	case cHandle:
		if slices.Contains(d.m.claimsOf(full, "number"), "-") { // a handle in name alone: FindExecutableA's is over 32 where it found one, and else says why not
			outs = append(outs, res+" ∈ "+d.m.ref(d.mod, "basetsd", "ULONG_PTR"))
			break
		}
		// WHAT IT ANSWERS WHERE IT FAILS is not in the type: NULL of most, -1 of some, and a handle to a program that was told the other. So somebody says it of each, or it is no declaration
		set := d.m.ref(d.mod, rc.Mod, rc.Name)
		v, said := d.m.claim(full, "niche")
		if _, bare := d.m.claim(full, "notnull"); said {
			niche = " niche " + v
			set = "Option(" + set + ")"
		} else if !bare && !rd.NotNull {
			out("%s", whyFails)
		}
		outs = append(outs, res+" ∈ "+set)
	case cPtr:
		if b := d.block(-1); b != nil { // the address, which C answers where it answers an integer of its width
			b.at = res
			outs = append(outs, res+" ∈ "+d.m.ref(d.mod, "basetsd", "ULONG_PTR"))
			break
		}
		if d.text("") { // a text the host made or keeps
			outs, niche = append(outs, res+" ∈ Option("+d.m.ref(d.mod, "winnt", d.hostText(res, rc))+")"), " niche NULL"
			break
		}
		if narrow, _ := d.m.charOf(rc.To); narrow && d.buffer {
			outs = append(outs, res+" ∈ "+d.m.ref(d.mod, "winnt", "LPSTR"))
			break
		}
		out("it answers an address")
	case cCOM, cFunc:
		out("it answers an address")
	case cRec:
		out("it answers a struct by value")
	case cFloat:
		outs = append(outs, res+" ∈ "+d.m.ref(d.mod, rc.Mod, rc.Name))
	default:
		out("it answers %s", or(rc.Why, "a type not read"))
	}
	conv := ""
	switch d.fn.Conv {
	case "stdcall":
		conv = " stdcall"
	case "", "cdecl":
	default:
		out("its convention is %s", d.fn.Conv)
	}
	if d.form == "" {
		d.check86()
	}
	if _, back := d.m.claim(full, "back"); back || d.row.Kind == "method" { // what it is lent is the program's again when it answers
		for _, p := range d.params {
			if n, s, _ := strings.Cut(p, " ∈ "); s == "String" || strings.HasPrefix(s, "Array(") && (d.row.Kind == "method" || !strings.HasSuffix(s, " inout")) {
				d.ensure = append(d.ensure, n+"' ↦ _")
			}
		}
	}
	for _, a := range d.m.claimsOf(full, "lends") { // and one table or text where a person settled that one (lends.tsv)
		for _, p := range d.params {
			if n, _, _ := strings.Cut(p, " ∈ "); slices.Contains(strings.Split(a, ","), n) && !slices.Contains(d.ensure, n+"' ↦ _") {
				d.ensure = append(d.ensure, n+"' ↦ _")
			}
		}
	}
	for _, a := range d.m.claimsOf(full, "lent") { // and a handle lent is, or a struct with some in it
		i := d.param(a)
		if i < 0 || d.cls[i].K != cHandle && !(d.cls[i].K == cPtr && d.m.classOf(d.cls[i].To).K == cRec) || d.dirs[i].Reserved {
			out("a claim says it is lent %s, no handle of its and no struct", a)
		}
		d.ensure = append(d.ensure, d.names[i]+"' ↦ _")
	}
	for _, a := range d.m.claimsOf(full, "reads") { // and a record of addresses, read in the call and no longer (given.go): what is lent is its tables too
		if i := d.param(a); i >= 0 && slices.ContainsFunc(d.params, func(p string) bool {
			n, s, _ := strings.Cut(p, " ∈ ")
			return n == d.names[i] && strings.HasSuffix(s, "_"+giveMode)
		}) {
			d.ensure = append(d.ensure, d.names[i]+"' ↦ _")
		}
	}
	for _, a := range d.m.claimsOf(full, "gives") { // and what it answers is the program's to give up: `-`, or the parameter it is left in, or a part of that
		p, part, _ := strings.Cut(a, ".")
		n := res
		if i := d.param(p); p != "-" {
			if i < 0 || !slices.ContainsFunc(outs, func(o string) bool { return strings.HasPrefix(o, d.names[i]+" ∈ ") }) {
				out("a claim says it gives %s, which it does not answer", p)
			}
			n = d.names[i]
		}
		if part != "" {
			n += "." + part
		}
		claim := n + " ↦ _"
		if p != "-" && !d.endsItself(p) { // left in a cell, it is there where the call did what it was asked (ADR 0306)
			if when := d.good(res, rd); when != "true" {
				claim = "(" + when + " ⇒ " + claim + ")"
			}
		}
		d.ensure = append(d.ensure, claim)
	}
	for _, a := range d.m.claimsOf(full, "takes") { // and it is what ends the one it is given
		i := d.param(a)
		if i < 0 || d.cls[i].K != cHandle || d.dirs[i].Reserved {
			out("a claim says it takes %s, no handle of its", a)
		}
		d.where = append(d.where, d.names[i]+" ↦ _")
	}
	d.where = append(d.where, d.m.claimsOf(full, "where")...) // a domain its page states
	if written := 0; len(outs) == 0 {
		for _, p := range d.params {
			if strings.Contains(p, " ∈ Array(") && strings.HasSuffix(p, " inout") {
				written++
			}
		}
		if written > 1 {
			out("it answers nothing and writes two tables, which no declaration says yet (ADR 0070)")
		}
	}
	result := "(" + strings.Join(outs, ", ") + ")"
	if d.fn.NoReturn {
		result, kind = "(∅)", "stmt"
	}
	write := func(name string, params, args, where, ensure []string, plain bool) string {
		var b strings.Builder
		if len(d.freed) > 0 {
			b.WriteString("    fn " + name + "_made(" + strings.Join(params, ", ") + ") " + result)
		} else {
			b.WriteString("    pub fn " + name + "(" + strings.Join(params, ", ") + ") " + result)
		}
		if len(where) > 0 {
			b.WriteString(" where " + strings.Join(where, " && "))
		}
		if len(ensure) > 0 {
			b.WriteString(" ensure " + strings.Join(ensure, " && "))
		}
		if d.row.Kind == "method" { // through its object's table
			b.WriteString(" { host " + kind + " call " + d.names[0] + "[0][" + d.row.Facts["place"] + "](" + strings.Join(args, ", ") + ")" + conv + niche + " }\n")
			return b.String()
		}
		b.WriteString(" { host " + kind + " call " + d.row.Name)
		if !plain {
			b.WriteString("(" + strings.Join(args, ", ") + ")")
		}
		dll := d.row.Facts["dll"]
		if a, ok := d.m.claim(full, "dll"); ok { // the SDK's libraries say an enclave's, and its page the one a program has
			dll = a
		}
		b.WriteString(conv + " lib \"" + dll + "\"" + niche + " }\n")
		if len(d.freed) > 0 {
			b.WriteString(d.wrapped(name, params, where, outs, res, rd))
		}
		return b.String()
	}
	text := write(d.row.Name+d.form, d.params, d.args, d.where, d.ensure, d.plain && d.form == "")
	if d.form != "" {
		return text
	}
	if len(d.strOpt) > 0 {
		gone := map[string]bool{}
		for _, n := range d.strOpt {
			gone[n] = true
		}
		var ps, as, ws []string
		for _, p := range d.params {
			if n, _, _ := strings.Cut(p, " ∈ "); !gone[n] {
				ps = append(ps, p)
			}
		}
		for _, a := range d.args {
			if gone[a] {
				a = "NULL"
			}
			as = append(as, a)
		}
		for _, w := range d.where {
			if n, ok := strings.CutPrefix(w, "nulfree("); !ok || !gone[strings.TrimSuffix(n, ")")] {
				ws = append(ws, w)
			}
		}
		var es []string // what is said of a parameter that is left out is said of nothing
		for _, e := range d.ensure {
			if n, _, ok := strings.Cut(e, "'"); !ok || !gone[n] {
				es = append(es, e)
			}
		}
		text += write(d.row.Name+"_null", ps, as, ws, es, false)
	}
	for _, i := range d.recOpt {
		n := d.names[i]
		set, amp := "", "&"+n
		c := d.m.classOf(d.cls[i].To)
		cell := d.dirs[i].Out
		if why := catch(func() { set = d.pointee(i, c) }); why != "" {
			continue
		}
		if cell || c.K == cInt || c.K == cFloat {
			set += " inout"
		}
		var ps, as []string
		for _, p := range d.params {
			if q, _, _ := strings.Cut(p, " ∈ "); q == n {
				p = n + " ∈ " + set
			}
			ps = append(ps, p)
		}
		for _, a := range d.args {
			if a == n {
				a = amp
			}
			as = append(as, a)
		}
		form := "_" + strings.TrimSuffix(d.names[i], "_")
		where := slices.Concat(d.where, d.m.claimsOf(full+form, "where")) // a field of the record, which this form alone is given
		ensure := d.ensure
		if strings.HasSuffix(set, "_"+giveMode) {
			ensure = append(slices.Clone(ensure), n+"' ↦ _")
		}
		text += write(d.row.Name+form, ps, as, where, ensure, false)
	}
	switch { // a table that may be left out: the one there is, or each by its name, and all of them
	case len(d.tabOpt) == 1 && len(d.strOpt) == 0:
		text += d.without("_null", d.tabOpt[0])
	case len(d.tabOpt) > 0:
		for _, i := range d.tabOpt {
			text += d.without("_null_"+strings.TrimSuffix(d.names[i], "_"), i)
		}
		if len(d.tabOpt) == 3 { // and each two: FindMimeFromData is asked of bytes alone, without a URL and without a type proposed
			for k := 2; k > 0; k-- {
				for l := k - 1; l >= 0; l-- {
					i, j := d.tabOpt[l], d.tabOpt[k]
					text += d.without("_null_"+strings.TrimSuffix(d.names[i], "_")+"_"+strings.TrimSuffix(d.names[j], "_"), i, j)
				}
			}
		}
		if len(d.tabOpt) > 1 {
			text += d.without("_null_tables", d.tabOpt...)
		}
	}
	if p, ok := d.m.claim(full, "first"); ok { // a table given as its bytes, of a function programs call with the NULL it had alone
		text += d.without("_" + p)
	}
	return text
}

// endsItself says that what parameter p is left is of the kind the compiler ends, a BSTR (ADR 0292). It is ended on every path, so it is given on every path: where the call failed it is 'none, which owes nothing, COM's rules having a call that fails leave NULL.
func (d *decl) endsItself(p string) bool {
	i := d.param(p)
	if i < 0 || d.cls[i].K != cPtr {
		return false
	}
	c := d.m.classOf(d.cls[i].To)
	return c.K == cHandle && c.Mod == "wtypes" && c.Name == "BSTR"
}

// check86 holds the arguments to what the 32-bit libraries say of them.
func (d *decl) check86() {
	said := strings.Split(d.row.Facts["x86"], "/")
	if _, err := strconv.Atoi(said[0]); err != nil {
		return
	}
	d.m.Has86++
	if !slices.Contains(said, strconv.Itoa(d.bytes86)) {
		out("its arguments are %d bytes here and %s to the 32-bit library", d.bytes86, d.row.Facts["x86"])
	}
	d.m.Checked86++
}

// text says a person read that the function answers a C string of the host's: its result, or parameter p's cell.
func (d *decl) text(p string) bool {
	return slices.Contains(d.m.claimsOf(d.mod+"."+d.row.Name, "text"), p)
}

// letters is asked where a declaration is to say that a parameter or an answer is a text of the program's, and refuses it of an A form whose page says that its letters are another code page's (`apart code page`, of its W): a
// `String` there claims of é what is false. Its bytes are bytes in any code page, so a form over them alone stays.
func (d *decl) letters() {
	if a, ok := strings.CutSuffix(d.row.Name, "A"); ok {
		if how, _ := d.m.claim(d.mod+"."+a+"W", "apart"); how == "code page" {
			out("its page says that its text is in another code page than the program's, and its UTF-16 form is declared")
		}
	}
}

// hostText is the set of a text the host made or keeps, p's: HostText where it is of bytes, HostWide where of UTF-16's units.
func (d *decl) hostText(n string, p class) string {
	if _, wide := d.m.charOf(p.To); wide {
		return "HostWide"
	}
	if q := d.m.classOf(p.To); q.K != cInt || q.Size.S != 1 {
		out("a claim says %s is a text, and it is none", n)
	}
	d.letters()
	return "HostText"
}

// pointee is the set of what a pointer points at, one of it.
func (d *decl) pointee(i int, c class) string {
	if d.dirs[i].Word && !d.dirs[i].Said && (c.K == cInt || c.K == cFloat || c.K == cRec || c.K == cHandle) && !slices.Contains(d.m.claimsOf(d.mod+"."+d.row.Name, "one"), d.fn.Params[i].Name) {
		out("the header says IN or OUT of it, and not that it is one")
	}
	switch c.K {
	case cInt:
		// ONE BYTE GIVEN BY ITS ADDRESS is bytes whose count SAL does not say, or the host's own memory given back: drafted as one, CryptSetKeyParam read past it and MrmFreeMemory freed a cell
		if d.dirs[i].In && c.Size.S == 1 && !d.dirs[i].Word {
			if !slices.Contains(d.m.claimsOf(d.mod+"."+d.row.Name, "one"), d.fn.Params[i].Name) {
				out("bytes, and the header does not say how many")
			}
		}
		return d.m.intSet(d.mod, c)
	case cRec:
		if _, kept := d.m.claim(c.Mod+"."+c.Name, "kept"); kept {
			out("%s: its %s is the host's until later, and SAL does not say until when", d.names[i], c.Name)
		}
		if _, fixed := d.m.claim(c.Mod+"."+c.Name, "fixed"); fixed {
			out("%s: it may be neither moved nor copied, and a record here is", c.Name)
		}
		if _, head := d.m.claim(c.Mod+"."+c.Name, "head"); head {
			out("%s: it is the head of a longer one, which the host reads past it", c.Name)
		}
		if _, given := d.m.claim(c.Mod+"."+c.Name, "given"); given {
			out("%s: it may hold an address, and by its address the host may write it", c.Name)
		}
		r := d.m.record(c)
		if r.why != "" {
			out("%s: %s", c.Name, r.why)
		}
		if d.dirs[i].In && d.m.mayPoint(c.Tag, 0, false) {
			out("%s: it holds a union one member of which is an address, and which one the host reads another field says", c.Name)
		}
		if r.mode == "out" && d.dirs[i].In && !d.dirs[i].Out && slices.Contains(d.m.claimsOf(d.mod+"."+d.row.Name, "reads"), d.fn.Params[i].Name) {
			if n := d.m.given(c); n != "" {
				return d.m.ref(d.mod, c.Mod, n)
			}
		}
		if r.mode == "out" && d.dirs[i].In {
			out("%s: it holds an address, and a program has none to give", c.Name)
		}
		if r.mode == "in" && !d.dirs[i].In {
			out("%s: it holds strings a program gives, and an answer of it is not read", c.Name)
		}
		return d.m.ref(d.mod, c.Mod, c.Name)
	case cHandle:
		if d.dirs[i].Out && !d.dirs[i].In { // NULL where the host wrote none
			return "Option(" + d.m.ref(d.mod, c.Mod, c.Name) + ")"
		}
		out("a handle of the program's written again through a pointer")
	case cPtr, cCOM, cFunc:
		out("an address answered through a pointer")
	case cVoid:
		out("a pointer to what the header does not say")
	case cFloat:
		return d.m.ref(d.mod, c.Mod, c.Name)
	}
	out("%s", or(c.Why, "a pointer to a type not read"))
	return ""
}

func (d *decl) parameter(i int) {
	m, c, dir, n := d.m, d.cls[i], d.dirs[i], d.names[i]
	switch c.K {
	case cInt:
		d.bytes86 += max86(c.Size.S86)
		if of, ok := d.m.claim(d.mod+"."+d.row.Name, "ctx"); ok && strings.HasPrefix(of, d.fn.Params[i].Name+" ") {
			d.arg("ctx(" + of[len(d.fn.Params[i].Name)+1:] + ")")
			d.plain = false
			return
		}
		set := m.intSet(d.mod, c)
		for t := range d.gone { // the count of a table left out is 0, where it counts no other
			if d.counts(i, t) {
				d.add(n, set)
				d.arg(n)
				d.say("%s == 0", n)
				return
			}
		}
		if t, ok := d.folded[i]; ok {
			d.arg("len(" + d.names[t] + ")")
			d.plain = false
			if c.Size.S < 8 {
				top := 8 * c.Size.S
				if c.Signed {
					top--
				}
				d.say("len(%s) <= 2^%d-1", d.names[t], top)
			}
			return
		}
		d.add(n, set)
		d.arg(n)
		if dir.Reserved {
			d.say("%s == 0", n)
		}
		if lo, err := m.eval(dir.Lo); err == nil {
			if hi, err := m.eval(dir.Hi); err == nil && lo <= hi {
				d.say("%d <= %s && %s <= %d", lo, n, n, hi)
			}
		}
		return
	case cHandle:
		d.bytes86 += 4
		if dir.Reserved {
			d.arg("NULL")
			d.plain = false
			return
		}
		if dir.Counted {
			out("a table of %s, and a C table here is of bytes", c.Name)
		}
		set := m.ref(d.mod, c.Mod, c.Name)
		if dir.Opt {
			set = "Option(" + set + ")"
		}
		d.add(n, set)
		d.arg(n)
		if c.com {
			d.ensure = append(d.ensure, n+"' ↦ _")
		}
		return
	case cRec:
		r := m.record(c)
		if r.why != "" {
			out("%s: %s", c.Name, r.why)
		}
		if r.mode != "" {
			out("%s by value, and it holds a pointer", c.Name)
		}
		if r.size.S == 0 {
			out("%s: its size is not known", c.Name)
		}
		d.bytes86 += max86(r.size.S86)
		d.add(n, m.ref(d.mod, c.Mod, c.Name))
		d.arg(n)
		if g, ok := m.claim(c.Mod+"."+c.Name, "given"); ok { // which of a sum's values a program may give: a VARIANT's with no address in them
			d.say("%s", strings.ReplaceAll(g, "@", n))
		}
		return
	case cFloat:
		d.bytes86 += max86(c.Size.S86)
		d.add(n, m.ref(d.mod, c.Mod, c.Name))
		d.arg(n)
		return
	case cVoid, cArray, cOther:
		out("%s", or(c.Why, "a parameter of a type not read"))
	}
	// a pointer
	d.bytes86 += 4
	if dir.Reserved || d.gone[i] {
		d.arg("NULL")
		d.plain = false
		return
	}
	if b := d.block(i); b != nil {
		if dir.In && dir.Out && !b.null {
			out("its %s is given an address and answers one", n)
		}
		b.at = d.answer(n)
		d.outs = append(d.outs, b.at+" ∈ "+m.ref(d.mod, "basetsd", "ULONG_PTR"))
		d.arg("&" + b.at)
		d.plain = false
		return
	}
	if dir.Unread != "" {
		out("SAL says %s of a pointer, and no more", dir.Unread)
	}
	if slices.Contains(m.claimsOf(d.mod+"."+d.row.Name, "host"), d.fn.Params[i].Name) {
		out("memory the host made, given back to it, and a program has none to give")
	}
	if slices.Contains(m.claimsOf(d.mod+"."+d.row.Name, "later"), d.fn.Params[i].Name) {
		out("memory the host writes after the call has answered")
	}
	if slices.Contains(m.claimsOf(d.mod+"."+d.row.Name, "number"), d.fn.Params[i].Name) { // an address the host asks a process about and checks, its own or another's: nothing of a program's is lent
		d.add(n, m.ref(d.mod, "basetsd", "ULONG_PTR"))
		d.arg(n)
		return
	}
	null := func() {
		if k := d.param(strings.Trim(dir.Count, "( )")); dir.Counted && (dir.In || d.none[i]) && k >= 0 && d.cls[k].K == cInt { // the host reads as many as the count says, and none is there
			if zero := d.names[k] + " == 0"; !slices.Contains(d.where, zero) {
				d.say("%s", zero)
			}
		}
		d.add(n, "Option(ptr)")
		d.arg(n)
	}
	switch c.K {
	case cFunc:
		if dir.Opt {
			null()
			return
		}
		if set := m.callback(d.mod, c); d.ended(i) {
			if !strings.Contains(set, ".") && !identifier(set) {
				out("%s", set)
			}
			d.add(n, set)
			d.arg(n)
			d.ensure = append(d.ensure, n+"' ↦ _")
			return
		}
		out("it is given a function, and SAL does not say until when the host calls it")
	case cCOM:
		if dir.Opt {
			null()
			return
		}
		out("a COM interface")
	}
	p := d.object(m.classOf(c.To))
	narrow, wide := m.charOf(c.To)
	if k := m.classOf(c.To); dir.Z && !wide && k.K == cInt && k.Size.S == 1 { // `_Null_terminated_ unsigned char *`, rpc's strings: a byte that ends in a zero is a character
		narrow = true
	}
	if dir.OutPtr {
		if dir.Opt && !p.com { // an object a method leaves where it is asked for: a program that does not want it has it ended
			null()
			return
		}
		if p.K == cPtr && d.text(d.fn.Params[i].Name) { // a text the host made or keeps
			p = class{K: cHandle, Mod: "winnt", Name: d.hostText(n, p)}
		}
		if p.K == cHandle {
			a := d.answer(n)
			d.outs = append(d.outs, a+" ∈ Option("+m.ref(d.mod, p.Mod, p.Name)+")")
			d.arg("&" + a)
			if p.whole {
				d.ensure = append(d.ensure, a+" ↦ _")
			} else if p.com {
				of := 0
				if p, ok := m.claim(d.mod+"."+d.row.Name, "keeps"); ok { // it holds another than its maker, which may be of an apartment its maker is not of
					if of = d.param(p); of < 0 {
						out("`keeps` of %q, which is no parameter", p)
					}
				}
				d.ensure = append(d.ensure, a+" ↦ "+d.names[of])
			}
			d.plain = false
			return
		}
		if p.K == cCOM || p.K == cPtr && m.classOf(p.To).K == cCOM {
			out("a COM interface")
		}
		out("an address answered through a pointer")
	}
	// what is said of a pointer the draft cannot give is not a reason where it may be NULL
	try := func(f func()) {
		np, na, nw, ne, no, b := len(d.params), len(d.args), len(d.where), len(d.ensure), len(d.outs), d.buffer
		why := catch(f)
		if why == "" {
			return
		}
		if !dir.Opt || d.forced[i] {
			out("%s", why)
		}
		for _, t := range d.folded { // its count is written already, as its length: again, the count a parameter
			if t == i {
				panic(unfold(i))
			}
		}
		d.params, d.args, d.where, d.ensure, d.outs, d.buffer = d.params[:np], d.args[:na], d.where[:nw], d.ensure[:ne], d.outs[:no], b
		null()
	}
	if dir.In && !dir.Out && !d.instead[i] { // DrawTextA's text, under DT_MODIFYSTRING
		for _, a := range d.fn.Params[i].SAL {
			if a.Name == "_When_" && strings.Contains(a.Args, "_Out_") {
				out("SAL says the host reads it, and under a flag writes it")
			}
		}
	}
	switch {
	case dir.In && !dir.Out && (dir.ZZ || (narrow || wide) && dir.Z && (strings.HasPrefix(n, "msz") || strings.Contains(n, "MultiSz"))): // Win32's names say it where its annotation does not: SCardListReadersA's mszGroups, a plain LPCSTR
		try(func() {
			if !narrow && !wide && !(p.K == cInt && p.Size.S == 1) {
				out("a list of what is no string")
			}
			if dir.Counted {
				d.table(i, c, p, dir, n, narrow, wide)
			} else {
				d.add(n, "Array(0..255)")
				d.arg(n)
				d.ensure = append(d.ensure, n+"' == "+n)
			}
			// a string is read to its zero, and the list to an empty one: two zeros at the end are both, wherever the last string begins
			if wide {
				d.say("%s", ended16(n, 4))
			} else {
				d.say("len(%s) >= 2 && %s[len(%s)-1] == 0 && %s[len(%s)-2] == 0", n, n, n, n, n)
			}
			if dir.Opt {
				d.tabOpt = append(d.tabOpt, i)
			}
		})
	case (dir.In || dir.Out) && !dir.Counted && m.total(p) != "":
		try(func() { d.sized(p, dir, n) })
	case dir.ZZ && !(dir.Out && !dir.In && dir.Counted):
		try(func() { out("a list of strings, each and the whole ended by a zero") })
	case p.K == cCOM:
		try(func() { out("a COM interface") })
	case dir.Counted && d.form == "" && slices.Contains(m.claimsOf(d.mod+"."+d.row.Name, "first"), d.fn.Params[i].Name):
		null()
	case dir.Counted:
		try(func() {
			d.table(i, c, p, dir, n, narrow, wide)
			if dir.Opt {
				d.tabOpt = append(d.tabOpt, i)
			}
		})
	case wide && dir.Z && dir.In: // UTF-16's bytes, the lower of a unit first, and a unit of zero at their end
		if dir.Out {
			d.within(i)
			d.add(n, "Array(0..255) inout")
		} else {
			d.add(n, "Array(0..255)")
			d.ensure = append(d.ensure, n+"' == "+n)
		}
		d.arg(n)
		d.say("%s", ended16(n, 2))
		if dir.Opt {
			d.tabOpt = append(d.tabOpt, i)
		}
	case narrow && dir.Z && dir.In && !dir.Out:
		d.letters()
		d.add(n, "String")
		d.arg(n)
		d.say("nulfree(%s)", n)
		if dir.Opt {
			d.strOpt = append(d.strOpt, n)
		}
	case narrow && dir.Z && dir.In && dir.Out:
		d.add(n, "Array(0..255) inout")
		d.within(i)
		d.arg(n)
		d.say("len(%s) >= 1 && %s[len(%s)-1] == 0", n, n, n)
		d.buffer = true
	case (narrow || wide) && dir.Z && dir.Out:
		try(func() { out("text answered into memory whose length the header does not say") })
	case !dir.In && !dir.Out:
		if len(dir.Other) > 0 {
			try(func() { out("SAL says %s of a pointer, and no more", dir.Other[0]) })
			return
		}
		try(func() { out("a pointer whose direction the header does not say") })
	case p.K == cVoid:
		if c.addr != "" {
			try(func() { out("an address, %s", c.addr) })
			return
		}
		try(func() { out("a pointer to what the header does not say") })
	case (narrow || wide) && dir.In && !dir.Out:
		try(func() { out("characters, and the header does not say where they end") })
	case dir.Out && !dir.In:
		try(func() {
			set := d.pointee(i, p)
			n := d.answer(n)
			d.outs = append(d.outs, n+" ∈ "+set)
			d.arg("&" + n)
			d.plain = false
		})
	case dir.Opt && !d.forced[i]:
		null()
		d.recOpt = append(d.recOpt, i)
	default:
		try(func() {
			set := d.pointee(i, p)
			if dir.Out || p.K == cInt || p.K == cFloat {
				set += " inout"
			}
			for t := range d.gone { // how many bytes the table left out has, asked by its address: none
				if e := strings.TrimLeft(strings.Trim(d.dirs[t].Count, "( )"), "* "); d.param(e) == i {
					d.say("%s == 0", n)
					break
				}
			}
			d.add(n, set)
			d.arg("&" + n)
			d.plain = false
		})
	}
}

// total is a record's field that says how many bytes of memory it has, with what follows its fields, where a person says so: `total F`.
func (m *Model) total(p class) string {
	if p.K != cRec {
		return ""
	}
	f, _ := m.claim(p.Mod+"."+p.Name, "total")
	return f
}

// sized gives a record with what follows it as the bytes it lies in, where a person read of the function that it writes there, and is done when it answers. The host reads and writes as far as the record says it has room, so what it says is no more than the table's length: its first field, four bytes, the lowest first.
func (d *decl) sized(p class, dir Dir, n string) {
	rc, l := d.m.R.Recs[p.Tag], d.m.layout(p.Tag)
	at := slices.IndexFunc(rc.Fields, func(f Param) bool { return f.Name == d.m.total(p) })
	if at != 0 || l.err != nil {
		out("%s: its first field is not how much room it has", p.Name)
	}
	if c := d.m.classOf(rc.Fields[0].Type); c.K != cInt || c.Signed || c.Size.S != 4 || c.Size.S86 != 4 {
		out("%s: its first field is not how much room it has", p.Name)
	}
	if !dir.Out {
		out("%s: it says where in it more lies, and the host may read there", p.Name)
	}
	d.say("len(%s) >= 4 && %s[0] + 2^8 * %s[1] + 2^16 * %s[2] + 2^24 * %s[3] <= len(%s)", n, n, n, n, n, n)
	d.add(n, "Array(0..255) inout")
	d.arg(n)
}

// within asks for a text the host writes over, whose size its header does not say, that a person read that what is written is no longer than what it was given. PathQualify makes a name a whole path, in a
// buffer it takes to be of MAX_PATH.
func (d *decl) within(i int) {
	if n := d.fn.Params[i].Name; !slices.Contains(d.m.claimsOf(d.mod+"."+d.row.Name, "within"), n) {
		out("it writes its %s over, and the header does not say how much it may write", n)
	}
}

// ended16 says a table of UTF-16's bytes ends in zeros: 2 for a text's unit, 4 for a list's two. A unit begins at an even place, so the length is even: of an odd one the last zeros are of two units, and the
// host reads past them.
func ended16(n string, zeros int) string {
	s := fmt.Sprintf("len(%s) >= %d && len(%s) %% 2 == 0", n, zeros, n)
	for k := 1; k <= zeros; k++ {
		s += fmt.Sprintf(" && %s[len(%s)-%d] == 0", n, n, k)
	}
	return s
}

// ended says a person says the host calls parameter i no more once the function has answered.
func (d *decl) ended(i int) bool {
	for _, a := range d.m.claimsOf(d.mod+"."+d.row.Name, "ended") {
		if a == d.fn.Params[i].Name {
			return true
		}
	}
	return false
}

// callback declares a function pointer's set, and is its name, or why it has none.
func (m *Model) callback(from string, c class) string {
	if c.Name == "" || c.Mod == "c" || c.Fn == nil {
		return "a function pointer of no name"
	}
	if m.Hand[c.Mod].has(c.Name) != "" {
		return m.ref(from, c.Mod, c.Name)
	}
	ctx, _ := m.claim(c.Mod+"."+c.Name, "ctx")
	var text string
	why := catch(func() {
		var ps, order []string
		for i, p := range c.Fn.Params {
			n := or(binder(p.Name), fmt.Sprintf("a%d", i+1))
			if ctx != "" && (p.Name == ctx || ctx == fmt.Sprintf("#%d", i+1)) {
				order = append(order, "ctx")
				continue
			}
			order = append(order, n)
			switch k := m.classOf(p.Type); k.K {
			case cInt:
				ps = append(ps, n+" ∈ "+m.intSet(c.Mod, k))
			case cHandle:
				ps = append(ps, n+" ∈ "+m.ref(c.Mod, k.Mod, k.Name))
			default:
				out("%s is called with a pointer", c.Name)
			}
		}
		k, r := m.classOf(c.Fn.Result.Type), ""
		switch k.K {
		case cInt:
			r = "r ∈ " + m.intSet(c.Mod, k)
		case cVoid: // nothing: LineDDA's
		default:
			out("%s answers no integer", c.Name)
		}
		conv := ""
		if c.Fn.Conv == "stdcall" {
			conv = " stdcall"
		}
		inTurn := ""
		if _, ok := m.claim(c.Mod+"."+c.Name, "ordered"); ok {
			inTurn = " ordered"
		}
		if c.Fn.Variadic {
			out("%s takes any number of arguments", c.Name)
		}
		text = "    pub set " + c.Name + " = fn(" + strings.Join(ps, ", ") + ") (" + r + ")" + inTurn + "\n    repr " + c.Name + " c(" + strings.Join(order, ", ") + ")" + conv + "\n"
	})
	if why != "" {
		return why
	}
	m.set(c.Mod, c.Name, text)
	return m.ref(from, c.Mod, c.Name)
}

// answer is a result's name, no other's.
func (d *decl) answer(n string) string {
	s := n
	for s == "" || binder(s) != s || s != n && (d.taken(s)) {
		s += "1"
	}
	return s
}

func (d *decl) taken(n string) bool {
	for _, x := range d.names {
		if x == n {
			return true
		}
	}
	return false
}

// table is a pointer to many: bytes, in one table.
func (d *decl) table(i int, c, p class, dir Dir, n string, narrow, wide bool) {
	bytes := dir.Bytes || p.K == cInt && p.Size.S == 1
	cell, set := 1, "Array(0..255)"
	if !bytes {
		switch {
		case p.K == cHandle:
			out("a table of handles")
		case p.K == cPtr || p.K == cFunc:
			out("a table of addresses")
		case p.K == cVoid:
			out("a pointer to what the header does not say")
		case p.K == cCOM:
			out("a COM interface")
		}
		if p.K == cFloat { // C's array of them is a table of them, each in C's width (ADR 0323)
			cell, set = 1, "Array("+d.m.ref(d.mod, p.Mod, p.Name)+")"
		} else if cell = d.cell(p); dir.In && p.K == cRec && d.m.mayPoint(p.Tag, 0, true) {
			out("%s: it holds an address, and a program has none to give", p.Name)
		}
		if cell == 0 {
			out("a table of %s, and a C table here is of bytes", or(p.Name, "what is not read"))
		}
		if d.structs(dir, p) {
			if r := d.m.record(p); r.why != "" {
				out("%s: %s", p.Name, r.why)
			}
			set, cell = "Array("+d.m.ref(d.mod, p.Mod, p.Name)+")", 1
		}
	}
	if !dir.In && !dir.Out {
		out("a pointer whose direction the header does not say")
	}
	if p.K == cRec { // a record given as bytes is the record still: what it holds, and until when the host has it
		if _, kept := d.m.claim(p.Mod+"."+p.Name, "kept"); kept {
			out("%s: its %s is the host's until later, and SAL does not say until when", n, p.Name)
		}
		if r := d.m.record(p); dir.In && !dir.Out && r.why == "" && r.mode != "" { // one the host writes over may be read as bytes
			out("%s: it holds an address, and a program has none to give", p.Name)
		}
	}
	d.buffer = d.buffer || narrow
	folded := false
	for _, t := range d.folded {
		folded = folded || t == i
	}
	if !folded {
		e, signed := d.count(dir.Count)
		if strings.Contains(e, " - ") { // iLast - iFirst + 1, which a program may turn about
			d.say("%s >= 0", e)
		}
		for _, s := range signed {
			d.say("%s >= 0", s)
		}
		if k, err := strconv.Atoi(e); err == nil {
			d.say("len(%s) >= %d", n, k*cell)
		} else if cell > 1 {
			if strings.ContainsAny(e, " +-*") {
				e = "(" + e + ")"
			}
			d.say("%d * %s <= len(%s)", cell, e, n)
		} else {
			d.say("%s <= len(%s)", e, n)
		}
	}
	if dir.In && dir.Out && narrow && dir.Z && !slices.Contains(d.m.claimsOf(d.mod+"."+d.row.Name, "counted"), d.fn.Params[i].Name) { // text read before it is written over, so there is an end to it: without one the host reads past the table
		d.say("len(%s) >= 1 && %s[len(%s)-1] == 0", n, n, n)
	}
	if dir.In && dir.Out && wide && dir.Z && !slices.Contains(d.m.claimsOf(d.mod+"."+d.row.Name, "counted"), d.fn.Params[i].Name) {
		d.say("%s", ended16(n, 2))
	}
	if dir.Out {
		d.add(n, set+" inout")
	} else {
		d.add(n, set)
		d.ensure = append(d.ensure, n+"' == "+n)
	}
	d.arg(n)
}

// cell is how many bytes one of a table's values has, where a program may give the table as those bytes: an integer, or a record of integers alone, whose size both windows give it. 0 for what is neither,
// or holds an address, whose bytes are no program's to write. A table of them is `cell * n` bytes, each value's lowest first.
func (d *decl) cell(p class) int { return d.m.cellOf(p) }

// structs says a table is given as the records it is of, `Array(windef.POINT)`, and its length is how many: C's array of structs is a table of them where every field is of one C type, for k of
// one type lie with nothing between them (ADR 0323). One counted in bytes may begin more than one kind of record, and stays bytes.
func (d *decl) structs(dir Dir, p class) bool {
	return !dir.Bytes && p.K == cRec && d.cell(p) > 0 && d.m.oneType(p)
}

// counts says parameter k, an integer by value, is the count of table t and is read for nothing else.
func (d *decl) counts(k, t int) bool {
	if d.param(d.dirs[t].Count) != k {
		return false
	}
	for i, dir := range d.dirs {
		if i == t || d.gone[i] || !dir.Counted {
			continue
		}
		for _, x := range Lex(nil, dir.Count, 0, 0) {
			if d.param(x.S) == k {
				return false
			}
		}
	}
	return true
}

// count writes a count as a term over the parameters.
func (d *decl) count(e string) (string, []string) {
	if e == "" {
		out("a table whose length the header does not say")
	}
	if n, err := d.m.eval(e); err == nil {
		return strconv.Itoa(n), nil
	}
	var b strings.Builder
	var signed []string
	ts := Lex(nil, e, 0, 0)
	for k := 0; k < len(ts); k++ {
		t := ts[k].S
		deref := false
		if t == "*" && (k == 0 || !isWord(ts[k-1].S) && ts[k-1].S != ")") {
			deref = true
			k++
			if k == len(ts) {
				out("a count written %s", e)
			}
			t = ts[k].S
		}
		if j := d.param(t); j >= 0 {
			c := d.cls[j]
			switch {
			case deref && c.K == cPtr:
				q := d.m.classOf(c.To)
				if q.K != cInt || !d.dirs[j].In {
					out("a table whose length is known only after the call")
				}
				if q.Signed {
					signed = append(signed, d.names[j])
				}
			case !deref && c.K == cInt:
				if c.Signed {
					signed = append(signed, d.names[j])
				}
			default:
				out("a count written %s", e)
			}
			b.WriteString(d.names[j])
			continue
		}
		if deref {
			out("a count written %s", e)
		}
		switch t {
		case "+", "-", "*":
			b.WriteString(" " + t + " ")
			continue
		case "(", ")":
			b.WriteString(t)
			continue
		}
		if t == "sizeof" && k+1 < len(ts) && ts[k+1].S == "(" {
			j := k
			for j < len(ts) && ts[j].S != ")" {
				j++
			}
			if n, err := d.m.eval(Text(ts[k:min(j+1, len(ts))])); err == nil {
				b.WriteString(strconv.Itoa(n))
				k = j
				continue
			}
		}
		n, err := d.m.eval(t)
		if err != nil {
			out("a count written %s", e)
		}
		b.WriteString(strconv.Itoa(n))
	}
	return b.String(), signed
}

// Files are the modules' drafted blocks, a header each.
func (m *Model) Files() map[string]string {
	mods := map[string]bool{}
	for k := range m.sets {
		mods[k] = true
	}
	for k := range m.fns {
		mods[k] = true
	}
	for k := range m.Const {
		mods[k] = true
	}
	for k := range m.head {
		mods[k] = true
	}
	files := map[string]string{}
	for mod := range mods {
		if !isModule(mod) {
			continue
		}
		var b strings.Builder
		b.WriteString(Mark + "\n")
		var cs []Row
		have := m.Hand[mod]
		for _, c := range m.Const[mod] {
			if (have == nil || !have.Fns[c.Name]) && have.has(c.Name) == "" && m.sets[mod][c.Name] == "" && binder(c.Name) == c.Name && m.fd[c.Name] == nil {
				cs = append(cs, c)
			}
		}
		if len(m.sets[mod])+len(m.fns[mod])+len(cs)+len(m.head[mod]) > 0 {
			b.WriteString("module windows/" + mod + " {\n")
			for _, u := range sorted(m.uses[mod]) {
				if n, ok := strings.CutPrefix(u, "../"); ok { // the library's
					b.WriteString("    use " + n + "\n")
					continue
				}
				b.WriteString("    use windows/" + u + "\n")
			}
			b.WriteString(m.head[mod])
			for _, s := range sorted(m.sets[mod]) {
				b.WriteString(m.sets[mod][s])
			}
			for _, f := range m.fns[mod] {
				b.WriteString(f)
			}
			for _, n := range m.notes[mod] {
				b.WriteString("    // " + n + "\n")
			}
			for _, c := range cs {
				b.WriteString("    pub " + c.Name + " = " + c.Facts["value"] + "\n")
			}
			b.WriteString("}\n")
		}
		by := map[string][]string{}
		for f, why := range m.left[mod] {
			by[why] = append(by[why], f)
		}
		for _, why := range sorted(by) {
			fs := by[why]
			sort.Strings(fs)
			b.WriteString("// left out, " + why + ": " + strings.Join(fs, ", ") + "\n")
		}
		files[mod] = b.String()
	}
	return files
}

func sorted[V any](m map[string]V) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// Left is why each function is left out, by module.
func (m *Model) Left() map[string]map[string]string { return m.left }

// Drafted are the C functions declared, by module.
func (m *Model) Drafted() map[string][]string { return m.ok }

// Sets are the sets declared, by module.
func (m *Model) Sets() map[string]map[string]string { return m.sets }
