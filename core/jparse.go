package core

import (
	"errors"
	"fmt"
	"github.com/hamzamez/oroboros/tally"
	"maps"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"
)

// parse_J, spec/j.md §2–3: J's text read into abstract.md's trees
// (core/abs.go), from which D gives the core term (abstract.md §9.1, R2). Where
// J has one form for what today's notation wrote two ways, the tree is the one
// whose D-image is the same (spec/j.md §7); today's reader is deleted (step 5b).

type parser struct {
	// notations are this file's notations as it writes them, each with the definition it applies, `g.peg` ↦ `g.peg` and, asked for, `peg` ↦ `g.peg` (ADR 0251, 0258)
	notations map[string]string
	// imports memoizes what registerSets reads of the modules this source
	// uses, across the sources of one load (Imports); nil reads them afresh
	imports *Imports
	// claims are the named claims a target file declares, `set Q = fn(…)`,
	// so a later `repr Q c(…)` is Q's C signature (ADR 0174)
	claims map[string]bool
	// pending are forms a declaration makes beside itself, an inline claim's
	// own declaration (ADR 0175), emitted before it
	pending []TargetForm
	written string // the last template read, its holes named (fewer)
	// pubStarts, where it is set, records the offset of each item a module or a fragment declares that a program may
	// name: where `pub` goes (TargetItemStarts, the migration to ADR 0078's rule for targets)
	pubStarts *[]int
	inModule  int
	// localFn is the local named λ whose header is being read, for its refusals
	localFn string

	// mods are the `module { }` blocks the parser is inside, innermost last:
	// a block's scope is its braces (j.md §2.1), so its close restores the
	// enclosing module (book finding 15)
	mods []string
	// file is the module the file itself is, "" for a program: what a block at its top closes into
	file string
	// consts are the file's integer constants by name, `cap = 100`, which
	// a range's end may name (Padoa's eliminability, as setDefs)
	consts map[string]*big.Int
	// target is a target file's reading (jreadtarget.go), whose `NAME ∈ S =
	// host …` is a host constant it reads itself
	target bool
	toks   []token
	i      int
	parens []bool // the open brackets: true for ( and [, where a line break is a space

	// a module read for the sets it gives (importSets): the modules being read so, each import's alias there and the name for its path, and those names' paths
	inside        map[string]bool
	alias, hidden map[string]string

	blocks *has // whether the file has a module block, nil until asked

	own      map[string]bool   // the sets this scope defines, a file or a block of it
	hostSets map[string]string // the sets a target's module has defined so far

	sets     map[string]string // a set's J name → its name in the abstract syntax (Result → result)
	folded   map[Expr]*big.Int
	indexed  map[Expr]bool   // applications written as indexing, t[i]
	ensures  bool            // reading an `ensure`, where `x ↦ _` is a claim
	overSets map[string]bool // the names that are sets in the definition being read: its header's and an arm's (setcase.go)
	labels   map[string]part // the labels an arm of a case on a set names, by which its body goes over the parts
	taking   bool            // reading a host declaration's `where`, where `x ↦ _` says the call takes x's
	at       int
	numbered bool // reading an LLVM target's model, whose templates number their holes
	// grouped are the expressions written in parentheses: `(A × B) × C` is a
	// pair whose first component is a pair, TLA+'s product, where the chain
	// `A × B × C` is a triple (ADR 0065).
	grouped map[Expr]bool
	// setDefs are the module's set definitions, `set Head = S`, by J name: an
	// explicit definition, eliminated by unfolding where it is used (Padoa's
	// eliminability: a definitional extension is conservative), so a header
	// names its own set and the checker sees the set it denotes (ADR 0084).
	setDefs map[string]Expr
	// over is, in a block, each set of the enclosing module's whose definition says a name the block defines as its own (takesOver)
	over    map[string]string
	unpub   map[string]string // the sets the modules it uses define and keep, by the name they would have here, each with its module
	setAt   map[string]int    // the line each set of the file that is no variant is defined on
	early   string            // what is wrong with the first one named before it
	namedAt map[string]int    // the line each name was first used as a set on, where nothing had defined it
	// setFns are the module's set-valued functions, `set F(x̄) = e` with e no
	// union of tags (ADR 0064 item 7): an abbreviation over parameters,
	// F(ā) unfolded to e[ā/x̄] where it is used (substExpr)
	setFns map[string]setFn
	// proof is whether a lemma's block is being read, its statements the steps
	proof bool
	// defining is the set a `set Head = S` is defining, and selfRef whether
	// S mentioned it: a recursive type (data.md §1)
	defining string
	selfRef  bool
	// resultHoles name a host template's destinations by its result binders,
	// for a group result: `${n}` is %r0 when n is the first (jreadtarget.go).
	resultHoles map[string]string
	// outScopes are the scopes outTables made, by the scope: the region's
	// name and the call lent it.
	outScopes map[*Local]outScope
}

type outScope struct {
	region string
	call   Expr
	holds  Expr // the set of its elements, a claim of what the call wrote
}

func (p *parser) peek() token { return p.toks[p.i] }
func (p *parser) peekN(n int) token {
	if p.i+n < len(p.toks) {
		return p.toks[p.i+n]
	}
	return p.toks[len(p.toks)-1]
}

// next consumes a token; the end of input is never consumed, so a parse that
// reads past it reports where it stands rather than reading beyond the tokens.
func (p *parser) next() token {
	t := p.toks[p.i]
	if t.kind != tEOF {
		p.i++
	}
	return t
}

func (p *parser) is(text string) bool {
	t := p.peek()
	return (t.kind == tSym || t.kind == tIdent) && t.text == text
}

func (p *parser) accept(text string) bool {
	if p.is(text) {
		p.next()
		return true
	}
	return false
}

func (p *parser) expect(text string) error {
	if !p.accept(text) {
		return p.errorf("%s where %q was expected", p.peek(), text)
	}
	return nil
}

func (p *parser) errorf(f string, args ...any) error {
	return fmt.Errorf("line %d: "+f, append([]any{p.peek().line}, args...)...)
}

// inParens reports whether a line break is a space here: inside ( or [.
func (p *parser) inParens() bool { return len(p.parens) > 0 && p.parens[len(p.parens)-1] }

func (p *parser) open(paren bool) { p.parens = append(p.parens, paren) }
func (p *parser) close()          { p.parens = p.parens[:len(p.parens)-1] }

// lineEnds reports whether a line break before the next token ends what is
// being read (spec/j.md §1.7).
func (p *parser) lineEnds() bool { return p.peek().nl && !p.inParens() }

// endOfStatement consumes the separators after a statement: `;` or line breaks.
func (p *parser) endOfStatement() {
	for p.accept(";") {
	}
}

// ---- declarations ----

// ReadProgram reads a program in J into declaration trees. module is the path
// a library file is found at, whose header J does not write (ADR 0064 item 1),
// and "" for an entry file; root is the repository, whose lib/ holds the
// modules imported, to know which of their names are sets.
func ReadProgram(src, module, dir, root string) ([]Decl, error) {
	return readProgram(nil, src, module, dir, root)
}

// readProgram is ReadProgram within a load, what it looks up of its imports found on im's path.
func readProgram(im *Imports, src, module, dir, root string) (read []Decl, err error) {
	nots, unasked, err := notationsOf(im, src, dir, root)
	if err != nil {
		return nil, err
	}
	defer func() { err = writtenBare(err, src, unasked) }()
	toks, err := lexWith(src, keywords(nots))
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks, sets: map[string]string{"Option": "option", AddressSet: AddressType, EndingSet: EndingType}, folded: map[Expr]*big.Int{},
		indexed: map[Expr]bool{}, notations: nots, imports: im}
	p.registerSets(src, dir, root)
	p.file = module
	var decls []Decl
	if module != "" {
		decls = append(decls, &ModuleDecl{Path: module, At: p.nextAt()})
	}
	items, marked, err := p.items()
	if err == nil {
		err = p.wholeFile()
	}
	if err != nil {
		return nil, err
	}
	if p.early != "" {
		return nil, errors.New(p.early)
	}
	// THE FILE'S INTERFACE IS WRITTEN ACROSS ITS ITEMS (ADR 0078): its line the first marked definition's, the file's where none is
	first := map[string]int{}
	for _, d := range items {
		if dd, ok := d.(*DefDecl); ok {
			if _, seen := first[dd.Name]; !seen {
				first[dd.Name] = LineOf(dd)
			}
		}
	}
	for _, d := range p.interfaceDecls(module != "", marked) {
		var names []string
		switch x := d.(type) {
		case *PubDecl:
			names = x.Names
		case *ExportDecl:
			names = x.Names
		}
		line := 0
		for _, n := range names {
			if l := first[n]; l > 0 && (line == 0 || l < line) {
				line = l
			}
		}
		if line == 0 {
			line = 1
		}
		markLine(d, line)
		decls = append(decls, d)
	}
	for _, a := range slices.Sorted(maps.Keys(p.hidden)) {
		u := &UseDecl{Path: p.hidden[a], As: a, At: p.nextAt()}
		markLine(u, 1)
		decls = append(decls, u)
	}
	decls = append(decls, items...)
	return decls, nil
}

func (p *parser) nextAt() int { p.at++; return p.at }

// registerSets knows a set's J name from its declaration in this file or in an
// imported library.
func (p *parser) registerSets(src, dir, root string) {
	toks := p.toks
	p.setAt = definedAt(outsideBlocks(toks))
	for i := 0; i+1 < len(toks); i++ {
		if toks[i].kind == tIdent && toks[i].text == "set" && toks[i+1].kind == tIdent && declStart(toks, i) && isVariantAt(toks, i+2) {
			p.sets[toks[i+1].text] = unsetName(toks[i+1].text)
		}
		if toks[i].kind == tIdent && toks[i].text == "use" && toks[i].nl {
			path, alias := "", ""
			j := i + 1
			for ; j < len(toks) && (toks[j].kind == tIdent || toks[j].text == "/") && !(j > i+1 && toks[j].nl); j++ {
				if j > i+1 && toks[j].kind == tIdent && toks[j-1].kind == tIdent && !PlantAliasReadAsPath {
					break // `use PATH as a`: a name after a name is no part of the path
				}
				path += toks[j].text
			}
			if j+1 < len(toks) && toks[j].text == "as" && !toks[j].nl {
				alias = toks[j+1].text
			}
			if alias == "" {
				alias = path[strings.LastIndex(path, "/")+1:]
			}
			by := alias // what its names are written by here: the alias, or in a module read for its sets (inside) a name for its path (pathAlias)
			if p.inside != nil && !PlantCarriedSetCaptured {
				by = p.pathAlias(path)
				p.alias[alias] = by
			}
			for _, name := range p.imports.variants(path, dir, root) {
				p.sets[Spell(alias)+"."+name] = by + "." + unsetName(name)
			}
			if !PlantSetFnsUnimported {
				p.importSets(path, alias, by, dir, root)
			}
		}
	}
}

// definedAt is the line each set definition of toks is on.
func definedAt(toks []token) map[string]int {
	at := map[string]int{}
	for i := 0; i+2 < len(toks); i++ {
		if toks[i].kind == tIdent && toks[i].text == "set" && toks[i+1].kind == tIdent && toks[i+2].text == "=" && !isVariantAt(toks, i+2) && declStart(toks, i) {
			at[toks[i+1].text] = toks[i].line
		}
	}
	return at
}

// A BLOCK IS A MODULE, SO WHAT IT DEFINES ENDS WITH IT (ADR 0064, 0271): inside, the file's sets and constants are in scope and its own shadow them; after it, neither its
// sets nor its constants are, and another block defines its own. They were left to the rest of the file, `0..cap` reading a constant of a module it never named.
// scope is that of the module whose text begins at toks[i], and answers its end. PlantBlockLeavesItsSets.
func (p *parser) scope(i int) func() {
	if PlantBlockLeavesItsSets {
		return func() {}
	}
	defs, fns, consts, at, named, own, over := p.setDefs, p.setFns, p.consts, p.setAt, p.namedAt, p.own, p.over
	p.setDefs, p.setFns, p.consts = maps.Clone(defs), maps.Clone(fns), maps.Clone(consts)
	p.namedAt, p.own, p.setAt = nil, nil, maps.Clone(at)
	if end, _ := blockAt(p.toks, i); end > 0 {
		if p.setAt == nil {
			p.setAt = map[string]int{}
		}
		for _, v := range importedVariants(p.toks[i:end]) { // the block's variant, which an enclosing scope's definition of the name gives way to
			delete(p.setAt, v)
		}
		maps.Copy(p.setAt, definedAt(p.toks[i:end]))
		p.over = maps.Clone(over)
		for _, n := range blockDeclares(p.toks[i:end]) {
			p.takesOver(n)
		}
	}
	return func() {
		p.setDefs, p.setFns, p.consts, p.setAt, p.namedAt, p.own, p.over = defs, fns, consts, at, named, own, over
	}
}

// takesOver marks each set in scope whose definition names n, which the block about to be read defines for itself: unfolded there, the definition would say the block's n, and the enclosing module's has no
// name in it, so the use is refused (setClash). An integer constant and a set are already their values (constantsIn, set).
func (p *parser) takesOver(n string) {
	if PlantSetReadWhereUsed {
		return
	}
	const other = "#other"
	names := func(e Expr) bool {
		for _, m := range []string{n, Unspell(n), unsetName(n)} {
			if out, ok := substExpr(e, map[string]Expr{m: &Var{Name: other}}); ok && exprNames(out, other) {
				return true
			}
		}
		return false
	}
	mark := func(set string) {
		if p.over == nil {
			p.over = map[string]string{}
		}
		p.over[set] = n
	}
	for set, e := range p.setDefs {
		if names(e) {
			mark(set)
		}
	}
	for set, fn := range p.setFns {
		if !slices.Contains(fn.params, n) && !slices.Contains(fn.params, Unspell(n)) && names(fn.body) {
			mark(set)
		}
	}
}

// setClash refuses the set named where a name its definition says is another's.
func (p *parser) setClash(set string) {
	if n := p.over[set]; n != "" && p.early == "" {
		p.early = fmt.Sprintf("line %d: the set %s is defined with the enclosing module's %s, and this module defines a %s of its own, which is another: give one of the two another name",
			p.toks[max(p.i-1, 0)].line, set, n, n)
	}
}

// blockDeclares is what the block whose `module` is toks[0] declares itself.
func blockDeclares(toks []token) []string {
	var out []string
	depth := 0
	for i := 0; i+2 < len(toks); i++ {
		if t := toks[i]; t.kind == tSym && t.text == "{" {
			depth++
		} else if t.kind == tSym && t.text == "}" {
			depth--
		}
		if depth != 1 || toks[i].kind != tIdent || !declStart(toks, i) {
			continue
		}
		if a, b := toks[i], toks[i+1]; (a.text == "fn" || a.text == "set" || a.text == "notation") && b.kind == tIdent {
			out = append(out, b.text)
		} else if b.kind == tSym && (b.text == "=" || b.text == "∈") {
			out = append(out, a.text)
		}
	}
	return out
}

// defineSet is the scope's one definition of the set jn, which an enclosing scope's gives way to.
func (p *parser) defineSet(jn string) error {
	if p.own[jn] {
		return p.errorf("set %s is defined twice", jn)
	}
	if p.own == nil {
		p.own = map[string]bool{}
	}
	p.own[jn] = true
	delete(p.over, jn)
	delete(p.setDefs, jn)
	delete(p.setFns, jn)
	return nil
}

// PlantBlockLeavesItsSets leaves a block's sets and constants to the rest of its file, as before (TestABlocksDefinitionsEndWithIt).
var PlantBlockLeavesItsSets bool

// declStart reports whether toks[i] begins a declaration: it begins a line, or
// it follows the markers that begin one, `pub` and `export` (ADR 0078), or a
// block's `{` or a `;`, as in `module m { pub set T = 0..4 }`.
func declStart(toks []token, i int) bool {
	for j := i; j >= 0; j-- {
		if toks[j].nl || j == 0 || toks[j-1].kind == tSym && (toks[j-1].text == "{" || toks[j-1].text == "}" || toks[j-1].text == ";") {
			return true
		}
		if k := toks[j-1]; k.kind != tIdent || (k.text != "pub" && k.text != "export") {
			return false
		}
	}
	return false
}

// importedVariants is the variant set names a module declares, as J spells
// them, read from its source's tokens.
func importedVariants(toks []token) []string {
	var out []string
	for i := 0; i+1 < len(toks); i++ {
		if toks[i].kind == tIdent && toks[i].text == "set" && toks[i+1].kind == tIdent && declStart(toks, i) && isVariantAt(toks, i+2) {
			out = append(out, toks[i+1].text)
		}
	}
	return out
}

// Imports memoizes, for ONE LOAD, what the reader reads of the modules its
// sources use: each directory's repository root, and each imported file's
// tokens and variant names. Within a load the files are fixed, so each is a
// function of its path and the memo changes no answer. It is passed down a
// load explicitly, never held by the package, since a process may rewrite a
// file between two loads (a test's temporary module). Without it a Go
// compile read and lexed lib/result.oro twice per `use result` in each of the
// target's files, and walked up to go.mod by os.Stat for each
// (golibtime-2026-11-28). A nil *Imports memoizes nothing.
type Imports struct {
	// path is the load's search path, the directories its modules are found in (onPath); nil where the reader is given none, a target's files
	path  []string
	roots map[string]rootAt
	files map[string]*importedFile
	// listed is what each folder an import may be in holds, by a listing of it (holds)
	listed map[string]map[string]bool
	// Folders is what this load's folders held when first listed, the load's own where its maker gave it (emit/loadpart.go)
	Folders *Folders
	// parts is what the files of each package provide, by its folder: of a module, the first file that does (fragmentOf)
	parts map[string]map[string]string
	// Without are the target's files the load leaves out, which its program does not mention (emit/loadpart.go)
	Without map[string]bool
	// Text is what it reads of a file instead of the whole, by file (emit/loadpart.go)
	Text map[string]string
	// program is the file being compiled, which no `use` names; and far the imports a library's file has, of the libraries alone (from)
	program string
	far     *Imports
}

// from is the imports that a file's own `use`s are read by. A NAME IS LOOKED UP FROM WHERE IT IS WRITTEN, as every other is: the folder of the program stands before the libraries for the program's files, and is not there for a
// library's. A person's chars.oro beside the program was the `chars` of the library's text (leavingnext2-2026-12-31). PlantLibrarySeesTheProgram.
func (im *Imports) from(file string) *Imports {
	if im == nil || len(im.path) < 2 || PlantLibrarySeesTheProgram || !libraryFile(im.path, file) {
		return im
	}
	if im.far == nil {
		far := *im
		far.path, far.program, far.far = im.path[1:], "", nil
		far.files = map[string]*importedFile{}
		im.far = &far
		far.far = &far
	}
	return im.far
}

// libraryFile says that file is a library's, of a search path whose first folder is the program's: that of the folders holding it which is nearest to it is a library.
func libraryFile(dirs []string, file string) bool {
	most, of := -1, 0
	for i, d := range dirs {
		d = filepath.Clean(d)
		if r, err := filepath.Rel(d, file); err == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator)) && len(d) > most {
			most, of = len(d), i
		}
	}
	return of > 0
}

// PlantLibrarySeesTheProgram looks what a library's file uses up in the program's folder first, as before (TestALibraryIsNotTheProgramsToChange).
var PlantLibrarySeesTheProgram bool

type rootAt struct {
	dir string
	ok  bool
}

// importedFile is an import file as read: absent (not that exact name, or
// unreadable), or its tokens, or why they did not lex.
type importedFile struct {
	present  bool
	toks     []token
	lexErr   error
	variants []string
	// notations are the names its `pub notation` lines declare (ADR 0251), read from its text, before and apart from its tokens
	notations []string
	has       *has // nil until asked
}

// NewImports is an empty memo for one load.
func NewImports() *Imports {
	return &Imports{roots: map[string]rootAt{}, files: map[string]*importedFile{}}
}

// ImportsOn is an empty memo for a load whose modules are found on path.
func ImportsOn(path []string) *Imports {
	im := NewImports()
	if !PlantReaderFindsItsOwn {
		im.path = path
	}
	return im
}

// PlantReaderFindsItsOwn looks an import up under the repository above the file, or the working directory's, whatever path the load is given
// (TestTheReaderFindsWhatTheLoaderFinds).
var PlantReaderFindsItsOwn bool

// PlantImportsUnshared reads every import afresh, as with no memo: the answers
// are the same and only the reads differ (TestImportsAreMemoizedWithinALoad).
var PlantImportsUnshared bool

// ImportReads counts the import files read and lexed, for the memo's test.
var ImportReads tally.N

// on is the folders of im's load.
func (im *Imports) on() *Folders {
	if !im.memo() {
		return nil
	}
	if im.Folders == nil {
		im.Folders = NewFolders()
	}
	return im.Folders
}

func (im *Imports) memo() bool { return im != nil && !PlantImportsUnshared }

// holds is ExactFile of one name, ONE LISTING OF A FOLDER ANSWERING EVERY NAME ASKED OF IT: a target's files use its other modules, `use windows/windef`, and each was looked for in the library,
// where it is not, by a question of the system's own (loadwalk-2026-12-28). PlantFolderAskedEach.
func (im *Imports) holds(dir, name string) bool {
	if !im.memo() || PlantCaseBlind || PlantFolderAskedEach {
		return ExactFile(dir, name)
	}
	names, ok := im.listed[dir]
	if !ok {
		es, _ := im.on().List(dir) // none where there is no such folder
		names = make(map[string]bool, len(es))
		for _, e := range es {
			names[e.Name()] = true
		}
		if im.listed == nil {
			im.listed = map[string]map[string]bool{}
		}
		im.listed[dir] = names
	}
	return names[name]
}

// PlantFolderAskedEach asks the system of each file, as before; FoldersListed counts the folders listed (TestAFolderIsListedOnceALoad).
var PlantFolderAskedEach bool

var FoldersListed tally.N

func (im *Imports) root(dir string) (string, bool) {
	if !im.memo() {
		return rootAbove(dir)
	}
	if r, ok := im.roots[dir]; ok {
		return r.dir, r.ok
	}
	d, ok := rootAbove(dir)
	im.roots[dir] = rootAt{d, ok}
	return d, ok
}

// Root is Root(dir) through the memo.
func (im *Imports) Root(dir string) string {
	if r, ok := im.root(dir); ok {
		return r
	}
	return "."
}

// source is a file's text as the load reads it: THE PART THE LOAD HAS OF IT IS WHAT ANOTHER FILE'S `use` HAS TOO, and of one left out, nothing. A program that prints a line lexed a megabyte of
// Win32's, whole files for the sets they declare, of which the load had a tenth (loadwalk-2026-12-28). PlantImportsWhole.
func (im *Imports) source(path string) ([]byte, error) {
	if im.memo() && !PlantImportsWhole {
		if s, ok := im.Text[path]; ok {
			return []byte(s), nil
		}
		if im.Without[path] {
			return nil, nil
		}
	}
	return ReadSource(path)
}

// PlantImportsWhole reads the whole of each file a target's file uses, as before (TestAnImportIsReadInThePart).
var PlantImportsWhole bool

func (im *Imports) file(path string) *importedFile {
	if im.memo() {
		if f, ok := im.files[path]; ok {
			return f
		}
	}
	f := &importedFile{}
	if im.holds(filepath.Dir(path), filepath.Base(path)) {
		if b, err := im.source(path); err == nil {
			ImportReads.Inc()
			f.present = true
			f.notations = declaredNotations(string(b))
			// its own notations, from the `use` lines that begin it, so that a library using one is read
			nots, _, _ := notationsOf(im.from(path), string(b), filepath.Dir(path), im.Root(filepath.Dir(path)))
			f.toks, f.lexErr = lexWith(string(b), keywords(nots))
			if f.lexErr == nil {
				f.variants = importedVariants(f.toks)
			}
		}
	}
	if im.memo() {
		im.files[path] = f
	}
	return f
}

// importFiles are the files a source's `use PATH` is read from, in order. Where the load has a search path, they are those the loader reads (onPath), so that the reader and the loader agree on
// which file it is (onepath-2026-12-19). Where it has none, a target's file or a fragment: lib/PATH.oro under the root, PATH.oro beside the source, and last, for a
// source outside every repository (a test's temporary file), lib/PATH.oro under
// the working directory's repository, where the drivers' search path `lib`
// finds it.
func (im *Imports) importFiles(path, dir, root string) []string {
	if im != nil && im.path != nil {
		if file, ok := im.onPath(im.path, path); ok {
			return []string{file}
		}
		return nil
	}
	files := []string{filepath.Join(root, "lib", path+".oro"), filepath.Join(dir, filepath.Base(path)+".oro")}
	if _, ok := im.root(dir); !ok {
		if r, ok := im.root("."); ok {
			files = append(files, filepath.Join(r, "lib", path+".oro"))
		}
	}
	return files
}

// variants is the variant names of the first import file present, nil where
// it does not lex.
func (im *Imports) variants(path, dir, root string) []string {
	for _, file := range im.importFiles(path, dir, root) {
		if f := im.file(file); f.present {
			return f.variants
		}
	}
	return nil
}

// unsetName is a set's name in the core: the language's own by its table, any other ITSELF (j.md §1.5, σ_J injective and reading
// nothing from case). A variant's was lower-cased, `set Reply` the core's `reply`, so a program's set and its function of that
// spelling were one name, refused where the set was a header's, and a message said *case on shape* of the program's `Shape`
// (specj-2026-12-12). PlantVariantLowered lowers it.
func unsetName(s string) string {
	for t, l := range langSets {
		if l == s {
			return t
		}
	}
	if !PlantVariantLowered {
		return s
	}
	var b strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 {
				b.WriteByte('-')
			}
			r = unicode.ToLower(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}

// PlantSetAndValueOneName lets a set and a value of one module share a name, as before (TestAModulesNameIsOneThing).
var PlantSetAndValueOneName bool

// PlantVariantLowered lower-cases a variant's name, as before (TestASetsNameIsItsSpelling).
var PlantVariantLowered bool

// items reads declarations to the end of the file or a closing brace. In a
// "pub" the names marked `pub`, the module's interface, and "export" the ones
// marked `export`, its entry points (ADR 0078).
func (p *parser) items() ([]Decl, map[string][]string, error) {
	var out []Decl
	marked := map[string][]string{}
	kinds := map[string]string{} // each name this module gives, a set's or a value's
	for {
		p.endOfStatement()
		if p.peek().kind == tEOF || p.is("}") {
			return out, marked, nil
		}
		at := p.i
		for at < len(p.toks) && p.toks[at].kind == tIdent && (p.toks[at].text == "pub" || p.toks[at].text == "export") {
			at++
		}
		ds, names, err := p.item()
		if err != nil {
			return nil, nil, err
		}
		// ONE NAMESPACE (typevalues.md §2): a set and a value are both a module's constants, so a name is one or the other. `set g = 0..9`
		// beside `fn g(y) { y }` was accepted, the set unfolded where a set is read and the function applied elsewhere. PlantSetAndValueOneName.
		if !p.target && !PlantSetAndValueOneName {
			if at+1 < len(p.toks) && p.toks[at].text == "set" && p.toks[at+1].kind == tIdent {
				if n := p.toks[at+1].text; kinds[n] == "value" {
					return nil, nil, fmt.Errorf("line %d: %s is a set here and a value above, in one module: a name is one or the other", p.toks[at+1].line, n)
				} else {
					kinds[n] = "set"
				}
			}
			for _, d := range ds {
				if _, inner := d.(*ModuleDecl); inner && !PlantInnerNamesClash { // a module's names are its own, and were asked where it was read
					break
				}
				if def, ok := d.(*DefDecl); ok && !def.OfSet {
					n := Spell(def.Name)
					if kinds[n] == "set" {
						return nil, nil, fmt.Errorf("line %d: %s is a value here and a set above, in one module: a name is one or the other", p.toks[at].line, n)
					}
					kinds[n] = "value"
				}
			}
		}
		out = append(out, ds...)
		for k, v := range names {
			marked[k] = append(marked[k], v...)
		}
	}
}

// PlantBlockClosesToRoot ends a library file's block in the program and not in the file (TestALibraryFilesBlockClosesIntoIt).
var PlantBlockClosesToRoot bool

// wholeFile refuses a `}` that closes nothing: the declarations of a file ended there, and what follows was not read and not said, so a module lost the rest of its names (the codecs' finding 10). PlantBraceEndsFile.
func (p *parser) wholeFile() error {
	if p.is("}") && !PlantBraceEndsFile {
		return p.errorf("this `}` closes nothing: what is open here is the file")
	}
	return nil
}

// PlantBraceEndsFile ends a file at a `}` too many, and says nothing (TestABraceTooManyIsRefused).
var PlantBraceEndsFile bool

// interfaceDecls are a module's two relations (ADR 0078): its interface, always
// present for a library or a nested module so that an empty one hides every
// name, and its entry points when it marks any.
func (p *parser) interfaceDecls(library bool, marked map[string][]string) []Decl {
	var out []Decl
	if library || len(marked["pub"]) > 0 {
		out = append(out, &PubDecl{Names: marked["pub"], At: p.nextAt()})
	}
	if len(marked["export"]) > 0 {
		out = append(out, &ExportDecl{Names: marked["export"], At: p.nextAt()})
	}
	if len(marked["lemma"]) > 0 {
		out = append(out, &LogicDecl{Kind: "lemma", Names: marked["lemma"], At: p.nextAt()})
	}
	return out
}

func (p *parser) itemUnlined() ([]Decl, map[string][]string, error) {
	marked := map[string][]string{}
	pub, export := false, false
	// THE MARKERS ARE A SET, each at most once, in either order (ADR 0078):
	// `pub` puts a name in the interface, `export` makes it an entry point.
	for {
		switch {
		case p.is("private"):
			return nil, nil, p.errorf("`private` is the default: a declaration is private to its module " +
				"unless it is marked `pub` (ADR 0078)")
		case p.is("pub") && !pub && p.peekN(1).kind == tIdent:
			p.next()
			pub = true
			continue
		case p.is("export") && !export:
			p.next()
			export = true
			continue
		}
		break
	}
	public := func(names ...string) {
		if pub {
			marked["pub"] = append(marked["pub"], names...)
		}
		if export {
			marked["export"] = append(marked["export"], names...)
		}
	}
	t := p.peek()
	switch {
	case p.is("use"):
		p.next()
		path := p.path()
		u := &UseDecl{Path: path, At: p.nextAt()}
		// THE PATH IS A FILE'S NAME, kept as written; THE ALIAS IS AN
		// IDENTIFIER, spelled by σ_J⁻¹ as every reference to it is: `zz_b7.k`
		// reads as `zz-b7.k`, so `use zz_b7`'s alias is `zz-b7`, and a file
		// named with `_` is reachable (book finding 16)
		if p.accept("as") {
			u.As = Unspell(p.next().text)
		} else if seg := path[strings.LastIndex(path, "/")+1:]; Unspell(seg) != seg && !PlantAliasRaw {
			u.As = Unspell(seg)
		}
		// THE NOTATIONS IT ASKS TO WRITE BARE (ADR 0258), read before the file's tokens by notationsOf, so only of the lines that begin it
		if p.is("(") && !p.peek().nl {
			p.next()
			for {
				n := p.next()
				if p.notations[n.text] == "" {
					return nil, nil, p.errorf("%s is asked for after the file's first declaration: a file's `use` lines that name a notation begin it", n)
				}
				if !p.accept(",") {
					break
				}
			}
			if err := p.expect(")"); err != nil {
				return nil, nil, err
			}
		}
		return []Decl{u}, nil, nil
	case p.is("module"):
		begins := p.i
		p.next()
		path := p.path()
		if err := p.expect("{"); err != nil {
			return nil, nil, err
		}
		p.open(false)
		m := &ModuleDecl{Path: path, At: p.nextAt()}
		// the file's own module, where the block is at its top: a library's was the program's, so what followed a block in a library file was dropped in silence and its `pub`
		// reached no module, which then hid nothing (intdecimal-2026-12-13)
		enclosing := p.file
		if PlantBlockClosesToRoot {
			enclosing = ""
		}
		if n := len(p.mods); n > 0 {
			enclosing = p.mods[n-1]
		}
		p.mods = append(p.mods, path)
		leave := p.scope(begins)
		inner, names, err := p.items()
		leave()
		p.mods = p.mods[:len(p.mods)-1]
		if err != nil {
			return nil, nil, err
		}
		p.close()
		if err := p.expect("}"); err != nil {
			return nil, nil, err
		}
		out := append([]Decl{m}, p.interfaceDecls(true, names)...)
		out = append(out, inner...)
		// THE BLOCK'S CLOSE IS ITS SCOPE'S END: the core's `(module X)`, which
		// D makes of the block, runs to the next one, so the enclosing module
		// is opened again here, and a declaration after the block is its, not
		// the block's
		if !PlantModuleNoClose {
			out = append(out, &ModuleDecl{Path: enclosing, At: p.nextAt()})
		}
		return out, nil, nil
	case (p.is("fn") || p.is("notation") && p.peekN(1).kind == tIdent && p.peekN(2).text == "(") && p.peekN(1).text != "(":
		// A NOTATION IS A DEFINITION (ADR 0251 item 2) whose last parameter is a block's text; what makes it a keyword is the
		// line `pub notation NAME` an importer reads, so here it is a definition as `fn`'s
		notation := p.next().text == "notation"
		if t := p.peek(); t.kind == tIdent && formWords[t.text] && !PlantFormWordDefined {
			return nil, nil, p.errorf("a definition named `%s`: the word begins a form of the language, so nothing could call it; choose another name", t.text)
		}
		if t := p.peek(); t.kind != tIdent && t.kind != tQuoted && !PlantAnyTokenNames {
			return nil, nil, p.errorf("%s where a definition's name was expected", t)
		}
		name := p.name()
		claimAt := p.nextAt()
		lam, err := p.lamHeader(false)
		if err != nil {
			return nil, nil, err
		}
		if notation && asksOf(lam) && !strings.HasSuffix(p.notations[Spell(name)], AsksMark) {
			return nil, nil, p.errorf("the notation %s takes `%s`, the program's expressions, on another line than its name: a file that uses it reads that line alone", Spell(name), Spell(lam.Params[len(lam.Params)-1]))
		}
		if lam.Claim != nil {
			lam.Claim.At = claimAt
		}
		if lam.Proof && !export {
			marked["lemma"] = append(marked["lemma"], name)
		}
		public(name)
		return []Decl{&DefDecl{Name: name, Value: lam, At: p.nextAt()}}, marked, nil
	case goneWord[p.peek().text] != "" && p.peekN(1).kind == tIdent:
		return nil, nil, p.gone()
	case p.is("set") && p.peekN(1).kind == tIdent && p.peekN(2).text == "=" && p.peekN(3).kind != tTag:
		// A SET DEFINITION, `set Head = S`: ⟦Head⟧ = ⟦S⟧, unfolded where it is
		// used. Defined before its uses, as TLA+'s are, so the unfolding is the
		// order the module is read in.
		p.next()
		jtok := p.next()
		jn := jtok.text
		p.next()
		if export || pub && PlantSetFnsUnimported {
			return nil, nil, p.errorf("set %s is a definition unfolded where it is used, and is no entry point", jn)
		}
		if err := p.defineSet(jn); err != nil {
			return nil, nil, err
		}
		e, err := p.expr()
		if err != nil {
			return nil, nil, err
		}
		p.defining, p.selfRef = jn, false
		s := p.set(e)
		p.defining = ""
		if !PlantSetReadWhereUsed {
			s = p.constantsIn(s)
		}
		// A SET MAY NOT MENTION ITSELF, as a variant may not (type-algebra.md
		// §3.1): `set Node = record { next ∈ Node }` is μ, which the well-founded
		// order of definitions refuses. Unrefused, it was accepted unused and
		// refused at its first use as a name that is no set (book-2026-11-20).
		if p.selfRef && !PlantSelfSetAccepted {
			return nil, nil, fmt.Errorf("line %d: set %s mentions %s itself, so the set contains itself. That "+
				"is a recursive type, which is refused; recursive data is a flat table plus indices "+
				"(type-algebra.md §3.1)", jtok.line, jn, jn)
		}
		if err := p.nestedSep(s, true); err != nil {
			return nil, nil, err
		}
		if p.setDefs == nil {
			p.setDefs = map[string]Expr{}
		}
		p.setDefs[jn] = s
		if v := setValue(s); v != nil && !p.target && !PlantSetNoValue {
			public(Unspell(jn))
			return []Decl{&DefDecl{Name: Unspell(jn), Value: v, At: p.nextAt(), OfSet: true}}, marked, nil
		}
		return nil, marked, nil
	case p.is("set") && p.peekN(1).kind == tIdent && p.peekN(2).text == "(" && !isVariantAt(p.toks, p.i+2):
		// A SET-VALUED FUNCTION, `set F(x̄) = e` (j.md §2.2, ADR 0064 item 7):
		// fn F(x̄) (subsets(any)) { e }, an abbreviation over its parameters,
		// unfolded at each application, F(ā) = e[ā/x̄], as `set Head = S` is
		// unfolded where it is named (Padoa: a definition is eliminable). A
		// `pub` one is named from a module that uses this one (importSets).
		if export {
			return nil, nil, p.errorf("a set-valued function is unfolded where it is used, and is no entry point")
		}
		jn, fn, err := p.setFnDecl()
		if err != nil {
			return nil, nil, err
		}
		if err := p.defineSet(jn); err != nil {
			return nil, nil, err
		}
		if p.setFns == nil {
			p.setFns = map[string]setFn{}
		}
		p.setFns[jn] = fn
		return nil, marked, nil
	case p.is("set") && p.peekN(1).kind == tIdent:
		p.next()
		at := p.peek().line
		p.defining, p.selfRef = "", false
		if p.peek().kind == tIdent {
			p.defining = p.peek().text
		}
		jn := p.defining
		if !p.own[jn] { // an enclosing scope's of the name gives way
			delete(p.over, jn)
			delete(p.setDefs, jn)
			delete(p.setFns, jn)
		}
		v, err := p.variant()
		p.defining = ""
		if err != nil {
			return nil, nil, err
		}
		if err := p.liftPayloads(v, pub || export); err != nil {
			return nil, nil, err
		}
		// A VARIANT READ AS AN INSTANCE IS A SET DEFINITION, so it is defined after what it names and before what names it, as every other is; the variants
		// that carry each other by name alone are the core's to refuse (wellfounded.go). PlantSetNamedEarly.
		if _, lifted := p.setDefs[jn]; lifted && !PlantSetNamedEarly {
			if p.selfRef {
				return nil, nil, fmt.Errorf("line %d: set %s mentions %s itself, so the set contains itself. That is a recursive type, which is refused; "+
					"recursive data is a flat table plus indices (type-algebra.md §3.1)", at, jn, jn)
			}
			if l := p.namedAt[jn]; l > 0 && p.early == "" {
				p.early = fmt.Sprintf("line %d: set %s is named before it is defined, on line %d: a set is defined before what names it, and two that name each other are "+
					"defined by themselves, which the language has not (type-algebra.md §3.1)", l, jn, at)
			}
		}
		for _, it := range v.Items {
			if it.Ctor != "" {
				public(TagSym(it.Ctor))
			}
		}
		if s, lifted := p.setDefs[jn]; lifted && !p.target { // one read as an instance is known by that, and its name is its value as another set's is
			if x := setValue(s); x != nil {
				public(Unspell(jn))
				return []Decl{v, &DefDecl{Name: Unspell(jn), Value: x, At: p.nextAt(), OfSet: true}}, marked, nil
			}
		}
		return []Decl{v}, marked, nil
	case (t.kind == tIdent || t.kind == tQuoted) && p.peekN(1).text == "∈" && !p.target && !PlantTopClaimRefused:
		// A VALUE WITH ITS SET, `cap ∈ 0..100 = 64` (j.md §2.2's value_decl,
		// a binder): the(S; e), the claim a block's binder makes, here at the
		// file's level (book finding 14)
		name := p.name()
		p.next()
		set, err := p.expr()
		if err != nil {
			return nil, nil, err
		}
		if err := p.expect("="); err != nil {
			return nil, nil, err
		}
		e, err := p.expr()
		if err != nil {
			return nil, nil, err
		}
		p.constant(name, e)
		public(name)
		return []Decl{&DefDecl{Name: name, Value: &The{Set: p.toSet(set, ""), E: e, Name: name}, At: p.nextAt()}}, marked, nil
	case (t.kind == tIdent || t.kind == tQuoted) && p.peekN(1).text == "=" && p.peekN(1).kind == tSym:
		name := p.name()
		p.next()
		e, err := p.expr()
		if err != nil {
			return nil, nil, err
		}
		p.constant(name, e)
		public(name)
		return []Decl{&DefDecl{Name: name, Value: e, At: p.nextAt()}}, marked, nil
	}
	// A FILE IS A THEORY (ADR 0064): it holds declarations, and a bare
	// expression at the top level is none — read as one, junk became terms.
	return nil, nil, p.errorf("%s begins no declaration; a file holds fn, set, use, module and NAME = e "+
		"(ADR 0064)", t)
}

func (p *parser) path() string {
	// A module path is a file's path under its library (ADR 0025, 0064): its
	// segments are separated by `/`, and a segment may hold a `-`, as a file
	// name may.
	var b strings.Builder
	for {
		t := p.next()
		b.WriteString(t.text)
		if (!p.is("/") && !p.is("-")) || p.peek().nl {
			return b.String()
		}
		b.WriteString(p.next().text)
	}
}

// name reads a defined name: an identifier, σ_J⁻¹, or a quoted name.
func (p *parser) name() string {
	t := p.next()
	if t.kind == tQuoted {
		return t.text
	}
	return Unspell(t.text)
}

// ONE MODE, `inout` (ADR 0268 item 2). A parameter that is a table or a map, or whose set is not said, is the place itself, lent for the call: an element's
// store and another table put in its place are both the body's to write. A number's is a cell.
func isLent(set Expr) bool {
	a, ok := set.(*Apply)
	if !ok {
		return false
	}
	v, ok := a.Fn.(*Var)
	return ok && (v.Name == "buffer" || v.Name == "map")
}

// nameBound reads the name a construct binds, refused where what stands there is none: a literal was a variable nothing names, in a loop, a `var`, a table's rule and a quantifier as in a definition's parameters (the book's finding 425).
func (p *parser) nameBound(what string) (string, error) {
	if k := p.peek().kind; k != tIdent && k != tQuoted && !PlantLiteralIsAParameter {
		return "", p.errorf("%s where %s is named", p.peek(), what)
	}
	return p.name(), nil
}

// PlantLiteralIsAParameter reads `fn f(0) { 1 }` as a function of one parameter that nothing names, as before (TestAParameterIsAName).
var PlantLiteralIsAParameter bool

// PlantSecondClauseTaken takes a header's second `where` or `ensure` in place of its first, as before: what the first said was owed by nobody (TestAHeaderGivesAClauseOnce).
var PlantSecondClauseTaken bool

// lamHeader reads a definition's parameters, result, clauses and body: a λ
// carrying its claims (ADR 0051), the claim present when the header states a
// set, a result, a precondition or a postcondition. An anonymous λ, `anon`,
// reads the same header (j.md's `lambda ::= "fn" params result? clause*
// block`): a λ and a definition differ by a name (ADR 0051's Why not), and a
// definition is the name bound to it (book finding 121).
func (p *parser) lamHeader(anon bool) (*Lam, error) {
	line := p.peek().line
	if err := p.expect("("); err != nil {
		return nil, err
	}

	p.open(true)
	lam := &Lam{Line: line}
	claim := &Claim{}
	claimed, moded := false, false
	defer p.underItsNames()()
	for !p.is(")") {
		if k := p.peek().kind; k != tIdent && k != tQuoted && (anon || !PlantLiteralIsAParameter) {
			if !anon {
				return nil, p.errorf("%s in a definition's parameters, which are names, each with an optional set `∈ S`, separated by \",\". What is done of one value is an arm of the body, `case { n == 0 -> …; else -> … }`", p.peek())
			}
			return nil, p.errorf("%s in a λ's parameters, which are names, each with an optional set `∈ S`, separated by \",\"", p.peek())
		}
		n := p.name()
		lam.Params = append(lam.Params, n)
		cp := ClaimParam{Name: n}
		if p.accept("∈") {
			var s Expr
			var err error
			if !anon && p.is("fn") && p.peekN(1).text == "(" {
				// THE ARROW AS A BINDER'S SET (j.md §2.4, ADR 0178): a set of
				// functions, Π(ū ∈ S̄). R
				s, err = p.arrowSet()
			} else {
				s, err = p.expr()
			}
			if err != nil {
				return nil, err
			}
			if err := p.coreFormer(s); err != nil {
				return nil, err
			}
			cp.Set = s
			claimed = true
		} else {
			p.ownName(n)
		}
		mode := ""
		if p.is("linear") {
			return nil, p.gone()
		}
		if p.is("inout") {
			if anon && p.localFn != "" {
				return nil, p.errorf("`%s` on the parameter %s of the local function %s: a parameter passed as a place is a top-level definition's, `fn f(%s ∈ S %s)`", p.peek().text, Spell(n), Spell(p.localFn), Spell(n), p.peek().text)
			}
			if anon {
				// A MODE IS HOW A PLACE IS PASSED (ADR 0135): an anonymous λ is
				// applied where it is written or lent to a host, and a borrow
				// through it is a named definition's (ADR 0070, 0144)
				return nil, p.errorf("`%s` on an anonymous λ's parameter %s: a parameter passed as a place is a named definition's, `fn f(%s ∈ S %s)`", p.peek().text, Spell(n), Spell(n), p.peek().text)
			}
			mode = p.next().text
		}
		moded = moded || mode != ""
		if mode == "inout" && (cp.Set == nil || isLent(p.toSet(cp.Set, "linear"))) {
			mode = "linear"
		}
		if mode == "linear" {
			// A BORROWED PARAMETER is a place in the body (ADR 0052 item 3).
			lam.Borrows = append(lam.Borrows, n)
		}
		cp.Set = p.toSet(cp.Set, mode)
		if err := p.nestedSep(cp.Set, true); err != nil {
			return nil, err
		}
		claim.Params = append(claim.Params, cp)
		if !p.accept(",") {
			if anon && !p.is(")") {
				return nil, p.errorf("%s in a λ's parameters, which are names, each with an optional set `∈ S`, separated by \",\"", p.peek())
			}
			break
		}
	}
	p.close()
	if err := p.expect(")"); err != nil {
		return nil, err
	}
	if err := distinct(lam.Params, "fn", line); err != nil {
		return nil, err
	}
	results, several := map[string]int{}, false // the named results' places
	if p.is("(") {
		p.next()
		p.open(true)
		claimed = true
		if p.is(")") {
			claim.Result = &Apply{Fn: &Var{Name: "tuple", Made: true}}
		} else {
			var parts []Expr
			for {
				rname := ""
				switch {
				case p.peek().kind == tIdent && p.peekN(1).text == "∈":
					rname = p.next().text
					// ITS PLACE AMONG THEM ALL, which is how the loader and the evaluator count. A place handed back before it was left out here, so of `(b' ∈ S, c ∈ T, i ∈ U) ensure i < 5` c was asked, and i was 8 (ascribed-2026-12-26)
					results[rname] = len(parts)
					if PlantHandedBackUncounted {
						results[rname] -= len(claim.Back)
					}
					p.next()
				case p.peek().kind == tIdent && p.peekN(1).kind == tPrime && p.peekN(2).text == "∈":
					// a primed result, `b' ∈ …`, the parameter b handed back (ADR 0140)
					rname = p.next().text + "'"
					p.next()
					p.next()
				}
				s, err := p.expr()
				if err != nil {
					return nil, err
				}
				if err := p.coreFormer(s); err != nil {
					return nil, err
				}
				if p.is("linear") {
					return nil, p.gone()
				}
				// A PLACE HANDED BACK, `(b' ∈ Array(V))` with b a parameter lent as one (ADR 0070, 0140): the prime says it, and the
				// core's is (buffer V). Any other result is a value, its caller's own where its `ensure` says so; neither takes a mode.
				base, primed := strings.CutSuffix(rname, "'")
				if p.is("inout") {
					if !primed {
						return nil, p.errorf("`inout` on the result %s, which is a value and no place lent: a table that is its caller's own is `(%s ∈ S) ensure %s ↦ _` (ADR 0268)", Spell(rname), Spell(rname), Spell(rname))
					}
					return nil, p.errorf("`inout` on the result %s: a result takes no mode, and the prime says it is the parameter %s as the call leaves it, `(%s ∈ S)` (ADR 0268)", rname, base, rname)
				}
				if primed {
					if !containsString(lam.Borrows, Unspell(base)) {
						return nil, p.errorf("the result %s is primed, so it is the parameter %s handed back, and %s is no `inout` parameter of this definition (ADR 0140)", rname, base, base)
					}
					if claim.Back == nil {
						claim.Back = map[int]string{}
					}
					claim.Back[len(parts)] = Unspell(base)
					parts = append(parts, p.toSet(s, "linear"))
					if err := p.nestedSep(parts[len(parts)-1], true); err != nil {
						return nil, err
					}
					if !p.accept(",") {
						break
					}
					continue
				}
				before := map[string]string{} // a result's set may name the results before it (telescope.go)
				for n, j := range results {
					if n != rname {
						before[Unspell(n)] = ResultComponent(j)
					}
				}
				parts = append(parts, renameExpr(p.toSet(s, ""), before))
				if err := p.nestedSep(parts[len(parts)-1], true); err != nil {
					return nil, err
				}
				if !p.accept(",") {
					break
				}
			}
			claim.Result = parts[0]
			several = len(parts) > 1
			if several && len(results) > 0 { // each by its name, where a set of theirs is what a refusal says
				claim.Said = map[string]string{}
				for n, j := range results {
					claim.Said[ResultComponent(j)] = Unspell(n)
				}
			}
			if len(parts) > 1 {
				claim.Result = &Apply{Fn: &Var{Name: "tuple", Made: true}, Args: parts}
			}
		}
		p.close()
		if err := p.expect(")"); err != nil {
			return nil, err
		}
	}
	for {
		switch {
		case p.is("receive"):
			// WHAT ITS PROCESS TAKES (ADR 0272), on the arrow, after what it answers
			if claim.Takes != nil {
				return nil, p.errorf("a header says once what its process takes, `receive M`")
			}
			p.next()
			s, err := p.expr()
			if err != nil {
				return nil, err
			}
			if err := p.coreFormer(s); err != nil {
				return nil, err
			}
			if s = p.toSet(s, ""); p.nestedSep(s, true) != nil {
				return nil, p.nestedSep(s, true)
			}
			claim.Takes, claimed = s, true
			continue
		case p.accept("where"):
			if claim.Pre != nil && !PlantSecondClauseTaken { // as a host declaration's (oneClause)
				return nil, p.errorf("a header gives `where` twice, and one would be dropped; write one, `where a && b`")
			}
			e, err := p.expr()
			if err != nil {
				return nil, err
			}
			claim.Pre, claimed = e, true
			continue
		case p.accept("ensure"):
			if claim.Post != nil && !PlantSecondClauseTaken { // as a host declaration's (oneClause)
				return nil, p.errorf("a header gives `ensure` twice, and one would be dropped; write one, `ensure a && b`")
			}
			p.ensures = true
			e, err := p.expr()
			p.ensures = false
			if err != nil {
				return nil, err
			}
			// A NAMED RESULT is `result`, and one of several its component, by its place among them
			sub := map[string]string{}
			for n, j := range results {
				sub[Unspell(n)] = ResultName
				if several && !PlantComponentIsTheResult {
					sub[Unspell(n)] = ResultComponent(j)
				}
			}
			if len(sub) > 0 {
				e = renameExpr(e, sub)
				claim.Said = map[string]string{} // the way back, for a refusal to say (the book's finding 313)
				for n, r := range sub {
					claim.Said[r] = n
				}
			}
			claim.Post, claimed = e, true
			continue
		}
		break
	}
	var body Tail
	var err error
	if !anon {
		over := p.overSets
		defer func() { p.overSets = over }()
		p.overSets = map[string]bool{}
		for i, q := range claim.Params {
			if q.Set == nil && p.byItsCases(q.Name) {
				claim.Params[i].IsSet, claimed = true, true
				p.overSets[q.Name] = true
			}
			if q.Set == nil && (isSetOf(claim, q.Name) || claim.Result != nil && exprNames(claim.Result, q.Name)) {
				p.overSets[q.Name] = true
			}
		}
	}
	if !anon && !p.proof && !moded && isTheorem(claim) {
		// A THEOREM AND ITS PROOF (ADR 0268 item 1): every parameter's set said, nothing answered and something concluded, over a block of steps. Where the block is
		// more than steps it is a definition's as any other.
		at, open := p.i, len(p.parens)
		p.proof = true
		b, no := p.block()
		p.proof = false
		if no == nil {
			body, lam.Proof = b, true
		} else {
			p.i, p.parens = at, p.parens[:min(open, len(p.parens))]
			if body, err = p.block(); err != nil {
				return nil, no // neither a proof's nor a definition's: what a proof's steps are is the reason
			}
		}
	}
	if body == nil {
		if body, err = p.block(); err != nil {
			return nil, err
		}
	}
	e, ok := body.(Expr)
	if !ok && anon {
		return nil, p.errorf("a λ's body is never a tail (ADR 0051)")
	}
	if !ok {
		return nil, p.errorf("a definition's body ends in a jump")
	}
	lam.Body = e
	if claimed {
		lam.Claim = claim
	}
	if claim.Takes != nil { // `self` is the clause's, as a parameter is the header's
		for _, n := range lam.Params {
			if n == "self" {
				return nil, p.errorf("the parameter self: a function with a `receive` clause has `self`, its process's own address, bound by the clause (ADR 0272)")
			}
		}
		lam.Body = &Let{Binds: []LetBind{{Pat: &PVar{Name: "self"}, Value: &Apply{Fn: &Var{Name: SelfName}}}}, Body: e}
	}
	return lam, nil
}

// isTheorem is whether a header states every parameter's set, answers `()` and has an `ensure`.
func isTheorem(c *Claim) bool {
	if c.Post == nil || PlantTheoremUnread {
		return false
	}
	if !isUnit(c.Result) {
		return false
	}
	for _, q := range c.Params {
		if q.Set == nil && !isSetOf(c, q.Name) {
			return false
		}
	}
	return true
}

// isSetOf is whether a claim's parameter n stands in it as a set, `fn alike(S, a ∈ Array(S), …)`: a theorem of every set (family.go).
func isSetOf(c *Claim, n string) bool {
	return n != "" && !PlantLogicOfOneSet && slices.ContainsFunc(c.Params, func(q ClaimParam) bool { return q.Set != nil && exprNames(q.Set, n) })
}

// PlantTheoremUnread reads a theorem as a definition that does nothing, proven only where something calls it (TestAProofIsAFunction).
var PlantTheoremUnread bool

// ArrowSetName heads an arrow written as a definition's parameter set (ADR
// 0178), (#arrow (#params S₁ … Sₙ) R pure (#names "u₁" … "uₙ")), the set of
// functions Π(u₁ ∈ S₁, …, uₙ ∈ Sₙ). R, pure a Boolean: the functions that are
// pure. Its parameters' names bind nothing outside it; they name the
// codomain's quantifier, as the program wrote them.
const ArrowSetName = "#arrow"

// arrowSet reads `fn(u ∈ S, …) (R) pure` in a binder's set position: the
// parameters' sets, the result's (unstated, it claims nothing: `any`), and
// the marker `pure`.
func (p *parser) arrowSet() (Expr, error) {
	p.next() // fn
	if err := p.expect("("); err != nil {
		return nil, err
	}
	p.open(true)
	var sets []Expr
	var names []string
	for !p.is(")") {
		n, err := p.nameBound("a parameter")
		if err != nil {
			return nil, err
		}
		names = append(names, n)
		if err := p.expect("∈"); err != nil {
			p.close()
			return nil, err
		}
		s, err := p.expr()
		if err != nil {
			p.close()
			return nil, err
		}
		sets = append(sets, s)
		if !p.accept(",") {
			break
		}
	}
	p.close()
	if err := p.expect(")"); err != nil {
		return nil, err
	}
	if err := distinct(names, "fn", p.peek().line); err != nil {
		return nil, err
	}
	var result Expr = &Var{Name: "any"}
	if p.is("(") && p.peekN(1).text == ")" {
		p.next()
		p.next() // `()`, the unit: what it claims, every function that ends gives
	} else if p.is("(") {
		p.next()
		p.open(true)
		r, err := p.expr()
		p.close()
		if err != nil {
			return nil, err
		}
		if err := p.expect(")"); err != nil {
			return nil, err
		}
		result = r
	}
	return arrowOf(names, sets, result, p.accept("pure")), nil
}

// variant reads `set N(T…) = 'a ∪ 'c(S) … success 'a relevant` (ADR 0064 item 8).
func (p *parser) variant() (*VariantDecl, error) {
	jname := p.next().text
	v := &VariantDecl{Name: unsetName(jname)}
	if p.accept("(") {
		for !p.is(")") {
			v.Params = append(v.Params, p.next().text)
			p.accept(",")
		}
		p.next()
		defer p.binds(v.Params)()
	}
	if err := p.expect("="); err != nil {
		return nil, err
	}
	v.At = p.nextAt()
	for {
		if p.peek().kind != tTag {
			return nil, p.errorf("%s where a tag was expected in a set of tags", p.peek())
		}
		it := VariantItem{Ctor: Unspell(p.next().text)}
		if p.is("(") && !p.lineEnds() {
			p.next()
			p.open(true)
			s, err := p.expr()
			if err != nil {
				return nil, err
			}
			if p.is(",") && !PlantTagOfOneArgument {
				parts := []Expr{s} // 'c(S, T) is 'c((S, T)), as 'c(a, b) is 'c((a, b))
				for p.accept(",") {
					if s, err = p.expr(); err != nil {
						return nil, err
					}
					parts = append(parts, s)
				}
				s = &Apply{Fn: &Var{Name: "tuple", Made: true}, Args: parts}
			}
			it.Payload = p.toSet(s, "")
			if holdsSep(it.Payload) && PlantPayloadSetRefused { // as before the shorthand: a separation refused here (ADR 0228 item 4)
				return nil, p.errorf("a constructor's payload is a set with no claim of its own, and '%s's holds a separation, set { x ∈ S : φ }: make "+
					"it the variant's parameter, `set R(T) = '%s(T) ∪ …`, and write R(that set) where it is claimed", Spell(it.Ctor), Spell(it.Ctor))
			}
			p.close()
			if err := p.expect(")"); err != nil {
				return nil, err
			}
		}
		v.Items = append(v.Items, it)
		if !p.accept("∪") {
			break
		}
	}
	for !p.lineEnds() && !p.is("}") && !p.is(";") && p.peek().kind != tEOF {
		switch {
		case p.accept("success"):
			v.Items = append(v.Items, VariantItem{Success: Unspell(p.next().text)})
		case p.accept("relevant"):
			v.Items = append(v.Items, VariantItem{Relevant: true})
			if !p.lineEnds() && !p.is("success") && !p.is("relevant") && !p.is("}") && !p.is(";") && p.peek().kind != tEOF {
				return nil, p.errorf("variant %s: relevant takes nothing; got %s", v.Name, p.peek())
			}
		default:
			// The line is the declaration: a token after its tags and markers
			// is no part of it, and must not be read as the next item.
			return nil, p.errorf("variant %s: %s after its tags; a variant's markers are success 'tag and relevant", v.Name, p.peek())
		}
	}
	return v, nil
}

// A PAYLOAD THAT IS A SET OF ITS OWN IS THE VARIANT'S PARAMETER, applied (ADR 0247, the shorthand of ADR 0228's form): a variant is
// a polynomial functor F(B, R) = byte × B + call × R + …, and `set I = 'byte(0..255) ∪ 'call(0..5)` is F applied to those sets, whose
// membership is the predicate lifted tag by tag, tag(y) = call ⇒ payload(y) ∈ 0..5 (Hermida and Jacobs 1998; ADR 0228). So the
// reader writes what a program would: the generic variant `I#sets(P1, P2) = 'byte(P1) ∪ 'call(P2)`, one parameter for each distinct
// payload set that is no set's name (two payloads of one set share one, as one slot), and I, a set definition, its instance at the
// sets written. Nothing after the reader sees the shorthand. PlantPayloadSetRefused refuses it as before.
func (p *parser) liftPayloads(v *VariantDecl, named bool) error {
	var args []Expr
	param := map[string]string{}
	for i := range v.Items {
		it := &v.Items[i]
		if it.Payload == nil {
			continue
		}
		// A SET'S NAME STAYS THE PAYLOAD IT IS, and every other set is lifted: a range and a separation (ADR 0247), and a product, a
		// record, a table's or a variant's instance alike, F applied to an object being F applied to that object whatever it is made of
		// (payloadparts-2026-12-23). A function is no set of values a variant holds. PlantPayloadPartsRefused.
		if t := newDesugarer().term(it.Payload); !holdsSep(it.Payload) && !strings.HasPrefix(TypeName(t), "int ") &&
			(t.Kind == KName || TypeName(t) == "" && !(t.Kind == KApp && t.Kids[0].Kind == KName && !headIs(t, "∪")) && !(t.Kind == KFn && !PlantProductOfPartsRefused) || strings.HasPrefix(TypeName(t), "fn") || PlantPayloadPartsRefused) {
			continue
		}
		if PlantPayloadSetRefused {
			return nil // refused by the reader of the core term, as before
		}
		key := p.showSet(it.Payload)
		name, ok := param[key]
		if !ok {
			name = fmt.Sprintf("P%d#", len(args)+1)
			param[key] = name
			args = append(args, it.Payload)
		}
		it.Payload = &Var{Name: name}
	}
	if len(args) == 0 {
		return nil
	}
	jn := v.Name
	switch {
	case named && PlantSetFnsUnimported:
		return p.errorf("set %s: a payload of a set of its own makes %s a set definition, an instance of a variant the reader writes, and a "+
			"set definition is not named from another module (spec/typevalues.md §10): write the variant's parameters, "+
			"`pub set R(T) = '%s(T) ∪ …`, and R(the set) where it is claimed", jn, jn, Spell(v.Items[0].Ctor))
	case len(v.Params) > 0 && PlantTagOfOneArgument:
		return p.errorf("set %s: a variant with parameters of its own takes its payloads' sets as parameters too: `set %s(%s, T) = …(T) …`, "+
			"and the set written at its instance", jn, jn, strings.Join(v.Params, ", "))
	}
	if err := p.defineSet(jn); err != nil {
		return err
	}
	generic := v.Name + SetsSuffix
	v.Name = generic
	own := v.Params
	// OF ITS OWN PARAMETERS the generic variant keeps those a payload still names, and N(T̄) is its instance at them and at the sets written, a set-valued function:
	// `set M(T) = 'one(T) ∪ 'two(T, T)` is M#sets(T, P) = 'one(T) ∪ 'two(P), and M(T) = M#sets(T, T × T)
	v.Params = nil
	var given []Expr
	for _, t := range own {
		for _, it := range v.Items {
			if x, ok := it.Payload.(*Var); ok && x.Name == t {
				v.Params, given = append(v.Params, t), append(given, &Var{Name: t})
				break
			}
		}
	}
	for _, a := range args {
		v.Params = append(v.Params, param[p.showSet(a)])
	}
	args = append(given, args...)
	if len(own) > 0 {
		if p.setFns == nil {
			p.setFns = map[string]setFn{}
		}
		p.setFns[jn] = setFn{params: own, body: &Apply{Fn: &Var{Name: generic}, Args: args}}
		return nil
	}
	if p.setDefs == nil {
		p.setDefs = map[string]Expr{}
	}
	p.setDefs[jn] = &Apply{Fn: &Var{Name: generic}, Args: args}
	v.Sets = args
	return nil
}

// PlantTagOfOneArgument leaves a constructor of several arguments refused, as before (TestAConstructorOfSeveralArgumentsIsOfTheirProduct).
var PlantTagOfOneArgument bool

// PlantProductOfPartsRefused refuses `'came(0..99, A)` where A is a variant that holds a record: a product, which is a function of the core's, of a set and an instance that no type's name says (TestAConstructorOfSeveralArgumentsIsOfTheirProduct).
var PlantProductOfPartsRefused bool

// PlantPayloadPartsRefused refuses a payload of several parts, as before payloadparts-2026-12-23 (TestAPayloadOfSeveralPartsIsTheVariantsParameter).
var PlantPayloadPartsRefused bool

// PlantPayloadSetRefused refuses a payload of a set of its own, as before ADR 0247 (TestAPayloadsSetIsTheVariantsParameter).
var PlantPayloadSetRefused bool

// coreFormer refuses the core's place formers written as a binder's set
// (ADR 0135): a set ranges over values, and a cell or a buffer is a place, so
// J writes the set and the mode, `x ∈ T inout` and `b ∈ Array(V) inout`, and
// `cell(T)` and `buffer(V)` are D's image of them, the core's.
func (p *parser) coreFormer(e Expr) error {
	if PlantCoreFormerAccepted {
		return nil
	}
	a, ok := e.(*Apply)
	if !ok || len(a.Args) != 1 {
		return nil
	}
	v, ok := a.Fn.(*Var)
	if !ok {
		return nil
	}
	switch v.Name {
	case "cell":
		return p.errorf("a cell is a place, not a set: write the value's set and the mode, `x ∈ T inout`, not `cell(T)` (ADR 0135)")
	case "buffer":
		return p.errorf("a buffer is a place, not a set: write the table's set and the mode, `b ∈ Array(V) inout`, not `buffer(V)` (ADR 0135); at a result, the buffer parameter b handed back is `(b' ∈ Array(V))` (ADR 0140)")
	}
	return nil
}

// PlantCoreFormerAccepted reads `cell(T)` and `buffer(V)` at a binder again, as
// before ADR 0135 (TestACellIsAModeNotASet).
var PlantCoreFormerAccepted bool

// setValue is the static value a set's definition names (spec/typevalues.md §1: a set may be bound, passed and applied to, and a program names its own), nil for one no term spells: a range, and a set of another name. `set Byte = 0..255` was a set in a header and nothing in a term, so `sup(Byte)` and `codec(Byte, 'le)`
// were "Byte is not bound", where `Byte = 0..255` was both. PlantSetNoValue.
func setValue(s Expr) Expr {
	switch s := s.(type) {
	case *Var:
		return s
	case *Apply:
		if v, ok := s.Fn.(*Var); ok && v.Name == "int" && len(s.Args) == 2 {
			open := false // `set Count = Nat`, by its text
			for _, a := range s.Args {
				if v, ok := a.(*Var); ok && (v.Name == "+inf" || v.Name == "-inf") && !PlantOpenSetNoValue {
					open = true
				} else if l, ok := a.(*Lit); !ok || l.T == nil {
					return nil
				}
			}
			if open {
				return &Apply{Fn: &Var{Name: SetOfName}, Args: []Expr{s}}
			}
			return &Apply{Fn: &Var{Name: ".."}, Args: s.Args}
		}
	}
	if !holdsSep(s) && !PlantSetNoValue { // any other but one with a condition, by its text (family.go)
		return &Apply{Fn: &Var{Name: SetOfName}, Args: []Expr{s}}
	}
	return nil
}

// underItsNames is a definition's scope for the names of sets, until what it returns is called: a parameter named as a set of the file's is the parameter there (ownName).
func (p *parser) underItsNames() func() {
	defs, fns, sets, at := p.setDefs, p.setFns, p.sets, p.setAt
	return func() { p.setDefs, p.setFns, p.sets, p.setAt = defs, fns, sets, at }
}

// ownName has a parameter hide the file's set of its name: `set S = 0..3` above `fn first(S, t ∈ Array(S)) (S)`, whose S is what it is given. PlantParameterIsTheFilesSet.
func (p *parser) ownName(n string) {
	if PlantParameterIsTheFilesSet {
		return
	}
	jn := Spell(n)
	if _, ok := p.setDefs[jn]; ok {
		p.setDefs = maps.Clone(p.setDefs)
		delete(p.setDefs, jn)
	}
	if _, ok := p.setFns[jn]; ok {
		p.setFns = maps.Clone(p.setFns)
		delete(p.setFns, jn)
	}
	if _, ok := p.sets[jn]; ok {
		p.sets = maps.Clone(p.sets)
		delete(p.sets, jn)
	}
	if _, ok := p.setAt[jn]; ok {
		p.setAt = maps.Clone(p.setAt)
		delete(p.setAt, jn)
	}
}

// PlantParameterIsTheFilesSet reads a set a parameter names as the file's set of that name (TestAHeaderNamesASetItIsGiven).
var PlantParameterIsTheFilesSet bool

// PlantInnerNamesClash takes a function of a module in a file for the file's own, so that it clashes with a set of the file's (TestASetsNameIsAValueToo).
var PlantInnerNamesClash bool

// PlantSetNoValue leaves a set's name nothing in a term (TestASetsNameIsAValueToo).
var PlantSetNoValue bool

// toSet reads a set expression back into today's spelling of a set: the
// language's sets by name (Int is int), a range, a product, a variant's set by
// its declared name, and a mode on a binder as today's former: Array(V) linear
// is (buffer V), T inout is (cell T) (ADR 0050 item 2).
func (p *parser) toSet(e Expr, mode string) Expr {
	if e == nil {
		return nil
	}
	out := p.set(e)
	switch mode {
	case "linear":
		if a, ok := out.(*Apply); ok && len(a.Args) == 1 {
			if v, ok := a.Fn.(*Var); ok && v.Name == "array" {
				return &Apply{Fn: &Var{Name: "buffer", Made: true}, Args: a.Args}
			}
		}
	case "inout":
		return &Apply{Fn: &Var{Name: "cell", Made: true}, Args: []Expr{out}}
	}
	return out
}

// writtenHere is a set's definition as one place names it, a node of its own, so that its line is that place's: the definition's own node is written where the definition is, and the
// first header that named it gave its line to all. PlantSetsLineShared.
func writtenHere(d Expr) Expr {
	v := reflect.ValueOf(d)
	if PlantSetsLineShared || v.Kind() != reflect.Pointer || v.IsNil() {
		return d
	}
	n := reflect.New(v.Type().Elem())
	n.Elem().Set(v.Elem())
	out := n.Interface().(Expr)
	if l, ok := out.(interface{ pos() *Pos }); ok {
		l.pos().Ln = 0
	}
	return out
}

// PlantSetsLineShared gives every place that names a set one node, as before (TestTwoHeadersOfOneSetAreTwoPlaces).
var PlantSetsLineShared bool

// PlantSetNamedEarly takes a set named before its definition for a name of nothing (TestSetsInACircleAreRefused).
var PlantSetNamedEarly bool

func (p *parser) set(e Expr) Expr {
	switch e := e.(type) {
	case *Var:
		if e.Tag { // a constructor names no set, and one of its name is another's: `Color ∖ 'blue` (formOf)
			return e
		}
		if p.defining != "" && e.Name == p.defining {
			p.selfRef = true
		}
		if e.Name == NatSet {
			// ℕ, TLA+'s Nat, is ↑0 by definition: `0..`, the core's (int 0 +inf).
			// A set names no representation (ADR 0079), so this is ℕ and only ℕ.
			return &Apply{Fn: &Var{Name: "int", Made: true}, Args: []Expr{&Lit{T: IntLiteral("0")}, &Var{Name: "+inf"}}}
		}
		if d, ok := p.setDefs[e.Name]; ok {
			p.setClash(e.Name)
			return writtenHere(d)
		}
		p.hiddenSet(e.Name)
		if at := p.setAt[e.Name]; at > 0 && p.early == "" && !PlantSetNamedEarly {
			p.early = fmt.Sprintf("line %d: set %s is named before it is defined, on line %d: a set is defined before what names it, and two that name each other are "+
				"defined by themselves, which the language has not (type-algebra.md §3.1)", p.toks[max(p.i-1, 0)].line, e.Name, at)
		}
		if p.namedAt == nil {
			p.namedAt = map[string]int{}
		}
		if p.namedAt[e.Name] == 0 {
			p.namedAt[e.Name] = p.toks[max(p.i-1, 0)].line
		}
		return p.setVar(e)
	case *Apply:
		v, ok := e.Fn.(*Var)
		if !ok {
			return e
		}
		// A SET-VALUED FUNCTION APPLIED is its body with the arguments for its
		// parameters, then read as a set (setFns)
		if fn, ok := p.setFns[v.Name]; ok && len(fn.params) == len(e.Args) && !PlantSetFnUnfolded {
			m := map[string]Expr{}
			for i, x := range fn.params {
				m[x] = p.given(e.Args[i])
			}
			if out, ok := substExpr(fn.body, m); ok {
				p.setClash(v.Name)
				return p.set(out)
			}
		}
		p.hiddenSet(v.Name)
		// AN ADDRESS NAMES A VARIANT AND IS MADE OF NONE OF ITS ELEMENTS (spec/processes.md §2), so the name stands: a set may name itself there, and two each other,
		// in either order.
		if v.Name == AddressSet && p.sets[AddressSet] == AddressType && len(e.Args) == 1 && !PlantAddressCarries {
			if x, ok := e.Args[0].(*Var); ok && p.sets[x.Name] != "" && LangSetName(p.sets[x.Name]) == "" && p.sets[x.Name] != EndingType && p.setFns[x.Name].params == nil {
				p.hiddenSet(x.Name)
				return &Apply{Fn: &Var{Name: AddressType, Made: true}, Args: []Expr{&Var{Name: p.setName(x.Name)}}}
			}
		}
		if v.Name == SepName && len(e.Args) == 3 {
			// { x ∈ S : φ }: the binder and the formula are no sets.
			return &Apply{Fn: v, Args: []Expr{e.Args[0], p.set(e.Args[1]), e.Args[2]}}
		}
		if v.Name == ImageName { // a replacement's formula and binders are no sets, each binder's set one
			args := append([]Expr(nil), e.Args...)
			for i := 2; i < len(args); i += 2 {
				args[i] = p.set(args[i])
				if n, ok := algebraic(args[i]); ok {
					args[i] = n
				}
			}
			out := &Apply{Fn: v, Args: args}
			if s, err := p.imageSet(args); err == nil {
				return s
			}
			return out // refused where a set is checked (nestedSep)
		}
		args := make([]Expr, len(e.Args))
		for i, a := range e.Args {
			args[i] = p.set(a)
		}
		switch v.Name {
		case "..":
			// AN INTEGER CONSTANT AT A RANGE'S END IS ITS VALUE: a constant is
			// an abbreviation, eliminable by unfolding (Padoa), as a set
			// definition is, so `0..cap` with `cap = 100` is the type 0..100
			// (book finding 13)
			ends := make([]Expr, len(e.Args))
			for i, a := range e.Args {
				ends[i] = a
				if c, ok := a.(*Var); ok && !PlantConstEndOpaque {
					if v, ok := p.consts[c.Name]; ok {
						ends[i] = p.fold(new(big.Int).Set(v))
					}
				} else if _, app := a.(*Apply); app && !PlantConstEndOpaque && !PlantEndsArithmeticLeft { // and so its arithmetic, `0..N - 1`, wherever the range stands: a header reads its ends itself, and an argument's of an argument nobody did
					if v, ok := p.closed(a); ok {
						ends[i] = p.fold(new(big.Int).Set(v))
					}
				}
			}
			return &Apply{Fn: &Var{Name: "int", Made: true}, Args: ends}
		case "×":
			return &Apply{Fn: &Var{Name: "tuple", Made: true}, Args: args}
		case "tuple":
			return &Apply{Fn: v, Args: args}
		}
		return &Apply{Fn: p.setVar(v), Args: args}
	}
	return e
}

// binds makes the names a set's own parameters for what is read until the answer is called: a parameter binds, so a set, a constant or a variant of the file by its name is not what it says.
// `set Q = 0..100` made `set Box(Q) = 'full(Q) ∪ 'empty` hold 0..100 whatever it was given (wrong-answers.md). PlantSetsParameterCaptured.
func (p *parser) binds(names []string) func() {
	if PlantSetsParameterCaptured {
		return func() {}
	}
	defs, fns, consts, at, sets := p.setDefs, p.setFns, p.consts, p.setAt, p.sets
	p.setDefs, p.setFns, p.consts, p.setAt, p.sets = maps.Clone(defs), maps.Clone(fns), maps.Clone(consts), maps.Clone(at), maps.Clone(sets)
	for _, n := range names {
		delete(p.setDefs, n)
		delete(p.setFns, n)
		delete(p.consts, n)
		delete(p.setAt, n)
		delete(p.sets, n)
	}
	return func() { p.setDefs, p.setFns, p.consts, p.setAt, p.sets = defs, fns, consts, at, sets }
}

// constantsIn is e with each integer constant of the module its value, in a separation's formula as at a range's end, so that a block's own constant of the name is not read for it.
func (p *parser) constantsIn(e Expr) Expr {
	m := map[string]Expr{}
	for n, v := range p.consts {
		if mentions(e, n) {
			m[n] = p.fold(new(big.Int).Set(v))
		}
	}
	if out, ok := substExpr(e, m); ok {
		return out
	}
	return e
}

// PlantEndsArithmeticLeft leaves a constant's arithmetic at a range's end to who reads the set (TestASetOfMessagesIsWhatItsArgumentsSay).
var PlantEndsArithmeticLeft bool

// PlantSetsParameterCaptured reads a set's parameter as the file's set of its name, and PlantSetReadWhereUsed what a set's definition names as the names are where the set is used (TestASetsNamesAreItsOwn).
var PlantSetsParameterCaptured, PlantSetReadWhereUsed bool

// setFnDecl reads `set F(x̄) = e` from its `set`: F, and its parameters and
// body as written. A body mentioning F is a set containing itself, refused as
// `set Head`'s is.
func (p *parser) setFnDecl() (string, setFn, error) {
	p.next() // set
	jtok := p.next()
	jn := jtok.text
	p.next() // (
	var params []string
	for !p.is(")") {
		n, err := p.nameBound("a set's parameter")
		if err != nil {
			return "", setFn{}, err
		}
		params = append(params, n)
		if !p.accept(",") {
			break
		}
	}
	if err := p.expect(")"); err != nil {
		return "", setFn{}, err
	}
	if err := p.expect("="); err != nil {
		return "", setFn{}, err
	}
	defer p.binds(params)()
	e, err := p.expr()
	if err != nil {
		return "", setFn{}, err
	}
	p.defining, p.selfRef = jn, false
	closed := p.set(e) // what it names is what the names are here, not where it is applied
	p.defining = ""
	if !PlantSetReadWhereUsed {
		e = p.constantsIn(closed)
	}
	if p.selfRef && !PlantSelfSetAccepted {
		return "", setFn{}, fmt.Errorf("line %d: set %s mentions %s itself, so the set contains itself. That "+
			"is a recursive type, which is refused; recursive data is a flat table plus indices "+
			"(type-algebra.md §3.1)", jtok.line, jn, jn)
	}
	return jn, setFn{params: params, body: e}, nil
}

// importSets registers what the sets a used module marks `pub` are, under the import's alias: a set-valued function, `order.Preorder` (preorder-research §3.3), a set
// defined as another, and a variant whose payloads are sets of their own (ADR 0247), each an abbreviation the importer unfolds as its module does (Padoa: a definition is
// eliminable). The module's set declarations are read in their order from its own source, found as importedVariants finds it, and what a body names of the module, a
// variant or a constant, is that module's: `m.Msg#sets`, `m.cap`. A NAME IT IMPORTS IS ITS IMPORT'S, WHATEVER THE IMPORTER CALLS BY THAT ALIAS: `n.Q` in the body is written by
// a name for n's path no program can write (pathAlias), an import added to the importer's, so an importer's own `n` never captures it. PlantCarriedSetCaptured.
func (p *parser) importSets(path, alias, by, dir, root string) {
	if p.inside[path] {
		return // modules that use each other, which loading refuses
	}
	toks, dir := p.moduleText(path, dir, root)
	if len(toks) == 0 {
		return
	}
	sub := &parser{toks: toks, sets: map[string]string{"Option": "option", AddressSet: AddressType, EndingSet: EndingType}, folded: map[Expr]*big.Int{}, indexed: map[Expr]bool{}, imports: p.imports,
		inside: map[string]bool{path: true}, alias: map[string]string{}, hidden: map[string]string{}}
	for q := range p.inside {
		sub.inside[q] = true
	}
	if !p.target {
		sub.registerSets("", dir, p.imports.Root(dir))
	}
	its := map[string]bool{} // what a body may name of the module
	for _, n := range importedVariants(toks) {
		sub.sets[n] = unsetName(n)
		its[unsetName(n)] = true
	}
	var pubs []string
	for i := 0; i+3 < len(toks); i++ {
		if toks[i].kind == tIdent && toks[i+1].text == "=" && toks[i+1].kind == tSym && declStart(toks, i) && !p.target {
			its[toks[i].text] = true
			sub.i = i + 2
			if e, err := sub.expr(); err == nil { // a range's end is a number where the program is read: the constant's, read in its module
				sub.constant(toks[i].text, e)
			}
		}
		if toks[i].kind == tIdent && toks[i].text == "fn" && toks[i+1].kind == tIdent && declStart(toks, i) && !p.target && !PlantLawLostWithItsSet {
			its[Unspell(toks[i+1].text)] = true // a law the set names is its module's (ADR 0308 item 4)
		}
		if toks[i].kind != tIdent || toks[i].text != "set" || toks[i+1].kind != tIdent || !declStart(toks, i) {
			continue
		}
		jn := toks[i+1].text
		if p.target && (toks[i+2].text != "(" || isVariantAt(toks, i+2)) { // a target's file: `set Color = host "…"` declares a host's type, and its loader names it (emit)
			continue
		}
		sub.i = i
		switch {
		case isVariantAt(toks, i+2):
			sub.next()
			v, err := sub.variant()
			if err != nil || sub.liftPayloads(v, false) != nil {
				continue
			}
			its[v.Name] = true
		case toks[i+2].text == "(":
			_, fn, err := sub.setFnDecl()
			if err != nil {
				continue
			}
			if sub.setFns == nil {
				sub.setFns = map[string]setFn{}
			}
			sub.setFns[jn] = fn
		case toks[i+2].text == "=":
			sub.i = i + 3
			e, err := sub.expr()
			if err != nil {
				continue
			}
			if sub.setDefs == nil {
				sub.setDefs = map[string]Expr{}
			}
			sub.setDefs[jn] = sub.constantsIn(sub.set(e))
		}
		if i > 0 && toks[i-1].text == "pub" {
			pubs = append(pubs, jn)
		} else if !p.target {
			if p.unpub == nil {
				p.unpub = map[string]string{}
			}
			p.unpub[alias+"."+Unspell(jn)] = path
		}
	}
	of := func(e Expr, params []string) (Expr, bool) {
		m := map[string]Expr{}
		for n := range its {
			if !slices.Contains(params, n) {
				m[n] = &Var{Name: by + "." + n}
			}
		}
		for i := 0; i+2 < len(toks); i++ {
			if a := sub.alias[toks[i].text]; a != "" && toks[i+1].text == "." {
				n := "." + Unspell(toks[i+2].text)
				m[toks[i].text+n] = &Var{Name: a + n}
			}
		}
		return substExpr(e, m)
	}
	for a, q := range sub.hidden {
		if p.hidden == nil {
			p.hidden = map[string]string{}
		}
		p.hidden[a] = q
	}
	for _, jn := range pubs {
		at := alias + "." + Unspell(jn)
		if fn, ok := sub.setFns[jn]; ok {
			if fn.body, ok = of(fn.body, fn.params); ok {
				if p.setFns == nil {
					p.setFns = map[string]setFn{}
				}
				p.setFns[at] = fn
			}
		} else if d, ok := sub.setDefs[jn]; ok {
			if d, ok = of(d, nil); ok {
				if p.setDefs == nil {
					p.setDefs = map[string]Expr{}
				}
				p.setDefs[at] = d
			}
		}
	}
}

// hiddenSet refuses a set another module defines and does not make `pub`, as a function's name is (ADR 0078): it is a set, and not this module's to name. A module's variant was taken, and
// any other was "no set" (the book's finding 355). PlantPrivateSetUnsaid.
func (p *parser) hiddenSet(name string) {
	path, ok := p.unpub[name]
	if !ok || p.early != "" || PlantPrivateSetUnsaid {
		return
	}
	p.early = fmt.Sprintf("line %d: module %s defines the set %s and does not make it `pub`: a declaration is private to its module unless marked `pub` (ADR 0078)",
		p.toks[max(p.i-1, 0)].line, path, ShowName(name[strings.LastIndexByte(name, '.')+1:]))
}

// PlantPrivateSetUnsaid reads another module's private set as before: a variant is one, and any other is no set (TestAPrivateSetIsSaidPrivate).
var PlantPrivateSetUnsaid bool

// moduleText is the tokens of the module path names and the directory its imports are found from: a block of this file, `module path { … }`, a file outside its
// blocks, or a block of its parent's file (ADR 0166). None where it is not found or does not lex.
func (p *parser) moduleText(path, dir, root string) ([]token, string) {
	if p.blocks == nil {
		p.blocks = &has{blocks: holdsBlock(p.toks)}
	}
	if p.blocks.blocks {
		if b := moduleBlock(p.toks, path); b != nil {
			return b, dir
		}
	}
	for _, file := range p.imports.importFiles(path, dir, root) {
		if f := p.imports.file(file); f.present { // none where it does not lex
			if f.has == nil {
				f.has = &has{blocks: holdsBlock(f.toks), sets: importableSets(f.toks, false), fns: importableSets(f.toks, true)}
			}
			switch {
			case p.target && !f.has.fns || !f.has.sets:
				return nil, dir
			case f.has.blocks:
				return outsideBlocks(f.toks), filepath.Dir(file)
			}
			return f.toks, filepath.Dir(file)
		}
	}
	if i := strings.LastIndex(path, "/"); i > 0 && !p.target { // a target's modules are files
		files := p.imports.importFiles(path[:i], dir, root)
		if p.imports == nil || p.imports.path == nil { // by its whole path, not a file beside this one that has its last name
			files = files[:1]
		}
		for _, file := range files {
			if f := p.imports.file(file); f.present {
				return moduleBlock(f.toks, path[i+1:]), filepath.Dir(file)
			}
		}
	}
	return nil, dir
}

// has is what a file's text holds that an import looks for: blocks, sets it marks `pub`, and set-valued functions among those, asked once a file.
type has struct{ blocks, sets, fns bool }

func holdsBlock(toks []token) bool {
	return slices.ContainsFunc(toks, func(t token) bool { return t.kind == tIdent && t.text == "module" })
}

// PlantFirstSetUnread misses a set that is the file's first word, as before: private, it was no set where another module named it (the book's finding 359; TestAPrivateSetIsSaidPrivate).
var PlantFirstSetUnread bool

func importableSets(toks []token, fns bool) bool {
	from := 0
	if PlantFirstSetUnread {
		from = 1
	}
	for i := from; i+2 < len(toks); i++ {
		if toks[i].kind == tIdent && toks[i].text == "set" && toks[i+1].kind == tIdent && (!fns && declStart(toks, i) || i > 0 && toks[i-1].text == "pub" && (!fns || toks[i+2].text == "(")) {
			return true
		}
	}
	return false
}

// blockAt is the end of the module block that begins at toks[i], `module X {` to its `}`, and X; 0 where none begins there.
func blockAt(toks []token, i int) (end int, name string) {
	if toks[i].kind != tIdent || toks[i].text != "module" || !declStart(toks, i) {
		return 0, ""
	}
	depth := 0
	for j := i + 1; j < len(toks); j++ {
		switch t := toks[j]; {
		case t.kind == tSym && t.text == "{":
			depth++
		case t.kind == tSym && t.text == "}":
			if depth--; depth == 0 {
				return j + 1, name
			}
		case depth == 0:
			name += t.text
		}
	}
	return 0, ""
}

// moduleBlock is the text of the block of toks named name, and outsideBlocks what is in no block.
func moduleBlock(toks []token, name string) []token {
	for i := range toks {
		if end, x := blockAt(toks, i); end > 0 && x == name {
			at := i
			for toks[at].kind != tSym || toks[at].text != "{" {
				at++
			}
			return append(slices.Clone(toks[at+1:end-1]), toks[len(toks)-1])
		}
	}
	return nil
}

func outsideBlocks(toks []token) []token {
	var out []token
	from := 0
	for i := 0; i < len(toks); i++ {
		if end, _ := blockAt(toks, i); end > 0 {
			out, from, i = append(out, toks[from:i]...), end, end-1
		}
	}
	if from == 0 {
		return toks
	}
	return append(out, toks[from:]...)
}

// pathAlias is the alias path is imported by where a set carried from another module names it: `#` begins no name a program writes.
func (p *parser) pathAlias(path string) string {
	a := "#" + strings.ReplaceAll(path, ".", "#")
	p.hidden[a] = path
	return a
}

// PlantCarriedSetCaptured leaves a carried set's names of its module's imports by their aliases there, which the importer's own may be (TestAModulesSetIsNamedFromAnother).
var PlantCarriedSetCaptured bool

// PlantAliasReadAsPath reads `use m as q` as an import of `masq`, so none of m's sets is known by q, as before (TestAModulesSetIsNamedFromAnother).
var PlantAliasReadAsPath bool

// setFn is a set-valued function's parameters and body, as written.
type setFn struct {
	params []string
	body   Expr
}

// PlantSetFnsUnimported reads no set-valued function from a module this one
// uses: `order.Preorder(Int)` is then no set (TestASetValuedFunctionIsUnfolded).
var PlantSetFnsUnimported bool

// PlantSetFnUnfolded leaves a set-valued function's application as it is: `c
// ∈ Order(Int)` is then a name no set denotes (TestASetValuedFunctionIsUnfolded).
var PlantSetFnUnfolded bool

// PlantRoundedSetUnread leaves a rounding's set as it is written, as before: a program's own name for one is no set (TestARoundingNamesASet).
var PlantRoundedSetUnread bool

// goneWord is a word that was, and what says it now (ADR 0268): each is an identifier like another, refused only where the old form is written.
var goneWord = map[string]string{
	"spec":    "`spec f(x ∈ S) (R) { e }` is `fn f(x ∈ S) (R) { e }`: a definition that calls itself is the logic's, and a host's symbol is a header with no body",
	"lemma":   "`lemma L(x ∈ S) where φ ensure ψ { steps }` is `fn L(x ∈ S) () where φ ensure ψ { steps }`: a definition that answers `()` and has an `ensure` is a proof",
	"linear":  "a parameter lent as a place is `x ∈ S inout`, of a table as of a number, and a result that is its caller's own is `(r ∈ S) ensure r ↦ _`",
	"kept":    "what is not said to be given back may be kept: a function given back when the call ends is `ensure f' ↦ _`, a place the host takes `where p ↦ _`",
	"include": "`axiom T ⊆ I` gives T what may be asked of an I",
	"fact":    "a table's greatest length is `axiom ∀ a ∈ Array(A) : len(a) <= N`",
}

// gone refuses the word the reader is at, saying what is written for it.
func (p *parser) gone() error {
	return p.errorf("`%s` is no word of the language: %s (ADR 0268)", p.peek().text, goneWord[p.peek().text])
}

// setVar is a set's name read, the reader's own word where it names a set of the language's.
func (p *parser) setVar(v *Var) *Var {
	n := p.setName(v.Name)
	return &Var{Name: n, Made: v.Made || n != v.Name && LangSetName(n) != ""}
}

// PlantMadeWordIsAName takes a word the reader wrote for a name of the file's, as before (TestASetsWordsAreTheLanguages).
var PlantMadeWordIsAName bool

// setName is a set's name in the abstract syntax: the language's and the
// variants' by the convention's inverse, a host's as written.
func (p *parser) setName(n string) string {
	if t, ok := p.sets[n]; ok {
		return t
	}
	for t, l := range langSets {
		if l == n {
			return t
		}
	}
	return n
}

// ---- blocks and statements ----

type stmt struct {
	line  int    // where it was written
	kind  string // "bind", "var", "buffer", "map", "expect", "expr"
	pat   Pat
	name  string
	value Tail
	items []Expr
}

// block reads `{ statements }`: a scope (ADR 0054), folded from its last
// statement as μ builds today's let, seq, local and the handled bind.
func (p *parser) blockUnlined() (Tail, error) {
	if err := p.expect("{"); err != nil {
		return nil, err
	}
	p.open(false)
	var stmts []stmt
	for {
		p.endOfStatement()
		if p.is("}") {
			break
		}
		s, err := p.statement()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, s)
		if !p.is("}") && !p.is(";") && !p.peek().nl {
			if p.i > 0 && p.toks[p.i-1].text == "host" && (p.is("expr") || p.is("stmt") || p.peek().kind == tString) {
				return nil, p.errorf("a `host` form is how a target does an operation: it stands in a target's file or in a library's " +
					"`provides T M { … }` (target-system.md §8.1), and a program calls what one declares")
			}
			return nil, p.errorf("%s after a statement; a statement ends at a line break or `;`", p.peek())
		}
	}
	p.close()
	p.next()
	if len(stmts) == 0 {
		if p.proof {
			return qed(), nil
		}
		return &Apply{Fn: &Var{Name: "tuple", Made: true}}, nil
	}
	return p.foldStmts(stmts)
}

// RemoveName is `remove(m, k)`: m, a map a `var` holds, is lent, and is m[k ↦ ⊥] after (maps.md §3.4, ADR 0288).
const RemoveName = "#remove"

// RemovedName is m[k ↦ ⊥] itself, the value RemoveName writes: the evaluator's, which no program says.
const RemovedName = "#removed"

// QedName is the end of a lemma's proof, or of one of its cases: what it concludes is owed there (eval/lemma.go).
const QedName = "#qed"

func qed() Expr {
	return &Apply{Fn: &Var{Name: QedName}, Args: []Expr{&Apply{Fn: &Var{Name: "tuple", Made: true}}}}
}

// isUnit is whether e is `()`.
func isUnit(e Expr) bool {
	a, ok := e.(*Apply)
	if !ok || len(a.Args) > 0 {
		return false
	}
	v, ok := a.Fn.(*Var)
	return ok && v.Name == "tuple"
}

func isQed(t Tail) bool {
	a, ok := t.(*Apply)
	if !ok {
		return false
	}
	v, ok := a.Fn.(*Var)
	return ok && v.Name == QedName
}

func (p *parser) foldStmts(stmts []stmt) (Tail, error) {
	last := stmts[len(stmts)-1]
	if p.proof {
		// A PROOF BY CASES SHOWS ITS CONCLUSION IN EACH: the end of a lemma's block, and of each arm of a choice that ends it, is where what
		// it concludes is owed (#qed), since what an arm's steps show is known in the arm. A choice before the end would show nothing after it.
		for _, s := range stmts[:len(stmts)-1] {
			if _, choice := s.value.(*If); choice && s.kind == "expr" {
				return nil, fmt.Errorf("line %d: a choice in a proof is its last step, and shows the conclusion in each of its arms: what an arm "+
					"shows is known in the arm alone (ADR 0230)", s.line)
			}
		}
		if _, choice := last.value.(*If); !choice || last.kind != "expr" {
			if v, ok := last.value.(*Apply); ok && last.kind == "expr" && !isQed(v) && !isUnit(v) && !p.indexed[v] { // a theorem used, `L(…)`, which answers ()
				last.value = &Apply{Fn: &Var{Name: QedName}, Args: []Expr{v}}
				stmts[len(stmts)-1] = last
			}
			if last.kind == "expr" && !isQed(last.value) {
				return nil, fmt.Errorf("line %d: a proof's step is `assert φ`, a theorem used by its call `L(…)`, or a choice of steps; its block has no value (ADR 0230)", last.line)
			}
			if last.kind != "expr" {
				last = stmt{line: last.line, kind: "expr", value: qed()}
				stmts = append(stmts, last)
			}
		}
	}
	if last.kind != "expr" {
		what := map[string]string{"bind": "a binding", "assert": "an `assert`"}[last.kind]
		if what == "" {
			what = "a statement"
		}
		return nil, fmt.Errorf("line %d: a block's value is its last line, and this block ends in %s, which has none: end it with `()` where it answers nothing", last.line, what)
	}
	acc := last.value
	for i := len(stmts) - 2; i >= 0; i-- {
		s := stmts[i]
		body, isExpr := acc.(Expr)
		switch s.kind {
		case "bind":
			// AN OUT TABLE BOUND BY ITS PAIR, `(buf, r) = f(…, out S, …)`: the
			// rest of the block runs inside the region's scope, the region named
			// buf there, so nothing but the block's value crosses the scope's
			// boundary (outTables).
			if loc, ok := s.value.(*Local); ok && isExpr {
				if o, ok := p.outScopes[loc]; ok {
					if pt, ok := s.pat.(*PTuple); ok && len(pt.Names) == 2 {
						// The region takes the program's name, and the call's
						// argument is renamed to it.
						if mentions(o.call, pt.Names[0]) {
							return nil, fmt.Errorf("%s names both the out table and an argument of its call",
								pt.Names[0])
						}
						bind := loc.Binds[0]
						bind.Name = pt.Names[0]
						call := renameExpr(o.call, map[string]string{o.region: pt.Names[0]})
						bs := []LetBind{{Pat: &PVar{Name: pt.Names[1]}, Value: call}}
						if o.holds != nil { // S's elements, claimed of what the host wrote
							bs = append(bs, LetBind{Pat: &PVar{Name: "#_"}, Value: &The{Name: outName(), Set: o.holds, E: &Var{Name: pt.Names[0]}}})
						}
						acc = &Local{Binds: []LocalBind{bind}, Body: &Let{Binds: bs, Body: body}}
						markLine(acc, s.line)
						continue
					}
				}
			}
			b := LetBind{Pat: s.pat, Value: s.value.(Expr)}
			if isExpr {
				acc = &Let{Binds: []LetBind{b}, Body: body}
			} else {
				acc = &TLet{Binds: []LetBind{b}, Body: acc}
			}
		case "expr":
			e, ok := s.value.(Expr)
			if !ok {
				return nil, fmt.Errorf("a jump stands before the end of its block")
			}
			if isExpr {
				if seq, ok := body.(*Seq); ok {
					acc = &Seq{Xs: append([]Expr{e}, seq.Xs...)}
				} else {
					acc = &Seq{Xs: []Expr{e, body}}
				}
			} else if ts, ok := acc.(*TSeq); ok {
				acc = &TSeq{Xs: append([]Expr{e}, ts.Xs...), Last: ts.Last}
			} else {
				acc = &TSeq{Xs: []Expr{e}, Last: acc}
			}
		case "var":
			init := s.value.(Expr)
			if !isExpr {
				// A `var` AROUND A JUMP (ADR 0205 item 4): its scope is this pass of the block, as an expression's is
				if PlantLocalAroundJump {
					return nil, fmt.Errorf("local state around a jump")
				}
				acc = &TLocal{Binds: []LocalBind{{Name: s.name, Init: init, Place: freshTable(init) || writesElement(acc, s.name)}}, Body: acc}
				markLine(acc, s.line)
				continue
			}
			// A STATE BINDER HOLDING A FRESH TABLE IS A BUFFER, in program order
			// (ADR 0052, spec/local.md §2.1); and so is one its scope writes
			// element by element, `b[i] := v`, whatever its initializer: a fresh
			// region holding the initializer's value, moved in when that value is
			// itself a fresh region (ADR 0084), copied in
			// otherwise (scope.go, adopt). Any other state binder is a cell.
			acc = &Local{Binds: []LocalBind{{Name: s.name, Init: init, Place: freshTable(init) || writesElement(body, s.name)}}, Body: body}
		case "mapvar":
			bind := []LocalBind{{Name: s.name, Init: s.value.(Expr), Map: true}}
			if isExpr {
				acc = &Local{Binds: bind, Body: body}
			} else if PlantLocalAroundJump { // a `var` around a jump, as above
				return nil, fmt.Errorf("a map buffer around a jump")
			} else {
				acc = &TLocal{Binds: bind, Body: acc}
			}
		case "assert":
			// the rest of the block under the assertion's mark, its value the
			// rest's: (#reqw "an assertion" φ rest)
			if !isExpr {
				// BEFORE A JUMP, WHAT A CLAIM IS: a statement (ADR 0203, 0204), the one before it, its value the unit. It was refused as long as a claim was a mark about the rest of
				// its block, which a jump cannot be under (ADR 0056); what it proves is known to what follows it in the arm, the jump's arguments included.
				here := &Apply{Fn: &Var{Name: RequireWhereName}, Args: []Expr{&Lit{T: Str(AssertDef)}, s.value.(Expr), &Apply{Fn: &Var{Name: "tuple", Made: true}}}}
				if ts, ok := acc.(*TSeq); ok {
					acc = &TSeq{Xs: append([]Expr{here}, ts.Xs...), Last: ts.Last}
				} else {
					acc = &TSeq{Xs: []Expr{here}, Last: acc}
				}
				markLine(here, s.line)
				markLine(acc, s.line)
				continue
			}
			acc = &Apply{Fn: &Var{Name: RequireWhereName}, Args: []Expr{&Lit{T: Str(AssertDef)}, s.value.(Expr), body}}
		case "expect":
			if isExpr {
				acc = &Monad{Form: "expect", Items: s.items, Body: body}
			} else {
				acc = &TMonad{Form: "expect", Items: s.items, Body: acc}
			}
		}
		markLine(acc, s.line)
	}
	return acc, nil
}

func (p *parser) statementUnlined() (stmt, error) {
	t := p.peek()
	switch {
	case p.accept("var"):
		name, err := p.nameBound("a `var`")
		if err != nil {
			return stmt{}, err
		}
		if err := p.expect(":="); err != nil {
			return stmt{}, err
		}
		if p.is("map") && p.peekN(1).text == "(" {
			// A MAP BUFFER, a place whose value is a map (ADR 0058).
			p.next()
			p.next()
			p.open(true)
			c, err := p.expr()
			p.close()
			if err != nil {
				return stmt{}, err
			}
			return stmt{kind: "mapvar", name: name, value: c}, p.expect(")")
		}
		e, err := p.expr()
		return stmt{kind: "var", name: name, value: e}, err
	case p.accept("assert"):
		// AN ASSERTION, `assert φ` (ADR 0062, 0145): a sequent at its point,
		// and φ in Γ after it (spec/abstract.md §7)
		phi, err := p.expr()
		return stmt{kind: "assert", value: phi}, err
	case p.accept("expect"):
		pat, err := p.exprAt(pCmp + 1)
		if err == nil {
			err = p.takesApart("expect", pat)
		}
		if err != nil {
			return stmt{}, err
		}
		if err := p.expect("="); err != nil {
			return stmt{}, err
		}
		v, err := p.expr()
		if err != nil {
			return stmt{}, err
		}
		if err := p.expect("else"); err != nil {
			return stmt{}, err
		}
		w, err := p.expr()
		return stmt{kind: "expect", items: []Expr{pat, v, w}}, err
	case p.is("fn") && (p.peekN(1).kind == tIdent || p.peekN(1).kind == tQuoted):
		// A LOCAL NAMED λ (ADR 0064, j.md §2.6): a definition is a name bound to
		// a λ (ADR 0051), and in a block the binding is the block's, so this is
		// `f = fn(x̄) H { e }`. A header goes where any λ's goes: D lifts a claimed
		// one (ADR 0158). f is not in scope in its own body (noLocalRecursion).
		p.next()
		name := p.name()
		p.localFn = name
		lam, err := p.lamHeader(true)
		p.localFn = ""
		if err != nil {
			return stmt{}, err
		}
		lam.Self = name
		return stmt{kind: "bind", pat: &PVar{Name: name}, value: lam}, nil
	case (t.kind == tIdent || t.kind == tQuoted) && p.peekN(1).text == "linear" && p.peekN(2).text == "=":
		p.next()
		return stmt{}, p.errorf("`linear` is no word of the language: a place is `var %s := …` (ADR 0047, 0268)", t.text)
	case (t.kind == tIdent || t.kind == tQuoted) && p.peekN(1).text == "∈":
		// A BINDER WITH ITS SET, `b ∈ S = e` (spec/j.md §5): b bound to the(S; e),
		// a claim on the value, an obligation discharged as a declared range is
		// (ADR 0028, desugar.go), and once proven the set the IR reads of b
		// (ownbuf-2026-10-21). Today's reader had the form; J's reader lacked it.
		// WITH NO `=` IT IS MEMBERSHIP, a statement's value `x ∈ S` (ADR 0061):
		// the binder's set is read, and the reader goes back to read the line as
		// an expression
		save := p.i
		name := p.name()
		p.next()
		set, err := p.expr()
		if err != nil {
			return stmt{}, err
		}
		if !p.is("=") {
			p.i = save
			e, err := p.tail()
			return stmt{kind: "expr", value: e}, err
		}
		if err := p.expect("="); err != nil {
			return stmt{}, err
		}
		e, err := p.expr()
		if err != nil {
			return stmt{}, err
		}
		return stmt{kind: "bind", pat: &PVar{Name: name}, value: &The{Set: p.toSet(set, ""), E: e, Name: name}}, nil
	case (t.kind == tIdent || t.kind == tQuoted) && p.peekN(1).text == "=" && p.peekN(1).kind == tSym:
		name := p.name()
		p.next()
		e, err := p.expr()
		var pat Pat = &PVar{Name: name}
		if name == "-" || t.text == "_" {
			pat = &PWild{}
		}
		return stmt{kind: "bind", pat: pat, value: e}, err
	case (t.kind == tIdent || t.kind == tQuoted) && p.isWrite():
		w, err := p.write()
		if !PlantStoreLineLost {
			markLine(w, t.line)
		}
		return stmt{kind: "expr", value: w}, err
	case p.is("(") && p.tupleBinding():
		p.next()
		var names []string
		for !p.is(")") {
			names = append(names, p.name())
			p.accept(",")
		}
		p.next()
		p.next() // =
		e, err := p.expr()
		var pat Pat = &PTuple{Names: names}
		if len(names) == 1 {
			pat = &PVar{Name: names[0]}
		}
		if err == nil {
			err = distinct(names, "a tuple pattern", t.line)
		}
		return stmt{kind: "bind", pat: pat, value: e}, err
	}
	e, err := p.tail()
	return stmt{kind: "expr", value: e}, err
}

// freshTable reports a table former, `array { … }`: what a buffer's binder and
// whole write may hold (R0).
func freshTable(e Expr) bool {
	if a, ok := e.(*Apply); ok {
		if v, ok := a.Fn.(*Var); ok {
			return v.Name == TableName || v.Name == "array"
		}
	}
	return false
}

// PlantAnyTokenNames takes any token for a definition's name, as before: `fn 5()` (TestADefinitionIsNamedByAName).
var PlantAnyTokenNames bool

// isWrite reports whether a statement is a write: places, `x`, `b[i]`,
// `b[i][j]`, separated by commas, then `:=` (spec/j.md §2.6).
func (p *parser) isWrite() bool {
	k := p.i
	for {
		if t := p.toks[k]; t.kind != tIdent && t.kind != tQuoted {
			return false
		}
		k++
		for {
			if p.toks[k].kind == tSym && p.toks[k].text == "." && k+1 < len(p.toks) && p.toks[k+1].kind == tIdent {
				k += 2 // a record's component, p.l := e (ADR 0128)
				continue
			}
			if !(p.toks[k].kind == tSym && p.toks[k].text == "[") {
				break
			}
			depth := 0
			for ; k < len(p.toks); k++ {
				switch p.toks[k].text {
				case "[":
					depth++
				case "]":
					depth--
				}
				if depth == 0 {
					break
				}
			}
			if k++; k >= len(p.toks) { // no `]`: the index's own reading says so, where it was the compiler's panic
				return false
			}
		}
		switch t := p.toks[k]; {
		case t.kind == tSym && t.text == ":=":
			return true
		case t.kind == tSym && t.text == ",":
			k++
		default:
			return false
		}
	}
}

// PlantStoreLineLost leaves a store the line of its block's first statement, as before (TestAStoreSaysItsLine).
var PlantStoreLineLost bool

// place reads what a write names: `x`, `b[i]`, `b[i][j]`, `p.l`, `b[i].l`, `p.l[i]`.
func (p *parser) place() (Place, error) {
	pl := Place{Name: p.name()}
	labels := func() (ls []string) {
		for p.is(".") && p.peekN(1).kind == tIdent {
			p.next()
			ls = append(ls, Unspell(p.next().text))
		}
		return ls
	}
	if pl.In = labels(); !p.is("[") {
		pl.In, pl.Path = nil, pl.In
		return pl, nil
	}
	for p.accept("[") {
		p.open(true)
		i, err := p.expr()
		p.close()
		if err != nil {
			return pl, err
		}
		if err := p.expect("]"); err != nil {
			return pl, err
		}
		pl.At = append(pl.At, i)
	}
	// the component of the element it names, b[i].l.m := e (ADR 0128)
	if pl.Path = labels(); len(pl.Path) > 0 && p.is("[") {
		return pl, p.errorf("a table within a table's element is written whole, " +
			"`b[i].l := e`: a table's elements are values, and none holds a place of its own")
	}
	return pl, nil
}

// write reads places, `:=`, and as many values: one write, or a concurrent
// assignment, every value in the state before (spec/local.md §2.1).
func (p *parser) write() (*Write, error) {
	w := &Write{}
	for {
		pl, err := p.place()
		if err != nil {
			return nil, err
		}
		w.Places = append(w.Places, pl)
		if !p.accept(",") {
			break
		}
	}
	if err := p.expect(":="); err != nil {
		return nil, err
	}
	for {
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		w.Values = append(w.Values, e)
		if !p.accept(",") {
			break
		}
	}
	if len(w.Values) != len(w.Places) {
		return nil, p.errorf("%d places and %d values in one assignment", len(w.Places), len(w.Values))
	}
	// THE PLACES OF ONE ASSIGNMENT ARE DISTINCT (Dijkstra 1975): no two may name one
	// cell, or a cell and its own component, which no order of the writes could keep.
	// Two elements of a buffer are two places wherever their indices differ, and
	// written left to right where they do not (Gries 1981).
	for i, a := range w.Places {
		for _, b := range w.Places[:i] {
			if a.Name == b.Name && (len(a.At) == 0 || len(b.At) == 0) && prefixPath(a.within(), b.within()) && !PlantPlaceWrittenTwice {
				return nil, p.errorf("%s is written twice in one assignment, whose places are distinct (Dijkstra's "+
					"concurrent assignment; docs/spec/local.md §2.1): write one, and then the other", Spell(a.Name))
			}
		}
	}
	return w, nil
}

// prefixPath reports that one of two paths of labels begins with the other.
func prefixPath(a, b []string) bool {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// PlantPlaceWrittenTwice lets one assignment write one cell twice, as before: the first
// write is lost (TestAComponentsWriteIsItsOwn).
var PlantPlaceWrittenTwice bool

// tupleBinding reports whether `(` begins a tuple pattern bound by `=`.
func (p *parser) tupleBinding() bool {
	for k := p.i + 1; k < len(p.toks); k++ {
		t := p.toks[k]
		switch {
		case t.kind == tSym && t.text == ")":
			n := p.toks[k+1]
			return n.kind == tSym && n.text == "="
		case t.kind == tIdent || t.kind == tQuoted || (t.kind == tSym && t.text == ","):
		default:
			return false
		}
	}
	return false
}

// ---- expressions ----

var binary = map[string]int{
	"||": pOr, "&&": pAnd,
	// THE LOGIC'S CONNECTIVES (ADR 0145 L1), below `||`: ⇒ right-associative,
	// ⇔ lowest. A formula's own, never a computation's (logic-research §1).
	"⇒": pImp, "⇔": pIff,
	"==": pCmp, "!=": pCmp, "<": pCmp, "<=": pCmp, ">": pCmp, ">=": pCmp, "∈": pCmp, "∉": pCmp, "⊆": pCmp, "⊂": pCmp,
	// x ↦ _: the view of x's memory is the caller's (ADR 0191); a claim's own
	"↦": pCmp,
	"∪": pSet, "∩": pSet, "∖": pSet, "×": pProd, "..": pRange,
	"+": pAdd, "-": pAdd, "++": pAdd, "*": pMul, "/": pMul, "%": pMul, "^": pPow,
	// The Boolean operations and the shifts at Go's levels (ADR 0082 item 6):
	// `x & 1 == 0` is `(x & 1) == 0`. `mod` is a word, read as an operator only
	// between two operands (binaryFrom).
	"<<": pMul, ">>": pMul, "&": pMul, "mod": pMul, "|": pAdd, "⊕": pAdd,
	// THE REAL QUOTIENT (ADR 0086): at `/`'s level, and legal only at the root
	// of a rounding's argument, which the reducer's Σ_L rule checks.
	"÷": pMul,
}

var opName = map[string]string{"==": "=", "++": ConcatName, "⇒": ImpliesName, "⇔": IffName}

// AN EXPRESSION IN A PROOF IS NO PROOF: `assert n == (if b { 1 } else { 2 })` is a step whose blocks have values, where a choice of steps is a
// tail's. They were read as steps, "its block has no value". PlantProofInExpressions.
func (p *parser) expr() (Expr, error) {
	if p.proof && !PlantProofInExpressions {
		defer func() { p.proof = true }()
		p.proof = false
	}
	return p.exprAt(pLowest)
}

// PlantProofInExpressions reads the blocks of an expression in a proof as steps, as before (TestAnExpressionInAProofIsNoProof).
var PlantProofInExpressions bool

// tail reads an expression or a jump.
func (p *parser) tailUnlined() (Tail, error) {
	if p.is("again") {
		p.next()
		args, err := p.args()
		return &Again{Args: args}, err
	}
	if p.is("{") {
		return p.block()
	}
	if p.is("try") {
		return p.try()
	}
	// A CASE IN A TAIL may have arms that are tails (ADR 0076). One whose arms
	// are all expressions is an expression, and the expression goes on from it.
	if p.is("case") || p.is("if") || p.receiving() || p.scopeAhead() {
		read := p.caseAny
		if p.is("if") {
			read = p.ifAny
		}
		if p.is(RoundName) {
			read = p.roundAny
		}
		if p.is("receive") {
			read = p.receiveAny
		}
		p.next()
		t, err := read()
		if err != nil {
			return nil, err
		}
		if e, ok := t.(Expr); ok {
			if e, err = p.postfix(e); err != nil {
				return nil, err
			}
			return p.binaryFrom(e, pLowest)
		}
		// A tail is no operand: what continues an expression after it would make
		// a jump inside one.
		if n := p.peek(); !p.lineEnds() && n.kind == tSym {
			if _, op := binary[n.text]; op || n.text == "(" || n.text == "[" || n.text == "." {
				return nil, jumpingOperand(n.line)
			}
		}
		return t, nil
	}
	return p.expr()
}

// scopeAhead says the reader stands at `round(S) {`, which in a tail may jump (ADR 0328).
func (p *parser) scopeAhead() bool {
	if !p.is(RoundName) || p.peekN(1).text != "(" || PlantRoundingNeverJumps {
		return false
	}
	depth, args := 0, 1
	for k := 1; p.peekN(k).kind != tEOF; k++ {
		n := p.peekN(k)
		if n.kind != tSym {
			continue
		}
		switch n.text {
		case "(", "[", "{":
			depth++
		case ",":
			if depth == 1 {
				args++
			}
		case ")", "]", "}":
			if depth--; depth == 0 {
				return args == 1 && p.peekN(k+1).kind == tSym && p.peekN(k+1).text == "{"
			}
		}
	}
	return false
}

// roundAny reads round(S) { … } in a tail, after the word: a value where its block is one.
func (p *parser) roundAny() (Tail, error) {
	args, err := p.args()
	if err != nil {
		return nil, err
	}
	b, err := p.block()
	if err != nil {
		return nil, err
	}
	if x, ok := b.(Expr); ok {
		return &Apply{Fn: &Var{Name: RoundScopeName}, Args: []Expr{p.set(args[0]), x}}, nil
	}
	return &TRound{Set: p.set(args[0]), Body: b}, nil
}

// PlantRoundedTailUnrounded lets a jump through a rounding with its operations as they are, and PlantRoundingNeverJumps refuses the jump, as before (TestARoundingMayJump).
var PlantRoundedTailUnrounded, PlantRoundingNeverJumps bool

func (p *parser) exprAtUnlined(min int) (Expr, error) {
	left, err := p.unary()
	if err != nil {
		return nil, err
	}
	return p.binaryFrom(left, min)
}

// primedPart is `t'.id`, a part of a parameter's struct as the call leaves it (ADR 0306).
func primedPart(e Expr) bool {
	for {
		switch x := e.(type) {
		case *Var:
			return strings.HasSuffix(x.Name, "'")
		case *Apply:
			if f, ok := x.Fn.(*Var); !ok || f.Name != GetName || len(x.Args) != 2 {
				return false
			}
			e = x.Args[1]
		default:
			return false
		}
	}
}

// binaryFrom reads the binary operators that follow an operand already read.
func (p *parser) binaryFrom(left Expr, min int) (Expr, error) {
	for {
		t := p.peek()
		prec, ok := binary[t.text]
		if t.kind != tSym && !(t.kind == tIdent && t.text == "mod") || !ok || prec < min || p.lineEnds() {
			return left, nil
		}
		p.next()
		if t.text == ".." && !p.beginsOperand() {
			// lo.. is ↑lo: the range with its upper bound absent (ADR 0077),
			// the core's (int lo +inf).
			left = &Apply{Fn: &Var{Name: ".."}, Args: []Expr{left, &Var{Name: "+inf"}}}
			continue
		}
		next := prec + 1
		if t.text == "^" || t.text == "&&" || t.text == "||" || t.text == "⇒" {
			// `^` is right-associative; `&&` and `||` are associative, and read
			// right-nested they are today's n-ary connective (core/desugar.go).
			next = prec
		}
		if t.text == "↦" {
			v, ok := left.(*Var)
			ok = ok && v.Name != "" && (p.ensures || p.taking) || p.ensures && primedPart(left)
			if ok && !p.accept("_") { // WHAT IT HOLDS, and nothing else (ADR 0292): a parameter
				x, err := p.exprAt(next)
				held, name := x.(*Var)
				if err != nil || !name || held.Name == "" || !p.ensures {
					return nil, p.errorf("on the right of `↦` stands `_`, or in an `ensure` the parameter that is held: `ensure k ↦ x` says that k is new and that x is the call's until k is given up, `where k ↦ _` (ADR 0292)")
				}
				left = &Apply{Fn: &Var{Name: GivenName}, Args: []Expr{left, held}}
				continue
			}
			if !ok {
				return nil, p.errorf("`x ↦ _` says a call gives the memory of its result x, new, or x', a parameter's, " +
					"back, and stands in an `ensure`; or, in a host declaration's `where`, that the call takes the memory of its parameter x (ADR 0191, 0261)")
			}
			left = &Apply{Fn: &Var{Name: GivenName}, Args: []Expr{left}}
			continue
		}
		right, err := p.exprAt(next)
		if err != nil {
			return nil, err
		}
		left = p.combine(t.text, left, right)
	}
}

// rangeEnds are the header's contextual words (j.md §2.4), which may follow a
// range in a binder and would otherwise be read as its bound: `n ∈ 0.. inout`.
var rangeEnds = map[string]bool{
	"where": true, "ensure": true, "pure": true, "implicit": true, "index": true, "variadic": true,
	"linear": true, "kept": true, "inout": true, "out": true,
}

// beginsOperand reports whether the next token can begin a range's bound. When
// it cannot, the bound is absent (ADR 0077 item 2): a line end, the file's end,
// a symbol that begins no expression, or a word of the header's grammar.
func (p *parser) beginsOperand() bool {
	t := p.peek()
	if p.lineEnds() {
		return false
	}
	switch t.kind {
	case tEOF:
		return false
	case tSym:
		switch t.text {
		case "(", "{", "-", "!", "~":
			return true
		}
		return false
	case tIdent:
		return !rangeEnds[t.text]
	}
	return true
}

// combine builds a binary operation. `^` folds, as do `+` and `-` beside a
// folded power: a power is a constant (ADR 0067 item 4), and `2^62 - 1` is the
// literal it was written for.
func (p *parser) combine(op string, l, r Expr) Expr {
	lv, lf := p.folded[l]
	rv, rf := p.literal(r)
	switch {
	case op == "∈" || op == "∉":
		// MEMBERSHIP'S RIGHT IS A SET (ADR 0061, member.go): read as one, its
		// definitions unfolded, so D can write its characteristic function
		if v, ok := r.(*Var); ok && p.overSets[v.Name] { // of a set the definition is given, known where its member is made (setcase.go)
			in := Expr(&Apply{Fn: &Var{Name: InGivenName}, Args: []Expr{setAsValue(p.set(r)), l}})
			if op == "∉" {
				in = &Not{X: in}
			}
			return in
		}
		return &Apply{Fn: &Var{Name: op}, Args: []Expr{l, p.toSet(r, "")}}
	case op == "⊆": // two sets (ADR 0314)
		return &Apply{Fn: &Var{Name: op}, Args: []Expr{p.toSet(l, ""), p.toSet(r, "")}}
	case op == "^":
		// AN ABSURD EXPONENT IS NOT FOLDED: the cap — 2^1000000 is far past any
		// representation anyone will ask for — keeps a typo from asking the
		// reader for a gigabyte-long integer. A negative one is the number of ℚ it is (ADR 0332).
		base, bok := p.literal(l)
		if bok && rf && rv.Sign() >= 0 && rv.IsInt64() && rv.Int64() <= 1000000 {
			v := new(big.Int).Exp(base, rv, nil)
			return p.fold(v)
		}
		if bok && rf && !PlantNegativePowerUnread {
			if q, ok := NegativePower(base, rv); ok && q.IsInt() {
				return p.fold(q.Num())
			} else if ok {
				return &Lit{T: Decimal(DecOfRat(q))}
			}
		}
	case (op == "-" || op == "+") && lf && rf:
		v := new(big.Int)
		if op == "-" {
			v.Sub(lv, rv)
		} else {
			v.Add(lv, rv)
		}
		return p.fold(v)
	case op == "×":
		// A product chain is one n-ary product; a parenthesized one is a
		// component (p.grouped).
		if a, ok := l.(*Apply); ok && !p.grouped[l] {
			if v, ok := a.Fn.(*Var); ok && v.Name == "×" {
				return &Apply{Fn: v, Args: append(append([]Expr(nil), a.Args...), r)}
			}
		}
	case op == "&&":
		if a, ok := r.(*And); ok {
			return &And{Xs: append([]Expr{l}, a.Xs...)}
		}
		return &And{Xs: []Expr{l, r}}
	case op == "||":
		if o, ok := r.(*Or); ok {
			return &Or{Xs: append([]Expr{l}, o.Xs...)}
		}
		return &Or{Xs: []Expr{l, r}}
	case op == "!=":
		// a ≠ b is ¬(a = b), a derived operator over the language's equality,
		// which every target has (ADR 0017): erased here, as `!` is. Read as a
		// name it was one nothing binds (shape-2026-10-21).
		return &Not{X: &Apply{Fn: &Var{Name: "="}, Args: []Expr{l, r}}}
	}
	name := op
	if n, ok := opName[op]; ok {
		name = n
		if PlantOperatorBare {
			name = strings.TrimPrefix(n, "#")
		}
	}
	return &Apply{Fn: &Var{Name: name}, Args: []Expr{l, r}}
}

// transitional maps the calls print_J writes for today's constructs an ADR has
// not yet replaced (spec/j.md §7): a threaded store, `store(b, i, v)`, is
// today's three-argument `set`.

func (p *parser) fold(v *big.Int) Expr {
	e := &Lit{T: IntLiteral(v.String())}
	p.folded[e] = v
	return e
}

// literal is an integer literal's value.
func (p *parser) literal(e Expr) (*big.Int, bool) {
	if v, ok := p.folded[e]; ok {
		return v, true
	}
	if l, ok := e.(*Lit); ok && l.T.Kind == KInt {
		return big.NewInt(l.T.Int), true
	}
	return nil, false
}

func (p *parser) unaryUnlined() (Expr, error) {
	switch {
	case p.is("-"):
		p.next()
		if p.peek().kind == tInt && p.peekN(1).text != "^" {
			v, _ := new(big.Int).SetString(p.next().text, 10)
			v.Neg(v)
			l := &Lit{T: IntLiteral(v.String())}
			return p.postfix(l)
		}
		// A NEGATIVE NUMERAL is one element of N, its negation exact
		// (ADR 0086), as a negative integer literal is: a literal, not an
		// operation a comparison or a rounding would have to read.
		if p.peek().kind == tFloat && p.peekN(1).text != "^" {
			if d, err := ParseNum(p.peek().text); err == nil {
				p.next()
				return p.postfix(&Lit{T: Decimal(d.Neg())})
			}
		}
		x, err := p.exprAt(pPrefix)
		if err != nil {
			return nil, err
		}
		if v, ok := p.folded[x]; ok {
			return p.fold(new(big.Int).Neg(v)), nil
		}
		// −x IS THE ADDITIVE INVERSE, 0 − x in the ring: `-` is binary, and
		// applied to x alone it was refused, though j.md §3 lists prefix `-`
		// (book finding 5)
		if PlantPrefixMinusUnary {
			return &Apply{Fn: &Var{Name: "-"}, Args: []Expr{x}}, nil
		}
		return &Apply{Fn: &Var{Name: "-"}, Args: []Expr{&Lit{T: IntLiteral("0")}, x}}, nil
	case p.is("!"):
		p.next()
		x, err := p.exprAt(pPrefix)
		return &Not{X: x}, err
	case p.is("∀") || p.is("∃"):
		// A BOUNDED QUANTIFIER (ADR 0145 L1, L2), TLA+'s: `∀ x ∈ S : φ`, its
		// set always written, its body extending as far right as it can. The
		// binder is the core's λ under the quantifier's name, D's
		// (#forall S (fn (x) φ)): a formula's binder, opened only by the
		// decision, never applied (logic-research §2).
		q := ForallName
		if p.next().text == "∃" {
			q = ExistsName
		}
		// SEVERAL BINDERS are quantifiers one in another, ∀ a, b ∈ S, c ∈ T : φ being ∀ a ∈ S : ∀ b ∈ S : ∀ c ∈ T : φ, as in TLA+; a later set may name an
		// earlier binder, and the one set of several names none of them (TestAQuantifierBindsSeveralNames).
		type bound struct {
			x   string
			set Expr
		}
		var bounds []bound
		for {
			var xs []string
			for {
				x, err := p.nameBound("a quantifier's variable")
				if err != nil {
					return nil, err
				}
				if x == "" {
					return nil, p.errorf("a quantifier binds a name, `∀ x ∈ S : φ` (ADR 0145)")
				}
				if slices.Contains(xs, x) || slices.ContainsFunc(bounds, func(b bound) bool { return b.x == x }) {
					return nil, p.errorf("a quantifier binds %s twice", x)
				}
				xs = append(xs, x)
				if !p.is(",") {
					break
				}
				p.next()
			}
			if err := p.expect("∈"); err != nil {
				return nil, p.errorf("a quantifier ranges over a set, `∀ %s ∈ S : φ` (ADR 0145 L2)", strings.Join(xs, ", "))
			}
			// the set is read once for each name, so that no two share a tree
			from := p.i
			for _, x := range xs {
				p.i = from
				set, err := p.exprAt(pCmp + 1)
				if err != nil {
					return nil, err
				}
				if len(xs) > 1 && !PlantOneSetNamesItsNames {
					for _, y := range xs {
						if mentions(set, y) {
							return nil, p.errorf("the one set of %s names %s: give each its own, `∀ %s ∈ S, %s ∈ T : φ`", strings.Join(xs, ", "), y, xs[0], xs[1])
						}
					}
				}
				bounds = append(bounds, bound{x, set})
			}
			if !p.is(",") {
				break
			}
			p.next()
		}
		if err := p.expect(":"); err != nil {
			return nil, p.errorf("a quantifier's body follows a colon, `∀ %s ∈ S : φ` (ADR 0145 L1)", bounds[len(bounds)-1].x)
		}
		body, err := p.expr()
		for i := len(bounds) - 1; i >= 0 && err == nil; i-- {
			body, err = p.quantified(q, bounds[i].x, bounds[i].set, body)
		}
		return body, err
	case p.is("~"):
		// not on ℤ, −x − 1 (ADR 0082), folded on a literal as `-` is.
		p.next()
		x, err := p.exprAt(pPrefix)
		if err != nil {
			return nil, err
		}
		if v, ok := p.literal(x); ok {
			return p.fold(new(big.Int).Sub(new(big.Int).Neg(v), big.NewInt(1))), nil
		}
		return &Apply{Fn: &Var{Name: "~"}, Args: []Expr{x}}, nil
	case p.is(".."):
		// ..hi is ↓hi, the lower bound absent (ADR 0077), the core's (int -inf hi).
		p.next()
		if !p.beginsOperand() {
			return nil, p.errorf("`..` with neither end is ℤ, which is `Int`; a range omits at most one end (ADR 0077)")
		}
		x, err := p.exprAt(pRange + 1)
		if err != nil {
			return nil, err
		}
		return &Apply{Fn: &Var{Name: ".."}, Args: []Expr{&Var{Name: "-inf"}, x}}, nil
	}
	e, err := p.primary()
	if err != nil {
		return nil, err
	}
	return p.postfix(e)
}

func (p *parser) postfix(e Expr) (Expr, error) {
	// A PRIMED NAME, `x'`: a binder's value on exit (ADR 0066 item 7), read as the
	// name `x'`. Only a host declaration's `ensure` gives it a meaning, the
	// storage a `linear` parameter hands back (ADR 0070, jreadtarget.go); anywhere
	// else it is a name nothing binds.
	if v, ok := e.(*Var); ok && p.peek().kind == tPrime {
		p.next()
		e = &Var{Name: v.Name + "'"}
	}
	for !p.lineEnds() {
		switch {
		case p.is("("):
			args, err := p.args()
			if err != nil {
				return nil, err
			}
			// zero(T)'S ARGUMENT IS A SET (data.md §4.6), read in a set's position
			// so that a set definition unfolds there as in a header.
			if v, ok := e.(*Var); ok && v.Name == ZeroName && len(args) == 1 {
				args[0] = p.set(args[0])
			}
			// and so is a rounding's first (float-2026-12-24): `set Price = D(2, 0..1000)`, then round(Price, x ÷ 2), named a set the numbers' pass had never heard of.
			if v, ok := e.(*Var); ok && v.Name == RoundName && len(args) >= 1 && !PlantRoundedSetUnread {
				args[0] = p.set(args[0])
			}
			if v, ok := e.(*Var); ok && v.Name == "tuple" && len(args) == 1 {
				return nil, p.errorf("tuple takes no terms, the unit, or two or more; a tuple of one is just the value")
			}
			if call, ok, err := p.outTables(e, args); err != nil {
				return nil, err
			} else if ok {
				e = call
				continue
			}
			// THE SCOPE round(S) { body } (ADR 0086 item 6, numbers.md §3): IEEE's
			// per-operation rounding, written once over a body.
			if v, ok := e.(*Var); ok && v.Name == RoundName && len(args) == 1 && p.is("{") {
				at := p.peek().line // the reader is past the block when it is refused (the book's finding 423)
				b, err := p.block()
				if err != nil {
					return nil, err
				}
				x, ok := b.(Expr)
				if !ok {
					return nil, fmt.Errorf("line %d: round(S) { … } is a value, so its body does not jump: write the "+
						"`again` outside it", at)
				}
				e = &Apply{Fn: &Var{Name: RoundScopeName}, Args: []Expr{args[0], x}}
				continue
			}
			// A CONSTRUCTOR OF SEVERAL ARGUMENTS IS OF THEIR PRODUCT, 'c(a, b) = 'c((a, b)): an injection takes one value, and the product's is the one pair of
			// a and b. A pattern is read as an expression first, so 'c(x, y) takes the pair apart (consargs-2026-12-23). PlantTagOfOneArgument.
			if c, ok := e.(*Var); ok && c.Tag && len(args) > 1 && !PlantTagOfOneArgument {
				args = []Expr{&Apply{Fn: &Var{Name: "tuple", Made: true}, Args: args}}
			}
			if v, ok := e.(*Var); ok && isWord(v.Name) && langSets[v.Name] == "" {
				for i := range args {
					args[i] = p.given(args[i])
				}
			}
			e = &Apply{Fn: e, Args: args}
			if why := formatOutside(e); why != "" {
				at := p.toks[p.i-1].line // its last bracket's, the next token being another declaration's
				if PlantFormatNextLine {
					at = p.peek().line
				}
				return nil, fmt.Errorf("line %d: %s", at, why)
			}
		case p.is("["):
			p.next()
			p.open(true)
			i, err := p.expr()
			if err != nil {
				return nil, err
			}
			if p.accept(":") {
				// A SEGMENT, b[lo:hi] or b[lo:]: the rule k ↦ b[lo + k] on
				// [0, hi − lo), formed where 0 ≤ lo ≤ hi ≤ len b (ADR 0084;
				// amends ADR 0074). The reducer gives it its meaning
				// (SegmentName); here it is only read.
				var hi Expr = &Apply{Fn: &Var{Name: "len"}, Args: []Expr{e}}
				if !p.is("]") {
					if hi, err = p.expr(); err != nil {
						return nil, err
					}
				}
				p.close()
				if err := p.expect("]"); err != nil {
					return nil, err
				}
				e = &Apply{Fn: &Var{Name: SegmentName}, Args: []Expr{e, i, hi}}
				continue
			}
			p.close()
			if err := p.expect("]"); err != nil {
				return nil, err
			}
			e = &Apply{Fn: e, Args: []Expr{i}}
			p.indexed[e] = true
		case p.is(".") && p.peekN(1).kind == tIdent:
			// A RECORD'S PROJECTION on a value that is no name, `f(x).l`,
			// `t[i].l` (ADR 0128): a name's `r.l` is read whole, and Load
			// decides it by the binder (resolve).
			p.next()
			if l := Unspell(p.next().text); p.aLabel(l) {
				e = &Apply{Fn: &Var{Name: GetPartName}, Args: []Expr{&Var{Name: l}, e}}
			} else {
				e = recordProjection(e, l)
			}
		case p.is("with") && p.peekN(1).text == "{":
			// OVERRIDE, `r with { p : e, … }` (ADR 0128, data.md §4.3).
			p.next()
			x, err := p.override(e)
			if err != nil {
				return nil, err
			}
			e = x
		default:
			return e, nil
		}
	}
	return e, nil
}

// args reads `( arg, … )`: an expression, a spread `xs...`, or an out-cell
// `out S` (spec/j.md G1, G2).
func (p *parser) args() ([]Expr, error) {
	if err := p.expect("("); err != nil {
		return nil, err
	}
	p.open(true)
	var out []Expr
	for !p.is(")") {
		var a Expr
		if p.is("out") && (p.peekN(1).kind == tIdent || p.peekN(1).kind == tQuoted) {
			p.next()
			s, err := p.exprAt(pCmp + 1)
			if err != nil {
				return nil, err
			}
			a = &Apply{Fn: &Var{Name: outName()}, Args: []Expr{p.toSet(s, "")}}
		} else {
			e, err := p.expr()
			if err != nil {
				return nil, err
			}
			a = e
			if p.accept("...") {
				a = &Apply{Fn: &Var{Name: "spread"}, Args: []Expr{e}}
			}
		}
		out = append(out, a)
		if !p.accept(",") {
			break
		}
	}
	p.close()
	return out, p.expect(")")
}

func (p *parser) primaryUnlined() (Expr, error) {
	t := p.peek()
	switch t.kind {
	case tInt:
		p.next()
		return &Lit{T: IntLiteral(t.text)}, nil
	case tFloat:
		p.next()
		d, err := ParseNum(t.text)
		if err != nil {
			return nil, err
		}
		return &Lit{T: Decimal(d)}, nil
	case tString:
		p.next()
		return &Lit{T: Str(t.text)}, nil
	case tTag:
		p.next()
		if q, ok := p.labels[Unspell(t.text)]; ok && q.tag { // of each constructor of the set's (setcase.go)
			return &Apply{Fn: &Var{Name: TheTagName}, Args: []Expr{&Var{Name: Unspell(t.text)}}}, nil
		}
		return &Var{Name: Unspell(t.text), Tag: true}, nil
	case tQuoted:
		if t.text == "+inf" || t.text == "-inf" {
			// AN ABSENT BOUND IS NO ELEMENT (ADR 0077): ↑a is a set of integers,
			// and ±∞ are the ends of the IR's abstract domain, not of a set.
			return nil, p.errorf("`%s` is no integer: an unbounded end is omitted, `lo..` or `..hi` (ADR 0077)", t.text)
		}
		p.next()
		return p.qualified(t.text)
	case tIdent:
		if d := p.peekN(1); d.kind == tSym && d.text == "." && !d.nl {
			if callee, ok := p.notations[t.text+"."+p.peekN(2).text]; ok {
				p.next()
				p.next()
				return p.notation(callee)
			}
		} else if callee, ok := p.notations[t.text]; ok {
			return p.notation(callee)
		}
		switch t.text {
		case "true", "false":
			p.next()
			return &Lit{T: Bool(t.text == "true")}, nil
		case "fn":
			p.next()
			return p.lambda()
		case "the":
			// THE CORE'S ASCRIPTION IS NOT SURFACE (ADR 0062: "`the` leaves the
			// surface"). Written as a call it reached the core as a trusted claim,
			// `the("int 0 5", 10)` compiling; a claim is `b ∈ S = e`, an obligation
			// (ownbuf-2026-10-21).
			if p.peekN(1).text == "(" {
				return nil, p.errorf("`the` is the core's ascription, not J's (ADR 0062): " +
					"claim a value's set with a binder, `b ∈ S = e`, which is proven or refused")
			}
		case "array":
			if p.peekN(1).text == "{" {
				p.next()
				return p.array()
			}
		case "set":
			if p.peekN(1).text == "{" {
				p.next()
				return p.separation()
			}
		case "map":
			if p.peekN(1).text == "{" {
				p.next()
				return p.mapGraph()
			}
		case "record":
			if p.peekN(1).text == "{" {
				p.next()
				return p.recordFormer()
			}
		case "if":
			line := p.next().line
			t, err := p.ifAny()
			if err != nil {
				return nil, err
			}
			e, ok := t.(Expr)
			if !ok {
				return nil, jumpingOperand(line)
			}
			return e, nil
		case "case":
			line := p.next().line
			t, err := p.caseAny()
			if err != nil {
				return nil, err
			}
			e, ok := t.(Expr)
			if !ok {
				return nil, jumpingOperand(line)
			}
			return e, nil
		case "receive":
			if !p.receiving() {
				break
			}
			line := p.next().line
			t, err := p.receiveAny()
			if err != nil {
				return nil, err
			}
			e, ok := t.(Expr)
			if !ok {
				return nil, jumpingOperand(line)
			}
			return e, nil
		case "loop":
			p.next()
			return p.loop()
		case "try":
			e, err := p.try()
			if err != nil {
				return nil, err
			}
			if x, ok := e.(Expr); ok {
				return x, nil
			}
			return nil, p.errorf("a try whose body jumps stands where a value is needed")
		}
		p.next()
		return p.qualified(Unspell(t.text))
	case tSym:
		switch t.text {
		case "(":
			p.next()
			p.open(true)
			if p.is(")") {
				p.close()
				p.next()
				return &Apply{Fn: &Var{Name: "tuple", Made: true}}, nil
			}
			e, err := p.expr()
			if err != nil {
				return nil, err
			}
			if v, ok := p.folded[e]; ok {
				// A parenthesized power is a literal and no longer a power: `(2^16) - 1`
				// is a subtraction (print.go writes the parentheses).
				e = &Lit{T: IntLiteral(v.String())}
			}
			if p.is(",") {
				parts := []Expr{e}
				for p.accept(",") {
					x, err := p.expr()
					if err != nil {
						return nil, err
					}
					parts = append(parts, x)
				}
				e = &Apply{Fn: &Var{Name: "tuple", Made: true}, Args: parts}
			} else {
				if p.grouped == nil {
					p.grouped = map[Expr]bool{}
				}
				p.grouped[e] = true
			}
			p.close()
			return e, p.expect(")")
		case "{":
			b, err := p.block()
			if err != nil {
				return nil, err
			}
			if x, ok := b.(Expr); ok {
				return x, nil
			}
			return nil, p.errorf("a block that jumps stands where a value is needed")
		}
	}
	return nil, p.errorf("%s begins no expression", t)
}

// qualified reads the rest of a qualified name, `a.b`, `go.\`+\“, `result.'ok`.
func (p *parser) qualified(first string) (Expr, error) {
	name := first
	tag := false
	for p.is(".") && !p.peek().nl {
		p.next()
		m := p.next()
		tag = m.kind == tTag
		switch m.kind {
		case tIdent, tTag:
			name += "." + Unspell(m.text)
		case tQuoted:
			name += "." + m.text
		default:
			return nil, p.errorf("%s after `.`", m)
		}
	}
	if i := strings.LastIndexByte(name, '.'); i > 0 && !tag && p.aLabel(name[i+1:]) {
		return &Apply{Fn: &Var{Name: GetPartName}, Args: []Expr{&Var{Name: name[i+1:]}, &Var{Name: name[:i]}}}, nil
	}
	return &Var{Name: name, Tag: tag}, nil
}

func (p *parser) lambdaUnlined() (Expr, error) {
	// A λ CARRIES ITS CLAIMS (ADR 0051 D1, j.md §2.7): the header a definition
	// reads, `fn(x ∈ S) (R) where φ ensure ψ { e }`; D gives the claimed λ a
	// name of its own (lamclaim.go, liftClaimed).
	lam, err := p.lamHeader(true)
	if err != nil {
		return nil, err
	}
	return lam, nil
}

// array reads `array { e, … }`, a table's graph, or `array { e : k ∈ 0..n-1 }`,
// its rule (ADR 0061): today's (table n f), where a rule that only indexes a
// table is that table, by η (a table is its own rule, tables.md §2.4), and a
// rule whose binder is `_` is a fill.
func (p *parser) arrayUnlined() (Expr, error) {
	p.next() // {
	p.open(true)
	defer p.close()
	if p.accept("}") {
		return &Apply{Fn: &Var{Name: "array", Made: true}}, nil
	}
	first, err := p.expr()
	if err != nil {
		return nil, err
	}
	if p.accept(":") {
		at := p.i
		if _, err := p.nameBound("a table's index"); err != nil {
			return nil, err
		}
		p.i = at
		k := p.next().text
		if p.aLabel(Unspell(k)) && p.is("}") { // of each field (setcase.go)
			return p.overParts(EachPartName, Unspell(k), first), p.expect("}")
		}
		if err := p.expect("∈"); err != nil {
			return nil, err
		}
		lo, err := p.exprAt(pRange + 1)
		if err != nil {
			return nil, err
		}
		// A table is a function on [0, n) (tables.md §1): its rule's binder
		// ranges from 0, or the former would mean another domain silently.
		if v, ok := p.literal(lo); !ok || v.Sign() != 0 {
			return nil, p.errorf("a table's index ranges over 0..n-1, so its binder's set starts at 0")
		}
		if err := p.expect(".."); err != nil {
			return nil, err
		}
		hi, err := p.exprAt(pRange + 1)
		if err != nil {
			return nil, err
		}
		if err := p.expect("}"); err != nil {
			return nil, err
		}
		n := p.count(hi)
		var f Expr = first
		if k != "_" {
			if a, ok := first.(*Apply); ok && len(a.Args) == 1 && p.indexed[a] {
				if v, ok := a.Args[0].(*Var); ok && v.Name == Unspell(k) {
					if t, ok := a.Fn.(*Var); ok && t.Name != v.Name {
						return &Apply{Fn: &Var{Name: TableName}, Args: []Expr{n, t}}, nil
					}
				}
			}
			f = &Lam{Params: []string{Unspell(k)}, Body: first}
		} else if _, lit := first.(*Lit); !lit {
			// `_` binds nothing: every element is the one value. A literal is
			// today's fill; anything else is the constant rule, never a rule
			// itself, which (table n e) would read it as.
			f = &Lam{Params: []string{"_"}, Body: first}
		}
		return &Apply{Fn: &Var{Name: TableName}, Args: []Expr{n, f}}, nil
	}
	elems := []Expr{first}
	for p.accept(",") {
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		elems = append(elems, e)
	}
	return &Apply{Fn: &Var{Name: "array", Made: true}, Args: elems}, p.expect("}")
}

// count is n from a rule's upper bound n − 1: a literal plus one, or the n of
// `n-1`, as print_J wrote it (the raw reader shows it so).
func (p *parser) count(hi Expr) Expr {
	if v, ok := p.literal(hi); ok {
		return p.fold(new(big.Int).Add(v, big.NewInt(1)))
	}
	if a, ok := hi.(*Apply); ok && len(a.Args) == 2 {
		if v, ok := a.Fn.(*Var); ok && v.Name == "-" {
			if one, ok := p.literal(a.Args[1]); ok && one.Int64() == 1 {
				return a.Args[0]
			}
		}
	}
	return &Apply{Fn: &Var{Name: "+"}, Args: []Expr{hi, &Lit{T: Int(1)}}}
}

// ifAny reads `if c { a } else { b }`, whose arms may be tails (ADR 0202): an If when
// both are expressions, a TIf when one is not. With no `else` the other arm is ().
func (p *parser) ifAnyUnlined() (Tail, error) {
	c, err := p.expr()
	if err != nil {
		return nil, err
	}
	a, err := p.block()
	if err != nil {
		return nil, err
	}
	var b Tail = &Apply{Fn: &Var{Name: "tuple", Made: true}}
	if p.proof {
		b = qed()
	}
	if p.accept("else") {
		if p.accept("if") {
			b, err = p.ifAny()
		} else {
			b, err = p.block()
		}
		if err != nil {
			return nil, err
		}
	}
	return choice(c, a, b), nil
}

// choice is 𝔹's eliminator: an expression where its arms are, and a tail otherwise.
func choice(c Expr, a, b Tail) Tail {
	x, ok1 := a.(Expr)
	y, ok2 := b.(Expr)
	if ok1 && ok2 {
		return &If{C: c, A: x, B: y}
	}
	return &TIf{C: c, A: a, B: b}
}

// unguarded reads a loop's body that has no guard, `loop { receive { … } }`, as the block it is: the loop of the one arm `else`. A block that never says `again` is no loop's
// body, and what was wrong with it as arms is said. The reader stands after it where it was one, and where it stood where not.
func (p *parser) unguarded(at parser) (Tail, bool) {
	stood := *p
	*p = at
	b, err := p.block()
	if _, value := b.(Expr); err != nil || value {
		*p = stood
		return nil, false
	}
	return b, true
}

// jumpingOperand refuses a choice with an arm that jumps where a value is wanted.
func jumpingOperand(line int) error {
	return fmt.Errorf("line %d: a choice (`case`, `if`) with an arm that jumps is a tail, and stands only where a tail "+
		"may, a clause's body or the body of a binding in one (ADR 0076, 0202)", line)
}

// caseAny reads `case { g -> b … }`, the guarded choice (ADR 0056 item 2), or
// `case e { p -> b … }`, whose arms may be tails (ADR 0076, 0202): a Case or a Cond when
// every arm is an expression, a TCase or a chain of TIf when one is not.
func (p *parser) caseAnyUnlined() (Tail, error) {
	line := p.peek().line
	if p.is("{") {
		p.next()
		p.open(false)
		var arms []CondArm
		var bodies []Tail
		jumps := false
		for {
			p.endOfStatement()
			if p.accept("}") {
				break
			}
			var guard Expr
			if !p.accept("else") {
				g, err := p.expr()
				if err != nil {
					return nil, err
				}
				guard = g
			}
			if err := p.expect("->"); err != nil {
				return nil, err
			}
			b, err := p.tail()
			if err != nil {
				return nil, err
			}
			e, ok := b.(Expr)
			jumps = jumps || !ok
			bodies = append(bodies, b)
			arms = append(arms, CondArm{Guard: guard, Body: e})
		}
		p.close()
		// The last arm is `else`, and only the last, as a loop's is (booleans.md
		// §4, abstract.md W4): D's chain takes the last body as its tail with no
		// test, so a last guard would be dropped, and one after an `else` has
		// nothing to be the tail of.
		if len(arms) == 0 {
			return nil, fmt.Errorf("line %d: the last arm of case must be `else`, and this case has no arm", line)
		}
		for i, arm := range arms {
			if (arm.Guard == nil) != (i == len(arms)-1) {
				return nil, fmt.Errorf("line %d: the last arm of case must be `else`, and only the last, "+
					"so that the choice has a value whatever its guards are (choice.md §2)", line)
			}
		}
		if jumps {
			t := bodies[len(bodies)-1]
			for i := len(bodies) - 2; i >= 0; i-- {
				t = &TIf{C: arms[i].Guard, A: bodies[i], B: t}
			}
			return t, nil
		}
		return &Cond{Arms: arms}, nil
	}
	scrut, err := p.expr()
	if err != nil {
		return nil, err
	}
	if v, ok := scrut.(*Var); ok && p.overSets[v.Name] && p.is("{") {
		return p.setCase(v.Name)
	}
	if len(p.labels) > 0 && p.is("{") {
		if x, ok, err := p.tagCase(scrut); ok || err != nil {
			return x, err
		}
	}
	return p.arms(scrut)
}

// receiving is whether what comes is `receive { … }`, the form, and no name a program gave.
func (p *parser) receiving() bool {
	return p.is("receive") && p.i+1 < len(p.toks) && p.toks[p.i+1].kind == tSym && p.toks[p.i+1].text == "{"
}

// receiveAny reads a `receive`'s arms, its word read: a case on the message, which D gives the arm that leaves one (process.go).
func (p *parser) receiveAny() (Tail, error) {
	line := p.peek().line
	x, err := p.arms(&Apply{Fn: &Var{Name: ReceiveName}})
	if err == nil {
		markLine(x, line)
	}
	return x, err
}

// arms reads a choice's arms on what scrut is, `{ PATTERN -> TAIL … }`.
func (p *parser) arms(scrut Expr) (Tail, error) {
	if err := p.expect("{"); err != nil {
		return nil, err
	}
	p.open(false)
	tc := &TCase{Scrut: scrut}
	for {
		p.endOfStatement()
		if p.accept("}") {
			break
		}
		var pat Expr
		if p.accept("else") {
			pat = &Var{Name: "else"}
		} else {
			x, err := p.casePattern()
			if err != nil {
				return nil, err
			}
			pat = x
		}
		if err := p.expect("->"); err != nil {
			return nil, err
		}
		b, err := p.tail()
		if err != nil {
			return nil, err
		}
		tc.Arms = append(tc.Arms, TCaseArm{Pat: pat, Body: b})
	}
	p.close()
	c := &Case{Scrut: tc.Scrut}
	for _, a := range tc.Arms {
		e, ok := a.Body.(Expr)
		if !ok {
			return tc, nil
		}
		c.Arms = append(c.Arms, CaseArm{Pat: a.Pat, Body: e})
	}
	return c, nil
}

// loop reads `loop x = e, … { guard -> tail … }` (ADR 0055, 0015).
func (p *parser) loopUnlined() (Expr, error) {
	l := &Loop{}
	line := p.peek().line
	for !p.is("{") { // of no variables, a loop's state is ()
		x, err := p.nameBound("a loop's variable")
		if err != nil {
			return nil, err
		}
		l.Vars = append(l.Vars, x)
		if err := p.expect("="); err != nil {
			return nil, err
		}
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		l.Inits = append(l.Inits, e)
		if !p.accept(",") {
			break
		}
	}
	if p.accept("invariant") {
		inv, err := p.expr()
		if err != nil {
			return nil, err
		}
		l.Invariant = inv
	}
	at := *p
	if err := p.expect("{"); err != nil {
		return nil, err
	}
	p.open(false)
	for {
		p.endOfStatement()
		if p.accept("}") {
			break
		}
		arm := LoopArm{}
		if p.accept("else") {
			arm.Else = true
		} else {
			g, err := p.expr()
			if len(l.Arms) == 0 && (err != nil || !p.is("->")) {
				if b, ok := p.unguarded(at); ok {
					l.Arms = []LoopArm{{Else: true, Body: b}}
					return l, tailOK(b, len(l.Vars), line)
				}
			}
			if err != nil {
				return nil, err
			}
			arm.Guard = g
		}
		if err := p.expect("->"); err != nil {
			return nil, err
		}
		b, err := p.tail()
		if err != nil {
			return nil, err
		}
		arm.Body = b
		l.Arms = append(l.Arms, arm)
	}
	p.close()
	if err := distinct(l.Vars, "loop", line); err != nil {
		return nil, err
	}
	// ADR 0015: the last arm is `else`, and only the last, so that every path
	// out of the loop is an arm and the arm list is its whole control flow.
	for i, arm := range l.Arms {
		if arm.Else != (i == len(l.Arms)-1) {
			return nil, fmt.Errorf("line %d: the last arm of loop must be `else`, and only the last, "+
				"so that every path out of the loop is one of its arms (ADR 0015)", line)
		}
	}
	if len(l.Vars) == 0 && !slices.ContainsFunc(l.Arms, func(a LoopArm) bool { _, value := a.Body.(Expr); return !value }) {
		return nil, fmt.Errorf("line %d: a loop of no variable that never says `again` is no loop: write what its arms choose as a `case`", line)
	}
	for _, arm := range l.Arms {
		if arm.Guard != nil && strays(arm.Guard) {
			return nil, strayAgain(line)
		}
		if err := tailOK(arm.Body, len(l.Vars), line); err != nil {
			return nil, err
		}
	}
	return l, nil
}

// distinct is W2 (abstract.md §3): a binder group names distinct things, or
// the second binder would silently shadow the first. `_` binds nothing.
func distinct(names []string, what string, line int) error {
	seen := map[string]bool{}
	for _, n := range names {
		if n == "_" || n == "-" {
			continue
		}
		if seen[n] {
			return fmt.Errorf("line %d: %s binds %s twice; a binder group may not repeat a name, "+
				"because the second would silently shadow the first", line, what, n)
		}
		seen[n] = true
	}
	return nil
}

// tailOK is W3, the tail rule at a loop (ADR 0015, abstract.md §2.5): a clause
// body is a back edge with one argument per loop variable, a binding whose body
// is one — a let, a sequence, a success arm — or an expression with no `again`
// in it. A binding may wrap an `again`; a branch or an expression may not.
func tailOK(t Tail, arity, line int) error {
	switch t := t.(type) {
	case *Again:
		if len(t.Args) != arity {
			return fmt.Errorf("line %d: again takes %d argument(s), one per loop variable, "+
				"given %d", line, arity, len(t.Args))
		}
		for _, a := range t.Args {
			if strays(a) {
				return strayAgain(line)
			}
		}
		return nil
	case *TLet:
		for _, b := range t.Binds {
			if strays(b.Value) {
				return strayAgain(line)
			}
		}
		return tailOK(t.Body, arity, line)
	case *TLocal:
		for _, b := range t.Binds {
			if strays(b.Init) {
				return strayAgain(line)
			}
		}
		return tailOK(t.Body, arity, line)
	case *TSeq:
		for _, x := range t.Xs {
			if strays(x) {
				return strayAgain(line)
			}
		}
		return tailOK(t.Last, arity, line)
	case *TMonad:
		for _, x := range t.Items {
			if strays(x) {
				return strayAgain(line)
			}
		}
		return tailOK(t.Body, arity, line)
	case *TIf:
		// 𝔹's eliminator (ADR 0202), as a sum's
		if strays(t.C) {
			return strayAgain(line)
		}
		if PlantIfArmUnchecked {
			return nil
		}
		if err := tailOK(t.A, arity, line); err != nil {
			return err
		}
		return tailOK(t.B, arity, line)
	case *TRound:
		return tailOK(t.Body, arity, line)
	case *TCase:
		// The tail sort closed under the eliminator (ADR 0076): the scrutinee
		// and the patterns are expressions, each arm a tail.
		if strays(t.Scrut) {
			return strayAgain(line)
		}
		for _, a := range t.Arms {
			if err := tailOK(a.Body, arity, line); err != nil {
				return err
			}
		}
		return nil
	case Expr:
		if strays(t) {
			return strayAgain(line)
		}
	}
	return nil
}

// PlantIfArmUnchecked takes an `if`'s arms for tails of any loop: an `again` of another arity
// compiles to whatever the reducer makes of it (TestAChoiceInATailIsATail).
var PlantIfArmUnchecked bool

// strays reports an `again` inside an expression: in J an `again` that is no
// clause body reads as the name applied, which inside a loop is a jump where
// none may stand.
func strays(e Expr) bool {
	found := false
	visit(e, func(x Expr) {
		if a, ok := x.(*Apply); ok {
			if v, ok := a.Fn.(*Var); ok && v.Name == "again" {
				found = true
			}
		}
	})
	return found
}

func strayAgain(line int) error {
	return fmt.Errorf("line %d: `again` is a jump, and stands only in a tail: a clause's body, a block's end, "+
		"or an arm of a choice in one; not inside an expression", line)
}

// PlantTryCommaReversed nests the binds last-first, so a bind meets a name an
// earlier one binds before it exists: TestTryWithSeveralBindsIsNested must
// catch it.
var PlantTryCommaReversed bool

// try reads `try p = e, … { body }`, the handled bind with no handler: try's
// law, a failure passes through re-built (ADR 0057). Several binds are nested
// binds, try b₁, …, bₙ { e } = try b₁ { try b₂, …, bₙ { e } }: bind is
// associative (the monad law), so the comma is sequence, each bind seeing the
// names bound before it, the first failure the result (j.md §2.8).
func (p *parser) tryUnlined() (Tail, error) {
	p.next()
	var binds [][2]Expr
	for {
		pat, err := p.exprAt(pCmp + 1)
		if err == nil {
			err = p.takesApart("try", pat)
		}
		if err != nil {
			return nil, err
		}
		if err := p.expect("="); err != nil {
			return nil, err
		}
		v, err := p.expr()
		if err != nil {
			return nil, err
		}
		binds = append(binds, [2]Expr{pat, v})
		if !p.accept(",") {
			break
		}
	}
	body, err := p.block()
	if err != nil {
		return nil, err
	}
	if PlantTryCommaReversed {
		for i, j := 0, len(binds)-1; i < j; i, j = i+1, j-1 {
			binds[i], binds[j] = binds[j], binds[i]
		}
	}
	for i := len(binds) - 1; i >= 0; i-- {
		pat, v := binds[i][0], binds[i][1]
		if b, ok := body.(Expr); ok {
			body = &Monad{Form: "try", Items: []Expr{pat, v}, Body: b}
		} else {
			body = &TMonad{Form: "try", Items: []Expr{pat, v}, Body: body}
		}
	}
	return body, nil
}

// takesApart refuses a name alone where a `try` or an `expect` wants the constructor of its success: read as a constructor of no quote, it was said to be one of no variant (the book's finding 375). PlantBareNameAConstructor.
func (p *parser) takesApart(form string, pat Expr) error {
	v, ok := pat.(*Var)
	if !ok || v.Tag || PlantBareNameAConstructor {
		return nil
	}
	return p.errorf("`%s` takes a success apart, and `%s` is a name alone: write its constructor, `%s result.'ok(%s) = …`, or `%s 'some(%s) = …` of an Option", form, v.Name, form, v.Name, form, v.Name)
}

// PlantBareNameAConstructor reads a name alone there as a constructor, as before (TestATryOfANameAloneIsSaid).
var PlantBareNameAConstructor bool

// isVariantAt reports whether a set declaration's right side, after its
// optional parameters and `=`, begins with a tag: a variant, not a host's
// carrier or a set expression.
func isVariantAt(toks []token, k int) bool {
	if k < len(toks) && toks[k].text == "(" {
		for k < len(toks) && toks[k].text != ")" {
			k++
		}
		k++
	}
	return k+1 < len(toks) && toks[k].text == "=" && toks[k+1].kind == tTag
}

// Precedence, highest first (spec/j.md §3), as numbers: higher binds tighter.
const (
	pLowest = iota
	pIff
	pImp
	pOr
	pAnd
	pCmp
	pSet
	pProd
	pRange
	pAdd
	pMul
	pPrefix
	pPow
	pPost
)

// mapGraph reads `map { k : v, … }`, a map given by its graph (spec/j.md §2,
// ADR 0061): Σ₀'s `map` applied to the pairs, each the key applied to its
// value, today's `(map (k v) …)`.
func (p *parser) mapGraphUnlined() (Expr, error) {
	p.next() // {
	p.open(true)
	defer p.close()
	var pairs []Expr
	for !p.is("}") {
		k, err := p.exprAt(pCmp + 1)
		if err != nil {
			return nil, err
		}
		if err := p.expect(":"); err != nil {
			return nil, err
		}
		v, err := p.expr()
		if err != nil {
			return nil, err
		}
		pairs = append(pairs, &Apply{Fn: k, Args: []Expr{v}})
		if !p.accept(",") {
			break
		}
	}
	return &Apply{Fn: &Var{Name: "map", Made: true}, Args: pairs}, p.expect("}")
}

// SepName is separation's former in the abstract syntax, `(#sep x S φ)`, the
// set { x ∈ S : φ } (ADR 0061 item 1; Zermelo 1908): a name a program cannot
// write, so the former is only J's.
const SepName = "#sep"

// separation reads `set { x ∈ S : φ }`, the elements of S for which φ holds.
// Its characteristic function is χ_S ∧ φ, so membership in it is membership in
// S and the formula φ, which is what a header states as its `where` and its
// `ensure` (decl.go, sig). The binder-last form `set { e : x ∈ S }` is
// replacement (Fraenkel 1922), decided by ADR 0061 and not built.
func (p *parser) separationUnlined() (Expr, error) {
	p.next() // {
	p.open(true)
	defer p.close()
	if p.peek().kind != tIdent || p.peekN(1).text != "∈" {
		return p.replacement()
	}
	x := Unspell(p.next().text)
	p.next() // ∈
	// A SET OF FUNCTIONS SEPARATED (ADR 0178, preorder-research §3.1): the arrow
	// is a set expression, read here as at a binder, so `set { c ∈ fn(u ∈ S,
	// v ∈ S) (Int) pure : φ }` is the comparators that obey φ
	var s Expr
	var err error
	if p.is("fn") && p.peekN(1).text == "(" {
		s, err = p.arrowSet()
	} else {
		s, err = p.expr()
	}
	if err != nil {
		return nil, err
	}
	if err := p.expect(":"); err != nil {
		return nil, err
	}
	phi, err := p.expr()
	if err != nil {
		return nil, err
	}
	if err := p.expect("}"); err != nil {
		return nil, err
	}
	sep := &Apply{Fn: &Var{Name: SepName}, Args: []Expr{&Var{Name: x}, s, phi}}
	// A GRID SEPARATED BY CONSTANT BOUNDS IS THE GRID RESTRICTED TO AN INTERVAL
	// (numbers.md §2, SeparatedGrid): the same set, in the one normal form a
	// rounding targets and a table's element may be, with no formula left.
	if g, ok := SeparatedGrid(sep); ok {
		return g, nil
	}
	// and so of a grid by the program's name for it, `set F32 = float(2, 24, -126, 127)`, unfolded as in any set's position
	if _, named := s.(*Var); named && !PlantRoundedSetUnread {
		if g, ok := SeparatedGrid(&Apply{Fn: &Var{Name: SepName}, Args: []Expr{&Var{Name: x}, p.set(s), phi}}); ok {
			return g, nil
		}
	}
	return sep, nil
}

// replacement reads `set { e : x ∈ S, … }` from its formula on, the binders after the colon (ADR 0061 item 2).
func (p *parser) replacement() (Expr, error) {
	e, err := p.expr()
	if err != nil {
		return nil, err
	}
	if err := p.expect(":"); err != nil {
		return nil, p.errorf("a set is written by its condition, `set { x ∈ S : φ }`, by its values, `set { e : x ∈ S }`, or between its ends, lo..hi")
	}
	args := []Expr{e}
	for {
		x, err := p.nameBound("a replacement's variable")
		if err != nil {
			return nil, err
		}
		if x == "" || !p.accept("∈") {
			return nil, p.errorf("a replacement's binders follow its colon, `set { 3 * k : k ∈ 0..9 }` (ADR 0229)")
		}
		s, err := p.expr()
		if err != nil {
			return nil, err
		}
		args = append(args, &Var{Name: x}, s)
		if !p.accept(",") {
			break
		}
	}
	if err := p.expect("}"); err != nil {
		return nil, err
	}
	return &Apply{Fn: &Var{Name: ImageName}, Args: args}, nil
}

// nestedSep refuses a separation where its claim would be read by nobody: among a map's values, of which the logic has no formula, and in a
// variant's own constructors, whose payloads are sets every program of the variant shares. Anywhere else inside a former it is the predicate
// lifted (lift.go, ADR 0228).
func (p *parser) nestedSep(e Expr, top bool) error {
	a, ok := e.(*Apply)
	if !ok {
		return nil
	}
	if args, ok := isImage(a); ok { // no normal form: say why
		if _, err := p.imageSet(args); err != nil {
			return p.errorf("%s", err)
		}
	}
	if v, ok := a.Fn.(*Var); ok && v.Name == "map" && holdsSep(a) {
		return p.errorf("a separation, set { x ∈ S : φ }, among a map's keys or values: what a map holds is claimed of each value put in it, " +
			"and a formula of them is not built (ADR 0228)")
	}
	for _, x := range a.Args {
		if err := p.nestedSep(x, false); err != nil {
			return err
		}
	}
	return nil
}

// writesElement reports a write `x[i] := v` in t: x is then a buffer, since a
// cell is written whole.
func writesElement(t any, x string) bool {
	found := false
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		if found || !v.IsValid() {
			return
		}
		switch v.Kind() {
		case reflect.Interface, reflect.Pointer:
			if v.IsNil() {
				return
			}
			if w, ok := v.Interface().(*Write); ok {
				for _, p := range w.Places {
					if p.Name == x && len(p.At) > 0 && len(p.In) == 0 {
						found = true
						return
					}
				}
			}
			walk(v.Elem())
		case reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				if v.Type().Field(i).IsExported() {
					walk(v.Field(i))
				}
			}
		case reflect.Slice:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i))
			}
		}
	}
	walk(reflect.ValueOf(t))
	return found
}

// outTables is `out S` at an argument whose set is a set of tables, `out
// set { t ∈ Array(V) : len(t) <= n }` (ADR 0084 item 8, U3): a fresh region of
// S's greatest length, lent to the call, whose value is then the region's
// contents and the call's own, as ADR 0048's out cell is:
//
//	f(…, out S, …)   ⇝   { var #o := array { 0 : _ ∈ 0..sup-1 }; r = f(…, #o, …); (#o, r) }
//
// The supremum is read off S's formula, a conjunct len(t) <= e, len(t) < e or
// len(t) == e with e free of t; a set with none has no greatest element, and
// nothing to allocate. A cell's `out S` (a set that is no set of tables) is
// left to the cell translation (outcell.go).
func (p *parser) outTables(f Expr, args []Expr) (Expr, bool, error) {
	at := -1
	var sup, holds Expr
	for i, a := range args {
		ap, ok := a.(*Apply)
		if !ok || len(ap.Args) != 1 {
			continue
		}
		if v, ok := ap.Fn.(*Var); !ok || !IsOut(v.Name) {
			continue
		}
		sep, ok := ap.Args[0].(*Apply)
		if !ok || len(sep.Args) != 3 {
			continue
		}
		if v, ok := sep.Fn.(*Var); !ok || v.Name != SepName {
			continue
		}
		base, ok := sep.Args[1].(*Apply)
		if !ok {
			continue // a refined set of no table, `out set { x ∈ Int : … }`: eval's to refuse (whole)
		}
		if v, isVar := base.Fn.(*Var); !isVar || v.Name != "array" {
			continue
		}
		x := sep.Args[0].(*Var).Name
		s, ok := supLen(sep.Args[2], x)
		if !ok {
			return nil, false, p.errorf("`out S` allocates S's longest element, and S's formula bounds no " +
				"length: write len(t) <= n, len(t) < n or len(t) == n among its conjuncts")
		}
		if _, more := sep.Args[2].(*And); more && !PlantOutTableUnclaimed { // nothing the host wrote is known of it, but what it is declared to write
			return nil, false, p.errorf("`out S` is given a region of S's length, and what the host writes there is not known to be in a set that says more: say the length alone, " +
				"and ask the rest with an `if`")
		}
		if at >= 0 {
			return nil, false, p.errorf("one `out` table to a call; bind the others first")
		}
		at, sup, holds = i, s, base
	}
	if at < 0 {
		return nil, false, nil
	}
	o := fmt.Sprintf("#out%d", p.nextAt())
	r := fmt.Sprintf("#res%d", p.nextAt())
	call := append([]Expr(nil), args...)
	call[at] = &Var{Name: o}
	zero := &Apply{Fn: &Var{Name: TableName}, Args: []Expr{sup, &Lit{T: Int(0)}}}
	app := &Apply{Fn: f, Args: call}
	body := &Let{Binds: []LetBind{{Pat: &PVar{Name: r}, Value: app}},
		Body: &Apply{Fn: &Var{Name: "tuple", Made: true}, Args: []Expr{&Var{Name: o}, &Var{Name: r}}}}
	if PlantOutTableUnclaimed {
		holds = nil
	} else { // S's elements, claimed of what the host wrote
		body.Body.(*Apply).Args[0] = &The{Name: outName(), Set: holds, E: &Var{Name: o}}
	}
	loc := &Local{Binds: []LocalBind{{Name: o, Init: zero, Place: true}}, Body: body}
	if p.outScopes == nil {
		p.outScopes = map[*Local]outScope{}
	}
	p.outScopes[loc] = outScope{region: o, call: app, holds: holds}
	return loc, true, nil
}

// PlantOutTableUnclaimed reads of `out set { t ∈ Array(V) : φ }` its length and nothing else, as before: V, and what more φ says, were claims asked of nobody (TestAnOutTableIsInItsSet).
var PlantOutTableUnclaimed bool

// supLen is the greatest length φ allows t: a conjunct len(t) <= e, len(t) < e
// (e − 1) or len(t) == e, e free of t.
func supLen(phi Expr, x string) (Expr, bool) {
	var cs []Expr
	if a, ok := phi.(*And); ok {
		cs = a.Xs
	} else {
		cs = []Expr{phi}
	}
	for _, c := range cs {
		ap, ok := c.(*Apply)
		if !ok || len(ap.Args) != 2 {
			continue
		}
		op, ok := ap.Fn.(*Var)
		if !ok {
			continue
		}
		l, ok := ap.Args[0].(*Apply)
		if !ok || len(l.Args) != 1 {
			continue
		}
		if v, ok := l.Fn.(*Var); !ok || v.Name != "len" {
			continue
		}
		if v, ok := l.Args[0].(*Var); !ok || v.Name != x || mentions(ap.Args[1], x) {
			continue
		}
		switch op.Name {
		case "<=", "=":
			return ap.Args[1], true
		case "<":
			return &Apply{Fn: &Var{Name: "-"}, Args: []Expr{ap.Args[1], &Lit{T: Int(1)}}}, true
		}
	}
	return nil, false
}

// given is what a call is given, a set with a condition as itself where a name or an operator says it, `commuting(Even, op)`: a law ranges over it, and no name of a set is
// known where a formula is staged but a range's. Any other argument is what it is.
func (p *parser) given(x Expr) Expr {
	switch s := x.(type) {
	case *Var:
		if _, ok := p.setDefs[s.Name]; !ok {
			return x
		}
	case *Apply:
		v, ok := s.Fn.(*Var)
		if !ok || v.Name != SepName && v.Name != ImageName && v.Name != "∪" && v.Name != "∩" && v.Name != "∖" {
			return x
		}
	default:
		return x
	}
	s := p.set(x)
	if args, ok := isImage(s); ok {
		if n, err := p.imageSet(args); err == nil {
			s = n
		}
	}
	if n, ok := algebraic(s); ok {
		s = n
	}
	if _, _, _, ok := separation(s); ok {
		return s
	}
	return x
}

// PlantOpenSetNoValue has a set with no end, `Nat`, no value under a name of the program's, as before (TestASetWithAConditionIsGivenToACall).
var PlantOpenSetNoValue bool

// PlantLawLostWithItsSet leaves the name of a law in an imported set as its module writes it, which nothing binds here (TestALawIsSaidOnce).
var PlantLawLostWithItsSet bool

// PlantOneSetNamesItsNames lets the one set of `∀ i, j ∈ 0..i` name its own binders: j's would be up to the new i, and i's up to an i outside (TestAQuantifierBindsSeveralNames).
var PlantOneSetNamesItsNames bool

// mentions reports a variable x in e.
func mentions(e Expr, x string) bool {
	found := false
	namesOf(e, func(n string) { found = found || n == x })
	return found
}

// namesOf gives each variable's name in e.
func namesOf(e Expr, each func(string)) { namesOutside(e, "", each) }

// namesOutside gives each variable's name in e but in the λs whose first parameter is l.
func namesOutside(e Expr, l string, each func(string)) {
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		if !v.IsValid() {
			return
		}
		switch v.Kind() {
		case reflect.Interface, reflect.Pointer:
			if v.IsNil() {
				return
			}
			if w, ok := v.Interface().(*Var); ok {
				each(w.Name)
				return
			}
			if w, ok := v.Interface().(*Lam); ok && l != "" && len(w.Params) > 0 && w.Params[0] == l {
				return
			}
			walk(v.Elem())
		case reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				if v.Type().Field(i).IsExported() {
					walk(v.Field(i))
				}
			}
		case reflect.Slice:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i))
			}
		}
	}
	walk(reflect.ValueOf(e))
}

// PlantModuleNoClose leaves a block's close unmarked, as before: a declaration
// after `module inner { … }` is then read into inner (TestAModuleBlockEndsAtItsBrace).
var PlantModuleNoClose bool

// PlantAliasRaw leaves a `use`'s alias as its path's last segment, as before:
// `use zz_b7` is then unreachable from `zz_b7.k` (TestAModuleFileMayHoldAnUnderscore).
var PlantAliasRaw bool

// PlantPrefixMinusUnary reads -x as `-` applied to x alone, as before: it is
// then refused for its arity (TestPrefixMinusIsTheAdditiveInverse).
var PlantPrefixMinusUnary bool

// constant records a top-level value whose expression folds to an integer, by
// its name as a variable of it is read: an end of a range may name it (set's `..`). By the name as it is
// typed, `cap_bytes = 9; 0..cap_bytes` was no type, σ_J's `_` being the core's `-` (jget-2026-12-20).
// PlantConstByItsSpelling.
func (p *parser) constant(jn string, e Expr) {
	if PlantConstByItsSpelling {
		jn = strings.ReplaceAll(jn, "-", "_")
	}
	v, ok := p.closed(e)
	if !ok {
		return
	}
	if p.consts == nil {
		p.consts = map[string]*big.Int{}
	}
	p.consts[jn] = v
}

// closed is the integer e is by the arithmetic a range's end is read with (endpoint): a numeral, a constant before it, and their sums, differences, products and powers, so that a name for `3 * 1000` is an end
// where `3 * 1000` is (finding 334). PlantConstOfANumeralOnly.
func (p *parser) closed(e Expr) (*big.Int, bool) {
	if v, ok := p.literal(e); ok {
		return v, true
	}
	if PlantConstOfANumeralOnly {
		return nil, false
	}
	switch x := e.(type) {
	case *Var:
		v, ok := p.consts[x.Name]
		return v, ok
	case *Apply:
		f, ok := x.Fn.(*Var)
		if !ok || len(x.Args) != 2 {
			return nil, false
		}
		a, ok1 := p.closed(x.Args[0])
		b, ok2 := p.closed(x.Args[1])
		if !ok1 || !ok2 {
			return nil, false
		}
		return endpoint2(f.Name, a, b)
	}
	return nil, false
}

// PlantConstOfANumeralOnly knows a constant at a range's end only where it is one numeral (TestAConstantInARangeIsItsValue).
var PlantConstOfANumeralOnly bool

// PlantTopClaimRefused refuses a top-level `NAME ∈ S = e`, as before
// (TestATopLevelValueMayClaimItsSet).
var PlantTopClaimRefused bool

// PlantConstByItsSpelling records a constant by its name as it is typed, as before (TestAConstantInARangeIsItsValue).
var PlantConstByItsSpelling bool

// PlantConstEndOpaque leaves a constant at a range's end unfolded, as before:
// `0..cap` is then no type (TestAConstantInARangeIsItsValue).
var PlantConstEndOpaque bool

// containsString says whether xs holds x.
func containsString(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

// PlantSelfSetAccepted reads a set that mentions itself, as before: chapter
// 11's no-self.oro compiles again (TestASetMayNotMentionItself).
var PlantSelfSetAccepted bool

// PlantComponentIsTheResult reads a name of one of several results as the whole
// result, as before: a claim `a <= b` over two is of the tuple
// (TestAnEnsureNamesAComponent).
var PlantComponentIsTheResult bool

// exprAt is exprAtUnlined with the line of its first token on what it reads (frontend-research step 1).
func (p *parser) exprAt(min int) (Expr, error) {
	line := p.peek().line
	x, err := p.exprAtUnlined(min)
	if err == nil {
		markLine(x, line)
	}
	return x, err
}

// primary is primaryUnlined with the line of its first token on what it reads (frontend-research step 1).
func (p *parser) primary() (Expr, error) {
	line := p.peek().line
	x, err := p.primaryUnlined()
	if err == nil {
		markLine(x, line)
	}
	return x, err
}

// unary is unaryUnlined with the line of its first token on what it reads (frontend-research step 1).
func (p *parser) unary() (Expr, error) {
	line := p.peek().line
	x, err := p.unaryUnlined()
	if err == nil {
		markLine(x, line)
	}
	return x, err
}

// tail is tailUnlined with the line of its first token on what it reads (frontend-research step 1).
func (p *parser) tail() (Tail, error) {
	line := p.peek().line
	x, err := p.tailUnlined()
	if err == nil {
		markLine(x, line)
	}
	return x, err
}

// block is blockUnlined with the line of its first token on what it reads (frontend-research step 1).
func (p *parser) block() (Tail, error) {
	line := p.peek().line
	x, err := p.blockUnlined()
	if err == nil {
		markLine(x, line)
	}
	return x, err
}

// caseAny is caseAnyUnlined with the line of its first token on what it reads (frontend-research step 1).
func (p *parser) caseAny() (Tail, error) {
	line := p.peek().line
	x, err := p.caseAnyUnlined()
	if err == nil {
		markLine(x, line)
	}
	return x, err
}

// ifAny is ifAnyUnlined with the line of its first token on what it reads (frontend-research step 1).
func (p *parser) ifAny() (Tail, error) {
	line := p.peek().line
	x, err := p.ifAnyUnlined()
	if err == nil {
		markLine(x, line)
	}
	return x, err
}

// loop is loopUnlined with the line of its first token on what it reads (frontend-research step 1).
func (p *parser) loop() (Expr, error) {
	line := p.peek().line
	x, err := p.loopUnlined()
	if err == nil {
		markLine(x, line)
	}
	return x, err
}

// try is tryUnlined with the line of its first token on what it reads (frontend-research step 1).
func (p *parser) try() (Tail, error) {
	line := p.peek().line
	x, err := p.tryUnlined()
	if err == nil {
		markLine(x, line)
	}
	return x, err
}

// lambda is lambdaUnlined with the line of its first token on what it reads (frontend-research step 1).
func (p *parser) lambda() (Expr, error) {
	line := p.peek().line
	x, err := p.lambdaUnlined()
	if err == nil {
		markLine(x, line)
	}
	return x, err
}

// array is arrayUnlined with the line of its first token on what it reads (frontend-research step 1).
func (p *parser) array() (Expr, error) {
	line := p.peek().line
	x, err := p.arrayUnlined()
	if err == nil {
		markLine(x, line)
	}
	return x, err
}

// mapGraph is mapGraphUnlined with the line of its first token on what it reads (frontend-research step 1).
func (p *parser) mapGraph() (Expr, error) {
	line := p.peek().line
	x, err := p.mapGraphUnlined()
	if err == nil {
		markLine(x, line)
	}
	return x, err
}

// separation is separationUnlined with the line of its first token on what it reads (frontend-research step 1).
func (p *parser) separation() (Expr, error) {
	line := p.peek().line
	x, err := p.separationUnlined()
	if err == nil {
		markLine(x, line)
	}
	return x, err
}

// statement is statementUnlined with its line.
func (p *parser) statement() (stmt, error) {
	line := p.peek().line
	s, err := p.statementUnlined()
	s.line = line
	return s, err
}

// item is itemUnlined with its line on each declaration it reads.
func (p *parser) item() ([]Decl, map[string][]string, error) {
	line := p.peek().line
	ds, marked, err := p.itemUnlined()
	for _, d := range ds {
		markLine(d, line)
		fillLines(d, LineOf(d))
	}
	return ds, marked, err
}

// NotationName marks a notation's application in the trees and the core (ADR 0251): (#notation first indent call), the block's
// first line, the columns removed from each of its lines, and the definition applied to its arguments and its text.
const NotationName = "#notation"

var declaredNotation = regexp.MustCompile(`(?m)^pub notation ([\p{L}_][\p{L}\p{N}_]*)(\([^\n]*\bString, *[\p{L}_][\p{L}\p{N}_]*\))?`)

// declaredNotations are the notations a module's text declares, each by a line `pub notation NAME`, read without its tokens; AsksMark is after the name of one that takes the program's expressions (ADR 0304).
func declaredNotations(src string) []string {
	var out []string
	for _, m := range declaredNotation.FindAllStringSubmatch(src, -1) {
		if m[2] != "" {
			m[1] += AsksMark
		}
		out = append(out, m[1])
	}
	return out
}

// asked is how a notation is written and asked for: its module's name in the file, and the `use` line that would name it.
type asked struct{ alias, use string }

// useLine is a `use` line as the reader of notations reads it: its path, its `as`, and the notations it asks to write bare (ADR 0258).
var useLine = regexp.MustCompile(`^use\s+([^\s(]+)(?:\s+as\s+([^\s(]+))?\s*(?:\(([^()]*)\))?\s*(?://.*)?$`)

// ownNotation is a line declaring a notation, the file's own, which it writes bare.
var ownNotation = regexp.MustCompile(`(?m)^(?:pub )?notation ([\p{L}_][\p{L}\p{N}_]*)(\([^\n]*\bString, *[\p{L}_][\p{L}\p{N}_]*\))?`)

// notationsOf is a file's notations as it writes them, each with the definition it applies (ADR 0251 item 2, ADR 0258): of each module its `use` lines name, before any other line, `m.k` for each k it declares, m its
// name or its `as`; and bare, k where the line asks for it, `use m (k)`, and where the file declares it. unasked are those it may write only with their module, a bare one's the word to the reader. A module is
// found on the load's path, or with none exactly, `lib/PATH.oro` under the root or `PATH.oro` beside the file, and read for its `pub notation` lines alone (declaredIn), never lexed: a child module
// (`use int/text`) is no file, and the reader's other lookups take a file by its base.
func notationsOf(im *Imports, src, dir, root string) (nots map[string]string, unasked map[string][]asked, err error) {
	nots, unasked = map[string]string{}, map[string][]asked{}
	if strings.Contains(src, "notation ") {
		for _, m := range ownNotation.FindAllStringSubmatch(src, -1) {
			nots[m[1]] = Unspell(m[1])
			if m[2] != "" {
				nots[m[1]] += AsksMark
			}
		}
	}
	for i, l := range strings.Split(src, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "//") {
			continue
		}
		f := strings.Fields(l)
		if f[0] != "use" || len(f) < 2 {
			break
		}
		u := useLine.FindStringSubmatch(l)
		if u == nil {
			if strings.Contains(l, "(") {
				return nil, nil, fmt.Errorf("line %d: the notations a file writes bare are named on its `use` line, `use grammar (peg)`", i+1)
			}
			continue // the parser's to refuse
		}
		path, alias := u[1], u[2]
		if alias == "" {
			alias = path[strings.LastIndex(path, "/")+1:]
		}
		files := []string{filepath.Join(root, "lib", path+".oro"), filepath.Join(dir, filepath.FromSlash(path)+".oro")}
		if im != nil && im.path != nil {
			files = im.importFiles(path, dir, root)
		}
		names, found := []string(nil), false
		for _, file := range files {
			if names, found = im.declaredIn(file); found {
				break
			}
		}
		names = slices.Clone(names)
		for i, n := range names {
			n, asks := strings.CutSuffix(n, AsksMark)
			names[i] = n
			nots[alias+"."+n] = Unspell(alias) + "." + Unspell(n)
			if asks {
				nots[alias+"."+n] += AsksMark
			}
			unasked[n] = append(unasked[n], asked{alias, strings.TrimSpace(strings.SplitN(strings.SplitN(l, "//", 2)[0], "(", 2)[0])})
		}
		if u[3] == "" {
			continue
		}
		for _, n := range strings.Split(u[3], ",") {
			n = strings.TrimSpace(n)
			if found && !slices.Contains(names, n) { // of a module that is not there the load says so
				has := "it gives none"
				if len(names) > 0 {
					has = "it gives " + strings.Join(names, ", ")
				}
				return nil, nil, fmt.Errorf("line %d: %q is no notation of %s, %s; only a notation is asked for by name, any other is written with its module, `%s.name`", i+1, n, path, has, alias)
			}
			if was, two := nots[n]; two {
				was = strings.TrimSuffix(was, AsksMark)
				return nil, nil, fmt.Errorf("line %d: %s is written bare already, %s: write this one with its module, `%s.%s { … }`", i+1, n, was, alias, n)
			}
			nots[n] = nots[alias+"."+n]
			if nots[n] == "" { // of a module that is not there
				nots[n] = Unspell(alias) + "." + Unspell(n)
			}
			delete(unasked, n)
		}
	}
	for n := range unasked {
		if nots[n] != "" {
			delete(unasked, n)
		}
	}
	return nots, unasked, nil
}

// writtenBare is err with what is to be written said beside it, where src holds, no later than the line err names, a block after the bare name of a notation that the file did not ask for: without its module
// `peg { … }` is a name and J's own block, whose text is then no program.
func writtenBare(err error, src string, unasked map[string][]asked) error {
	if err == nil || len(unasked) == 0 {
		return err
	}
	at := len(src)
	var line int
	if n, _ := fmt.Sscanf(err.Error(), "line %d:", &line); n == 1 {
		for i, c := range src {
			if c == '\n' {
				if line--; line == 0 {
					at = i
					break
				}
			}
		}
	}
	for _, m := range bareBlock.FindAllStringSubmatchIndex(src[:at], -1) {
		n := src[m[2]:m[3]]
		if of := unasked[n]; len(of) > 0 && (m[2] == 0 || !strings.ContainsRune("./`", rune(src[m[2]-1]))) {
			var forms []string
			for _, a := range of {
				forms = append(forms, fmt.Sprintf("`%s.%s { … }`", a.alias, n))
			}
			return fmt.Errorf("%w\n  %s is a notation, written with its module, %s, or bare where the file asks for it, `%s (%s)`", err, n, strings.Join(forms, " or "), of[0].use, n)
		}
	}
	return err
}

var bareBlock = regexp.MustCompile(`([\p{L}_][\p{L}\p{N}_]*)[ \t]*(?:\([^()\n]*\))?[ \t]*#*\{`)

// declaredIn is the notations the file at path declares, and whether it is a file; memoized by its path, size and time of writing.
func (im *Imports) declaredIn(path string) ([]string, bool) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() || !im.holds(filepath.Dir(path), filepath.Base(path)) {
		return nil, false
	}
	key := fmt.Sprintf("%s\x00%d\x00%d", path, info.Size(), info.ModTime().UnixNano())
	if v, ok := declaredMemo.Load(key); ok {
		return v.([]string), true
	}
	b, err := ReadSource(path)
	if err != nil {
		return nil, false
	}
	names := declaredNotations(string(b))
	declaredMemo.Store(key, names)
	return names, true
}

var declaredMemo sync.Map

// keywords are the notations' names.
func keywords(nots map[string]string) map[string]bool {
	if len(nots) == 0 {
		return nil
	}
	out := map[string]bool{}
	for n := range nots {
		out[n] = true
	}
	return out
}

// notation reads a notation's application (ADR 0251), its module read: its name, its arguments if any, and its block, as (#notation first
// indent (callee args… text)).
func (p *parser) notation(callee string) (Expr, error) {
	kw := p.next()
	var args []Expr
	if p.is("(") {
		as, err := p.args()
		if err != nil {
			return nil, err
		}
		args = as
	}
	b := p.next()
	if b.kind != tBlock {
		return nil, p.errorf("%s is a notation, followed by its block, `%s { … }`", kw.text, kw.text)
	}
	callee, asks := strings.CutSuffix(callee, AsksMark)
	args = append(args, &Lit{T: Str(b.text)})
	if asks {
		args = append(args, writtenOf(b.text, b.first, b.indent))
	}
	return &Apply{Fn: &Var{Name: NotationName}, Args: []Expr{&Lit{T: Int(int64(b.first))}, &Lit{T: Int(int64(b.indent))}, &Apply{Fn: &Var{Name: callee}, Args: args}}}, nil
}

// formWords are the words that begin a form wherever they stand, so that a definition so named is called by nothing: `case(3)` reads as a `case`. The words that are Σ_L's own names, `if` and `loop` among them, are refused as such where a module is resolved.
var formWords = map[string]bool{"fn": true, "var": true, "case": true, "try": true, "expect": true, "again": true}

// PlantFormWordDefined lets a definition be named by a word that begins a form, as before: `fn case(n) …` was accepted and called by nothing (TestADefinitionIsNoFormsWord).
var PlantFormWordDefined bool
