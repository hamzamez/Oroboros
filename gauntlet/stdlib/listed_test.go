package stdlib

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	moduleAtTop = regexp.MustCompile("(?m)^module `?([^` {]+)`?")
	moduleInIt  = regexp.MustCompile("(?m)^    module `?([^` {]+)`? \\{")
	// a function of the host's, its body the host's: a header with none is a symbol of the logic (ADR 0268), and the host has nothing to check it against
	hasAFunc    = regexp.MustCompile(`(?m)^        pub fn [^\n]*(?:\n {9,}[^\n]*)*?\bhost `)
	hasAFuncTop = regexp.MustCompile(`(?m)^    pub fn [^\n]*(?:\n {5,}[^\n]*)*?\bhost `)
)

// unlisted is the modules of a hand file that declare functions and that none of listed names.
func unlisted(src string, listed map[string]bool) (out []string) {
	top := moduleAtTop.FindStringSubmatch(src)
	if top == nil {
		return []string{"a file with no module"}
	}
	in := moduleInIt.FindAllStringSubmatchIndex(src, -1)
	for i, m := range in {
		end := len(src)
		if i+1 < len(in) {
			end = in[i+1][0]
		}
		if name := top[1] + "/" + src[m[2]:m[3]]; hasAFunc.MatchString(src[m[1]:end]) && !listed[name] {
			out = append(out, name)
		}
	}
	if hasAFuncTop.MatchString(src) && !listed[top[1]] {
		out = append(out, top[1])
	}
	return out
}

// EVERY MODULE OF A HAND FILE IS CHECKED (golibnetip6-2026-12-13). The check against the host reads the modules its table names, and a module added to a file and not to the table was
// checked by nothing: `Rat`, `AddrPort` and `Config`, 40 declarations, were reported agreeing. THE FAULT: a module no row names.
func TestEveryHandModuleIsListed(t *testing.T) {
	listed, files := map[string]map[string]bool{}, map[string]string{}
	for _, h := range handDeclared {
		if h.host != "go" {
			continue
		}
		f := filepath.Join(root, filepath.FromSlash(h.dir), filepath.FromSlash(h.generated))
		if listed[f] == nil {
			listed[f] = map[string]bool{}
		}
		for _, ms := range [][]string{h.modules, h.ifaces, h.variadics} {
			for _, m := range ms {
				listed[f][m] = true
			}
		}
		for n := range h.exempt {
			listed[f][n] = true
		}
		files[f] = h.generated
	}
	read := 0
	for f, name := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue // a package of variables, or one whose file has another name
		}
		src := strings.ReplaceAll(string(b), "\r\n", "\n")
		read++
		for _, m := range unlisted(src, listed[f]) {
			t.Errorf("%s declares %s, and the table of hand declarations does not name it, so nothing checks it against the host", name, m)
		}
		if len(unlisted(src+"    module Planted {\n        pub fn F() (Bool) pure { host expr \"p.F()\" }\n    }\n", listed[f])) == 0 {
			t.Errorf("planted: %s with a module no row names was accepted", name)
		}
	}
	if read < 60 {
		t.Errorf("%d files read: the check reads nothing", read)
	}
}
