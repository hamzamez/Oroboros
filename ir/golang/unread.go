package golang

import (
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strings"
)

// GO REFUSES A LOCAL NO EXPRESSION READS, and whether one is read is a property of the text. The printer leaves out what nothing reads, folds what is known, prints a loop's variable handed to itself as nothing at
// all, and takes a value's two digits apart, and each of these may take away the last read of a name already written: a buffer, a loop's variable and a digit were each found left so in one day, by random
// programs (pidigits-2026-12-13). So it is asked once, of what is printed, by Go's own rule: a name is read where it stands anywhere but alone on the left of an assignment or in its declaration. One that
// is not gets `_ = x` after it, which is Go's own spelling of "not read", and costs nothing. PlantUnreadLeft leaves it.

// PlantUnreadLeft leaves a local nothing reads as it is printed (TestWhatNothingReadsIsSaidSo).
var PlantUnreadLeft bool

// unreadSaid is a function's text with each local nothing reads said to be one.
func unreadSaid(text string) string {
	if PlantUnreadLeft {
		return text
	}
	const head = "package p\n"
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", head+text, parser.SkipObjectResolution)
	if err != nil {
		return text // Go says what is wrong with it
	}
	read, at := map[string]bool{}, map[string]int{} // a declared name, and the end of its declaration
	write := map[*ast.Ident]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, l := range n.Lhs {
				if x, ok := l.(*ast.Ident); ok && (n.Tok == token.DEFINE || n.Tok == token.ASSIGN) {
					write[x] = true
					if _, have := at[x.Name]; n.Tok == token.DEFINE && !have {
						at[x.Name] = fset.Position(n.End()).Offset
					}
				}
			}
		case *ast.ValueSpec:
			for _, x := range n.Names {
				write[x] = true
				at[x.Name] = fset.Position(n.End()).Offset
			}
		case *ast.Ident:
			if !write[n] {
				read[n.Name] = true
			}
		}
		return true
	})
	var unread []string
	for x := range at {
		if x != "_" && !read[x] {
			unread = append(unread, x)
		}
	}
	if len(unread) == 0 {
		return text
	}
	sort.Slice(unread, func(i, j int) bool {
		return at[unread[i]] > at[unread[j]] || at[unread[i]] == at[unread[j]] && unread[i] > unread[j]
	})
	for _, x := range unread { // from the last, so each place stands
		i := at[x] - len(head)
		line := strings.LastIndexByte(text[:i], '\n') + 1
		in := text[line : line+len(text[line:])-len(strings.TrimLeft(text[line:], "\t"))]
		end := strings.IndexByte(text[i:], '\n')
		if end < 0 {
			continue
		}
		text = text[:i+end+1] + in + "_ = " + x + "\n" + text[i+end+1:]
	}
	return text
}
