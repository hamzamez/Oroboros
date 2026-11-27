package stdlib

import (
	"bytes"
	"encoding/ascii85"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash"
	"hash/adler32"
	"hash/crc32"
	"hash/crc64"
	"hash/fnv"
	"math/bits"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf16"

	"oroboros/emit"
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

// base64Mistakes, planted in the Encoding module: a receiver of another
// package's type, the bound on dst dropped to a buffer, and a decode declared
// total.
var base64Mistakes = map[string]func(m map[string]emit.Prim){
	"Strict on another package's encoding": func(m map[string]emit.Prim) {
		p := m["Strict"]
		p.Args = []string{"go/encoding/base32.Encoding"}
		m["Strict"] = p
	},
	"Encode's dst not a buffer": func(m map[string]emit.Prim) {
		p := m["Encode"]
		p.Args = append([]string{p.Args[0], "array int 0 255"}, p.Args[2:]...)
		p.InPlace = nil
		m["Encode"] = p
	},
	"DecodeString without its error": func(m map[string]emit.Prim) {
		p := m["DecodeString"]
		p.Results, p.Result = nil, "array int 0 255"
		m["DecodeString"] = p
	},
}

// THE POINTER-RECEIVER RULE CAN FAIL: with PlantPointerReceiverAnyType a
// receiver of another type passes, so the base64 entry's planted mistake is
// then not caught.
func TestThePointerReceiverRuleCanFail(t *testing.T) {
	var h handEntry
	for _, e := range handDeclared {
		if e.generated == "encoding/base64.oro" {
			h = e
		}
	}
	s := surveyOf(t, h.host)
	hostTg, err := emit.LoadTarget(filepath.Join(s.runs[0].emit, h.generated))
	if err != nil {
		t.Fatal(err)
	}
	handTg, err := emit.LoadTarget(filepath.Join(root, filepath.FromSlash(h.dir)))
	if err != nil {
		t.Fatal(err)
	}
	module := h.modules[0]
	hand, host := modulePrims(handTg, module), modulePrims(hostTg, module)
	m := map[string]emit.Prim{}
	for k, v := range hand {
		m[k] = v
	}
	base64Mistakes["Strict on another package's encoding"](m)
	caught := func() bool {
		return len(agreeAll(hostTg.Word, m, host, realization(handTg), realizationOver(hostTg, handTg), hostTg)) > 0
	}
	if !caught() {
		t.Fatal("a receiver of another type was not caught")
	}
	PlantPointerReceiverAnyType = true
	defer func() { PlantPointerReceiverAnyType = false }()
	if caught() {
		t.Error("with the rule planted to accept any receiver, the mistake is still caught: the test is vacuous")
	}
}

// encodingReference is acceptance/encoding.oro's expected output.
func encodingReference() []string {
	return lines(func(p func(a ...any)) {
		errOf := func(err error) string {
			if err != nil {
				return "err"
			}
			return "ok"
		}
		src := []byte{77, 97, 110, 251, 255, 191, 62}
		b64 := func(enc *base64.Encoding) {
			s := enc.EncodeToString(src)
			d, err := enc.DecodeString(s)
			p(s, len(s), enc.EncodedLen(len(src)), len(d), errOf(err), enc.DecodedLen(len(s)))
			b := make([]byte, 4*((len(src)+2)/3))
			enc.Encode(b, src)
			p(len(b), b[0], b[1])
		}
		b32 := func(enc *base32.Encoding) {
			s := enc.EncodeToString(src)
			d, err := enc.DecodeString(s)
			p(s, len(s), enc.EncodedLen(len(src)), len(d), errOf(err))
		}
		u := utf16.Encode([]rune{104, 233, 128578, 55296, 1114112, -1})
		back := utf16.Decode(u)
		p(len(u), len(back), back)
		r1, r2 := utf16.EncodeRune(128578)
		p(r1, r2, utf16.DecodeRune(r1, r2), utf16.DecodeRune(r2, r1), utf16.IsSurrogate(r1))
		e1, e2 := utf16.EncodeRune(104)
		p(utf16.RuneLen(104), utf16.RuneLen(128578), utf16.RuneLen(55296), e1, e2)
		grown := utf16.AppendRune([]uint16{0}, 128578)
		p(len(grown), grown[1])
		b64(base64.StdEncoding)
		b64(base64.URLEncoding)
		b64(base64.RawStdEncoding)
		b64(base64.RawURLEncoding)
		b64(base64.StdEncoding.WithPadding(base64.NoPadding))
		d, err := base64.StdEncoding.DecodeString("TWFu*bad")
		p(len(d), errOf(err))
		d2, err2 := base64.StdEncoding.Strict().DecodeString("TWE=")
		d3, err3 := base64.StdEncoding.Strict().DecodeString("TWF=")
		p(len(d2), errOf(err2), len(d3), errOf(err3), base64.StdPadding, base64.NoPadding)
		b32(base32.StdEncoding)
		b32(base32.HexEncoding)
		b32(base32.StdEncoding.WithPadding(base32.NoPadding))
		zeros := []byte{0, 0, 0, 0, 1, 2}
		enc := make([]byte, ascii85.MaxEncodedLen(len(zeros)))
		n := ascii85.Encode(enc, zeros)
		p(n, ascii85.MaxEncodedLen(len(zeros)), enc[0])
		for _, flush := range []bool{true, false} {
			nd, ns, err := ascii85.Decode(make([]byte, 16), enc, flush)
			p(nd, ns, errOf(err))
		}
	})
}

// byteOrderReference is acceptance/byte-order.oro's expected output.
func byteOrderReference() []string {
	return lines(func(p func(a ...any)) {
		put := func(o binary.ByteOrder, v uint64) []byte {
			b := make([]byte, 8)
			o.PutUint64(b, v)
			return b
		}
		orders := func(o interface {
			binary.ByteOrder
			binary.AppendByteOrder
		}) {
			b := put(o, 1234605616436508552)
			p(o.String(), b, o.Uint64(b), o.Uint32(b), o.Uint16(b))
			c := make([]byte, 4)
			o.PutUint32(c, 4294967295)
			d := make([]byte, 2)
			o.PutUint16(d, 258)
			p(c, o.Uint32(c), d, o.Uint16(d))
			p(o.Uint64(put(o, 18446744073709551615)))
			a := o.AppendUint64(o.AppendUint32(o.AppendUint16([]byte{9}, 258), 16909060), 1)
			p(len(a), a, o.String())
		}
		orders(binary.BigEndian)
		orders(binary.LittleEndian)
		big, little := put(binary.BigEndian, 72623859790382856), put(binary.LittleEndian, 72623859790382856)
		p(big[0] == little[7] && big[3] == little[4] && big[7] == little[0])
		native := put(binary.NativeEndian, 72623859790382856)
		p(binary.NativeEndian.String(), native[0] == big[0] || native[0] == little[0])
		d, err := hex.DecodeString("abc")
		p(len(d), err, err == hex.ErrLength)
		p(strconv.IntSize, bits.UintSize)
	})
}

// A PACKAGE VARIABLE IS CHECKED AGAINST GO'S MANIFEST (agreeVariable): io.EOF
// declared as it is passes; with an argument, another template or another type
// it is refused; and under PlantVariableAnyForm the wrong template and type
// pass, so the check is not vacuous.
func TestAVariableIsCheckedAgainstTheManifest(t *testing.T) {
	tg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	ty, ok := manifestVars()["go/io.EOF"]
	if !ok || ty != "error" {
		t.Fatalf("the manifest's io.EOF: %q, %v", ty, ok)
	}
	eof := modulePrims(tg, "go/io")["EOF"]
	if err := agreeVariable("go/io", "EOF", eof, ty, realization(tg)); err != nil {
		t.Fatalf("io.EOF as declared: %v", err)
	}
	wrongForm, wrongType, withArg := eof, eof, eof
	wrongForm.Form = "io.ErrUnexpectedEOF"
	wrongType.Result, wrongType.Results = "int", nil
	withArg.Args = []string{"int"}
	for what, p := range map[string]emit.Prim{"another template": wrongForm, "another type": wrongType, "an argument": withArg} {
		if agreeVariable("go/io", "EOF", p, ty, realization(tg)) == nil {
			t.Errorf("io.EOF with %s was not caught", what)
		}
	}
	PlantVariableAnyForm = true
	defer func() { PlantVariableAnyForm = false }()
	if agreeVariable("go/io", "EOF", wrongForm, ty, realization(tg)) != nil || agreeVariable("go/io", "EOF", wrongType, ty, realization(tg)) != nil {
		t.Error("under the fault the wrong template and type are still caught: the test is vacuous")
	}
}

// unicodeReference is acceptance/unicode.oro's expected output.
func unicodeReference() []string {
	return lines(func(p func(a ...any)) {
		count := func(lo, hi rune, f func(rune) bool) int {
			n := 0
			for r := lo; r <= hi; r++ {
				if f(r) {
					n++
				}
			}
			return n
		}
		const hi = 12288
		p(count(0, hi, unicode.IsSpace), count(0, hi, func(r rune) bool { return unicode.Is(unicode.White_Space, r) }))
		p(count(0, hi, func(r rune) bool { return unicode.IsGraphic(r) != unicode.IsOneOf(unicode.GraphicRanges, r) }))
		p(count(0, hi, func(r rune) bool { return unicode.IsPrint(r) != (unicode.IsOneOf(unicode.PrintRanges, r) || r == 32) }))
		p(count(0, hi, func(r rune) bool { return unicode.IsLetter(r) != unicode.Is(unicode.L, r) }),
			count(0, hi, func(r rune) bool { return unicode.IsUpper(r) != unicode.Is(unicode.Lu, r) }))
		p(count(0, hi, unicode.IsDigit), count(0, hi, unicode.IsLetter), count(0, hi, unicode.IsPunct))
		p(unicode.In(65), unicode.In(65, unicode.Latin, unicode.Greek), unicode.In(945, unicode.Latin), unicode.Is(unicode.Greek, 945))
		p(count(0, hi, func(r rune) bool { return unicode.ToUpper(unicode.ToUpper(r)) != unicode.ToUpper(r) }))
		p(unicode.ToUpper(97), unicode.ToLower(65), unicode.ToTitle(454), unicode.To(unicode.UpperCase, 97), unicode.To(7, 97))
		k1 := unicode.SimpleFold(107)
		k2 := unicode.SimpleFold(k1)
		k3 := unicode.SimpleFold(k2)
		p(k1, k2, k3, unicode.SimpleFold(-1))
		p(unicode.TurkishCase.ToUpper(105), unicode.AzeriCase.ToLower(73), unicode.TurkishCase.ToTitle(97))
		p(unicode.MaxRune, unicode.ReplacementChar, unicode.MaxASCII, unicode.MaxLatin1, unicode.MaxCase, unicode.UpperLower, unicode.Version)
	})
}
