package emit

import (
	"go/scanner"
	"go/token"
	"strconv"
	"strings"
)

// WHAT A GO FILE CALLS A PACKAGE (goimports-2026-12-22). A declaration names its package as Go's own text does, by the package's name, and a path has one: `rand` is math/rand/v2's and crypto/rand's both. The name is no
// injective function of the path, so a program using two such packages was written with one name declared twice, and Go refused it.
//
// So a reference is the PATH until the file is written: where a target has two packages of one name, the printer writes `name` marked by its path (GoMark), and File, which alone sees every import of the file, names the paths
// injectively: the package's own name where one path of the file has it, and the path's words joined where two do, `mathrand`, as a Go programmer renames an import. A file without two is written as it always was.

// GoPackageName is the name a path of the standard library's declares: its last element, and the one before for a major version, `math/rand/v2`.
func GoPackageName(path string) string {
	parts := strings.Split(path, "/")
	n := len(parts) - 1
	if n > 0 && len(parts[n]) > 1 && parts[n][0] == 'v' && strings.Trim(parts[n][1:], "0123456789") == "" {
		n--
	}
	return parts[n]
}

// goMark separates a package's name from its path in a reference File has yet to name. It and the slash's stand-in are letters to Go, so a reference is one identifier until then.
const goMark, goSlash = "ǃ", "ǀ"

// GoMark is the reference to path in a target where another package has its name, and the plain name elsewhere.
func (tg *Target) GoMark(path string) string {
	name := GoPackageName(path)
	if PlantOneNameTwoPackages || !tg.sharedNames()[name] {
		return name
	}
	return goMarked(path)
}

// goMarked is the marked reference to path.
func goMarked(path string) string {
	return GoPackageName(path) + goMark + strings.NewReplacer("/", goSlash, ".", "ǂ", "-", "ǁ").Replace(path)
}

type sharedNamesKey struct{}

// sharedNames are the package names two paths of the target's declarations have.
func (tg *Target) sharedNames() map[string]bool {
	if v, ok := tg.Cache().Load(sharedNamesKey{}); ok {
		return v.(map[string]bool)
	}
	path, out := map[string]string{}, map[string]bool{}
	see := func(p string) {
		if p == "" {
			return
		}
		n := GoPackageName(p)
		if q, ok := path[n]; ok && q != p {
			out[n] = true
		}
		path[n] = p
	}
	for _, p := range tg.Prims.All() {
		see(p.Import)
		for _, i := range p.Externs {
			if GoHelper(i) == "" {
				see(i)
			}
		}
	}
	for n, h := range tg.Types {
		if strings.Contains(h, ".") {
			see(hostPackage(n))
		}
	}
	tg.Cache().Store(sharedNamesKey{}, out)
	return out
}

// GoReferences writes text's references to the packages at paths as GoMark does: each identifier that is such a package's name, before a dot and after none. Two of the paths with one name say nothing of which is meant: ok is false.
func (tg *Target) GoReferences(text string, paths []string) (out string, ok bool) {
	to := map[string]string{}
	for _, p := range paths {
		if n, m := GoPackageName(p), tg.GoMark(p); m != n {
			if old, seen := to[n]; seen && old != m {
				return text, false
			}
			to[n] = m
		}
	}
	if len(to) == 0 {
		return text, true
	}
	return renamed(text, func(id string, before, after token.Token) string {
		if before != token.PERIOD && after == token.PERIOD {
			return to[id]
		}
		return ""
	}), true
}

// renamed is text with each identifier f names another for, "" to leave it; f sees the tokens beside it. A string's text is one token, so nothing in one is renamed.
func renamed(text string, f func(id string, before, after token.Token) string) string {
	type tok struct {
		at  int
		t   token.Token
		lit string
	}
	var toks []tok
	var s scanner.Scanner
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(text))
	s.Init(file, []byte(text), func(token.Position, string) {}, 0)
	for {
		pos, t, lit := s.Scan()
		if t == token.EOF {
			break
		}
		if t == token.SEMICOLON && lit != ";" {
			continue // the one Go puts at a line's end
		}
		toks = append(toks, tok{file.Offset(pos), t, lit})
	}
	var b strings.Builder
	done := 0
	for i, t := range toks {
		if t.t != token.IDENT {
			continue
		}
		before, after := token.ILLEGAL, token.ILLEGAL
		if i > 0 {
			before = toks[i-1].t
		}
		if i+1 < len(toks) {
			after = toks[i+1].t
		}
		if to := f(t.lit, before, after); to != "" {
			b.WriteString(text[done:t.at])
			b.WriteString(to)
			done = t.at + len(t.lit)
		}
	}
	b.WriteString(text[done:])
	return b.String()
}

// goFile is a Go file's names for the packages it imports, by path, and the path each marked reference is to.
type goFile struct{ local, marked map[string]string }

// goFileNames names each import of a file of these functions: its package's name where no other import has it, else its path's words joined, made fresh of the identifiers the file has.
func goFileNames(imports map[string]bool, funcs map[string]string) goFile {
	count := map[string]int{}
	for p := range imports {
		count[GoPackageName(p)]++
	}
	out := goFile{map[string]string{}, map[string]string{}}
	var used map[string]bool
	for _, p := range sortedSet(imports) {
		n := GoPackageName(p)
		out.marked[goMarked(p)] = p
		if count[n] == 1 || PlantOneNameTwoPackages {
			out.local[p] = n
			continue
		}
		if used == nil {
			used = map[string]bool{}
			for q := range imports {
				used[GoPackageName(q)] = true
			}
			for _, text := range funcs {
				renamed(text, func(id string, _, _ token.Token) string { used[id] = true; return "" })
			}
		}
		n = strings.NewReplacer("/", "", ".", "", "-", "").Replace(p)
		for used[n] || goKeywords[n] {
			n += "_"
		}
		used[n], out.local[p] = true, n
	}
	return out
}

// spec is the import's line: its path, after its name where that is not the package's own.
func (g goFile) spec(path string) string {
	if n := g.local[path]; n != GoPackageName(path) {
		return n + " " + strconv.Quote(path)
	}
	return strconv.Quote(path)
}

// write is a function's text with each marked reference the name the file gives its path.
func (g goFile) write(text string) string {
	if !strings.Contains(text, goMark) {
		return text
	}
	return renamed(text, func(id string, _, _ token.Token) string { return g.local[g.marked[id]] })
}

// PlantOneNameTwoPackages names every package by its own name, as before: two of one name in a file, and Go refuses it (TestTwoPackagesOfOneName).
var PlantOneNameTwoPackages bool

// GoHelper is the name of the function a Go template's import clause writes, `import "unicode/utf8" "func text(s string) string { … }"`, or "" of a package's path: the text is the program's own function,
// written once, and the template calls it by that name.
func GoHelper(clause string) string {
	if rest, ok := strings.CutPrefix(clause, "type "); ok { // or of the type of an object's, its methods after it (object.go)
		name, _, _ := strings.Cut(rest, " ")
		return name
	}
	rest, ok := strings.CutPrefix(clause, "func ")
	if !ok {
		return ""
	}
	name, _, _ := strings.Cut(rest, "(")
	return name
}
