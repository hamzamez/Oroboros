package stdlib

import (
	"go/importer"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A NAME THAT BEGINS WITH A CAPITAL IS GO'S (ADR 0290): in a module of a package it is one the package exports, and in a companion a field or a method of the type. A name of ours begins small, so that
// whoever reads a program knows which names Go's documentation has.

type handName struct{ path, typ, name, at string }

var (
	moduleLine = regexp.MustCompile(`^(\s*)module ([^\s{]+) \{(.*)$`)
	nameLine   = regexp.MustCompile("^(?:pub )?(?:fn|set) ([A-Za-z_][A-Za-z_0-9]*)|^pub ([A-Za-z_][A-Za-z_0-9]*)(?: ∈ .*)? = ")
	inOneLine  = regexp.MustCompile(`(?:fn|set) ([A-Za-z_][A-Za-z_0-9]*)`)
	hostOfSet  = regexp.MustCompile(`^(?:pub )?set (\w+) = host "\*?(\w+)\.(\w+)"`)
)

// handNames are the names a target file declares, each in its package and its companion, and the Go type of each set, `ArrayType` of `arrayType = host "*types.Array"`.
func handNames(src, at string) (names []handName, hosts map[string][2]string) {
	hosts = map[string][2]string{}
	path, typ, indent := "", "", ""
	for _, l := range strings.Split(src, "\n") {
		s := strings.TrimSpace(l)
		if strings.HasPrefix(s, "//") {
			continue
		}
		if m := moduleLine.FindStringSubmatch(l); m != nil {
			name := strings.Trim(m[2], "`")
			if p, ok := strings.CutPrefix(name, "go/"); ok {
				path, typ = p, ""
			} else if strings.HasSuffix(s, "}") {
				for _, n := range inOneLine.FindAllStringSubmatch(m[3], -1) {
					names = append(names, handName{path, name, n[1], at})
				}
			} else {
				typ, indent = name, m[1]
			}
			continue
		}
		if typ != "" && l == indent+"}" {
			typ = ""
			continue
		}
		if m := nameLine.FindStringSubmatch(s); m != nil && path != "" {
			names = append(names, handName{path, typ, m[1] + m[2], at})
		}
		if m := hostOfSet.FindStringSubmatch(s); m != nil && typ == "" {
			hosts[path+"."+m[1]] = [2]string{m[2], m[3]}
		}
	}
	return names, hosts
}

func TestACapitalIsGosName(t *testing.T) {
	t.Parallel()
	im := importer.ForCompiler(token.NewFileSet(), "source", nil)
	packages := map[string]*types.Package{}
	pkg := func(p string) *types.Package {
		if q, ok := packages[p]; ok {
			return q
		}
		q, err := im.Import(p)
		if err != nil {
			q = nil
		}
		packages[p] = q
		return q
	}
	gos := func(n handName, hosts map[string][2]string) bool {
		p, typ := pkg(n.path), n.typ
		if p == nil { // a companion written with its whole path, `module go/net/url/URL`
			i := strings.LastIndex(n.path, "/")
			if i < 0 || typ != "" {
				return false
			}
			p, typ = pkg(n.path[:i]), n.path[i+1:]
			if p == nil {
				return false
			}
		}
		if typ == "" {
			return p.Scope().Lookup(n.name) != nil
		}
		if h, ok := hosts[n.path+"."+typ]; ok && h[0] == p.Name() {
			typ = h[1]
		}
		o := p.Scope().Lookup(typ)
		if o == nil {
			return false
		}
		x, _, _ := types.LookupFieldOrMethod(types.NewPointer(o.Type()), true, p, n.name)
		if x == nil {
			x, _, _ = types.LookupFieldOrMethod(o.Type(), true, p, n.name)
		}
		return x != nil
	}
	ours := func(names []handName, hosts map[string][2]string) (out []string, capitals int) {
		for _, n := range names {
			if n.name[0] < 'A' || n.name[0] > 'Z' {
				continue
			}
			capitals++
			if !gos(n, hosts) {
				out = append(out, n.at+": "+strings.Trim(n.typ+"."+n.name, "."))
			}
		}
		return out, capitals
	}
	asked := 0
	dir := filepath.Join(root, "targets", "go")
	err := filepath.WalkDir(dir, func(f string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(f, ".oro") {
			return err
		}
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		at, _ := filepath.Rel(dir, f)
		names, hosts := handNames(string(b), filepath.ToSlash(at))
		bad, n := ours(names, hosts)
		asked += n
		for _, s := range bad {
			t.Errorf("%s begins with a capital, and Go has no such name: a name of ours begins small (ADR 0290)", s)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if asked < 9000 {
		t.Errorf("only %d names with a capital were read: the reading of the files is broken", asked)
	}
	// what it is for: names of ours with a capital, in a package and in a companion, beside Go's own
	names, hosts := handNames("module go/log/slog {\n    pub set Level = Word\n    pub fn LevelOf(n ∈ Word) (Level)\n    module Record {\n        pub fn SetLevel(self ∈ Record) ()\n        pub fn Add(self ∈ Record) ()\n    }\n}\n", "planted")
	if bad, n := ours(names, hosts); n != 4 || strings.Join(bad, ", ") != "planted: LevelOf, planted: Record.SetLevel" {
		t.Errorf("of four names planted, two of them ours: %d read, refused %v", n, bad)
	}
}
