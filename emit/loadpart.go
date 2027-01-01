package emit

import (
	"crypto/sha256"
	"fmt"
	"hash"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/tally"
)

// A COMPILE LOADS THE PART OF ITS TARGET THAT ITS PROGRAM MENTIONS (loadpart-2026-12-22). A target is the glue of its files, T = ⊔ f, and a module of a host is named by its whole path, `go/io`, wherever it is named (ADR 0025). So the files are
// a graph, f → g where f's text has the path of a module g declares, and D, what is reached from the program's text, is closed under it: a declaration of D is over names of D, and finishing T|D gives what finishing T gives, at D's names
// (TestAPartOfATargetIsTheWholeAtItsNames asks it of each module of Go's). Go's library is 1.7 MB in 167 files; the median program of the corpus needs a fifth.
//
// THE UNIT IS THE DECLARATION (declpart-2026-12-24). In a module the program's text reaches, a declaration is a node, named by one word, and there is an edge d → e where d's text has e's name as a word: whatever d says of the target it says by names, so what is reached from the
// words of the program, of the files always read and of the compiler is closed, and more than is needed, since a word is taken for every declaration of that name in the modules opened. A program of Go's strings.Index reads some forty lines of 1,300, and a window's program 200 of Win32's 57,000.
//
// WHAT IS LEFT OUT IS ONLY WHAT IS SEEN TO BE OF A MODULE THAT A PATH NAMES: a file of modules, each of a path with a slash, and axioms of their sets. A fact A ⊆ B of a set nobody names is of use only between two others, A ⊆ B ⊆ C, and what needs it is refused, so asked of the whole.
// Any other file holds what belongs to the whole target (a `repr`, a `realize`, the module `go` itself), and is read.
//
// THE COMPILER IS A CLIENT OF THE TARGET TOO: it asks for llvm/isa's divq and adc by name, does with less where a target has none, and says nothing, so with that file left out three programs of 58 on windows were written another way and none was refused. What it names is mentioned by every
// program (compilerMentions).
//
// A REFUSAL ON A PART IS THE WHOLE'S (partrefusal-2026-12-24). The part is closed: upward too, a set it has bringing every set that an axiom puts it in, wherever the axiom stands (above), so with A and C it has each B between them. What it says of D's names is then what the
// whole says, a refusal as an acceptance, and a target that does not load too: what is wrong in D is wrong in T. That one alone was asked again whole until 2026-12-30, which could rescue only a part that was not closed, a fault of this file's, and hid it (hamza). ORO_PART asks every refusal again, and says where the two differ.

// part is what a load reads of the target's folders: the files it leaves out, and of others the text it reads instead of the whole; base names what every program reads, the same for each. Nil is all of it.
type part struct {
	without map[string]bool
	text    map[string]string
	cut     map[string]bool // the modules left out, whole
	base    string
	own     map[string]bool // the words that name what this program alone reads
	key     string
	read    []string            // the files of the target whose text it has, every program's and its own
	members map[string][]string // of each host's product whose module is reached, every member it has, the ones left out too (MembersOf)
}

// LoadTargetFor is LoadTargetLayers restricted to what the program src mentions, or the whole, and whether the whole is to be asked again where the program is refused: under ORO_PART alone, to see a part that is not closed.
func LoadTargetFor(whole bool, src, name string, dirs, libDirs []string) (*Target, bool, error) {
	var p *part
	on := core.NewFolders()
	if !whole && !PlantLoadsWhole {
		p = partFor(on, src, name, dirs, libDirs)
	}
	sayLoad(p, dirs)
	tg, err := loadLayers(on, p, name, dirs, libDirs)
	return tg, p != nil && os.Getenv("ORO_PART") != "", err
}

// LoadTargetOf is the target a compile of src has: the part src mentions. What compiles a program without the driver asks it: a whole target is 285 MB and 5.6 s on windows, and the part of a small program 6 MB and
// under half a second, so a process of tests that compiled on whole ones held more than its collector is given (checkmemory-2026-12-25).
func LoadTargetOf(src, name string, dirs, libDirs []string) (*Target, error) {
	tg, _, err := LoadTargetFor(false, src, name, dirs, libDirs)
	return tg, err
}

// sayLoad says what a load of a part of the target in dirs reads, or of all of it (core.SayLoad).
func sayLoad(of *part, dirs []string) {
	if of == nil {
		core.SayLoad(true, dirs)
		return
	}
	core.SayLoad(false, of.read)
}

// PartKey names the part of a target that src mentions, so that programs of one part share its load.
func PartKey(src, name string, dirs, libDirs []string) string {
	if p := partFor(core.NewFolders(), src, name, dirs, libDirs); p != nil {
		return p.key
	}
	return ""
}

// aboves are the edges browser/Element → browser/Node of the axioms a file's modules at its margin say of their own sets.
func aboves(text string, up map[string][]string) {
	at := ""
	for l := range strings.Lines(text) {
		if m, ok := marginModule(l); ok {
			at = m
			continue
		}
		t := strings.TrimPrefix(strings.TrimSpace(l), "pub ")
		if at == "" || !strings.HasPrefix(t, "axiom ") {
			continue
		}
		sub, ups, ok := strings.Cut(strings.TrimPrefix(t, "axiom "), "⊆")
		if !ok {
			continue
		}
		path := func(n string) string {
			return at + "/" + strings.TrimPrefix(strings.TrimSpace(n), at+".")
		}
		for _, u := range strings.Split(ups, "∩") {
			up[path(sub)] = append(up[path(sub)], path(u))
		}
	}
}

// marginModule is the module a line at the margin opens.
func marginModule(l string) (string, bool) {
	l = strings.TrimPrefix(l, "pub ")
	if !strings.HasPrefix(l, "module ") {
		return "", false
	}
	f := strings.Fields(l)
	return strings.Trim(f[1], "`{"), true
}

// PlantAboveUnread leaves out the modules an axiom takes from (TestAFileOfModulesIsReadModuleByModule).
var PlantAboveUnread bool

// PlantPartNotClosed leaves out what only a file of the target mentions (TestAPartThatIsNotClosedIsSeen).
var PlantPartNotClosed bool

// PartRefused says, where ORO_PART is set, a refusal on a part and what the whole made of it: a program accepted by the whole alone is one whose mentions were not closed, which costs it a second compile.
func PartRefused(src string, part, whole error) {
	if os.Getenv("ORO_PART") == "" {
		return
	}
	if whole == nil {
		fmt.Fprintf(os.Stderr, "part: %s: accepted by the whole target alone: %v\n", src, part)
	} else if part.Error() != whole.Error() {
		fmt.Fprintf(os.Stderr, "part: %s: refused otherwise: %v\n", src, part)
	}
}

// PlantLoadsWhole loads the whole target for every program, as before.
var PlantLoadsWhole bool

// PlantAboveElsewhereUnread leaves out an axiom of a set that stands in another module's file (TestAPartHasWhatIsBetween).
var PlantAboveElsewhereUnread bool

// fragmentText is a library file's text where it is a fragment, and whether it is. A load asks it of every file of a folder three times over (saysNothing, programMentions, libraryFragments), and a program at the top of a large folder read all of it each time;
// a file is read once a process while its size and its time of writing stand, as a load is kept (loadKey).
func fragmentText(p string, e fs.DirEntry) (text string, frag bool, err error) {
	info, err := e.Info()
	if err != nil {
		return "", false, err
	}
	key := fileAt{p, info.Size(), info.ModTime().UnixNano()}
	if r, ok := fragmentTexts.Load(key); ok {
		s := r.(string)
		return s, s != "", nil
	}
	b, err := core.ReadSource(p)
	if err != nil {
		return "", false, err
	}
	if core.IsFragment(string(b)) {
		text = string(b)
	}
	fragmentTexts.Store(key, text)
	return text, text != "", nil
}

type fileAt struct {
	path       string
	size, when int64
}

var fragmentTexts sync.Map

// compilerMentions are the modules of a target that the compiler itself asks for by name, whatever the program says: each string of its source that has one's path (TestWhatTheCompilerNamesIsInEveryPart).
var compilerMentions = []string{"big/limb", "big/limb/host", "big/nat", "dbl/e", "llvm/isa", "llvm/os", "llvm/str", "proc/clock", "proc/order", "proc/outside", "proc/vec"}

// PlantCompilerUnread leaves out what only the compiler names (TestWhatTheCompilerNamesIsInEveryPart).
var PlantCompilerUnread bool

// PlantPartOutsideKey keys a stored instance on the part its program loads, as before (TestAnInstanceIsStoredForEveryPart).
var PlantPartOutsideKey bool

// decl is a declaration of a module, from its first line to the next one's; name is the word that names it, "" for a line kept wherever its module is.
type decl struct {
	name     string
	from, to int
	kept     bool
	in       *modText
	mod      string // the path of the module it stands in: in's, or a child's
}

// calls is the C symbol a declaration calls, "" where it calls none: another of the same symbol is typed by it (a family's, ADR 0141).
func (d *decl) calls() string {
	_, after, ok := strings.Cut(d.in.file.text[d.from:d.to], " call ")
	if !ok {
		return ""
	}
	return lastWord(after)
}

// modText is a module at the margin of a file of modules, with what stands in it.
type modText struct {
	path    string
	file    *partFile
	from    int
	to      int
	decls   []*decl
	aliases map[string]string // a name of a `use` to its path
	open    bool
	record  bool // of a host's product, `repr D record`, which a program's record writes with no name of this module's (ADR 0285)
}

// labels are the other words a declaration of a product's module is wanted by: `new` and the `repr` by a record written anywhere, and what sets a member by its label, set_headers_Record by headers, setLevel by Level.
func (d *decl) labels() (out []string) {
	if !d.in.record || PlantProductUnread {
		return nil
	}
	if s, ok := strings.CutPrefix(d.name, "set"); ok && s != "" && s[0] >= 'A' && s[0] <= 'Z' {
		return []string{s}
	}
	if s, ok := strings.CutPrefix(d.name, "set_"); ok {
		for i := 0; i <= len(s); i++ {
			if i == len(s) || s[i] == '_' {
				out = append(out, s[:i])
			}
		}
		return out
	}
	if d.name == "new" || d.name == "zero" || d.name == "ref" || strings.HasPrefix(strings.TrimSpace(d.in.file.text[d.from:d.to]), "repr ") {
		return []string{"record"}
	}
	return nil
}

// PlantProductUnread leaves out what writes a product's members (TestARecordIsAHostsProduct).
var PlantProductUnread bool

// partFile is a file of modules, read when one of them is opened.
type partFile struct {
	records map[string]bool // the modules of it, by path, a child as its parent, that are a product of the host (repr D record)
	path    string
	mods    []string
	text    string
	of      map[string]*modText
}

// read takes a file apart into its modules and their declarations. It goes by the indentation a file of declarations is written in, a module's items four in from it: where a line is not so, its module is kept as it is, one declaration of no name (TestAPartsDeclarationsAreTheReaders asks the reader of every file).
func (f *partFile) read() {
	if f.of != nil {
		return
	}
	b, err := core.ReadSource(f.path)
	if err != nil {
		f.of = map[string]*modText{}
		return // the load's to say
	}
	f.parse(string(b))
}

func (f *partFile) parse(text string) {
	f.text, f.of = text, map[string]*modText{}
	var m *modText
	var d *decl
	depth := 0        // of the modules open, the margin's 0
	var kids []string // the names of those inside m that are open
	var axioms []*decl
	end := func(i int) {
		if d != nil {
			d.to, d = i, nil
		}
	}
	add := func(name string, i int) {
		end(i)
		if m != nil {
			d = &decl{name: name, from: i, in: m, mod: strings.Join(append([]string{m.path}, kids...), "/")}
			m.decls = append(m.decls, d)
		}
	}
	i := 0
	for l := range strings.Lines(f.text) {
		at := i
		i += len(l)
		t := strings.TrimLeft(l, " ")
		in := len(l) - len(t)
		t = strings.TrimRight(t, "\r\n")
		if t == "" || strings.HasPrefix(t, "//") {
			continue
		}
		if in == 0 {
			if p, ok := marginModule(l); ok {
				end(at)
				if m != nil {
					m.to = at
				}
				if m = f.of[p]; m == nil {
					m = &modText{path: p, file: f, from: at, aliases: map[string]string{}}
					f.of[p] = m
				} else {
					m = &modText{path: p, file: f, from: at, aliases: m.aliases} // a module written twice in a file: the second is another piece of it
					f.of[p+"\x00"+strconv.Itoa(at)] = m
				}
				depth, kids = 1, nil
				add("", at)
				if strings.HasSuffix(t, "}") { // on one line
					depth = 0
				}
				continue
			}
			if t == "}" && m != nil {
				add("", at)
				end(i)
				m.to, depth = i, 0
				continue
			}
			if strings.HasPrefix(t, "axiom ") { // of a set of one of the file's modules
				axioms = append(axioms, &decl{name: declared(t), from: at, to: i})
			}
			continue
		}
		if m == nil || in > 4*depth {
			continue // what goes on
		}
		w := strings.TrimPrefix(t, "pub ")
		switch {
		case t == "}" && in < 4*depth:
			add("", at)
			depth = in / 4
			kids = kids[:max(0, min(len(kids), depth-1))]
		case in < 4*depth || strings.HasPrefix(w, "}") || strings.HasPrefix(w, ")"):
			// the end of what stands above, `}` of a host's body
		case strings.HasPrefix(w, "module "):
			if strings.HasSuffix(w, "}") { // on one line, it and its members are one
				add(lastWord(strings.TrimPrefix(w, "module ")), at)
				continue
			}
			add("", at)
			depth++
			kids = append(kids[:len(kids):len(kids)], lastWord(strings.TrimSuffix(strings.TrimPrefix(w, "module "), "{")))
		case strings.HasPrefix(w, "use "):
			add("", at)
			u := strings.Fields(strings.ReplaceAll(w, "`", ""))
			a := u[1][strings.LastIndexByte(u[1], '/')+1:]
			if len(u) > 3 && u[2] == "as" {
				a = u[3]
			}
			m.aliases[a] = u[1]
		default:
			if strings.HasPrefix(w, "repr ") && strings.HasSuffix(w, " record") {
				m.record = true
				if f.records == nil {
					f.records = map[string]bool{}
				}
				f.records[strings.Join(append([]string{m.path}, kids...), "/")] = true
			}
			if n := declared(w); n != "" && !(PlantDeclarationRunsOn && len(m.decls)%7 == 0) {
				add(n, at)
			}
		}
	}
	end(i)
	if m != nil && m.to == 0 {
		m.to = i
	}
	for _, a := range axioms { // of a set of one of the file's modules, wherever it stands among them
		for p, m := range f.of {
			if m.path == p && strings.Contains(f.text[a.from:a.to], "`"+p+"`.") {
				a.in = m
				m.decls = append(m.decls, a)
				break
			}
		}
	}
}

// PlantDeclarationRunsOn takes some declarations for the end of the one before (TestAPartsDeclarationsAreTheReaders).
var PlantDeclarationRunsOn bool

// declared is the word a declaration's first line names, "" where the line begins none.
func declared(l string) string {
	word, rest, _ := strings.Cut(l, " ")
	switch word {
	case "fn", "set", "axiom", "repr", "notation":
		if word == "notation" {
			rest = strings.TrimPrefix(rest, "fn ")
		}
		return lastWord(rest)
	case "where", "ensure", "pure", "implicit", "throws", "host", "import", "calls", "ordered", "lib", "index":
		return ""
	}
	if strings.HasPrefix(rest, "∈ ") || strings.HasPrefix(rest, "= ") || strings.HasPrefix(rest, ":= ") {
		return lastWord(l)
	}
	return ""
}

// oneSpelling is a name as a program writes it, `_2d` where a declaration has `-2d`: the two are one name.
func oneSpelling(w string) string { return strings.ReplaceAll(w, "-", "_") }

// lastWord is the last word of the name a text begins with: Int64 of `go`.Int64, f* of `f*`.
func lastWord(s string) string {
	for {
		var w string
		if strings.HasPrefix(s, "`") {
			w, s, _ = strings.Cut(s[1:], "`")
		} else {
			i := 0
			for i < len(s) && !strings.ContainsRune(" (.`=⊆,", rune(s[i])) && s[i] < 0x80 || i < len(s) && s[i] >= 0x80 && !strings.HasPrefix(s[i:], "⊆") && !strings.HasPrefix(s[i:], "∈") {
				i++
			}
			w, s = s[:i], s[i:]
		}
		if !strings.HasPrefix(s, ".") {
			return oneSpelling(w)
		}
		s = s[1:]
	}
}

// wordsOf gives each word of a text, its lines' comments aside: a name, a name in backquotes whole and by its words, and a path, `go/net`, by each of its.
func wordsOf(text string, word func(string)) {
	for l := range strings.Lines(text) {
		if i := strings.Index(l, "//"); i >= 0 && !strings.Contains(l[:i], `"`) { // after a quote it may be a text's, `"https://…"`
			l = l[:i]
		}
		from := -1
		quote := -1
		for i, r := range l {
			if r == '`' {
				if quote >= 0 {
					word(oneSpelling(l[quote:i]))
					quote = -1
				} else {
					quote = i + 1
				}
			}
			if r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= 0x80 && (unicode.IsLetter(r) || unicode.IsNumber(r)) {
				if from < 0 {
					from = i
				}
				continue
			}
			if from >= 0 {
				word(l[from:i])
				from = -1
			}
		}
		if from >= 0 {
			word(l[from:])
		}
	}
}

// reached is the closure of what texts mention.
type reached struct {
	owner   map[string][]*partFile // a module's path to its files, of every layer
	up      map[string][]string
	words   map[string]bool
	asked   map[string]bool
	waiting map[string][]*decl // the declarations of the modules opened that no word has named
	says    []func()           // what is left to follow
	own     map[string]bool    // the words of the declarations kept from here on, nil for none
	takers  []taker            // who takes each kind, and who gets a value out of it, of all the target
	// elsewhere are, by a module, the axioms of its sets that stand in another's file
	elsewhere map[string][]taker
	within    map[string][]string // what an axiom of the target puts a set in, by their words
	products  map[string][]string // a host's product to the modules that say it is one
	named     map[string]bool     // the words of the program and of the declarations kept
	did       *undo               // what it sets in the files, nil where nobody else reads them (Reads)
}

func (r *reached) text(s string, in *modText) {
	for _, p := range mentions(s) {
		r.path(p)
	}
	wordsOf(s, func(w string) { r.word(w, in) })
}

func (r *reached) word(w string, in *modText) {
	if in != nil {
		if !PlantPartNotClosed {
			r.alias(w, in)
		}
	}
	if (in != nil || r.own != nil) && !r.named[w] { // by the program or by a declaration it needs, not by the list of a target's sets, which has each
		r.named[w] = true
		r.product(w)
	}
	if r.words[w] {
		return
	}
	r.words[w] = true
	for _, d := range r.waiting[w] {
		r.keep(d)
	}
	delete(r.waiting, w)
}

// alias opens what w is by a `use` of the module or of one it is inside of, all of which are open.
func (r *reached) alias(w string, in *modText) {
	if p := in.aliases[w]; p != "" {
		r.path(p)
	}
	for i := strings.LastIndexByte(in.path, '/'); i > 0 && !PlantOuterUseUnread; i = strings.LastIndexByte(in.path[:i], '/') {
		for _, f := range r.owner[in.path[:i]] {
			if m := f.of[in.path[:i]]; m != nil && m.aliases[w] != "" {
				r.path(m.aliases[w])
			}
		}
	}
}

// PlantOuterUseUnread leaves out what a module says through the import of one it is inside of (TestAPartThatIsNotClosedIsSeen).
var PlantOuterUseUnread bool

// product opens what makes a host's product of a record, where a record is written and the product named (ADR 0285).
func (r *reached) product(w string) {
	if PlantProductUnread {
		return
	}
	if w == "record" {
		for d, ms := range r.products {
			if r.named[d] {
				for _, m := range ms {
					r.path(m)
				}
			}
		}
	} else if r.named["record"] {
		for _, m := range r.products[w] {
			r.path(m)
		}
	}
}

func (r *reached) keep(d *decl) {
	if d.kept {
		return
	}
	d.kept = true
	if r.did != nil {
		r.did.kept = append(r.did.kept, d)
	}
	if r.own != nil {
		r.own[d.name] = true
	}
	for _, t := range r.elsewhere[d.in.path] {
		if t.kind == d.name {
			r.says = append(r.says, func() { r.path(t.module) })
		}
	}
	if !PlantPartNotClosed {
		r.says = append(r.says, func() {
			says := d.in.file.text[d.from:d.to]
			if strings.Contains(says, " call ") { // a symbol of another header's, by the header its module uses (ADR 0141)
				for _, p := range d.in.aliases {
					r.path(p)
				}
			}
			r.text(says, d.in)
			given, put := reGiven.MatchString(says) && !PlantPartWithoutTakers, reAnyIn.MatchString(says) && !PlantPartWithoutGivers
			if given || put {
				wordsOf(says, func(w string) {
					in := r.sets(w)
					for _, t := range r.takers {
						if (t.kind == w || given && slices.Contains(in, t.kind)) && (t.out && put || !t.out && given) {
							r.path(t.module)
							r.text(t.name, nil)
						}
					}
				})
			}
		})
	}
}

// sets are those that the kind w is in, as the axioms of the whole target say.
func (r *reached) sets(w string) (out []string) {
	if PlantTakenExactly {
		return nil
	}
	for todo := r.within[w]; len(todo) > 0; todo = todo[1:] {
		if s := todo[0]; !slices.Contains(out, s) {
			out = append(out, s)
			todo = append(slices.Clone(todo), r.within[s]...)
		}
	}
	return out
}

func (r *reached) path(p string) {
	if r.asked[p] {
		return
	}
	r.asked[p] = true
	if !PlantAboveUnread {
		for _, u := range r.up[p] {
			r.path(u)
		}
	}
	for { // its module's, or the module it is a child of: `go/bufio/Reader` is go/bufio's
		for _, f := range r.owner[p] {
			f.read()
			for _, m := range f.of {
				if m.path == p && !m.open {
					r.open(m)
				}
			}
		}
		// and those it is inside of, whose sets it may say by a bare name
		i := strings.LastIndexByte(p, '/')
		if i < 0 || len(r.owner[p]) > 0 && PlantOutsideUnread {
			return
		}
		p = p[:i]
	}
}

func (r *reached) open(m *modText) {
	m.open = true
	if r.did != nil {
		r.did.opened, r.did.kept = append(r.did.opened, m), append(r.did.kept, m.decls...)
	}
	whole := slices.Contains(compilerMentions, m.path)
	for _, d := range m.decls {
		switch {
		case d.name == "":
			d.kept = true
		case whole || r.words[d.name]:
			r.keep(d)
		default:
			c := d.calls()
			if c != "" && c != d.name && r.words[c] {
				r.keep(d)
				continue
			}
			if ls := d.labels(); len(ls) > 0 {
				if slices.ContainsFunc(ls, func(l string) bool { return r.words[l] }) {
					r.keep(d)
					continue
				}
				for _, l := range ls {
					r.waiting[l] = append(r.waiting[l], d)
				}
			}
			r.waiting[d.name] = append(r.waiting[d.name], d)
			if c != "" && c != d.name {
				r.waiting[c] = append(r.waiting[c], d)
			}
		}
	}
	at := len(r.up)
	aboves(m.file.text[m.from:m.to], r.up)
	if len(r.up) > at { // edges from what was asked before
		for p := range r.asked {
			if strings.HasPrefix(p, m.path+"/") {
				for _, u := range r.up[p] {
					r.path(u)
				}
			}
		}
	}
}

func (r *reached) follow() {
	for len(r.says) > 0 {
		f := r.says[len(r.says)-1]
		r.says = r.says[:len(r.says)-1]
		f()
	}
}

// partFor is what src needs of the target's folders, nil where that is all of it.
func partFor(on *core.Folders, src, name string, dirs, libDirs []string) *part {
	b := partBase(on, name, dirs, libDirs)
	if b == nil {
		return nil
	}
	b.texts.file(src)
	return b.of(b.texts.said)
}

// basePart is what a load of a target reads whatever the program says, from which each program's part is reached.
type basePart struct {
	*reached
	files []*partFile
	read  []string // the files of what belongs to the whole target
	texts *libTexts
	hash  hash.Hash // of what is read
}

// partBase is the target's, nil where it has no file of modules and so no part.
func partBase(on *core.Folders, name string, dirs, libDirs []string) *basePart {
	r := &reached{named: map[string]bool{}, within: map[string][]string{}, products: map[string][]string{}, elsewhere: map[string][]taker{}, owner: map[string][]*partFile{}, up: map[string][]string{}, words: map[string]bool{}, asked: map[string]bool{}, waiting: map[string][]*decl{}}
	base := sha256.New() // of what every program reads
	var files []*partFile
	var always, read []string
	index := map[string]*partIndex{}
	// the target's files and those of each it glues, windows' of win32 and of llvm, on every layer: what one mentions another declares
	names := []string{name}
	for i := 0; i < len(names); i++ {
		for _, d := range dirs {
			if d == "" {
				continue
			}
			ix := index[d]
			if ix == nil {
				ix = indexOf(d)
				index[d] = ix
			}
			at := filepath.Join(d, names[i])
			if _, err := os.Stat(at); err != nil {
				at += ".oro"
			}
			on.Walk(at, func(p string, e fs.DirEntry, err error) error {
				if err != nil || e.IsDir() || !strings.HasSuffix(p, ".oro") {
					return nil
				}
				ms, takers, text := ix.modules(p, e)
				for _, t := range takers {
					if t.product {
						r.products[t.kind] = append(r.products[t.kind], t.module)
						continue
					}
					if t.within != "" {
						r.within[t.kind] = append(r.within[t.kind], t.within)
						continue
					}
					if t.above {
						if !PlantAboveElsewhereUnread {
							r.elsewhere[t.of] = append(r.elsewhere[t.of], t)
						}
						continue
					}
					r.takers = append(r.takers, t)
				}
				if len(ms) > 0 {
					f := &partFile{path: p, mods: ms}
					files = append(files, f)
					for _, m := range ms {
						r.owner[m] = append(r.owner[m], f)
					}
					return nil
				}
				if text == "" {
					b, _ := core.ReadSource(p)
					text = string(b)
				}
				always, read = append(always, text), append(read, p)
				fmt.Fprintf(base, "%s\x00%d\x00%s", p, len(text), text)
				aboves(text, r.up)
				for _, g := range glued(text) {
					if !slices.Contains(names, g) && !PlantPartOfItsOwnName {
						names = append(names, g)
					}
				}
				return nil
			})
		}
	}
	for _, ix := range index {
		ix.save()
	}
	if len(files) == 0 {
		return nil
	}
	texts := &libTexts{on: on, dirs: libDirs, read: map[string]bool{}}
	texts.fragments()
	fragments := texts.said
	texts.said = nil
	for _, t := range append(always, fragments...) {
		r.text(t, nil)
	}
	for _, t := range fragments {
		fmt.Fprintf(base, "\x00%d\x00%s", len(t), t)
	}
	// WHICH ONE IS READ IS SAID TOO. Two folders may each have a fragment of one package, and both may lie in the program's own, which is a root itself: the texts are the same whichever `-lib` names, and what was proven of the one was
	// taken of the other (libroots-2027-01-01). A fragment is its package's under the first root that has it, so the roots are written in their order with what is where in each. PlantFragmentsInNoOrder.
	if !PlantFragmentsInNoOrder {
		base.Write([]byte(texts.found.String()))
	}
	if !PlantCompilerUnread {
		for _, m := range compilerMentions {
			r.path(m)
		}
	}
	r.follow()
	return &basePart{r, files, read, texts, base}
}

// PlantFragmentsInNoOrder keys a load by the texts of the libraries' fragments and not by where each is, as before (TestTheStoreKnowsWhichLibraryIsRead).
var PlantFragmentsInNoOrder bool

// of is the part of a program of these texts.
func (r *basePart) of(mine []string) *part {
	files, base := r.files, r.hash
	out := &part{read: r.read, without: map[string]bool{}, text: map[string]string{}, cut: map[string]bool{}, own: map[string]bool{}}
	for _, f := range files {
		if t := f.said(); t != "" {
			fmt.Fprintf(base, "%s\x00%d\x00%s", f.path, len(t), t)
		}
	}
	out.base = fmt.Sprintf("%x", base.Sum(nil))
	r.own = out.own
	for _, t := range mine {
		r.text(t, nil)
	}
	r.follow()
	key := sha256.New()
	fmt.Fprintf(key, "%s", out.base)
	for _, f := range files {
		for _, m := range f.mods {
			if f.of == nil || f.of[m] == nil || !f.of[m].open {
				out.cut[m] = true
			}
		}
		for _, m := range f.of { // a map's order is no matter: each goes to its own, and the list is sorted where it is said
			for _, d := range m.decls {
				if f.records[d.mod] {
					if out.members == nil {
						out.members = map[string][]string{}
					}
					out.members[d.mod] = append(out.members[d.mod], d.name)
				}
			}
		}
		t := f.said()
		if t == "" {
			out.without[f.path] = true
			continue
		}
		out.text[f.path], out.read = t, append(out.read, f.path)
		fmt.Fprintf(key, "%s\x00%d\x00%s", f.path, len(t), t)
	}
	out.key = fmt.Sprintf("%x", key.Sum(nil))
	return out
}

// said is the file's text with each declaration nobody named left empty, each line in its place, and "" where none of its modules is open.
func (f *partFile) said() string {
	if f.of == nil {
		return ""
	}
	type span struct{ from, to int }
	var gone []span
	open := false
	for _, m := range f.of {
		if !m.open {
			gone = append(gone, span{m.from, m.to})
			continue
		}
		open = true
		for _, d := range m.decls {
			if !d.kept {
				gone = append(gone, span{d.from, d.to})
			}
		}
	}
	if !open {
		return ""
	}
	slices.SortFunc(gone, func(a, b span) int { return a.from - b.from })
	var b strings.Builder
	i := 0
	for _, g := range gone {
		if g.from < i {
			continue // a module's, with an axiom of its own
		}
		b.WriteString(f.text[i:g.from])
		for range strings.Count(f.text[g.from:g.to], "\n") {
			b.WriteByte('\n')
		}
		i = g.to
	}
	b.WriteString(f.text[i:])
	return b.String()
}

// PlantOutsideUnread leaves out a module's enclosing ones, as before: a program of the inner one alone reads the outer's set as a kind nothing declares (TestAPartThatIsNotClosedIsSeen).
var PlantOutsideUnread bool

// PlantPartOfItsOwnName reads what the target's own files mention and nothing of what it glues (TestAPartThatIsNotClosedIsSeen).
var PlantPartOfItsOwnName bool

// glued are the targets a target's file says it glues.
func glued(text string) (out []string) {
	for l := range strings.Lines(text) {
		if f := strings.Fields(l); len(f) >= 2 && l[0] == 'g' && f[0] == "glue" {
			for _, g := range f[1:] {
				if strings.HasPrefix(g, "//") {
					break
				}
				out = append(out, strings.Trim(g, ",;"))
			}
		}
	}
	return out
}

// modulesAlone are the modules a target's file declares at its margin, and whether they, and axioms of their sets, are all it declares there, each of a path with a slash.
func modulesAlone(text string) (ms []string, only bool) {
	var axioms []string
	for l := range strings.Lines(text) {
		l = strings.TrimRight(l, "\r\n")
		if l == "" || l[0] == ' ' || l[0] == '\t' || l[0] == '}' || strings.HasPrefix(l, "//") {
			continue
		}
		if strings.HasPrefix(l, "axiom ") {
			axioms = append(axioms, l)
			continue
		}
		f := strings.Fields(strings.TrimPrefix(l, "pub "))
		if len(f) < 2 || f[0] != "module" || !strings.Contains(f[1], "/") {
			return nil, false
		}
		ms = append(ms, strings.Trim(f[1], "`{"))
	}
	for _, l := range axioms {
		if !slices.ContainsFunc(ms, func(m string) bool { return strings.Contains(l, "`"+m+"`.") }) {
			return nil, false
		}
	}
	return ms, len(ms) > 0
}

// mentions are the words of a text that have a slash in them, but for its lines of comment: every path it names is one, and what else is one names nothing.
func mentions(text string) []string {
	seen := map[string]bool{}
	var out []string
	for l := range strings.Lines(text) {
		if !strings.Contains(l, "/") || strings.HasPrefix(strings.TrimLeft(l, " \t"), "//") {
			continue
		}
		for _, w := range strings.FieldsFunc(l, func(r rune) bool {
			return r != '/' && r != '_' && r != '-' && (r < '0' || r > '9' && r < 'A' || r > 'Z' && r < 'a' || r > 'z' && r < 128)
		}) {
			if strings.Contains(w, "/") && !seen[w] {
				seen[w] = true
				out = append(out, w)
			}
		}
	}
	return out
}

// libTexts are texts and those of each module along dirs that they use and those use, each file once.
type libTexts struct {
	on     *core.Folders // the load's
	dirs   []string
	read   map[string]bool
	sought map[string]bool // the modules looked for along dirs, each once
	said   []string
	found  strings.Builder // each root of a library with its fragments, in the order the roots are asked
}

// ModulesSought counts the modules looked for along the folders; PlantModuleSoughtEach looks at each `use` for a module that one before it named, as before (TestAModuleIsSoughtOnceALoad).
var (
	ModulesSought         tally.N
	PlantModuleSoughtEach bool
)

func (r *libTexts) file(p string) {
	if r.read[p] {
		return
	}
	r.read[p] = true
	if b, err := core.ReadSource(p); err == nil {
		r.text(string(b))
	}
}

func (r *libTexts) text(s string) {
	r.said = append(r.said, s)
	for l := range strings.Lines(s) {
		f := strings.Fields(l)
		if len(f) < 2 || f[0] != "use" {
			continue
		}
		m := strings.Trim(f[1], "`;")
		if r.sought[m] && !PlantModuleSoughtEach {
			continue
		}
		if r.sought == nil {
			r.sought = map[string]bool{}
		}
		r.sought[m] = true
		ModulesSought.Inc()
		for _, d := range r.dirs {
			if d != "" && core.ExactFile(d, m+".oro") {
				r.file(filepath.Join(d, filepath.FromSlash(m)+".oro"))
			}
		}
	}
}

// fragments reads the fragments along dirs, which a load reads whatever the program says.
func (r *libTexts) fragments() {
	for _, d := range r.dirs {
		if d == "" {
			continue
		}
		first := true
		fragmentsIn(r.on, d, func(p, text string, err error) error {
			if rel, no := filepath.Rel(d, p); err == nil && no == nil {
				if first {
					r.found.WriteString("\x00root")
				}
				first = false
				fmt.Fprintf(&r.found, "\x00%s\x00%x", filepath.ToSlash(rel), sha256.Sum256([]byte(text)))
			}
			if err == nil && !r.read[p] {
				r.read[p] = true
				r.text(text)
			}
			return nil
		})
	}
}
