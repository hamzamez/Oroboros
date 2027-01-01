package winhdr

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// THE EVIDENCE: what the headers say, a line a function, a type and a constant, as they write it, macros done. A draft is a function of these lines and of the files the hand wrote (draft.go), so what a
// declaration rests on is read without the SDK, and a newer SDK is a difference of lines.

// Row is a line. Kind is `fn`, `type` or `const`.
type Row struct {
	Header, Kind, Name string
	Facts              map[string]string
	Text               string
}

// factOrder is the order a row's facts are written in.
var factOrder = []string{"dll", "x86", "pack", "other", "place", "iid", "base", "clsid", "makes", "value", "no"}

func (r Row) String() string {
	var fs []string
	for _, k := range factOrder {
		if v, ok := r.Facts[k]; ok {
			if k == "value" {
				fs = append(fs, v)
			} else {
				fs = append(fs, k+"="+v)
			}
		}
	}
	if r.Kind == "const" {
		return r.Kind + "\t" + r.Name + "\t" + strings.Join(fs, " ")
	}
	n := r.Name
	if r.Kind == "method" {
		n = last(r.Header) + "." + n
	}
	return r.Kind + "\t" + n + "\t" + strings.Join(fs, " ") + "\t" + r.Text
}

func parseRow(header, line string) (Row, error) {
	f := strings.Split(line, "\t")
	if len(f) < 3 {
		return Row{}, fmt.Errorf("a row is a kind, a name, its facts and its text: %q", line)
	}
	r := Row{Header: header, Kind: f[0], Name: f[1], Facts: map[string]string{}}
	if len(f) > 3 {
		r.Text = f[3]
	}
	switch r.Kind { // of a module inside the header's
	case "method":
		i, n, _ := strings.Cut(r.Name, ".")
		r.Header, r.Name = header+"/"+i, n
	case "interface", "class":
		r.Header = header + "/" + r.Name
	}
	if r.Kind == "const" {
		r.Facts["value"] = f[2]
		return r, nil
	}
	facts, no, why := strings.Cut(f[2], "no=") // why nothing calls it, the last fact and a sentence
	if why {
		r.Facts["no"] = no
	}
	for _, x := range strings.Fields(facts) {
		if k, v, ok := strings.Cut(x, "="); ok {
			r.Facts[k] = v
		}
	}
	return r, nil
}

// ReadRows reads every HEADER.tsv of a folder.
func ReadRows(dir string) ([]Row, error) {
	fs, err := filepath.Glob(filepath.Join(dir, "*.tsv"))
	if err != nil {
		return nil, err
	}
	sort.Strings(fs)
	var out []Row
	for _, f := range fs {
		h := strings.TrimSuffix(filepath.Base(f), ".tsv")
		if strings.HasPrefix(h, "prose") || h == "unlinked" || h == "lends" {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		for _, l := range strings.Split(string(b), "\n") {
			if l == "" || l[0] == '#' {
				continue
			}
			r, err := parseRow(h, l)
			if err != nil {
				return nil, fmt.Errorf("%s: %v", f, err)
			}
			out = append(out, r)
		}
	}
	return out, nil
}

// FileRows are the rows as files.
func FileRows(rows []Row) map[string]string {
	out := map[string]string{}
	for _, r := range rows {
		h, _, _ := strings.Cut(r.Header, "/")
		out[h] += r.String() + "\n"
	}
	return out
}

// Pack is a row's packing on a triple.
func (r Row) Pack(x86 bool) int {
	p := r.Facts["pack"]
	a, b, two := strings.Cut(p, "/")
	if two && x86 {
		a = b
	}
	n, _ := strconv.Atoi(a)
	return n
}

// nameOf is the function a prototype declares.
func nameOf(d *Decl) string { return d.Names[len(d.Names)-1].Name }

// tagsOf are the tags a type mentions.
func mentions(t *Type, f func(name string, tag bool)) {
	if t == nil {
		return
	}
	switch t.K {
	case KName:
		f(t.Name, false)
	case KTag:
		f(t.Name, true)
	case KPtr, KArray:
		mentions(t.To, f)
	case KFunc:
		mentions(t.Fn.Result.Type, f)
		for _, p := range t.Fn.Params {
			mentions(p.Type, f)
		}
	}
}

// IsInterface says a tag is COM's: a table of functions behind one pointer, or a name declared and never defined whose form is an interface's.
func (r *Reader) IsInterface(tag string) bool {
	if c := r.Recs[tag]; c != nil {
		return len(c.Fields) > 0 && c.Fields[0].Name == "lpVtbl"
	}
	n := strings.TrimPrefix(tag, "struct ")
	return len(n) > 1 && n[0] == 'I' && n[1] >= 'A' && n[1] <= 'Z' && reInterface.MatchString(n)
}

var reLevelType = regexp.MustCompile(`_result_bytebuffer_\((?:\*\w+\*)?sizeof\((\w+)\)`)

var reNumbered = regexp.MustCompile(` \d`)

var reInterface = regexp.MustCompile(`[a-z]`)

// reach marks every declaration of a type that d needs, not through an interface.
func (h *Header) reach(d *Decl, seen map[*Decl]bool) {
	if d == nil || seen[d] {
		return
	}
	seen[d] = true
	var see func(string, bool)
	see = func(n string, tag bool) {
		if !tag {
			h.reach(h.TypeD[n], seen)
			return
		}
		if h.IsInterface(n) {
			return
		}
		h.reach(h.TagD[n], seen)
	}
	for _, p := range d.Names {
		mentions(p.Type, see)
	}
	for _, t := range d.Tags {
		if h.IsInterface(t) {
			continue
		}
		if c := h.Recs[t]; c != nil {
			for _, f := range c.Fields {
				mentions(f.Type, see)
			}
		}
	}
}

// keyOf is the names a declaration of a type gives, or its tags.
func keyOf(d *Decl) string {
	var names []string
	for _, p := range d.Names {
		names = append(names, p.Name)
	}
	if len(names) == 0 {
		names = d.Tags
	}
	return strings.Join(names, ",")
}

// Gather makes the rows of the units read on both triples. The first unit that declares a name is the one it is read from.
// Asked are types no prototype reaches and a person's sentence names: USER_INFO_1, which NetUserEnum's page alone says is there.
func Gather(units []Unit, read func(Unit, string) (*Header, error), lk, lk86 *Linkage, asked map[string]bool, coms Wanted) (rows []Row, unlinked []Row, macros []Macro, err error) {
	fns, types := map[string]bool{}, map[string]string{} // a type's name to its text where it is first read
	named := map[string]string{}                         // and each of its names to the same
	seenMacro, seenCom := map[string]bool{}, map[string]bool{}
	mod := func(h *Header, d *Decl) string {
		if !h.IsSDK[d.File] {
			return "c"
		}
		return Module(h.Files[d.File])
	}
	for ui, u := range units {
		h, err := read(u, "x64")
		if err != nil {
			return nil, nil, nil, err
		}
		h86, err := read(u, "x86")
		if err != nil {
			return nil, nil, nil, err
		}
		need := map[*Decl]bool{}
		at := map[*Decl]int{} // each function's row
		for _, d := range h.Fns {
			n := nameOf(d)
			if !h.IsSDK[d.File] || fns[n] {
				continue
			}
			fns[n] = true
			r := Row{Header: mod(h, d), Kind: "fn", Name: n, Text: d.Text, Facts: map[string]string{}}
			dll, why := lk.DLLOf(n)
			if dll == "" {
				if strings.HasPrefix(why, "no import library") || strings.HasPrefix(why, "it is a static") {
					r.Facts["no"] = why
					unlinked = append(unlinked, r)
					continue
				}
				r.Facts["no"] = why
			} else {
				r.Facts["dll"] = dll
			}
			if e := h86.FnD[n]; e == nil {
				r.Facts["x86"] = "none"
			} else if b, ok := lk86.bytes86(n); ok {
				r.Facts["x86"] = b
			} else {
				r.Facts["x86"] = "none"
			}
			at[d] = len(rows)
			rows = append(rows, r)
			h.reach(d, need)
			for _, g := range reLevelType.FindAllStringSubmatch(strings.ReplaceAll(d.Text, " ", ""), -1) { // what SAL alone names, of each level
				h.reach(h.TypeD[g[1]], need)
			}
		}
		for n := range asked {
			if d := h.TypeD[n]; d != nil && h.IsSDK[d.File] {
				h.reach(d, need)
			}
		}
		of, err := h.comRows(h86, coms, seenCom, need)
		if err != nil {
			return nil, nil, nil, err
		}
		rows = append(rows, of...)
		var ds []*Decl
		for d := range need {
			ds = append(ds, d)
		}
		order := map[*Decl]int{}
		for i, d := range h.Decls {
			order[d] = i
		}
		sort.Slice(ds, func(i, j int) bool { return order[ds[i]] < order[ds[j]] })
		// `typedef struct _X X` first, and later `typedef struct _X { … } X`: one name, and the row is the one that says what it is
		whole := map[string]bool{}
		for _, d := range ds {
			if len(d.Tags) > 0 && len(d.Names) > 0 {
				whole[keyOf(d)] = true
			}
		}
		another := map[*Decl]string{} // winhttp.h's URL_COMPONENTS and wininet.h's: two types of one name, which no file includes both of
		for _, d := range ds {
			if d.What == "fn" || d.Text == "" {
				continue
			}
			key := keyOf(d)
			for _, n := range strings.Split(key, ",") { // a struct's LPURL_COMPONENTS may be a plain name's in the other
				tag, _, body := strings.Cut(d.Text, " {")
				if first, ok := named[n]; !ok || body && strings.HasPrefix(first, tag+" ") && !strings.Contains(first, "{") { // `typedef struct _X X` comes before what it is
					named[n] = d.Text
				} else if first != d.Text && body && another[d] == "" {
					another[d] = n
				}
			}
			if key == "" || types[key] != "" || whole[key] && len(d.Tags) == 0 {
				continue
			}
			types[key] = d.Text
			r := Row{Header: mod(h, d), Kind: "type", Name: key, Text: d.Text, Facts: map[string]string{}}
			pack := d.packOf(h.Reader)
			var e *Decl
			if len(d.Names) > 0 && len(d.Tags) > 0 && d.Names[0].Type.K == KTag && !reNumbered.MatchString(d.Names[0].Type.Name) { // the one that defines it there too; a tag the header does not name is numbered, and another's there
				e = h86.TagD[d.Names[0].Type.Name]
			}
			if e != nil && len(e.Names) > 0 {
			} else if len(d.Names) > 0 {
				e = h86.TypeD[d.Names[0].Name]
			} else {
				e = h86.TagD[d.Tags[len(d.Tags)-1]]
			}
			switch {
			case e == nil:
				r.Facts["x86"] = "none"
			case e.Text != d.Text:
				r.Facts["x86"] = "differs"
				if len(d.Names) > 0 {
					a, b := h.base(d.Names[0].Type), h86.base(e.Names[0].Type)
					if baseSize[a].S == 8 && baseSize[b].S == 4 && strings.HasPrefix(a, "unsigned") == strings.HasPrefix(b, "unsigned") {
						r.Facts["x86"] = "ptr" // an integer of a pointer's width
					}
				}
			}
			if e != nil {
				if q := e.packOf(h86.Reader); q != pack {
					r.Facts["pack"] = fmt.Sprintf("%d/%d", pack, q)
				} else if pack != 0 {
					r.Facts["pack"] = fmt.Sprint(pack)
				}
			}
			rows = append(rows, r)
		}
		for d, i := range at { // a function of the second reads its own, and the rows have the first
			if len(another) == 0 {
				break
			}
			mine := map[*Decl]bool{}
			h.reach(d, mine)
			for t := range mine {
				if n := another[t]; n != "" && (rows[i].Facts["other"] == "" || n < rows[i].Facts["other"]) {
					rows[i].Facts["other"] = n
				}
			}
		}
		for _, m := range h.Macros {
			if m.Name != "" && !seenMacro[m.Name] {
				seenMacro[m.Name] = true
				m.Unit = ui
				macros = append(macros, m)
			}
		}
		for _, d := range h.Decls {
			if !h.IsSDK[d.File] {
				continue
			}
			for _, t := range d.Tags {
				if e := h.Enums[t]; e != nil {
					for _, m := range e.Members {
						if !seenMacro[m] {
							seenMacro[m] = true
							macros = append(macros, Macro{Name: m, Mod: mod(h, d), Enum: true, Unit: ui})
						}
					}
				}
			}
		}
	}
	for _, i := range coms.Interfaces {
		if !seenCom[i] {
			return nil, nil, nil, fmt.Errorf("interfaces.txt: no header read has a table of %s", i)
		}
	}
	return rows, unlinked, macros, nil
}

// base is the name of the base type a typedef's integer is.
func (r *Reader) base(t *Type) string {
	for i := 0; t != nil && t.K == KName && i < 64; i++ {
		t = r.Types[t.Name]
	}
	if t == nil || t.K != KBase {
		return ""
	}
	return t.Name
}

func (d *Decl) packOf(r *Reader) int {
	for _, t := range d.Tags {
		if c := r.Recs[t]; c != nil {
			return c.Pack
		}
	}
	return 0
}

// bytes86 is what the 32-bit import libraries say of a function's arguments: `_F@28` is stdcall and 28 bytes, `_F` is C's convention and says no more.
func (lk *Linkage) bytes86(name string) (string, bool) {
	if lk.dec == nil {
		lk.dec = map[string]string{}
		for s := range lk.Idx {
			if !strings.HasPrefix(s, "_") {
				continue
			}
			n, b, at := strings.Cut(s[1:], "@")
			if !at {
				b = "c"
			}
			switch have, ok := lk.dec[n]; {
			case !ok || have == "c":
				lk.dec[n] = b
			case b != "c" && b != have: // two libraries, and two numbers: OleCreate is `@28` and `@32`
				l := append(strings.Split(have, "/"), b)
				sort.Strings(l)
				lk.dec[n] = strings.Join(l, "/")
			}
		}
	}
	b, ok := lk.dec[name]
	return b, ok
}

// Overruled takes out of a function's DLLs those a person set below another: dlls.txt, `advapi32 over sechost wmi`.
func (lk *Linkage) Overruled(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	over := map[string][]string{}
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Fields(l)
		if len(f) == 0 || strings.HasPrefix(l, "#") {
			continue
		}
		if len(f) < 3 || f[1] != "over" {
			return fmt.Errorf("%s: %q is not `DLL over DLL …`", path, l)
		}
		over[f[0]] = append(over[f[0]], f[2:]...)
	}
	for s, bs := range lk.Bind {
		have := map[string]bool{}
		for _, b := range bs {
			have[libOf(b.DLL)] = true
		}
		if len(have) < 2 {
			continue
		}
		out := map[string]bool{}
		for d := range have {
			for _, x := range over[d] {
				out[x] = true
			}
		}
		if len(out) == 0 {
			continue
		}
		var keep []Binding
		for _, b := range bs {
			if !out[libOf(b.DLL)] {
				keep = append(keep, b)
			}
		}
		lk.Bind[s] = keep
	}
	return nil
}

// NameNumbered marks as named the functions the SDK's library imports by number and the DLL of this machine exports by name as well, as ws2_32's `send`.
func (lk *Linkage) NameNumbered(system string) {
	exports := map[string]map[string]bool{}
	for s, bs := range lk.Bind {
		for i, b := range bs {
			if b.Named || APISet(b.DLL) {
				continue
			}
			e, ok := exports[b.DLL]
			if !ok {
				e = dllExports(filepath.Join(system, b.DLL))
				exports[b.DLL] = e
			}
			bs[i].Named = e[s]
		}
	}
}
