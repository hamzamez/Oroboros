package stdlib

import (
	"bytes"
	"fmt"
	"hash"
	"hash/adler32"
	"hash/crc32"
	"hash/crc64"
	"hash/fnv"
	"path"
	"path/filepath"

	"oroboros/emit"
	"strings"
)

// THE GO STANDARD LIBRARY, PACKAGE BY PACKAGE (golib-2026-11-28): each package
// declared by hand has an acceptance program, gauntlet/stdlib/acceptance/PKG.oro,
// whose expected output is computed here by hand-written Go calling the real
// package in the same order. A reference is never a copy of a run, so a wrong
// declaration shows as a difference from the host.

// lines is what a sequence of fmt.Println calls prints, as the acceptance
// runner splits it.
func lines(f func(p func(a ...any))) []string {
	var b bytes.Buffer
	f(func(a ...any) { fmt.Fprintln(&b, a...) })
	return strings.Split(strings.TrimRight(b.String(), "\n"), "\n")
}

// pathMistakes: a factorization returning one word, a template calling the
// next function, a name left out and a name the host lacks.
var pathMistakes = map[string]func(m map[string]emit.Prim){
	"Split returning one word": func(m map[string]emit.Prim) {
		p := m["Split"]
		p.Results, p.Result = nil, "go.bytestring"
		m["Split"] = p
	},
	"a template calling the wrong function": func(m map[string]emit.Prim) {
		p := m["Dir"]
		p.Form = strings.ReplaceAll(p.Form, "path.Dir(", "path.Base(")
		m["Dir"] = p
	},
	"a missing name":        func(m map[string]emit.Prim) { delete(m, "Ext") },
	"a name the host lacks": func(m map[string]emit.Prim) { m["Bogus"] = m["Ext"] },
}

// filepathMistakes: a sum's value as a bare word, the wrong letter map, and a
// list returned as one word.
var filepathMistakes = map[string]func(m map[string]emit.Prim){
	"Rel declared total": func(m map[string]emit.Prim) {
		p := m["Rel"]
		p.Results, p.Result = nil, "go.bytestring"
		m["Rel"] = p
	},
	"ToSlash calling FromSlash": func(m map[string]emit.Prim) {
		p := m["ToSlash"]
		p.Form = strings.ReplaceAll(p.Form, "filepath.ToSlash(", "filepath.FromSlash(")
		m["ToSlash"] = p
	},
	"SplitList returning one word": func(m map[string]emit.Prim) {
		p := m["SplitList"]
		p.Result = "go.bytestring"
		m["SplitList"] = p
	},
}

// crc32Mistakes: a 32-bit sum declared 64, the action's register dropped, the
// one-shot calling the action, and a constant's value changed.
var crc32Mistakes = map[string]func(m map[string]emit.Prim){
	"ChecksumIEEE returning 64 bits": func(m map[string]emit.Prim) {
		p := m["ChecksumIEEE"]
		p.Result = "int 0 18446744073709551615"
		m["ChecksumIEEE"] = p
	},
	"Update without its register": func(m map[string]emit.Prim) {
		p := m["Update"]
		p.Args = p.Args[1:]
		m["Update"] = p
	},
	"Checksum calling Update": func(m map[string]emit.Prim) {
		p := m["Checksum"]
		p.Form = strings.ReplaceAll(p.Form, "crc32.Checksum(", "crc32.Update(")
		m["Checksum"] = p
	},
}

// pathReference is acceptance/path.oro's expected output.
func pathReference() []string {
	return lines(func(p func(a ...any)) {
		show := func(ok bool, err error) {
			if err != nil {
				p("err", err, err == path.ErrBadPattern)
				return
			}
			p("ok", ok)
		}
		for _, w := range []string{"", "/", "a//b", "a/./b/", "/../a/../../b", "a/b/../../..", "./x/y/.", "//x//"} {
			c := path.Clean(w)
			p(c, path.Clean(c) == c, path.IsAbs(w))
			d, f := path.Split(w)
			p(d, f, strings.Join([]string{d, f}, "") == w)
			p(path.Dir(w), path.Dir(w) == path.Clean(d), path.Base(w), path.Ext(w))
		}
		p(path.Ext("a/b.tar.gz"), path.Ext(path.Ext("a/b.tar.gz")), path.Ext("a.b/c"))
		p(path.Join("a", "b"), path.Join("a", "", "../c"), path.Join("", ""), path.Join())
		p(path.Join(path.Join("a", "b"), "c") == path.Join("a", path.Join("b", "c")))
		show(path.Match("*.go", "main.go"))
		show(path.Match("a/*/c", "a/b/c"))
		show(path.Match("a?c", "a/c"))
		show(path.Match("[a-c]x", "bx"))
		show(path.Match("[", "a"))
	})
}

// filepathReference is acceptance/path-filepath.oro's expected output, on the
// operating system the test runs on, as the program's is.
func filepathReference() []string {
	return lines(func(p func(a ...any)) {
		show := func(v any, err error) {
			if err != nil {
				p("err", err)
				return
			}
			p("ok", v)
		}
		for _, w := range []string{"", "a//b", "a/./b/../c/", "/x/../y", `C:\a\..\b`, `\\host\share\x`, "x.tar.gz"} {
			c := filepath.Clean(w)
			d, f := filepath.Split(w)
			p(c, filepath.Clean(c) == c, filepath.VolumeName(w), filepath.IsAbs(w))
			p(d, f, strings.Join([]string{d, f}, "") == w, filepath.Dir(w), filepath.Base(w), filepath.Ext(w))
		}
		s := "a/b/c"
		p(filepath.FromSlash(s), filepath.ToSlash(filepath.FromSlash(s)) == s)
		p(filepath.Join("a", "b", "c"), filepath.Join("", ""), filepath.Join())
		rel := func(b, t string) {
			r, err := filepath.Rel(b, t)
			if err != nil {
				p("rel err", err)
				return
			}
			p("rel", r, filepath.Join(b, r) == filepath.Clean(t))
		}
		rel("a/b", "a/b/c/d")
		rel("a/b", "a/x")
		rel("a", "a")
		rel("/a", "b")
		p(len(filepath.SplitList("p;q:r")), len(filepath.SplitList("")))
		p(filepath.IsLocal("a/b"), filepath.IsLocal("../a"), filepath.IsLocal(""), filepath.IsLocal("/a"), filepath.IsLocal("NUL"))
		show(filepath.Localize("a/b"))
		show(filepath.Localize("a/../b"))
		show(filepath.Match("*.go", "main.go"))
		show(filepath.Match("[", "x"))
		show(filepath.Glob("["))
		if m, err := filepath.Glob("*.no-such-extension"); err != nil {
			p(err)
		} else {
			p(len(m) == 0)
		}
		p(filepath.Separator == '/' || filepath.Separator == 92, filepath.ListSeparator == ':' || filepath.ListSeparator == ';')
		p(filepath.ErrBadPattern == filepath.SkipDir, filepath.SkipDir == filepath.SkipAll)
	})
}

// hashReference is acceptance/hash.oro's expected output.
func hashReference() []string {
	return lines(func(p func(a ...any)) {
		x, y, xy := []byte("hello, "), []byte("world"), []byte("hello, world")
		stream32 := func(w hash.Hash32) {
			w.Write(x)
			w.Write(y)
			a, b := w.Sum32(), w.Sum32()
			s := w.Sum([]byte{7})
			p(a, a == b, len(s), s[0], w.Size(), w.BlockSize())
			w.Reset()
			p(w.Sum32())
		}
		stream64 := func(w hash.Hash64) {
			w.Write(x)
			w.Write(y)
			p(w.Sum64(), len(w.Sum(nil)), w.Size())
		}
		t := crc32.IEEETable
		c := crc32.ChecksumIEEE(xy)
		p(c, crc32.Update(crc32.ChecksumIEEE(x), t, y) == c)
		p(crc32.Update(c, t, []byte("")) == c, crc32.Checksum(xy, t) == c)
		p(crc32.Checksum(xy, crc32.MakeTable(crc32.IEEE)) == c)
		k := crc32.MakeTable(crc32.Castagnoli)
		p(crc32.Checksum(xy, k), crc32.Checksum(xy, crc32.MakeTable(crc32.Koopman)))
		p(crc32.Update(crc32.Checksum(x, k), k, y) == crc32.Checksum(xy, k))
		p(crc32.Size, crc64.Size, adler32.Size)
		stream32(crc32.NewIEEE())
		stream32(crc32.New(k))
		iso, ecma := crc64.MakeTable(crc64.ISO), crc64.MakeTable(crc64.ECMA)
		p(crc64.Checksum(xy, iso), crc64.Checksum(xy, ecma))
		p(crc64.Update(crc64.Checksum(x, ecma), ecma, y) == crc64.Checksum(xy, ecma))
		stream64(crc64.New(ecma))
		p(adler32.Checksum([]byte("")), adler32.Checksum(xy))
		stream32(adler32.New())
		stream32(fnv.New32())
		stream32(fnv.New32a())
		stream64(fnv.New64())
		stream64(fnv.New64a())
		w := fnv.New128a()
		w.Write(xy)
		d := w.Sum(nil)
		p(len(d), int(d[0])+int(d[15]), w.Size(), fnv.New128().Size())
	})
}
