package stdlib

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"cmp"
	"compress/bzip2"
	"compress/flate"
	"compress/gzip"
	"compress/lzw"
	"compress/zlib"
	"container/list"
	"container/ring"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/des"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/md5"
	"crypto/mlkem"
	"crypto/pbkdf2"
	crand "crypto/rand"
	"crypto/rc4"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/ascii85"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"go/version"
	"hash"
	"hash/adler32"
	"hash/crc32"
	"hash/crc64"
	"hash/fnv"
	"hash/maphash"
	"html"
	"image"
	"image/color"
	"image/color/palette"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"index/suffixarray"
	"io"
	"io/fs"
	"log"
	"math"
	"math/big"
	"math/bits"
	"math/rand/v2"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"net/netip"
	"net/textproto"
	"net/url"
	"os"
	"os/exec"
	"os/user"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"text/tabwriter"
	"text/template"
	"time"
	"unicode"
	"unicode/utf16"

	"github.com/hamzamez/oroboros/emit"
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
		// affine: crc(x ⊕ y) = crc(x) ⊕ crc(y) ⊕ crc(0ⁿ)
		defect := func(t *crc32.Table, n int) uint32 {
			x, y, xy, z := make([]byte, n), make([]byte, n), make([]byte, n), make([]byte, n)
			for j := range n {
				x[j], y[j] = byte((13*j+n)%256), byte((7*j+3*n)%256)
				xy[j] = x[j] ^ y[j]
			}
			return crc32.Checksum(xy, t) ^ crc32.Checksum(x, t) ^ crc32.Checksum(y, t) ^ crc32.Checksum(z, t)
		}
		ieee, cast := crc32.IEEETable, crc32.MakeTable(crc32.Castagnoli)
		holds, shifted := 0, 0
		for n := 1; n <= 64; n++ {
			if defect(ieee, n) == 0 && defect(cast, n) == 0 {
				holds++
			}
			if crc32.Checksum(make([]byte, n), ieee) != 0 {
				shifted++
			}
		}
		p(holds, shifted)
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
		b64(base64.NewEncoding("./ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"))
		b32(base32.NewEncoding("0123456789ABCDEFGHJKMNPQRSTVWXYZ"))
		rule := make([]byte, 64)
		for k := range rule {
			rule[k] = byte(64 + k)
		}
		b64(base64.NewEncoding(string(rule)))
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
		// partition: General_Category's majors over every scalar
		maj := func(r rune) int {
			n := 0
			for _, t := range []*unicode.RangeTable{unicode.L, unicode.M, unicode.N, unicode.P, unicode.S, unicode.Z, unicode.C} {
				if unicode.Is(t, r) {
					n++
				}
			}
			return n
		}
		any := func(r rune, ts ...*unicode.RangeTable) bool { return unicode.IsOneOf(ts, r) }
		top := rune(1114111)
		p(count(0, top, func(r rune) bool { return maj(r) > 1 }), count(0, top, func(r rune) bool { return maj(r) == 1 }))
		p(count(0, top, func(r rune) bool {
			return unicode.Is(unicode.L, r) != any(r, unicode.Lu, unicode.Ll, unicode.Lt, unicode.Lm, unicode.Lo)
		}),
			count(0, top, func(r rune) bool { return unicode.Is(unicode.M, r) != any(r, unicode.Mn, unicode.Mc, unicode.Me) }),
			count(0, top, func(r rune) bool { return unicode.Is(unicode.N, r) != any(r, unicode.Nd, unicode.Nl, unicode.No) }))
	})
}

// bytesReference is acceptance/bytes.oro's expected output.
func bytesReference() []string {
	return lines(func(p func(a ...any)) {
		b := func(s string) []byte { return []byte(s) }
		st := func(err error) string {
			if err != nil {
				return "err"
			}
			return "nil"
		}
		show := func(v any, err error) {
			if err != nil {
				p("err", err)
				return
			}
			p("ok", v)
		}
		digit := func(r rune) bool { return r >= 48 && r <= 57 }
		low := func(r rune) bool { return r < 58 }
		s := b("a,b,,c")
		parts := bytes.Split(s, b(","))
		p(len(parts), bytes.Equal(bytes.Join(parts, b(",")), s), bytes.Equal(bytes.Join(bytes.SplitAfter(s, b(",")), b("")), s))
		p(len(bytes.SplitN(s, b(","), 2)), len(bytes.SplitAfterN(s, b(","), 3)), len(bytes.Fields(b("  x  y\tz\n"))))
		p(len(bytes.FieldsFunc(b("a1b22c"), digit)))
		before, after, found := bytes.Cut(b("key=value=x"), b("="))
		// bytes.CutLast is Go 1.27's and this module go1.26: its definition, the
		// factorization at the last occurrence
		kv := b("key=value=x")
		i := bytes.LastIndex(kv, b("="))
		lb, la, lf := kv[:i], kv[i+1:], i >= 0
		p(string(before), string(after), found, string(lb), string(la), lf)
		rest, ok := bytes.CutPrefix(b("prefix-body"), b("prefix-"))
		stem, ok2 := bytes.CutSuffix(b("file.go"), b(".oro"))
		p(string(rest), ok, string(stem), ok2)
		h := b("hello, hello")
		p(bytes.Index(h, b("llo")), bytes.LastIndex(h, b("llo")), bytes.Index(h, b("")), bytes.LastIndex(h, b("")), bytes.Index(h, b("xyz")))
		p(bytes.IndexByte(h, 44), bytes.LastIndexByte(h, 104), bytes.IndexRune(h, 111), bytes.IndexAny(h, "zo"), bytes.LastIndexAny(h, "eh"))
		p(bytes.IndexFunc(h, func(r rune) bool { return r == 32 }), bytes.LastIndexFunc(h, func(r rune) bool { return r == 108 }), bytes.Count(h, b("l")), bytes.Count(h, b("")))
		p(bytes.Contains(h, b("lo, h")), bytes.ContainsAny(h, "xyz"), bytes.ContainsRune(h, 44), bytes.ContainsFunc(h, func(r rune) bool { return r > 127 }))
		p(bytes.HasPrefix(h, b("hel")), bytes.HasSuffix(h, b("llo")))
		up := func(r rune) rune {
			if r >= 97 && r <= 122 {
				return r - 32
			}
			return r
		}
		m := bytes.Map(up, b("abc-é"))
		p(string(m), bytes.Equal(m, bytes.ToUpper(b("abc-é"))), string(bytes.ToLower(b("ÀB"))), string(bytes.ToTitle(b("ǆ"))))
		p(string(bytes.ToUpperSpecial(unicode.TurkishCase, b("i"))), string(bytes.ToLowerSpecial(unicode.TurkishCase, b("I"))), string(bytes.ToTitleSpecial(unicode.TurkishCase, b("i"))))
		p(strings.ToUpperSpecial(unicode.TurkishCase, "i"), strings.ToLowerSpecial(unicode.AzeriCase, "I"), strings.ToTitleSpecial(unicode.TurkishCase, "i"))
		p(string(bytes.Map(func(r rune) rune {
			if r == 45 {
				return -1
			}
			return r
		}, b("a-b-c"))))
		p(string(bytes.Trim(b("xxhixx"), "x")), string(bytes.TrimLeft(b("xxhi"), "x")), string(bytes.TrimRight(b("hixx"), "x")), string(bytes.TrimSpace(b("  hi \n"))))
		p(string(bytes.TrimPrefix(b("go.mod"), b("go."))), string(bytes.TrimSuffix(b("go.mod"), b(".mod"))), string(bytes.TrimFunc(b("12ab34"), low)))
		p(string(bytes.TrimLeftFunc(b("12ab34"), low)), string(bytes.TrimRightFunc(b("12ab34"), low)))
		p(strings.TrimLeftFunc("12ab34", low), strings.TrimRightFunc("12ab34", low), len(strings.FieldsFunc("a1b22c", digit)))
		p(bytes.Compare(b("a"), b("b")), bytes.Compare(b("b"), b("a")), bytes.Compare(b("ab"), b("ab")), bytes.EqualFold(b("Kelvin"), b("Kelvin")))
		p(string(bytes.Repeat(b("ab"), 3)), string(bytes.Replace(b("aaaa"), b("a"), b("b"), 2)), string(bytes.ReplaceAll(b("aaaa"), b("a"), b("bc"))))
		p(bytes.Runes(b("aé😀")), string(bytes.ToValidUTF8([]byte{97, 255, 254, 98}, b("?"))), len(bytes.Clone(b("xyz"))))
		q := bytes.NewBufferString("first,")
		q.WriteString("second,")
		q.Write(b("third"))
		q.WriteByte(33)
		q.WriteRune(233)
		p(q.Len())
		one, r1 := q.ReadString(44)
		two, r2 := q.ReadBytes(44)
		show(q.ReadByte())
		p(one, st(r1), string(two), st(r2), q.Len(), q.String())
		tail, r3 := q.ReadString(44)
		p(tail, st(r3), q.Len())
		show(q.ReadByte())
		q.Reset()
		p(q.Len(), bytes.MinRead, bytes.ErrTooLarge == bytes.ErrTooLarge)
		w := bytes.NewBuffer(bytes.Clone(b("seed:")))
		w.WriteString("grown")
		w.Truncate(0)
		p(w.Len())
		r := bytes.NewReader(b("0123456789"))
		show(r.Seek(7, 0))
		show(r.ReadByte())
		p(r.Len(), r.Size())
		show(r.Seek(-2, 2))
		if c, n, err := r.ReadRune(); err != nil {
			p("err", err)
		} else {
			p("ok", c, n)
		}
	})
}

// ioAtReference is acceptance/io-at.oro's expected output.
func ioAtReference() []string {
	return lines(func(p func(a ...any)) {
		show := func(v any, err error) {
			if err != nil {
				p("err", err)
				return
			}
			p("ok", v)
		}
		st := func(err error) string {
			switch {
			case err == nil:
				return "nil"
			case err == io.EOF:
				return "EOF"
			}
			return "err"
		}
		at := func(r io.ReaderAt, off int64) {
			q := make([]byte, 3)
			n, err := r.ReadAt(q, off)
			p(n, st(err))
			p(string(q))
		}
		base := bytes.NewReader([]byte("0123456789"))
		sec := io.NewSectionReader(base, 2, 5)
		all, err := io.ReadAll(sec)
		p(string(all), st(err), sec.Size())
		_, off, n := sec.Outer()
		p(off, n)
		show(sec.Seek(1, io.SeekStart))
		show(sec.Seek(2, io.SeekCurrent))
		show(sec.Seek(-1, io.SeekEnd))
		show(sec.Seek(0, io.SeekCurrent))
		show(sec.Seek(-9, io.SeekStart))
		at(sec, 0)
		at(sec, 3)
		at(sec, 9)
		at(base, 7)
		at(base, 1)
		show(base.Seek(0, io.SeekCurrent))
		pre, err2 := io.ReadAll(&io.LimitedReader{N: 3, R: bytes.NewReader([]byte("abcdef"))})
		p(string(pre), st(err2))
		sc := bytes.NewReader([]byte("é!"))
		if r, w, err := sc.ReadRune(); err != nil {
			p(err)
		} else {
			p(r, w)
		}
		p(st(sc.UnreadRune()))
		if r, w, err := sc.ReadRune(); err != nil {
			p(err)
		} else {
			p(r, w)
		}
		k, err3 := sc.WriteTo(io.Discard)
		p(k, st(err3))
	})
}

// seqReference is acceptance/seq.oro's expected output.
func seqReference() []string {
	return lines(func(p func(a ...any)) {
		q := func(s string) { p(strconv.Quote(s)) }
		for v := range strings.Lines("a\nb\r\n\nc") {
			q(v)
		}
		for v := range strings.SplitSeq("a,b,,c", ",") {
			q(v)
		}
		for v := range strings.SplitAfterSeq("a,b,,c", ",") {
			q(v)
		}
		for v := range strings.FieldsSeq(" x  y\tz ") {
			q(v)
		}
		digit := func(r rune) bool { return r >= '0' && r <= '9' }
		for v := range strings.FieldsFuncSeq("a1b22c", digit) {
			q(v)
		}
		n := 0
		for v := range strings.SplitSeq("p,q,r,s", ",") {
			n++
			q(v)
			if n >= 2 {
				break
			}
		}
		p(n)
		for range strings.Lines("") {
			p("none")
		}
		for v := range strings.SplitSeq("", ",") {
			q(v)
		}
		t := []byte{97, 10, 98, 44, 99}
		piece := func(v []byte) { p(len(v), strconv.Quote(string(v))) }
		for v := range bytes.Lines(t) {
			piece(v)
		}
		for v := range bytes.SplitSeq(t, []byte{44}) {
			piece(v)
		}
		for v := range bytes.SplitAfterSeq(t, []byte{44}) {
			piece(v)
		}
		for v := range bytes.FieldsSeq(t) {
			piece(v)
		}
		for v := range bytes.FieldsFuncSeq(t, func(r rune) bool { return r == 98 }) {
			piece(v)
		}
		p("end")
	})
}

// splitFuncReference is acceptance/split-func.oro's expected output.
func splitFuncReference() []string {
	return lines(func(p func(a ...any)) {
		tokens := func(s *bufio.Scanner) {
			n := 0
			for s.Scan() {
				p(strconv.Quote(s.Text()))
				n++
			}
			p(n)
		}
		scan := func(text string, f bufio.SplitFunc) {
			s := bufio.NewScanner(strings.NewReader(text))
			s.Split(f)
			tokens(s)
		}
		tokens(bufio.NewScanner(strings.NewReader("a b\nc\r\n\nd")))
		scan("a b\nc\r\n\nd", bufio.ScanLines)
		scan("  the quick\tbrown\n fox é ", bufio.ScanWords)
		scan("", bufio.ScanWords)
		scan("aé✓", bufio.ScanRunes)
		scan("é!", bufio.ScanBytes)
	})
}

// bufioRestReference is acceptance/bufio-rest.oro's expected output.
func bufioRestReference() []string {
	return lines(func(p func(a ...any)) {
		st := func(err error) string {
			switch {
			case err == nil:
				return "nil"
			case err == io.EOF:
				return "EOF"
			}
			return "err"
		}
		factors := func(r *bufio.Reader) {
			for k := 0; k <= 5; k++ {
				f, err := r.ReadBytes(44)
				p(string(f), st(err))
				if err != nil {
					p(k + 1)
					return
				}
			}
			p("too many")
		}
		factors(bufio.NewReader(strings.NewReader("a,bb,,ccc")))
		factors(bufio.NewReader(strings.NewReader("x,")))
		small := bufio.NewReaderSize(strings.NewReader("0123456789"), 4)
		p(small.Size(), small.Buffered())
		if c, err := small.ReadByte(); err != nil {
			p(err)
		} else {
			p(c, small.Buffered())
		}
		d, e := small.Discard(3)
		p(d, st(e), small.Buffered())
		d2, e2 := small.Discard(100)
		p(d2, st(e2))
		d3, e3 := small.Discard(-1)
		p(d3, st(e3), e3 == bufio.ErrNegativeCount)
		rr := bufio.NewReader(strings.NewReader("é!"))
		if r, w, err := rr.ReadRune(); err == nil {
			p(r, w)
		}
		p(st(rr.UnreadRune()), st(rr.UnreadRune()))
		if r, w, err := rr.ReadRune(); err == nil {
			p(r, w)
		}
		sink := bytes.NewBufferString("")
		w := bufio.NewWriterSize(sink, 32)
		w.WriteString("hello ")
		w.WriteByte(33)
		w.WriteRune(233)
		p(w.Buffered(), w.Available(), w.Size(), w.Buffered()+w.Available() == w.Size(), sink.Len())
		p(st(w.Flush()), w.Buffered(), sink.Len(), sink.String())
		p(bufio.NewWriterSize(sink, 1).Size())
		out := bytes.NewBufferString("")
		pair := bufio.NewReadWriter(bufio.NewReader(strings.NewReader("line one\nline two\n")), bufio.NewWriter(out))
		l, e4 := pair.ReadString(10)
		pair.WriteString(l)
		pair.WriteString("end")
		n := out.Len()
		p(st(e4), n, st(pair.Flush()), out.String())
		rest, e5 := pair.ReadBytes(10)
		p(string(rest), st(e5))
		k, e6 := bufio.NewReader(strings.NewReader("abc")).WriteTo(io.Discard)
		p(k, st(e6), bufio.ErrTooLong == bufio.ErrFinalToken)
	})
}

// osRestReference is acceptance/os-rest.oro's expected output.
func osRestReference() []string {
	return lines(func(p func(a ...any)) {
		st := func(err error) string {
			switch {
			case err == nil:
				return "nil"
			case os.IsNotExist(err):
				return "notexist"
			case os.IsExist(err):
				return "exist"
			}
			return "err"
		}
		size := func(name string) int64 {
			if i, err := os.Stat(name); err == nil {
				return i.Size()
			}
			return -1
		}
		dir, err := os.MkdirTemp("", "oro-os-")
		if err != nil {
			p(err)
			return
		}
		pa := filepath.Join(dir, "a.txt")
		os.WriteFile(pa, []byte("hello"), 420)
		if f, err := os.OpenFile(pa, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 420); err != nil {
			p(st(err))
		} else {
			f.Close()
			p("opened")
		}
		if f, err := os.OpenFile(pa, os.O_APPEND|os.O_WRONLY, 0); err == nil {
			f.WriteString(", world")
			f.Close()
		}
		p(size(pa))
		if f, err := os.OpenFile(pa, os.O_RDWR, 0); err == nil {
			f.WriteAt([]byte("HE"), 0)
			io.NewOffsetWriter(f, 7).WriteAt([]byte("W"), 0)
			b := make([]byte, 5)
			n, err := f.ReadAt(b, 7)
			p(n, st(err))
			p(string(b))
			o, _ := f.Seek(-2, io.SeekEnd)
			p(o)
			o, _ = f.Seek(0, io.SeekCurrent)
			p(o)
			f.Truncate(4)
			p(st(f.Sync()))
			if i, err := f.Stat(); err == nil {
				p(i.Size(), i.IsDir())
			}
			f.Close()
		}
		if f, err := os.OpenFile(pa, os.O_TRUNC|os.O_WRONLY, 0); err == nil {
			f.Close()
		}
		p(size(pa), size(filepath.Join(dir, "missing")))
		a, e1 := os.Stat(pa)
		b, e2 := os.Lstat(pa)
		if e1 == nil && e2 == nil {
			p(os.SameFile(a, b), a.Mode().IsRegular())
		}
		if d, err := os.Stat(dir); err == nil {
			p(d.IsDir(), d.Mode().IsDir())
		}
		p(st(os.Chmod(pa, 292)), st(os.Truncate(pa, 3)), size(pa))
		os.Chmod(pa, 420)
		os.Mkdir(filepath.Join(dir, "sub"), 493)
		os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b"), 420)
		if d, err := os.Open(dir); err == nil {
			names, err := d.Readdirnames(0)
			p(len(names), st(err))
			d.Close()
		}
		if r, err := os.OpenRoot(dir); err == nil {
			r.WriteFile("sub/c.txt", []byte("inside"), 420)
			if b, err := r.ReadFile("sub/c.txt"); err == nil {
				p(string(b))
			}
			p(st(r.Remove("b.txt")), size(filepath.Join(dir, "b.txt")))
			if _, err := r.Open("../escape"); err != nil {
				p("refused")
			} else {
				p("escaped")
			}
			r.Close()
		}
		if rd, wr, err := os.Pipe(); err == nil {
			wr.WriteString("through")
			wr.Close()
			all, _ := io.ReadAll(rd)
			p(string(all))
			rd.Close()
		}
		os.RemoveAll(dir)
		os.Setenv("ORO_GOLIB", "set")
		p(os.ExpandEnv("$ORO_GOLIB and ${ORO_GOLIB}"), os.Getpagesize() > 0, os.IsPathSeparator(47))
		p(uint32(os.ModeDir), uint32(os.ModePerm), uint32(os.ModeType), os.O_RDONLY, os.O_WRONLY, os.O_RDWR)
		p(os.ErrNotExist == os.ErrExist, strings.Contains(os.DevNull, "ul"))
	})
}

// A NAMED INTEGER TYPE IS ITS SET AT A RESULT AND A RECEIVER (underlyingResult,
// and the receiver's conversion in agreeOne): time.Month declared 1..12 and
// Duration's methods on the integer pass; Month declared a string, or Hours
// calling Minutes through the conversion, are caught; and under
// PlantUnderlyingResultAny the string passes, so the result rule is not vacuous.
func TestANamedIntegerTypeIsItsSet(t *testing.T) {
	var h handEntry
	for _, e := range handDeclared {
		if e.generated == "time.oro" {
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
	check := func(module string, mutate func(m map[string]emit.Prim)) int {
		hand, host := modulePrims(handTg, module), modulePrims(hostTg, module)
		m := map[string]emit.Prim{}
		for k, v := range hand {
			m[k] = v
		}
		mutate(m)
		n := 0
		for _, e := range agreeAll(hostTg.Word, m, host, realization(handTg), realizationOver(hostTg, handTg), hostTg) {
			name, _, _ := strings.Cut(e.Error(), " ")
			if _, ok := h.exempt["go/math/big/Int."+name]; !ok && !strings.Contains(e.Error(), "is exported by the host and not declared by hand") {
				n++
			}
		}
		return n
	}
	if n := check("go/time/Time", func(map[string]emit.Prim) {}); n != 0 {
		t.Fatalf("time's Time as declared: %d findings", n)
	}
	monthString := func(m map[string]emit.Prim) {
		p := m["Month"]
		p.Result = "go.bytestring"
		m["Month"] = p
	}
	if check("go/time/Time", monthString) == 0 {
		t.Error("Month declared a string was not caught")
	}
	hoursMinutes := func(m map[string]emit.Prim) {
		p := m["Hours"]
		p.Form = strings.ReplaceAll(p.Form, ".Hours(", ".Minutes(")
		m["Hours"] = p
	}
	if check("go/time/Duration", hoursMinutes) == 0 {
		t.Error("Hours calling Minutes through the receiver's conversion was not caught")
	}
	PlantUnderlyingResultAny = true
	defer func() { PlantUnderlyingResultAny = false }()
	if check("go/time/Time", monthString) != 0 {
		t.Error("under the fault Month declared a string is still caught: the test is vacuous")
	}
}

// A FRESH RECEIVER IS THE FUNCTION IT COMPUTES (freshReceiver, ADR 0219): math/big's Int methods declared without their
// receiver, `new(big.Int).Sqrt(${x})`, agree with Go's `z.Sqrt(x)`; Sqrt calling Abs on its fresh receiver is caught, and so is
// GCD with one out parameter fewer; under PlantFreshReceiverAny the first passes, so the rule is not vacuous.
func TestAFreshReceiverIsTheFunctionItComputes(t *testing.T) {
	var h handEntry
	for _, e := range handDeclared {
		if e.generated == "math/big.oro" {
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
	check := func(mutate func(m map[string]emit.Prim)) int {
		hand, host := modulePrims(handTg, "go/math/big/Int"), modulePrims(hostTg, "go/math/big/Int")
		m := map[string]emit.Prim{}
		for k, v := range hand {
			m[k] = v
		}
		mutate(m)
		n := 0
		for _, e := range agreeAll(hostTg.Word, m, host, realization(handTg), realizationOver(hostTg, handTg), hostTg) {
			name, _, _ := strings.Cut(e.Error(), " ")
			if _, ok := h.exempt["go/math/big/Int."+name]; !ok && !strings.Contains(e.Error(), "is exported by the host and not declared by hand") {
				n++
			}
		}
		return n
	}
	if n := check(func(map[string]emit.Prim) {}); n != 0 {
		t.Fatalf("math/big's Int as declared: %d findings", n)
	}
	abs := func(m map[string]emit.Prim) {
		p := m["Sqrt"]
		p.Form = strings.ReplaceAll(p.Form, ".Sqrt(", ".Abs(")
		m["Sqrt"] = p
	}
	if check(abs) == 0 {
		t.Error("Sqrt calling Abs on its fresh receiver was not caught")
	}
	oneOut := func(m map[string]emit.Prim) {
		p := m["GCD"]
		p.Form = strings.Replace(p.Form, "x, y := new(big.Int), new(big.Int)", "x, y := new(big.Int), x", 1)
		m["GCD"] = p
	}
	if check(oneOut) == 0 {
		t.Error("GCD with one out parameter fewer was not caught")
	}
	PlantFreshReceiverAny = true
	defer func() { PlantFreshReceiverAny = false }()
	if check(abs) != 0 {
		t.Error("under the fault Sqrt calling Abs is still caught: the test is vacuous")
	}
}

// A NAMED SLICE TYPE IS A TABLE (namedTable): ed25519's Sign and Verify take a table of bytes where Go names the type
// PrivateKey and PublicKey, `type PrivateKey []uint8` in the manifest, and pass; a table of 0..65535 there, wider than the
// element, is caught; and under PlantNamedTableUnread the declaration as written is refused, so the rule is not vacuous.
func TestANamedSliceTypeIsATable(t *testing.T) {
	var h handEntry
	for _, e := range handDeclared {
		if e.generated == "crypto/ed25519.oro" {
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
	check := func(mutate func(m map[string]emit.Prim)) int {
		hand, host := modulePrims(handTg, "go/crypto/ed25519"), modulePrims(hostTg, "go/crypto/ed25519")
		m := map[string]emit.Prim{}
		for k, v := range hand {
			m[k] = v
		}
		mutate(m)
		n := 0
		for _, e := range agreeAll(hostTg.Word, m, host, realization(handTg), realizationOver(hostTg, handTg), hostTg) {
			name, _, _ := strings.Cut(e.Error(), " ")
			if h.exempt["go/crypto/ed25519."+strings.Trim(name, ":")] == "" && !strings.Contains(e.Error(), "is exported by the host and not declared by hand") {
				n++
			}
		}
		return n
	}
	if n := check(func(map[string]emit.Prim) {}); n != 0 {
		t.Fatalf("ed25519 as declared: %d findings", n)
	}
	wide := func(m map[string]emit.Prim) {
		p := m["Sign"]
		p.Args = append([]string(nil), p.Args...)
		p.Args[0] = "array int 0 65535"
		m["Sign"] = p
	}
	if check(wide) == 0 {
		t.Error("Sign taking a table of 0..65535 where Go's PrivateKey holds bytes was not caught")
	}
	// THE SETS: PublicKey = Array(0..255) is Go's []uint8; Array(0..65535) is not.
	if errs := aliasesAgree(hostTg.Word, handTg, "go/crypto/ed25519"); len(errs) != 0 {
		t.Fatalf("ed25519's sets as declared: %v", errs)
	}
	was := handTg.Aliases["go/crypto/ed25519.PublicKey"]
	handTg.Aliases["go/crypto/ed25519.PublicKey"] = "array int 0 65535"
	if len(aliasesAgree(hostTg.Word, handTg, "go/crypto/ed25519")) == 0 {
		t.Error("PublicKey = Array(0..65535) was not caught")
	}
	handTg.Aliases["go/crypto/ed25519.PublicKey"] = was
	PlantNamedTableUnread = true
	defer func() { PlantNamedTableUnread = false }()
	if check(func(map[string]emit.Prim) {}) == 0 {
		t.Error("under the fault ed25519 as declared still passes: the test is vacuous")
	}
	if len(aliasesAgree(hostTg.Word, handTg, "go/crypto/ed25519")) == 0 {
		t.Error("under the fault ed25519's sets still pass: the test is vacuous")
	}
}

// timeReference is acceptance/time.oro's expected output.
func timeReference() []string {
	return lines(func(p func(a ...any)) {
		show := func(t time.Time, err error) {
			if err != nil {
				p("err")
				return
			}
			p("ok", t.Format(time.RFC3339Nano))
		}
		d := 90*time.Minute + 30*time.Second + 5*time.Millisecond
		p(int64(d), d.String(), d.Seconds(), d.Minutes(), d.Hours())
		p(d.Milliseconds(), d.Microseconds(), d.Nanoseconds())
		p(int64(d.Truncate(time.Minute)), int64(d.Round(time.Minute)), int64(d.Round(time.Hour)), int64(d.Truncate(0)))
		p(int64((-d).Abs()), int64(time.Duration(math.MinInt64).Abs()), int64(time.Duration(math.MaxInt64).Round(3*time.Second)))
		t := time.Date(2026, 10, 32, 25, 61, 59, 999999999, time.UTC)
		y, m, day := t.Date()
		h, mi, s := t.Clock()
		p(y, int(m), day, h, mi, s, t.Nanosecond(), m.String(), t.Weekday().String(), t.YearDay())
		iy, iw := t.ISOWeek()
		p(iy, iw, t.Year(), int(t.Month()), t.Day(), t.Hour(), t.Minute(), t.Second(), int(t.Weekday()))
		u := t.Add(d)
		p(u.Sub(t) == d, t.Add(d).Add(d).Equal(t.Add(d+d)), t.Before(u), t.After(u), u.Compare(t))
		p(int64(time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC).Sub(time.Date(2262, 1, 1, 0, 0, 0, 0, time.UTC))))
		p(t.AddDate(0, 1, 31).Format(time.DateOnly), t.Truncate(time.Hour).Format(time.TimeOnly), t.Round(time.Second).Format(time.RFC3339))
		e := time.Unix(t.Unix(), 0)
		p(e.Equal(t.Truncate(time.Second)), time.UnixMilli(1700000000123).UnixMilli(), time.UnixMicro(-5).UnixMicro(), time.Unix(1, 2).UnixNano())
		l := time.RFC3339Nano
		show(time.Parse(l, t.Format(l)))
		if q, err := time.Parse(l, t.Format(l)); err == nil {
			p(q.Equal(t))
		} else {
			p(false)
		}
		show(time.Parse(time.DateOnly, "2026-02-30"))
		if q, err := time.ParseDuration("1h2m3.5s"); err == nil {
			p(int64(q), q.String())
		} else {
			p("err")
		}
		if q, err := time.ParseDuration("forever"); err == nil {
			p(int64(q))
		} else {
			p("err")
		}
		z := time.FixedZone("UTC+3", 3*3600)
		tz := t.In(z)
		zn, zo := tz.Zone()
		p(tz.Equal(t), tz.Hour() == t.Hour(), zn, zo, tz.Format(time.RFC1123Z))
		p(time.Unix(0, 0).IsZero(), time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC).IsZero())
	})
}

// A CONSTANT IS CHECKED AGAINST THE MANIFEST'S VALUE (agreeConstant): time.April
// as declared passes, declared 5 it is caught, and under PlantVariableAnyForm
// the wrong value passes.
func TestAConstantIsCheckedAgainstTheManifest(t *testing.T) {
	tg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	v, ok := manifestConsts()["go/time.April"]
	if !ok || v != "4" {
		t.Fatalf("the manifest's time.April: %q, %v", v, ok)
	}
	april := modulePrims(tg, "go/time")["April"]
	if err := agreeConstant("go/time", "April", april, v); err != nil {
		t.Fatalf("time.April as declared: %v", err)
	}
	wrong := april
	wrong.Result = "int 5 5"
	if agreeConstant("go/time", "April", wrong, v) == nil {
		t.Error("time.April declared 5 was not caught")
	}
	PlantVariableAnyForm = true
	defer func() { PlantVariableAnyForm = false }()
	if agreeConstant("go/time", "April", wrong, v) != nil {
		t.Error("under the fault the wrong value is still caught: the test is vacuous")
	}
}

// regexpMistakes: a match declared a sum, the leftmost match calling the last,
// and a split returning one word.
var regexpMistakes = map[string]func(m map[string]emit.Prim){
	"MatchString declared fallible": func(m map[string]emit.Prim) {
		p := m["MatchString"]
		p.Results, p.Result = []string{"bool", "error"}, ""
		m["MatchString"] = p
	},
	"FindString calling FindAllString": func(m map[string]emit.Prim) {
		p := m["FindString"]
		p.Form = strings.ReplaceAll(p.Form, ".FindString(", ".FindAllString(")
		m["FindString"] = p
	},
	"Split returning one word": func(m map[string]emit.Prim) {
		p := m["Split"]
		p.Result = "go.bytestring"
		m["Split"] = p
	},
}

// regexpReference is acceptance/regexp.oro's expected output.
func regexpReference() []string {
	return lines(func(p func(a ...any)) {
		st := func(b bool, err error) string {
			if err != nil {
				return "err"
			}
			if b {
				return "true"
			}
			return "false"
		}
		p(st(regexp.MatchString("a+b", "xaab")), st(regexp.MatchString("^a+b$", "xaab")), st(regexp.MatchString("a(", "a")))
		if _, err := regexp.Compile("("); err != nil {
			p("err", err)
		} else {
			p("parsed")
		}
		w := regexp.MustCompile(`(\w+)@(\w+)\.com`)
		s := "mail ann@ex.com or bob@zed.com now"
		p(w.MatchString(s), w.NumSubexp(), len(w.SubexpNames()), w.String())
		p(w.FindString(s), w.FindStringIndex(s), w.FindStringSubmatch(s), w.FindStringSubmatchIndex(s))
		p(w.FindAllString(s, -1), w.FindAllString(s, 1), w.FindAllStringIndex(s, -1))
		p(w.FindAllStringSubmatch(s, -1), len(w.FindAllStringSubmatchIndex(s, -1)))
		p(w.ReplaceAllString(s, "<$2:$1>"), w.ReplaceAllLiteralString(s, "<$2>"))
		opt := regexp.MustCompile(`a(x)?b`)
		p(opt.FindStringSubmatchIndex("ab"), opt.FindStringSubmatch("axb"))
		named := regexp.MustCompile(`(?P<year>\d{4})-(?P<month>\d{2})`)
		p(named.SubexpIndex("month"), named.SubexpIndex("day"), named.SubexpNames())
		sep := regexp.MustCompile(`[,;]\s*`)
		t := "a, b;c,  d"
		parts := sep.Split(t, -1)
		p(len(parts), parts, sep.Split(t, 2))
		pre, whole := regexp.MustCompile(`hello\d`).LiteralPrefix()
		pre2, whole2 := regexp.MustCompile(`hello`).LiteralPrefix()
		p(pre, whole, pre2, whole2)
		q := "a.b*c(d)"
		quoted := regexp.MustCompile("^" + regexp.QuoteMeta(q) + "$")
		p(regexp.QuoteMeta(q), quoted.MatchString(q), quoted.MatchString("axbbc(d)"))
		lw := regexp.MustCompile(`a+`)
		p(string(lw.Find([]byte("baaab"))), lw.FindIndex([]byte("baaab")), len(lw.FindAll([]byte("abaab"), -1)))
		p(string(lw.ReplaceAll([]byte("baab"), []byte("[$0]"))), string(lw.ReplaceAllLiteral([]byte("baab"), []byte("[$0]"))))
		posix := regexp.MustCompilePOSIX(`a|ab`)
		p(regexp.MustCompile(`a|ab`).FindString("ab"), posix.FindString("ab"))
		p(lw.MatchReader(strings.NewReader("xaay")), lw.FindReaderIndex(strings.NewReader("xaay")), st(regexp.MatchReader("y$", strings.NewReader("xaay"))))
		p(string(w.ExpandString([]byte("got "), "$2/$1", s, w.FindStringSubmatchIndex(s))))
		h := `<a href="x">Tom & Jerry's</a>`
		e := html.EscapeString(h)
		p(e, html.UnescapeString(e) == h, html.UnescapeString("&eacute;&#233;&#xE9;&lt;&#60;"))
		p(strings.Count(e, "&"), html.EscapeString("plain") == "plain")
	})
}

// cryptoReference is acceptance/crypto.oro's expected output.
func cryptoReference() []string {
	return lines(func(p func(a ...any)) {
		x := []byte("abcdef")
		stream := func(w hash.Hash, whole []byte) {
			w.Write([]byte("abc"))
			w.Write([]byte("def"))
			d := w.Sum(nil)
			p(hex.EncodeToString(d), bytes.Equal(d, whole), w.Size(), w.BlockSize())
		}
		m, s1 := md5.Sum(x), sha1.Sum(x)
		s256, s224 := sha256.Sum256(x), sha256.Sum224(x)
		s512, s384 := sha512.Sum512(x), sha512.Sum384(x)
		p(hex.EncodeToString(m[:]), len(m), hex.EncodeToString(s1[:]), len(s1))
		p(hex.EncodeToString(s256[:]), len(s256), len(s224), len(s512), len(s384))
		a, c := sha512.Sum512_224(x), sha512.Sum512_256(x)
		p(len(a), len(c), md5.Size, sha1.Size, sha256.Size, sha512.Size384, sha512.BlockSize)
		stream(md5.New(), m[:])
		stream(sha1.New(), s1[:])
		stream(sha256.New(), s256[:])
		stream(sha256.New224(), s224[:])
		stream(sha512.New(), s512[:])
		stream(sha512.New384(), s384[:])
		q := sha3.Sum256(x)
		q224, q384, q512 := sha3.Sum224(x), sha3.Sum384(x), sha3.Sum512(x)
		p(hex.EncodeToString(q[:]), len(q224), len(q384), len(q512))
		short, long := sha3.SumSHAKE128(x, 8), sha3.SumSHAKE128(x, 32)
		p(hex.EncodeToString(short), bytes.HasPrefix(long, short), len(sha3.SumSHAKE256(x, 0)))
		sk := sha3.NewSHAKE128()
		sk.Write(x)
		out := make([]byte, 8)
		sk.Read(out)
		p(bytes.Equal(out, short))
		p(subtle.ConstantTimeCompare(x, []byte("abcdef")), subtle.ConstantTimeCompare(x, []byte("abcdeg")), subtle.ConstantTimeCompare(x, []byte("abc")))
		p(subtle.ConstantTimeByteEq(7, 7), subtle.ConstantTimeEq(-5, 5), subtle.ConstantTimeSelect(1, 10, 20), subtle.ConstantTimeSelect(0, 10, 20))
		m2 := md5.Sum(x)
		p(subtle.ConstantTimeLessOrEq(3, 3), subtle.ConstantTimeLessOrEq(4, 3), hmac.Equal(m[:], m2[:]), hmac.Equal(m[:], s1[:]))
		k := []byte("key!!!")
		once, twice := make([]byte, 6), make([]byte, 6)
		subtle.XORBytes(once, x, k)
		subtle.XORBytes(twice, once, k)
		p(once, bytes.Equal(twice, x))
		c1, c0 := []byte("......"), []byte("......")
		subtle.ConstantTimeCopy(1, c1, x)
		subtle.ConstantTimeCopy(0, c0, x)
		p(string(c1), string(c0))
		seed := maphash.MakeSeed()
		one := maphash.String(seed, "abcdef")
		var hh maphash.Hash
		hh.SetSeed(seed)
		hh.WriteString("abc")
		hh.Write([]byte("def"))
		p(one == maphash.Bytes(seed, x), hh.Sum64() == one, one == maphash.String(maphash.MakeSeed(), "abcdef"), hh.Size())
		// hmac: Go's hmac.New(sha256.New, k) against RFC 2104's composition of sha256.Sum256
		hmac256 := func(k, m []byte) []byte {
			k0 := make([]byte, 64)
			copy(k0, k)
			in := make([]byte, 0, 64+len(m))
			for _, c := range k0 {
				in = append(in, c^0x36)
			}
			inner := sha256.Sum256(append(in, m...))
			out := make([]byte, 0, 96)
			for _, c := range k0 {
				out = append(out, c^0x5c)
			}
			outer := sha256.Sum256(append(out, inner[:]...))
			return outer[:]
		}
		gohmac := func(k, m []byte) []byte {
			w := hmac.New(sha256.New, k)
			w.Write(m)
			return w.Sum(nil)
		}
		hmsg := []byte("what do ya want for nothing?")
		ours1 := hmac256([]byte("Jefe"), hmsg)
		p(hex.EncodeToString(ours1), hmac.Equal(ours1, gohmac([]byte("Jefe"), hmsg)))
		hlong := make([]byte, 100)
		for j := range hlong {
			hlong[j] = byte((7*j + 3) % 256)
		}
		lk := sha256.Sum256(hlong)
		p(hmac.Equal(hmac256(lk[:], hmsg), gohmac(hlong, hmsg)))
	})
}

// sortRandReference is acceptance/sort-rand.oro's expected output.
func sortRandReference() []string {
	return lines(func(p func(a ...any)) {
		r := rand.New(rand.NewPCG(1, 2))
		p(r.IntN(100), r.IntN(100), r.IntN(100), r.Uint64(), r.Int64N(1000000))
		perm := r.Perm(10)
		p(perm, sort.IntsAreSorted(perm))
		s := append([]int(nil), perm...)
		sort.Ints(s)
		p(s, sort.IntsAreSorted(s), len(s))
		sum := 0
		for _, v := range s {
			sum += v
		}
		p(sum, sort.SearchInts(s, 4), sort.SearchInts(s, 42), sort.SearchInts(s, -1))
		p(sort.Search(100, func(i int) bool { return i*i >= 50 }), sort.Search(10, func(int) bool { return false }))
		k, found := sort.Find(10, func(i int) int {
			if i > 7 {
				return -1
			}
			if i < 0 {
				return 1
			}
			return 7 - i
		})
		k2, found2 := sort.Find(10, func(i int) int {
			if i < 100 {
				return 1
			}
			return 0
		})
		p(k, found, k2, found2)
		w := []string{"pear", "apple", "fig"}
		sort.Strings(w)
		p(w, sort.StringsAreSorted(w), sort.SearchStrings(w, "banana"))
		src := rand.NewPCG(7, 7)
		a := src.Uint64()
		src.Seed(7, 7)
		p(a == src.Uint64())
		q := rand.New(rand.NewPCG(3, 4))
		f := q.Float64()
		p(q.Uint32N(10), q.UintN(10), q.Int32N(10), q.Uint64N(10), f)
		p(true, 4) // a draw below 5, and a permutation of 4: the program asks the shared generator, and this its answers
	})
}

// recordsReference is acceptance/records.oro's expected output.
func recordsReference() []string {
	return lines(func(p func(a ...any)) {
		st := func(err error) string {
			switch {
			case err == nil:
				return "nil"
			case err == io.EOF:
				return "EOF"
			}
			return "err"
		}
		rows := [][]string{{"name", "note"}, {"Ann", `says "hi", twice`}, {" lead", "two\nlines"}}
		out := bytes.NewBufferString("")
		w := csv.NewWriter(out)
		p(st(w.WriteAll(rows)), st(w.Error()))
		text := out.String()
		p(text)
		if back, err := csv.NewReader(strings.NewReader(text)).ReadAll(); err != nil {
			p("err", err)
		} else {
			p(len(back), back)
		}
		r := csv.NewReader(strings.NewReader("a,b\nc,d\n"))
		one, e1 := r.Read()
		f1, c1 := r.FieldPos(1)
		two, e2 := r.Read()
		three, e3 := r.Read()
		p(one, st(e1), f1, c1, two, st(e2), len(three), st(e3), r.InputOffset())
		if _, err := csv.NewReader(strings.NewReader("a,b\nc\"d,e\n")).ReadAll(); err != nil {
			p(err, errors.Is(err, csv.ErrBareQuote))
		} else {
			p("parsed")
		}
		fr := csv.NewReader(strings.NewReader("a,b\nc\n"))
		fr.Read()
		if short, err := fr.Read(); err != nil {
			p(short, err, errors.Is(err, csv.ErrFieldCount))
		} else {
			p("ok")
		}
		sink := bytes.NewBufferString("")
		t := tabwriter.NewWriter(sink, 0, 8, 2, ' ', 0)
		t.Write([]byte("a\tbbb\tc\naaaa\tb\tc\n\nx\ty\n"))
		p(st(t.Flush()))
		p(sink.String())
		right := bytes.NewBufferString("")
		t2 := tabwriter.NewWriter(right, 0, 8, 1, '.', tabwriter.AlignRight|tabwriter.Debug)
		t2.Write([]byte("1\t22\t\n333\t4\t\n"))
		t2.Flush()
		p(right.String())
		if j := errors.Join(errors.New("first"), io.EOF); j != nil {
			p(j, errors.Is(j, io.EOF), errors.Is(j, io.ErrUnexpectedEOF))
		} else {
			p("nil")
		}
		p(errors.ErrUnsupported == errors.ErrUnsupported)
	})
}

// urlReference is acceptance/url.oro's expected output.
func urlReference() []string {
	return lines(func(p func(a ...any)) {
		show := func(v any, err error) {
			if err != nil {
				p("err", err)
				return
			}
			p("ok", v)
		}
		s := "a b&c=d/é?"
		q, pe := url.QueryEscape(s), url.PathEscape(s)
		p(q, pe)
		show(url.QueryUnescape(q))
		show(url.PathUnescape(pe))
		show(url.QueryUnescape("100%"))
		if x, err := url.Parse("https://ann:pw@example.com:8443/a/b/../c?x=1&y=2&x=3#frag"); err == nil {
			p(x.Scheme, x.Host, x.Hostname(), x.Port(), x.Path, x.RawQuery, x.Fragment, x.IsAbs())
			p(x.String(), x.Redacted(), x.RequestURI(), x.EscapedPath())
			if y, err := url.Parse(x.String()); err == nil {
				p(y.String() == x.String())
			}
			vs := x.Query()
			p(vs.Get("x"), vs.Has("y"), vs.Has("z"), vs.Encode())
			if r, err := x.Parse("../d/./e?z=9"); err == nil {
				p(r.String())
			}
		}
		base, e1 := url.Parse("http://h/a/b/c")
		ref, e2 := url.Parse("../../x")
		if e1 == nil && e2 == nil {
			p(base.ResolveReference(ref).String(), ref.IsAbs())
		}
		show(url.Parse("http://[::1"))
		show(url.JoinPath("https://h/a/", "b", "../c"))
		vals, err := url.ParseQuery("b=2&a=1&a=0&c")
		if err != nil {
			p(err)
		} else {
			p("nil")
		}
		vals.Add("d", "4")
		vals.Set("a", "x")
		vals.Del("b")
		p(vals.Encode(), vals.Get("c"), vals.Has("c"))
		w := make(url.Values)
		w.Set("k", "v w")
		p(w.Encode())
		pw, has := url.UserPassword("ann", "secret").Password()
		pw2, has2 := url.User("bob").Password()
		p(url.User("bob").Username(), pw, has, pw2, has2, url.UserPassword("a b", "c").String())
	})
}

// fsReference is acceptance/io-fs.oro's expected output.
func fsReference() []string {
	return lines(func(p func(a ...any)) {
		p(fs.ValidPath("a/b"), fs.ValidPath("."), fs.ValidPath("/a"), fs.ValidPath("a/../b"), fs.ValidPath("a/"), fs.ValidPath(""))
		dir, err := os.MkdirTemp("", "oro-fs-")
		if err != nil {
			p(err)
			return
		}
		defer os.RemoveAll(dir)
		os.MkdirAll(filepath.Join(dir, "a", "b"), 493)
		os.WriteFile(filepath.Join(dir, "a", "b", "c.txt"), []byte("deep"), 420)
		os.WriteFile(filepath.Join(dir, "a", "z.txt"), []byte("zz"), 420)
		os.WriteFile(filepath.Join(dir, "a", "m.go"), []byte("m"), 420)
		f := os.DirFS(dir)
		if b, err := fs.ReadFile(f, "a/b/c.txt"); err == nil {
			p(string(b))
		}
		if _, err := fs.ReadFile(f, "a/missing"); err != nil {
			p("missing", os.IsNotExist(err))
		}
		if es, err := fs.ReadDir(f, "a"); err == nil {
			p(len(es))
			for _, e := range es {
				p(e.Name(), e.IsDir())
			}
		}
		if sa, err := fs.Sub(f, "a"); err == nil {
			if sab, err := fs.Sub(sa, "b"); err == nil {
				if b, err := fs.ReadFile(sab, "c.txt"); err == nil {
					p("sub", string(b))
				}
			}
			if m, err := fs.Glob(sa, "*.txt"); err == nil {
				p(m)
			}
		}
		if _, err := fs.Glob(f, "["); err != nil {
			p("err", err)
		}
		if i, err := fs.Stat(f, "a/b"); err == nil {
			p(i.Name(), i.IsDir(), i.Mode().Type().IsDir(), i.Mode().Perm().IsDir())
		}
		if h, err := f.Open("a/z.txt"); err == nil {
			all, _ := io.ReadAll(h)
			if i, err := h.Stat(); err == nil {
				p(string(all), i.Size())
			}
			h.Close()
		}
		walk := func(root, skip string, most int) {
			n := 0
			err := fs.WalkDir(f, root, func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					if d != nil {
						p("unread", path)
					} else {
						p("no root", path, os.IsNotExist(err))
					}
					return err
				}
				p(path, d.Name(), d.IsDir())
				if path == skip {
					return fs.SkipDir
				}
				if n++; n > most {
					return fs.SkipAll
				}
				return nil
			})
			if err == nil {
				p(n, "walked")
			} else {
				p(n, "stopped")
			}
		}
		walk(".", "", 100)
		walk(".", "a/b", 100)
		walk(".", "a/m.go", 100)
		walk(".", "", 2)
		walk("nowhere", "", 100)
		for _, root := range []string{dir, filepath.Join(dir, "nowhere")} {
			n, dirs := 0, 0
			err := filepath.Walk(root, func(path string, i fs.FileInfo, err error) error {
				if i == nil {
					return err
				}
				if n++; i.IsDir() {
					dirs++
				}
				return err
			})
			if err == nil {
				p(n, dirs, "walked")
			} else {
				p(n, dirs, "stopped")
			}
		}
		cp := filepath.Join(dir, "copy")
		if err := os.CopyFS(cp, os.DirFS(filepath.Join(dir, "a"))); err == nil {
			if b, err := fs.ReadFile(os.DirFS(cp), "b/c.txt"); err == nil {
				p("copied", string(b))
			}
		} else {
			p(err)
		}
	})
}

// jsonMimeReference is acceptance/json-mime.oro's expected output.
func jsonMimeReference() []string {
	return lines(func(p func(a ...any)) {
		st := func(err error) string {
			if err != nil {
				return "err"
			}
			return "nil"
		}
		compact := func(src []byte) (string, string) {
			b := bytes.NewBufferString("")
			err := json.Compact(b, src)
			return b.String(), st(err)
		}
		t := []byte("{ \"a\" : [1, 2,\n 3], \"b\": {\"c\": \"<x&y>\"} }")
		p(json.Valid(t), json.Valid([]byte("{\"a\":")), json.Valid([]byte("[1, 2]")))
		c, r1 := compact(t)
		p(c, r1)
		c2, r2 := compact([]byte(c))
		p(c == c2, r2)
		ind := bytes.NewBufferString("")
		p(st(json.Indent(ind, t, "", "  ")))
		p(ind.String())
		c3, r3 := compact([]byte(ind.String()))
		p(c3 == c, r3)
		bad, r4 := compact([]byte("[1,]"))
		p(bad, r4)
		h := bytes.NewBufferString("")
		json.HTMLEscape(h, t)
		p(h.String(), json.Valid([]byte(h.String())))
		if n, err := json.Number("12345").Int64(); err == nil {
			p(n)
		} else {
			p("err")
		}
		if n, err := json.Number("1e3").Int64(); err == nil {
			p(n)
		} else {
			p("err")
		}
		p(json.Number("3.5").String())
		d := json.NewDecoder(strings.NewReader("[1, 2] {\"k\": 3}"))
		p(d.More(), d.InputOffset())
		p(mime.TypeByExtension(".html"), mime.TypeByExtension(".no-such-ext"))
		mime.AddExtensionType(".oro", "text/x-oroboros")
		p(mime.TypeByExtension(".oro"))
		if es, err := mime.ExtensionsByType("text/x-oroboros"); err == nil {
			p(es)
		} else {
			p(err)
		}
		w := mime.QEncoding.Encode("utf-8", "¡Hola, señor!")
		w2 := mime.BEncoding.Encode("utf-8", "¡Hola, señor!")
		p(w, w2, mime.QEncoding.Encode("utf-8", "plain"))
		if s, err := new(mime.WordDecoder).Decode(w); err == nil {
			p(s)
		} else {
			p(err)
		}
		if s, err := new(mime.WordDecoder).DecodeHeader("Re: " + w2); err == nil {
			p(s)
		} else {
			p(err)
		}
		p(int32(mime.BEncoding), int32(mime.QEncoding))
		td := json.NewDecoder(strings.NewReader(`{"a": [1, 2, {"b": true}], "c": "x", "d": null}`))
		opens, closes, low, depth, strs, nums, bools, nulls := 0, 0, 0, 0, 0, 0, 0, 0
		for range 64 {
			t, err := td.Token()
			if err != nil {
				break
			}
			switch x := t.(type) {
			case json.Delim:
				if x == '{' || x == '[' {
					opens, depth = opens+1, depth+1
				} else {
					closes, depth = closes+1, depth-1
					low = min(low, depth)
				}
			case string:
				strs++
			case float64:
				nums++
			case bool:
				bools++
			default:
				nulls++
			}
		}
		p(opens, closes, low, depth, strs, nums, bools, nulls)
	})
}

// mathReference is acceptance/math.oro's expected output.
func mathReference() []string {
	return lines(func(p func(a ...any)) {
		var b uint64 = 4614253070214989087
		p(math.Float64bits(math.Float64frombits(b)) == b, math.Float64bits(math.Sqrt(4.0)), math.Float32bits(1.0))
		p(math.IsNaN(math.Sqrt(-1.0)), math.IsInf(math.Exp(1000.0), 1), math.IsInf(math.Log(0.0), -1), math.IsNaN(math.NaN()))
		p(math.Floor(2.5), math.Ceil(2.5), math.Trunc(-2.5), math.Round(2.5), math.RoundToEven(2.5), math.Round(-2.5))
		frac, e := math.Frexp(8.0)
		ip, fp := math.Modf(3.75)
		p(frac, e, ip, fp, math.Ldexp(0.5, 4), math.Ilogb(8.0))
		p(math.Signbit(math.Copysign(0.0, -1.0)), math.Signbit(math.Abs(-3.0)), math.Copysign(3.0, -1.0))
		p(math.Sqrt(2.0), math.Cbrt(27.0), math.Pow(2.0, 10.0), math.Hypot(3.0, 4.0), math.Exp(0.0), math.Log10(1000.0), math.Log2(8.0))
		p(math.Sin(0.0), math.Cos(0.0), math.Atan2(1.0, 1.0), math.Pi, math.E, math.Max(1.0, 2.0), math.Min(1.0, 2.0))
		p(math.Mod(7.0, 3.0), math.Remainder(7.0, 3.0), math.FMA(2.0, 3.0, 4.0), math.Gamma(5.0), math.Erf(0.0), math.Dim(5.0, 3.0))
		p(math.MaxInt64, math.MinInt64, uint64(math.MaxUint64), math.MaxInt8, math.MinInt16, math.MaxUint32)
	})
}

// compressReference is acceptance/compress.oro's expected output.
func compressReference() []string {
	return lines(func(p func(a ...any)) {
		data := bytes.Repeat([]byte("the quick brown fox jumps over the lazy dog. "), 40)
		st := func(err error) string {
			if err != nil {
				return "err"
			}
			return "nil"
		}
		back := func(r io.Reader, sink *bytes.Buffer) {
			out, err := io.ReadAll(r)
			p(sink.Len() < len(data), bytes.Equal(out, data), st(err))
		}
		viaFlate := func(level int) {
			sink := bytes.NewBufferString("")
			w, err := flate.NewWriter(sink, level)
			if err != nil {
				p(level, "err")
				return
			}
			w.Write(data)
			w.Close()
			n := sink.Len()
			out, err := io.ReadAll(flate.NewReader(sink))
			p(level, n > 0, bytes.Equal(out, data), st(err))
		}
		viaFlate(flate.BestSpeed)
		viaFlate(flate.BestCompression)
		viaFlate(flate.NoCompression)
		viaFlate(flate.HuffmanOnly)
		viaFlate(42)
		g := bytes.NewBufferString("")
		w := gzip.NewWriter(g)
		w.Write(data)
		p(st(w.Close()))
		if r, err := gzip.NewReader(g); err == nil {
			back(r, g)
		} else {
			p("err")
		}
		if _, err := gzip.NewReader(strings.NewReader("not gzip at all")); err != nil {
			p("refused", err == gzip.ErrHeader)
		} else {
			p("read")
		}
		if _, err := gzip.NewWriterLevel(bytes.NewBufferString(""), 10); err != nil {
			p("level refused")
		} else {
			p("made")
		}
		z := bytes.NewBufferString("")
		zz := zlib.NewWriter(z)
		zz.Write(data)
		zz.Close()
		if r, err := zlib.NewReader(z); err == nil {
			back(r, z)
		} else {
			p("err")
		}
		l := bytes.NewBufferString("")
		lw := lzw.NewWriter(l, lzw.LSB, 8)
		lw.Write(data)
		lw.Close()
		back(lzw.NewReader(l, lzw.LSB, 8), l)
		fresh := bytes.NewBufferString("")
		fw0 := lzw.NewWriter(fresh, lzw.MSB, 8)
		fw0.Write(data)
		fw0.Close()
		used, first := bytes.NewBufferString(""), bytes.NewBufferString("")
		if x, ok := lzw.NewWriter(first, lzw.LSB, 8).(*lzw.Writer); ok {
			x.Write([]byte("a first stream, written and closed"))
			x.Close()
			x.Reset(used, lzw.MSB, 8)
			x.Write(data)
			x.Close()
			p(first.Len() > 0, used.Len(), used.String() == fresh.String())
		} else {
			p("not a *lzw.Writer")
		}
		_, we := lzw.NewWriter(bytes.NewBufferString(""), lzw.LSB, 4).Write([]byte{1, 2, 15, 16})
		if we != nil {
			p("err")
		} else {
			p("nil")
		}
		empty := []byte{66, 90, 104, 57, 23, 114, 69, 56, 80, 144, 0, 0, 0, 0}
		none, err := io.ReadAll(bzip2.NewReader(bytes.NewReader(empty)))
		p(len(none), st(err))
		_, err2 := io.ReadAll(bzip2.NewReader(strings.NewReader("BZh9 not really")))
		p(st(err2))
	})
}

// logReference is acceptance/log.oro's expected output.
func logReference() []string {
	return lines(func(p func(a ...any)) {
		st := func(err error) string {
			if err != nil {
				return "err"
			}
			return "nil"
		}
		b := bytes.NewBufferString("")
		l := log.New(b, "app: ", 0)
		p(st(l.Output(1, "first")), st(l.Output(1, "second\n")))
		l.SetPrefix("[x] ")
		l.SetFlags(log.Lmsgprefix)
		l.Output(1, "third")
		p(b.String())
		p(l.Flags(), l.Prefix(), log.LstdFlags, log.LUTC+log.Lshortfile)
	})
}

// execUserReference is acceptance/exec-user.oro's expected output.
func execUserReference() []string {
	return lines(func(p func(a ...any)) {
		if path, err := exec.LookPath("go"); err == nil {
			p("found", strings.Contains(path, "go"))
		} else {
			p("missing")
		}
		if _, err := exec.LookPath("no-such-command-anywhere"); err != nil {
			p("missing", errors.Is(err, exec.ErrNotFound))
		} else {
			p("found")
		}
		if b, err := exec.Command("go", "env", "GOARCH").Output(); err == nil {
			p(strings.TrimSpace(string(b)))
		} else {
			p("failed")
		}
		out, err := exec.Command("go", "no-such-subcommand").CombinedOutput()
		if err == nil {
			p("succeeded")
		} else if x, ok := errors.AsType[*exec.ExitError](err); ok {
			p(len(out) > 0, x.ExitCode() != 0, x.Exited(), x.Success())
		} else {
			p("not an exit error")
		}
		if u, err := user.Current(); err == nil {
			p(len(u.Username) > 0, len(u.Uid) > 0)
		} else {
			p("no user")
		}
		if _, err := user.Lookup("no-such-user-anywhere"); err != nil {
			p("unknown")
		} else {
			p("found")
		}
	})
}

// imageReference is acceptance/image.oro's expected output: the same sections in Go.
func imageReference() []string {
	return lines(func(p func(a ...any)) {
		a := image.Rect(3, 2, 0, 0)
		p(a.Dx(), a.Dy(), a.Eq(image.Rect(0, 0, 3, 2)), image.Rect(1, 1, 1, 5).Empty())
		m := image.NewRGBA(a)
		m.SetRGBA(1, 1, color.RGBA{10, 20, 30, 255})
		m.SetRGBA(7, 7, color.RGBA{1, 1, 1, 1})
		c, z, out := m.RGBAAt(1, 1), m.RGBAAt(0, 0), m.RGBAAt(7, 7)
		p(c.R, c.G, c.B, c.A, z.A, out.R, out.A, m.Opaque())
		r, g, b, al := color.RGBA{1, 128, 255, 0}.RGBA()
		p(r, g, b, al)
		const w, h, s = 48, 32, 4096
		escape := func(cx, cy int) int {
			i, x, y := 0, 0, 0
			for i < 32 && x*x+y*y <= 4*s*s {
				i, x, y = i+1, (x*x-y*y)/s+cx, 2*x*y/s+cy
			}
			return i
		}
		pic := image.NewRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				n := escape(x*3*s/w-2*s, y*2*s/h-s)
				pic.SetRGBA(x, y, color.RGBA{uint8(n * 7), uint8(n * 7), uint8(255 - n*7), 255})
			}
		}
		var sink bytes.Buffer
		if err := png.Encode(&sink, pic); err != nil {
			p("encode", "err")
			return
		}
		n := sink.Len()
		q, err := png.Decode(&sink)
		if err != nil {
			p("decode", "err")
			return
		}
		same := true
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				r1, g1, b1, a1 := pic.At(x, y).RGBA()
				r2, g2, b2, a2 := q.At(x, y).RGBA()
				same = same && r1 == r2 && g1 == g2 && b1 == b2 && a1 == a2
			}
		}
		p(n > 0, q.Bounds().Dx(), q.Bounds().Dy(), same)
		luma := func(r, g, b int) int { return (19595*257*r + 38470*257*g + 7471*257*b + 32768) >> 24 }
		one := image.NewGray(image.Rect(0, 0, 1, 1))
		goluma := func(r, g, b int) int {
			one.Set(0, 0, color.RGBA{uint8(r), uint8(g), uint8(b), 255})
			return int(one.GrayAt(0, 0).Y)
		}
		axis := 0
		for x := 0; x <= 255; x++ {
			if goluma(x, x, x) == x && luma(x, x, x) == x {
				axis++
			}
		}
		p(axis)
		agree := 0
		for r := 0; r <= 255; r += 15 {
			for g := 0; g <= 255; g += 15 {
				for b := 0; b <= 255; b += 15 {
					if goluma(r, g, b) == luma(r, g, b) {
						agree++
					}
				}
			}
		}
		p(agree, 18*18*18)
		gr, gg, gb, ga := color.Gray{Y: 200}.RGBA()
		p(gr, gg, gb, ga)
		gp := image.NewGray(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				gp.SetGray(x, y, color.Gray{Y: uint8(escape(x*3*s/w-2*s, y*2*s/h-s) * 7)})
			}
		}
		var sink2 bytes.Buffer
		if err := png.Encode(&sink2, gp); err != nil {
			p("encode", "err")
			return
		}
		gq, err := png.Decode(&sink2)
		if err != nil {
			p("decode", "err")
			return
		}
		same = true
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				r1, g1, b1, a1 := gp.At(x, y).RGBA()
				r2, g2, b2, a2 := gq.At(x, y).RGBA()
				same = same && r1 == r2 && g1 == g2 && b1 == b2 && a1 == a2
			}
		}
		p(same)
		nm := image.NewNRGBA(image.Rect(0, 0, 1, 1))
		pre, fixed, said, opaque := 0, 0, 0, 0
		for i := range 65536 {
			x, a := i%256, i/256
			r, g, b, al := color.NRGBA{uint8(x), 0, 0, uint8(a)}.RGBA()
			nm.Set(0, 0, color.RGBA64{uint16(r), uint16(g), uint16(b), uint16(al)})
			back := int(nm.NRGBAAt(0, 0).R) == x
			survives := 255*(257*x*a/255) >= 256*x*a
			if int(r) == 257*x*a/255 {
				pre++
			}
			if a > 0 && back {
				fixed++
			}
			if a > 0 && back == survives {
				said++
			}
			if a == 255 && back {
				opaque++
			}
		}
		p(pre, fixed, said, opaque)
		nm.Set(0, 0, color.NRGBA{200, 100, 50, 0})
		kept := nm.NRGBAAt(0, 0)
		zr, zg, zb, za := color.NRGBA{200, 100, 50, 0}.RGBA()
		nm.Set(0, 0, color.RGBA64{uint16(zr), uint16(zg), uint16(zb), uint16(za)})
		gone := nm.NRGBAAt(0, 0)
		p(kept.R, kept.G, kept.B, kept.A, gone.R, gone.G, gone.B, gone.A)
		grayOf := func(c color.Color) int {
			if g, ok := c.(color.Gray); ok {
				return int(g.Y)
			}
			return 256
		}
		p(grayOf(color.Gray{Y: 77}), grayOf(color.RGBA{77, 77, 77, 255}), grayOf(color.NRGBAModel.Convert(color.Gray{Y: 77})))
		idem := 0
		for i := range 5832 {
			r, g, b := i/324*15, i/18%18*15, i%18*15
			once := color.GrayModel.Convert(color.RGBA{uint8(r), uint8(g), uint8(b), 255})
			if grayOf(color.GrayModel.Convert(once)) == grayOf(once) && grayOf(once) == luma(r, g, b) {
				idem++
			}
		}
		p(idem)
		// over: Go's Draw against its fixed-point formula
		over := func(d, s, al int) int { return (d*((65535-257*al)*257)/65535 + 257*s) / 256 }
		one1 := image.NewRGBA(image.Rect(0, 0, 1, 1))
		oagree, ototal := 0, 0
		for i := range 140608 {
			d, al, s := i/2704*5, i/52%52*5, i%52*5
			if s <= al {
				one1.SetRGBA(0, 0, color.RGBA{uint8(d), 0, 0, 255})
				draw.Draw(one1, image.Rect(0, 0, 1, 1), image.NewUniform(color.RGBA{uint8(s), 0, 0, uint8(al)}), image.Pt(0, 0), draw.Over)
				if int(one1.RGBAAt(0, 0).R) == over(d, s, al) {
					oagree++
				}
				ototal++
			}
		}
		p(oagree, ototal)
		exact := 0
		for i := range 65536 {
			if over(i/256, 0, 0) == i/256 && over(i/256, i%256, 255) == i%256 {
				exact++
			}
		}
		p(exact)
		elo, ehi := 0, 0
		for i := range 16777216 {
			d, al, s := i/65536, i/256%256, i%256
			if s <= al {
				e := 255*over(d, s, al) - (255*s + d*(255-al))
				elo, ehi = min(elo, e), max(ehi, e)
			}
		}
		p(elo, ehi)
		worst, open := 0, 0
		for i := range 1048576 {
			pa, ps, qa, qs, rs := i/65536*17, i/4096%16*17, i/256%16*17, i/16%16*17, i%16*17
			if ps <= pa && qs <= qa {
				pqa, pqs, qr := over(qa, pa, pa), over(qs, ps, pa), over(rs, qs, qa)
				if pqa <= 255 && pqs <= pqa && qr <= 255 {
					left, right := over(rs, pqs, pqa), over(qr, ps, pa)
					worst = max(worst, max(left-right, right-left))
				} else {
					open++
				}
			}
		}
		p(worst, open)
		// palette: Index against the first nearest by Go's own distance, written out
		pr := []int{0, 255, 255, 0, 0, 128, 100, 0}
		pg := []int{0, 255, 0, 255, 0, 128, 0, 0}
		pb := []int{0, 255, 0, 0, 255, 128, 0, 0}
		pa := []int{255, 255, 255, 255, 255, 255, 128, 0}
		sq := func(x, y int) int { return 257 * (x - y) * (257 * (x - y)) / 4 }
		nearest := func(r, g, b, a int) int {
			best, bs := 0, 1<<40
			for j := range 8 {
				if d := sq(r, pr[j]) + sq(g, pg[j]) + sq(b, pb[j]) + sq(a, pa[j]); d < bs {
					best, bs = j, d
				}
			}
			return best
		}
		var p8 color.Palette
		for j := range 8 {
			p8 = append(p8, color.RGBA{uint8(pr[j]), uint8(pg[j]), uint8(pb[j]), uint8(pa[j])})
		}
		pnear, pidem := 0, 0
		for i := range 432 {
			al := 255
			if i >= 216 {
				al = 128
			}
			r, g, b := i%216/36*51*al/255, i%36/6*51*al/255, i%6*51*al/255
			c := color.RGBA{uint8(r), uint8(g), uint8(b), uint8(al)}
			k := p8.Index(c)
			if k == nearest(r, g, b, al) {
				pnear++
			}
			if p8.Index(p8.Convert(c)) == k {
				pidem++
			}
		}
		pfixed := 0
		for j := range 8 {
			if p8.Index(p8[j]) == j {
				pfixed++
			}
		}
		p(pnear, pidem, pfixed)
		// paletted: Set stores Index(c); At is Convert(c), ColorIndexAt is Index(c)
		pm := image.NewPaletted(image.Rect(0, 0, 1, 1), p8)
		pat, pidx := 0, 0
		for i := range 432 {
			al := 255
			if i >= 216 {
				al = 128
			}
			c := color.RGBA{uint8(i % 216 / 36 * 51 * al / 255), uint8(i % 36 / 6 * 51 * al / 255), uint8(i % 6 * 51 * al / 255), uint8(al)}
			pm.Set(0, 0, c)
			r1, g1, b1, a1 := pm.At(0, 0).RGBA()
			r2, g2, b2, a2 := p8.Convert(c).RGBA()
			if r1 == r2 && g1 == g2 && b1 == b2 && a1 == a2 {
				pat++
			}
			if int(pm.ColorIndexAt(0, 0)) == p8.Index(c) {
				pidx++
			}
		}
		p(pat, pidx)
	})
}

// mailReference is acceptance/mail.oro's expected output: the same sections in Go.
func mailReference() []string {
	return lines(func(p func(a ...any)) {
		a := &mail.Address{Name: "José Ñandú", Address: "jose@example.com"}
		w := a.String()
		b, _ := mail.ParseAddress(w)
		p(w, b.Name == a.Name, b.Address == a.Address, b.String() == w)
		x, _ := mail.ParseAddress("  Bob   Smith   <bob@example.com> ")
		once := x.String()
		y, _ := mail.ParseAddress(once)
		p(once, once == y.String())
		if _, err := mail.ParseAddress("no address here"); err != nil {
			p("refused")
		} else {
			p("parsed")
		}
		m, _ := mail.ReadMessage(strings.NewReader("Subject: Hello\r\nFROM: a@b.example\r\n\r\nthe body"))
		body, _ := io.ReadAll(m.Body)
		missing := "dated"
		if _, err := m.Header.Date(); err == mail.ErrHeaderNotPresent {
			missing = "not present"
		} else if err != nil {
			missing = "other"
		}
		p(m.Header.Get("subject"), m.Header.Get("From"), m.Header.Get("To") == "", string(body), missing)
		t, _ := mail.ParseDate("Mon, 02 Jan 2006 15:04:05 -0700")
		p(t.Unix())
	})
}

// pbkdf2Reference is acceptance/pbkdf2.oro's expected output: the same sections in Go, its own PBKDF2 through crypto/hmac.
func pbkdf2Reference() []string {
	return lines(func(p func(a ...any)) {
		key := func(pw string, salt []byte, c, n int) []byte {
			k, _ := pbkdf2.Key(sha256.New, pw, salt, c, n)
			return k
		}
		mac := func(k, m []byte) []byte { h := hmac.New(sha256.New, k); h.Write(m); return h.Sum(nil) }
		block := func(pw, s []byte, c int, i byte) []byte {
			u := mac(pw, append(append([]byte(nil), s...), 0, 0, 0, i))
			t := append([]byte(nil), u...)
			for r := 1; r < c; r++ {
				u = mac(pw, u)
				for j := range t {
					t[j] ^= u[j]
				}
			}
			return t
		}
		v := key("passwd", []byte("salt"), 1, 64)
		p(hex.EncodeToString(v))
		pw, s := []byte("password"), []byte("salt")
		p(bytes.Equal(block(pw, s, 1, 1), key("password", s, 1, 32)), bytes.Equal(block(pw, s, 2, 1), key("password", s, 2, 32)),
			bytes.Equal(block(pw, s, 7, 1), key("password", s, 7, 32)), bytes.Equal(block([]byte("passwd"), s, 1, 2), v[32:]))
		p(bytes.Equal(key("passwd", []byte("salt"), 1, 20), v[:20]))
		w, _ := pbkdf2.Key(sha3.New256, "passwd", []byte("salt"), 3, 32)
		w20, _ := pbkdf2.Key(sha3.New256, "passwd", []byte("salt"), 3, 20)
		p(hex.EncodeToString(w), bytes.Equal(w20, w[:20]))
	})
}

// textlawsReference is acceptance/textlaws.oro's expected output: the same sections in Go, JavaScript's reading of a string's escapes by hand.
func textlawsReference() []string {
	return lines(func(p func(a ...any)) {
		names := []string{"go1", "go1.0", "go1.9", "go1.10", "go1.20", "go1.20.0", "go1.21", "go1.21rc1", "go1.21rc2", "go1.21.0", "go1.21.3", "go1.21.3-mine", "go2", "1.21", "", "go1.x"}
		c := version.Compare
		rank := func(x string) (n int) {
			for _, z := range names {
				if c(z, x) < 0 {
					n++
				}
			}
			return
		}
		anti, trans, ranks, langs := 0, 0, 0, 0
		for _, x := range names {
			for _, y := range names {
				if c(x, y) == -c(y, x) {
					anti++
				}
				if cmp.Compare(rank(x), rank(y)) == c(x, y) {
					ranks++
				}
				for _, z := range names {
					if c(x, y) > 0 || c(y, z) > 0 || c(x, z) <= 0 {
						trans++
					}
				}
			}
			if l := version.Lang(x); version.IsValid(x) && version.Lang(l) == l && c(l, x) <= 0 || !version.IsValid(x) && l == "" {
				langs++
			}
		}
		p(anti, trans, ranks, langs, version.Lang("go1.21.3-mine"), c("go1.21", "go1.21rc1"), c("go1.20", "go1.20.0"))
		canon := textproto.CanonicalMIMEHeaderKey
		key := canon("content-LENGTH")
		p(key, key == "Content-Length", canon(key) == key, canon("x-a1-B") == canon("X-A1-b"), canon("no key"), textproto.TrimString("\t a b \n"))
		samples := []string{"a<b>&\"c'", "plain", "x\\y=z", "tab\tline\n", "&lt;", ""}
		hom, same, undone, hom2, back := 0, 0, 0, 0, 0
		read := func(s string) string { // `\uXXXX` and `\c`, over the four digits JavaScript takes
			var b strings.Builder
			for i := 0; i < len(s); i++ {
				if s[i] != '\\' {
					b.WriteByte(s[i])
				} else if i++; s[i] == 'u' {
					n, _ := strconv.ParseUint(s[i+1:i+5], 16, 16)
					b.WriteRune(rune(n))
					i += 4
				} else {
					b.WriteByte(s[i])
				}
			}
			return b.String()
		}
		for _, x := range samples {
			for _, y := range samples {
				e, j := template.HTMLEscapeString(x+y), template.JSEscapeString(x+y)
				for _, k := range []struct {
					ok bool
					n  *int
				}{{e == template.HTMLEscapeString(x)+template.HTMLEscapeString(y), &hom}, {e == html.EscapeString(x+y), &same}, {html.UnescapeString(e) == x+y, &undone},
					{j == template.JSEscapeString(x)+template.JSEscapeString(y), &hom2}, {read(j) == x+y, &back}} {
					if k.ok {
						*k.n++
					}
				}
			}
		}
		p(hom, same, undone, template.HTMLEscapeString("a\x00b"), template.HTMLEscapeString("a\x00b") == html.EscapeString("a\x00b"))
		one := template.JSEscapeString("\U000E0001")
		p(hom2, back, template.JSEscapeString(samples[0]), one, one == template.JSEscapeString("\uE0001"))
	})
}

// jpegReference is acceptance/jpeg.oro's expected output: what the host gives back, counted in Go; the law's 256 is the program's claim of it.
func jpegReference() []string {
	return lines(func(p func(a ...any)) {
		encode := func(m image.Image, q int) []byte {
			var b bytes.Buffer
			jpeg.Encode(&b, m, &jpeg.Options{Quality: q})
			return b.Bytes()
		}
		grey := func(m image.Image, x, y int) int { return int(color.GrayModel.Convert(m.At(x, y)).(color.Gray).Y) }
		sent := func(c, q int) int {
			m := image.NewGray(image.Rect(0, 0, 8, 8))
			for i := range m.Pix {
				m.Pix[i] = byte(c)
			}
			d, err := jpeg.Decode(bytes.NewReader(encode(m, q)))
			if err != nil {
				return 0
			}
			return grey(d, 3, 5)
		}
		qualities := []int{1, 10, 25, 50, 75, 90, 100}
		for i, q := range qualities {
			kept, far, twice := 0, 0, 0
			for c := range 256 {
				v := sent(c, q)
				if v == c {
					kept++
				}
				far = max(far, v-c, c-v)
				if sent(v, q) == v {
					twice++
				}
			}
			p(q, []int{255, 80, 32, 16, 8, 3, 1}[i], 256, kept, far, twice)
		}
		m := image.NewGray(image.Rect(0, 0, 64, 64))
		for i := range m.Pix {
			m.Pix[i] = byte(i%64*(i/64)/8 + i%64*3)
		}
		size, was := 0, 1<<40
		for _, q := range qualities {
			b := encode(m, q)
			d, _ := jpeg.Decode(bytes.NewReader(b))
			e := 0
			for i, w := range m.Pix {
				x := grey(d, i%64, i/64) - int(w)
				e += x * x
			}
			p(q, len(b), e, len(b) > size, e < was)
			size, was = len(b), e
		}
		c, _ := jpeg.DecodeConfig(bytes.NewReader(encode(image.NewGray(image.Rect(0, 0, 33, 17)), 75)))
		p(fmt.Sprintf("%dx%d", c.Width, c.Height), "no image", "no header", jpeg.DefaultQuality)
	})
}

// gifReference is acceptance/gif.oro's expected output: the same sections in Go.
func gifReference() []string {
	return lines(func(p func(a ...any)) {
		pal := color.Palette{color.RGBA{0, 0, 0, 255}, color.RGBA{255, 255, 255, 255}, color.RGBA{200, 30, 30, 255}, color.RGBA{10, 90, 220, 255}}
		m := image.NewPaletted(image.Rect(0, 0, 16, 16), pal)
		for k := 0; k < 256; k++ {
			x, y := k%16, k/16
			m.SetColorIndex(x, y, uint8((x*y+x)%4))
		}
		same := func(a, b color.Color) bool {
			r1, g1, b1, a1 := a.RGBA()
			r2, g2, b2, a2 := b.RGBA()
			return r1 == r2 && g1 == g2 && b1 == b2 && a1 == a2
		}
		agree := func(q *image.Paletted) (int, int) {
			ni, nc := 0, 0
			for k := 0; k < 256; k++ {
				x, y := k%16, k/16
				if q.ColorIndexAt(x, y) == m.ColorIndexAt(x, y) {
					ni++
				}
				if same(q.At(x, y), m.At(x, y)) {
					nc++
				}
			}
			return ni, nc
		}
		var sink bytes.Buffer
		if gif.Encode(&sink, m, &gif.Options{NumColors: 4}) == nil {
			p("encoded")
		} else {
			p("refused")
		}
		d, _ := gif.Decode(bytes.NewReader(sink.Bytes()))
		ni, nc := agree(d.(*image.Paletted))
		p(ni, nc)
		g, _ := gif.DecodeAll(bytes.NewReader(sink.Bytes()))
		first, _ := agree(g.Image[0])
		p(len(g.Image), first, g.LoopCount)
		if _, err := gif.Decode(strings.NewReader("GIF89a")); err != nil {
			p("refused")
		} else {
			p("decoded")
		}
	})
}

// rc4Reference is acceptance/rc4.oro's expected output: the same sections in Go.
func rc4Reference() []string {
	return lines(func(p func(a ...any)) {
		stream := func(key []byte) *rc4.Cipher { c, _ := rc4.NewCipher(key); return c }
		crypt := func(c *rc4.Cipher, x []byte) []byte { out := make([]byte, len(x)); c.XORKeyStream(out, x); return out }
		sized := func(n int) string {
			if _, err := rc4.NewCipher(bytes.Repeat([]byte{7}, n)); err != nil {
				return "refused"
			}
			return "ok"
		}
		key := []byte{1, 2, 3, 4, 5}
		p(hex.EncodeToString(crypt(stream(key), make([]byte, 16))))
		msg := []byte("attack at dawn, or at dusk, whichever comes first")
		c := crypt(stream(key), msg)
		one := crypt(stream(key), msg)
		two := stream(key)
		first := crypt(two, msg[:10])
		rest := crypt(two, msg[10:])
		p(bytes.Equal(crypt(stream(key), c), msg), bytes.Equal(c, msg), bytes.Equal(one, c),
			bytes.Equal(first, c[:10]) && bytes.Equal(rest, c[10:]))
		p(sized(1), sized(256), sized(0), sized(257))
	})
}

// quotedprintableReference is acceptance/quotedprintable.oro's expected output: the same sections in Go.
func quotedprintableReference() []string {
	return lines(func(p func(a ...any)) {
		encode := func(x []byte, binary bool) []byte {
			var sink bytes.Buffer
			w := quotedprintable.NewWriter(&sink)
			w.Binary = binary
			w.Write(x)
			w.Close()
			return sink.Bytes()
		}
		st := func(err error) string {
			if err != nil {
				return "err"
			}
			return "nil"
		}
		decode := func(x []byte) ([]byte, string) {
			b, err := io.ReadAll(quotedprintable.NewReader(bytes.NewReader(x)))
			return b, st(err)
		}
		longest := func(b []byte) int {
			m := 0
			for _, l := range bytes.Split(b, []byte("\n")) {
				l = bytes.TrimSuffix(l, []byte("\r"))
				m = max(m, len(l))
			}
			return m
		}
		printable := func(b []byte) bool {
			for _, c := range b {
				if !(c == 9 || c == 10 || c == 13 || c >= 32 && c <= 126) {
					return false
				}
			}
			return true
		}
		all := make([]byte, 512)
		for k := range all {
			all[k] = byte(k % 256)
		}
		e := encode(all, true)
		d, s := decode(e)
		p(bytes.Equal(d, all), s, longest(e) <= 76, printable(e), len(e))
		p(string(encode([]byte("x=y a "), true)), string(encode([]byte("café"), true)))
		t := []byte("first line\nsecond = line\r\nthird")
		et := encode(t, false)
		dt, s2 := decode(et)
		dt2, s3 := decode(encode(dt, false))
		p(string(et) == string(encode(dt, false)), bytes.Equal(dt2, dt), bytes.Equal(dt, t), s2, s3,
			bytes.Equal(dt, []byte("first line\r\nsecond = line\r\nthird")))
		r1, s4 := decode([]byte("caf=c3=a9"))
		r2, s5 := decode([]byte("bad =ZZ escape, =4"))
		r3, s6 := decode([]byte("trail=  \r\nx"))
		p(string(r1), string(r2), string(r3), s4, s5, s6)
	})
}

// desReference is acceptance/des.oro's expected output: the same sections in Go.
func desReference() []string {
	return lines(func(p func(a ...any)) {
		unhex := func(s string) []byte { b, _ := hex.DecodeString(s); return b }
		block := func(b cipher.Block, err error) cipher.Block { return b }
		enc := func(b cipher.Block, x []byte) []byte { e := make([]byte, 8); b.Encrypt(e, x); return e }
		dec := func(b cipher.Block, x []byte) []byte { d := make([]byte, 8); b.Decrypt(d, x); return d }
		not8 := func(x []byte) []byte {
			r := make([]byte, 8)
			for j := range r {
				r[j] = 255 ^ x[j]
			}
			return r
		}
		key, pt := unhex("133457799bbcdff1"), unhex("0123456789abcdef")
		b := block(des.NewCipher(key))
		nk := block(des.NewCipher(not8(key)))
		w := block(des.NewCipher(unhex("0101010101010101")))
		t1 := block(des.NewTripleDESCipher(unhex("133457799bbcdff1133457799bbcdff1133457799bbcdff1")))
		t3 := block(des.NewTripleDESCipher(unhex("133457799bbcdff10123456789abcdef0e329232ea6d0d73")))
		c := enc(b, pt)
		p(hex.EncodeToString(c), bytes.Equal(dec(b, c), pt))
		p(bytes.Equal(enc(nk, not8(pt)), not8(c)))
		p(bytes.Equal(enc(w, enc(w, pt)), pt), bytes.Equal(enc(b, c), pt))
		short, long := "accepted", "accepted"
		if _, err := des.NewCipher(unhex("01020304050607")); err != nil {
			short = "refused"
		}
		if _, err := des.NewTripleDESCipher(unhex("0102030405060708090a0b0c0d0e0f1011121314151617")); err != nil {
			long = "refused"
		}
		p(bytes.Equal(enc(t1, pt), c), bytes.Equal(enc(t3, pt), c), bytes.Equal(dec(t3, enc(t3, pt)), pt), short, long)
	})
}

// mathbigReference is acceptance/mathbig.oro's expected output: the same sections in Go's destination-passing form.
func mathbigReference() []string {
	return lines(func(p func(a ...any)) {
		n := func(x int64) *big.Int { return big.NewInt(x) }
		pow := func(b, e int64) *big.Int { return new(big.Int).Exp(n(b), n(e), nil) }
		mul := func(xs ...*big.Int) *big.Int {
			r := n(1)
			for _, x := range xs {
				r = new(big.Int).Mul(r, x)
			}
			return r
		}
		p(new(big.Int).Quo(n(-7), n(2)), new(big.Int).Rem(n(-7), n(2)), new(big.Int).Div(n(-7), n(2)), new(big.Int).Mod(n(-7), n(2)),
			new(big.Int).Div(n(7), n(-2)), new(big.Int).Mod(n(7), n(-2)))
		q, r := new(big.Int).QuoRem(n(-7), n(2), new(big.Int))
		d0, m := new(big.Int).DivMod(n(-7), n(-2), new(big.Int))
		p(new(big.Int).Add(new(big.Int).Mul(n(2), q), r).Cmp(n(-7)) == 0, new(big.Int).Add(new(big.Int).Mul(n(-2), d0), m).Cmp(n(-7)) == 0,
			m.Sign() >= 0 && m.Cmp(n(2)) < 0)
		a := mul(pow(2, 89), pow(3, 20))
		b := mul(pow(2, 70), pow(5, 30), pow(3, 7))
		x, y := new(big.Int), new(big.Int)
		d := new(big.Int).GCD(x, y, a, b)
		p(d, new(big.Int).Add(mul(x, a), mul(y, b)).Cmp(d) == 0, new(big.Int).Rem(a, d).Sign() == 0 && new(big.Int).Rem(b, d).Sign() == 0)
		pr := new(big.Int).Sub(pow(2, 127), n(1))
		g, _ := new(big.Int).SetString("12345678901234567890", 10)
		inv := new(big.Int).Mod(mul(new(big.Int).ModInverse(g, pr), g), pr)
		no := "none"
		if v := new(big.Int).ModInverse(n(6), n(9)); v != nil {
			no = v.String()
		}
		p(inv, no)
		p(new(big.Int).Exp(n(3), new(big.Int).Sub(pr, n(1)), pr), pr.ProbablyPrime(20), new(big.Int).Add(pow(2, 127), n(1)).ProbablyPrime(20),
			new(big.Int).Exp(n(2), n(100), n(0)).Cmp(pow(2, 100)) == 0)
		v := new(big.Int).Add(pow(10, 40), n(7))
		s := new(big.Int).Sqrt(v)
		s1 := new(big.Int).Add(s, n(1))
		t := new(big.Int).ModSqrt(n(2), n(7))
		p(s, mul(s, s).Cmp(v) <= 0 && v.Cmp(mul(s1, s1)) < 0, new(big.Int).Mod(mul(t, t), n(7)), big.Jacobi(n(2), n(7)), big.Jacobi(n(3), n(7)))
		txt := pr.Text(62)
		back, ok := new(big.Int).SetString(txt, 62)
		bad := "refused"
		if w, ok := new(big.Int).SetString("12x4", 10); ok {
			bad = w.String()
		}
		neg := new(big.Int).Neg(pr)
		p(txt, ok && back.Cmp(pr) == 0, new(big.Int).SetBytes(neg.Bytes()).Cmp(pr) == 0, bad, neg.String() == neg.Text(10))
		c := new(big.Int).Binomial(50, 25)
		p(c, c.Cmp(new(big.Int).Quo(new(big.Int).MulRange(26, 50), new(big.Int).MulRange(1, 25))) == 0,
			pow(2, 100).BitLen(), pow(2, 100).TrailingZeroBits(), pow(2, 100).Bit(100),
			new(big.Int).Rsh(new(big.Int).Lsh(n(5), 200), 199), neg.Sign(), pr.Cmp(pow(2, 127)))
	})
}

// mathbigratReference is acceptance/mathbigrat.oro's expected output: the same sections in Go's destination-passing form.
func mathbigratReference() []string {
	return lines(func(p func(a ...any)) {
		n := big.NewInt
		pow := func(b, e int64) *big.Int { return new(big.Int).Exp(n(b), n(e), nil) }
		R := func() *big.Rat { return new(big.Rat) }
		u := R().SetFrac(new(big.Int).Mul(n(6), pow(10, 30)), new(big.Int).Mul(n(-4), pow(10, 30)))
		p(u, u.Num(), u.Denom(), u.Cmp(big.NewRat(-3, 2)), R().SetFrac(u.Num(), u.Denom()).Cmp(u))
		x := R().SetFrac(new(big.Int).Add(pow(2, 89), n(1)), pow(3, 40))
		y := R().SetFrac(new(big.Int).Neg(pow(7, 30)), pow(2, 70))
		z := big.NewRat(1, 3)
		p(R().Mul(x, R().Add(y, z)).Cmp(R().Add(R().Mul(x, y), R().Mul(x, z))))
		p(R().Mul(x, R().Inv(x)).RatString())
		p(R().Quo(x, y).Cmp(R().Mul(x, R().Inv(y))))
		p("0 has no inverse")
		h := R()
		for k := int64(1); k <= 30; k++ {
			h.Add(h, big.NewRat(1, k))
		}
		p(h.RatString(), h.FloatString(20), strings.Replace(h.FloatString(20), ".", "", 1))
		cross := 0
		if new(big.Int).Mul(x.Num(), y.Denom()).Cmp(new(big.Int).Mul(y.Num(), x.Denom())) > 0 {
			cross = 1
		}
		p(x.Cmp(y), cross, y.Sign(), y.IsInt(), R().SetInt(pow(10, 30)).IsInt())
		read := func(s string) string {
			if v, ok := R().SetString(s); ok {
				return v.String()
			}
			return "refused"
		}
		p(read("3.125e-2"), read("22/7"), read("-0.75"), read("1/0"), read("1/"))
		n6, e6 := big.NewRat(1, 6).FloatPrec()
		n8, e8 := big.NewRat(1, 8).FloatPrec()
		p(n6, e6, n8, e8, big.NewRat(-1, 1000).FloatString(1), big.NewRat(1, 8).FloatString(2))
		t := R().SetFloat64(0.1)
		back, exact := t.Float64()
		p(t, t.Cmp(big.NewRat(1, 10)), back == 0.1, exact)
		third, whole := z.Float64()
		p(third, whole, "no rational")
		convergents := func(x *big.Rat, k int) {
			y, a, b, a1, b1 := R().Set(x), n(1), n(0), n(0), n(1)
			for i := 0; i < k; i++ {
				c := new(big.Int).Div(y.Num(), y.Denom())
				an := new(big.Int).Add(new(big.Int).Mul(c, a), a1)
				bn := new(big.Int).Add(new(big.Int).Mul(c, b), b1)
				y.Sub(y, R().SetInt(c))
				near := R().Sub(x, R().SetFrac(an, bn))
				near.Abs(near)
				if y.Sign() == 0 {
					p(an, bn, "exact", near.Sign())
					return
				}
				y.Inv(y)
				next := new(big.Int).Add(new(big.Int).Mul(new(big.Int).Div(y.Num(), y.Denom()), bn), b)
				p(an, bn, new(big.Int).Sub(new(big.Int).Mul(an, b), new(big.Int).Mul(a, bn)), near.Cmp(R().SetFrac(n(1), next.Mul(next, bn))) <= 0)
				a, b, a1, b1 = an, bn, a, b
			}
		}
		convergents(R().SetFloat64(math.Pi), 8)
		convergents(big.NewRat(649, 200), 8)
	})
}

// hkdfReference is acceptance/hkdf.oro's expected output: the same sections in Go, its own HKDF through crypto/hmac.
func hkdfReference() []string {
	return lines(func(p func(a ...any)) {
		unhex := func(s string) []byte { b, _ := hex.DecodeString(s); return b }
		ikm, salt, info := unhex("0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b"), unhex("000102030405060708090a0b0c"), unhex("f0f1f2f3f4f5f6f7f8f9")
		prk, _ := hkdf.Extract(sha256.New, ikm, salt)
		okm, _ := hkdf.Expand(sha256.New, prk, string(info), 42)
		key, _ := hkdf.Key(sha256.New, ikm, salt, string(info), 42)
		p(hex.EncodeToString(prk))
		p(hex.EncodeToString(okm), bytes.Equal(okm, key))
		mac := func(k, m []byte) []byte { h := hmac.New(sha256.New, k); h.Write(m); return h.Sum(nil) }
		var out, prev []byte
		for i := byte(1); len(out) < 42; i++ {
			prev = mac(prk, append(append(append([]byte(nil), prev...), info...), i))
			out = append(out, prev...)
		}
		p(bytes.Equal(mac(salt, ikm), prk), bytes.Equal(out[:42], okm))
		short, _ := hkdf.Expand(sha256.New, prk, string(info), 20)
		most, _ := hkdf.Expand(sha256.New, prk, string(info), 255*32)
		over := "accepted"
		if _, err := hkdf.Expand(sha256.New, prk, string(info), 255*32+1); err != nil {
			over = "refused"
		}
		p(bytes.Equal(short, okm[:20]), len(most), over)
		k3, _ := hkdf.Key(sha3.New256, ikm, salt, string(info), 42)
		p3, _ := hkdf.Extract(sha3.New256, ikm, salt)
		e3, _ := hkdf.Expand(sha3.New256, p3, string(info), 42)
		p(hex.EncodeToString(k3), bytes.Equal(k3, e3))
	})
}

// ecdhReference is acceptance/ecdh.oro's expected output: the same sections in Go.
func ecdhReference() []string {
	return lines(func(p func(a ...any)) {
		unhex := func(s string) []byte { b, _ := hex.DecodeString(s); return b }
		key := func(c ecdh.Curve, s string) *ecdh.PrivateKey { k, _ := c.NewPrivateKey(unhex(s)); return k }
		shared := func(k *ecdh.PrivateKey, q *ecdh.PublicKey) string {
			s, err := k.ECDH(q)
			if err != nil {
				return "refused"
			}
			return hex.EncodeToString(s)
		}
		const sa, sb = "77076d0a7318a57d3c16c17251b26645df4c2f87ebc0992ab177fba51db92c2a", "5dab087e624a8a4b79e17f8b83800ee66f3bb1292618b6fd1c2f8b27ff88e0eb"
		x := ecdh.X25519()
		a, b := key(x, sa), key(x, sb)
		p(hex.EncodeToString(a.PublicKey().Bytes()), hex.EncodeToString(b.PublicKey().Bytes()))
		p(shared(a, b.PublicKey()), shared(b, a.PublicKey()) == shared(a, b.PublicKey()))
		short := "no point"
		if _, err := x.NewPublicKey(bytes.Repeat([]byte{9}, 31)); err == nil {
			short = "a point"
		}
		zero := "no point"
		if q, err := x.NewPublicKey(make([]byte, 32)); err == nil {
			zero = shared(a, q)
		}
		p(short, zero)
		c, d := key(ecdh.P256(), sa), key(ecdh.P256(), sb)
		p(shared(c, d.PublicKey()) == shared(d, c.PublicKey()), len(c.PublicKey().Bytes()), bytes.Equal(c.Bytes(), unhex(sa)))
	})
}

// ed25519Reference is acceptance/ed25519.oro's expected output: the same sections in Go.
func ed25519Reference() []string {
	return lines(func(p func(a ...any)) {
		seed, _ := hex.DecodeString("9d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60")
		priv := ed25519.NewKeyFromSeed(seed)
		pub := ed25519.PublicKey(priv[32:])
		sig := ed25519.Sign(priv, nil)
		p(bytes.Equal(priv[:32], seed), hex.EncodeToString(pub), hex.EncodeToString(sig), ed25519.Verify(pub, nil, sig))
		bent := bytes.Clone(sig)
		bent[10] ^= 1
		p(ed25519.Verify(pub, []byte("another message"), sig), ed25519.Verify(pub, nil, bent),
			bytes.Equal(ed25519.Sign(priv, []byte("m")), ed25519.Sign(priv, []byte("m"))),
			ed25519.Verify(pub, []byte("m"), ed25519.Sign(priv, []byte("m"))))
	})
}

// zipReference is acceptance/zip.oro's expected output: the same sections in Go.
func zipReference() []string {
	return lines(func(p func(a ...any)) {
		text := []byte("an entry of text, compressed by deflate")
		run := make([]byte, 4000)
		for j := range run {
			run[j] = byte(65 + j%3)
		}
		var sink bytes.Buffer
		w := zip.NewWriter(&sink)
		for _, e := range []struct {
			n string
			c []byte
		}{{"a.txt", text}, {"b/c.txt", run}, {"empty", nil}} {
			f, err := w.Create(e.n)
			if err != nil {
				p("create", "err")
				continue
			}
			f.Write(e.c)
		}
		w.SetComment("an archive")
		w.Close()
		data := bytes.Clone(sink.Bytes())
		reads := func(r *zip.Reader, name string, c []byte) bool {
			f, err := r.Open(name)
			if err != nil {
				return false
			}
			got, err := io.ReadAll(f)
			return err == nil && bytes.Equal(got, c)
		}
		if r, err := zip.NewReader(bytes.NewReader(data), int64(len(data))); err == nil {
			p(reads(r, "a.txt", text), reads(r, "b/c.txt", run), reads(r, "empty", nil), r.Comment)
			if _, err := r.Open("never"); err != nil {
				p("missing refused")
			} else {
				p("opened")
			}
		} else {
			p("reader", "err")
		}
		bent := bytes.Clone(data)
		bent[40] ^= 1
		if r, err := zip.NewReader(bytes.NewReader(bent), int64(len(bent))); err == nil {
			p(len(data) > 100, reads(r, "a.txt", text), reads(r, "b/c.txt", run))
		} else {
			p("reader", "err")
		}
	})
}

// multipartReference is acceptance/multipart.oro's expected output: the same sections in Go.
func multipartReference() []string {
	return lines(func(p func(a ...any)) {
		say := func(err error) string {
			if err != nil {
				return "err"
			}
			return "ok"
		}
		next := func(r *multipart.Reader, name, as, value string) bool {
			q, err := r.NextPart()
			if err != nil {
				return false
			}
			got, err := io.ReadAll(q)
			return err == nil && q.FormName() == name && q.FileName() == as && string(got) == value
		}
		end := func(r *multipart.Reader) string {
			switch _, err := r.NextPart(); err {
			case nil:
				return "part"
			case io.EOF:
				return "EOF"
			}
			return "err"
		}
		var s bytes.Buffer
		w := multipart.NewWriter(&s)
		p(say(w.SetBoundary("next part")), w.FormDataContentType())
		p(say(w.WriteField("title", "a message")), say(w.SetBoundary("late")))
		f, _ := w.CreateFormFile("doc", "notes.txt")
		n, err := io.WriteString(f, "two\r\nlines\r\n")
		p(n, say(err))
		p(say(w.WriteField("empty", "")), say(w.Close()))
		p(true, s.Len()) // the program's own text is Go's message
		r := multipart.NewReader(&s, "next part")
		p(next(r, "title", "", "a message"), next(r, "doc", "notes.txt", "two\r\nlines\r\n"), next(r, "empty", "", ""), end(r))
		for _, c := range []string{"x--B\r\ny", "x\r\n--By", "x\r\n--C\r\ny", "x\r\n--B\r\ny", "x\r\n--B--\r\ny", "--B\r\ny", "x\r\n--B"} {
			var s bytes.Buffer
			w := multipart.NewWriter(&s)
			w.SetBoundary("B")
			w.WriteField("a", c)
			w.WriteField("b", "z")
			w.Close()
			r := multipart.NewReader(&s, "B")
			one, two := next(r, "a", "", c), next(r, "b", "", "z")
			p(one, two, end(r))
		}
		digits := strings.Repeat("0123456789", 7)
		for _, b := range []string{"aZ09'()+_,-./:=?", "in side", "ends ", "", "a;b", digits, digits + "0"} {
			w := multipart.NewWriter(io.Discard)
			err := w.SetBoundary(b)
			p(say(err), w.Boundary() == b)
		}
	})
}

// paletteReference is acceptance/palette.oro's expected output: Go's palettes against the loops that generated them (gen.go).
func paletteReference() []string {
	return lines(func(p func(a ...any)) {
		web, plan := color.Palette(palette.WebSafe), color.Palette(palette.Plan9)
		ws, wr, ps, pr, hits := 0, 0, 0, 0, 0
		for n, c := range web {
			if c == (color.RGBA{uint8(51 * (n / 36)), uint8(51 * (n / 6 % 6)), uint8(51 * (n % 6)), 255}) {
				ws++
			}
			if web.Index(c) == n {
				wr++
			}
		}
		for r, i := 0, 0; r != 4; r++ {
			for v := 0; v != 4; v, i = v+1, i+16 {
				for g, j := 0, v-r; g != 4; g++ {
					for b := 0; b != 4; b, j = b+1, j+1 {
						want := color.RGBA{uint8(17 * v), uint8(17 * v), uint8(17 * v), 255}
						if d := max(r, g, b); d > 0 {
							top := 17 * (4*d + v)
							want = color.RGBA{uint8(r * top / d), uint8(g * top / d), uint8(b * top / d), 255}
						}
						if plan[i+(j&15)] == want {
							ps++
						}
					}
				}
			}
		}
		for n, c := range plan {
			if plan.Index(c) == n {
				pr++
			}
		}
		for n := range 4096 {
			r, g, b := n/256*17, n/16%16*17, n%16*17
			if web.Index(color.RGBA{uint8(r), uint8(g), uint8(b), 255}) == 36*((r+25)/51)+6*((g+25)/51)+(b+25)/51 {
				hits++
			}
		}
		p(len(web), ws, len(plan), ps)
		p(wr, pr)
		p(hits)
	})
}

// mlkemReference is acceptance/mlkem.oro's expected output: the same sections in Go.
func mlkemReference() []string {
	return lines(func(p func(a ...any)) {
		say := func(err error) string {
			if err != nil {
				return "err"
			}
			return "ok"
		}
		s := make([]byte, 64)
		for j := range s {
			s[j] = byte((j*37 + 5) % 256)
		}
		d, _ := mlkem.NewDecapsulationKey768(s)
		e := d.EncapsulationKey()
		sent, rej := 0, 0
		for n := range 20 {
			key, c := e.Encapsulate()
			if k, err := d.Decapsulate(c); err == nil && bytes.Equal(k, key) {
				sent++
			}
			c[n*53] ^= 1
			want := sha3.SumSHAKE256(append(bytes.Clone(s[32:]), c...), 32)
			if k, err := d.Decapsulate(c); err == nil && bytes.Equal(k, want) && !bytes.Equal(k, key) {
				rej++
			}
		}
		p(sent, rej)
		_, c := e.Encapsulate()
		_, err := d.Decapsulate(c[:len(c)-1])
		p(say(err))
		pk := e.Bytes()
		rho := sha3.Sum512(append(bytes.Clone(s[:32]), 3))
		p(bytes.Equal(d.Bytes(), s), bytes.Equal(pk[1152:], rho[:32]))
		h := sha3.Sum256(pk)
		p(hex.EncodeToString(h[:]))
		q, err := mlkem.NewEncapsulationKey768(pk)
		same := err == nil && bytes.Equal(q.Bytes(), pk)
		bad := bytes.Clone(pk)
		bad[0], bad[1] = 255, bad[1]|15
		_, err = mlkem.NewEncapsulationKey768(bad)
		p(same, say(err))
		d4, _ := mlkem.GenerateKey1024()
		sent = 0
		for range 20 {
			key, c := d4.EncapsulationKey().Encapsulate()
			if k, err := d4.Decapsulate(c); err == nil && bytes.Equal(k, key) {
				sent++
			}
		}
		p(sent)
		_, err = mlkem.NewDecapsulationKey1024(s[:63])
		p(say(err))
	})
}

// ecdsaReference is acceptance/ecdsa.oro's expected output: the same sections in Go, its group by the curves' own methods.
func ecdsaReference() []string {
	return lines(func(p func(a ...any)) {
		for _, c := range []elliptic.Curve{elliptic.P224(), elliptic.P256(), elliptic.P384(), elliptic.P521()} {
			q := c.Params()
			x, y := c.ScalarBaseMult(q.N.Bytes())
			s, t := c.ScalarBaseMult(new(big.Int).Add(q.N, big.NewInt(1)).Bytes())
			p(q.Name, q.BitSize, x.Sign() == 0 && y.Sign() == 0, s.Cmp(q.Gx) == 0 && t.Cmp(q.Gy) == 0)
		}
		hexInt := func(s string) *big.Int { n, _ := new(big.Int).SetString(s, 16); return n }
		d := hexInt("C9AFA9D845BA75166B5C215767B1D6934E50C3DB36E89B127B8A622B120F6721")
		key, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), d.Bytes())
		if err != nil {
			p("err")
			return
		}
		own, _ := key.PublicKey.Bytes()
		x, y := elliptic.P256().ScalarBaseMult(d.Bytes())
		p(bytes.Equal(own, append(append([]byte{4}, x.FillBytes(make([]byte, 32))...), y.FillBytes(make([]byte, 32))...)))
		r := hexInt("EFD48B2AACB6A8FD1140DD9CD45E81D69D2C877B56AAF991C34D0EA84EAF3716")
		s := hexInt("F7CB1C942D657C41D436C7A1B6E29F65F3E900DBB9AFF4064DC4AB2F843ACDA8")
		p(true, true) // the program's own signature is RFC 6979's
		h, o := sha256.Sum256([]byte("sample")), sha256.Sum256([]byte("another"))
		is, not := ecdsa.Verify(&key.PublicKey, h[:], r, s), ecdsa.Verify(&key.PublicKey, o[:], r, s)
		p(is, is, not, not)
		t := new(big.Int).Sub(elliptic.P256().Params().N, s)
		twin := ecdsa.Verify(&key.PublicKey, h[:], r, t)
		p(t.Cmp(s) != 0, twin, twin)
		p(5) // Go's signatures verified by the program and the program's by Go
	})
}

// rsaReference is acceptance/rsa.oro's expected output: the same laws of a key of Go's own, its powers math/big's, its paddings the package's.
func rsaReference() []string {
	return lines(func(p func(a ...any)) {
		key, err := rsa.GenerateKey(crand.Reader, 2048)
		if err != nil {
			p("err")
			return
		}
		one := big.NewInt(1)
		n, e, d := key.N, big.NewInt(int64(key.E)), key.D
		P, q := key.Primes[0], key.Primes[1]
		p1, q1 := new(big.Int).Sub(P, one), new(big.Int).Sub(q, one)
		l := new(big.Int).Div(new(big.Int).Mul(p1, q1), new(big.Int).GCD(nil, nil, p1, q1))
		p("key", new(big.Int).Mul(P, q).Cmp(n) == 0, new(big.Int).Mod(new(big.Int).Mul(e, d), l).Cmp(one) == 0, key.Size())
		pow := func(x, k *big.Int) *big.Int { return new(big.Int).Exp(x, k, n) }
		at := func(s string, k uint, c int64) *big.Int {
			h := sha256.Sum256([]byte(s))
			x := new(big.Int).SetBytes(h[:])
			return x.Add(x.Lsh(x, k), big.NewInt(c))
		}
		x, y := at("x", 1700, 12345), at("y", 900, 6789)
		s := pow(x, d)
		a, b := new(big.Int).Exp(x, new(big.Int).Mod(d, p1), P), new(big.Int).Exp(x, new(big.Int).Mod(d, q1), q)
		t := new(big.Int).Mul(new(big.Int).Sub(a, b), new(big.Int).ModInverse(q, P))
		t.Add(b, new(big.Int).Mul(q, t.Mod(t, P)))
		p("inverse", pow(pow(x, e), d).Cmp(x) == 0, pow(s, e).Cmp(x) == 0, t.Cmp(s) == 0)
		mul := func(x, y *big.Int) *big.Int { return new(big.Int).Mod(new(big.Int).Mul(x, y), n) }
		h, o := sha256.Sum256([]byte("a message")), sha256.Sum256([]byte("another"))
		f, _ := rsa.SignPKCS1v15(nil, key, crypto.SHA256, h[:])
		g, _ := rsa.SignPKCS1v15(nil, key, crypto.SHA256, o[:])
		F, G := new(big.Int).SetBytes(f), new(big.Int).SetBytes(g)
		good := func(err error) bool { return err == nil }
		p("product", pow(mul(x, y), e).Cmp(mul(pow(x, e), pow(y, e))) == 0, pow(mul(F, G), e).Cmp(mul(pow(F, e), pow(G, e))) == 0,
			good(rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, h[:], mul(F, G).FillBytes(make([]byte, 256)))))
		p("pkcs1", true, true, good(rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, h[:], f)), good(rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, o[:], f)))
		w, _ := rsa.SignPSS(crand.Reader, key, crypto.SHA256, h[:], &rsa.PSSOptions{SaltLength: 32})
		is, not := good(rsa.VerifyPSS(&key.PublicKey, crypto.SHA256, h[:], w, &rsa.PSSOptions{SaltLength: 32})), good(rsa.VerifyPSS(&key.PublicKey, crypto.SHA256, o[:], w, &rsa.PSSOptions{SaltLength: 32}))
		p("pss", is, not, is, not)
		u, _ := rsa.EncryptPKCS1v15(crand.Reader, &key.PublicKey, []byte("meet me at noon"))
		v, err := rsa.DecryptPKCS1v15(nil, key, u)
		p("secret", err == nil && string(v) == "meet me at noon", true)
	})
}

// tarReference is acceptance/tar.oro's expected output: the same sections in Go.
func tarReference() []string {
	return lines(func(p func(a ...any)) {
		text := []byte("an entry of text")
		run := make([]byte, 1000)
		for j := range run {
			run[j] = byte((7*j + 3) % 251)
		}
		add := func(w *tar.Writer, name string, mode int64, c []byte) {
			if err := w.WriteHeader(&tar.Header{Name: name, Mode: mode, Size: int64(len(c))}); err != nil {
				p("header", "err")
				return
			}
			if _, err := w.Write(c); err != nil {
				p("write", "err")
			}
		}
		next := func(r *tar.Reader, name string, mode int64, c []byte) bool {
			h, err := r.Next()
			if err != nil {
				return false
			}
			got, err := io.ReadAll(r)
			return err == nil && h.Name == name && h.Mode == mode && h.Size == int64(len(c)) && bytes.Equal(got, c)
		}
		how := func(err error) string {
			switch err {
			case nil:
				return "ok"
			case io.EOF:
				return "EOF"
			case tar.ErrHeader:
				return "ErrHeader"
			case tar.ErrWriteTooLong:
				return "ErrWriteTooLong"
			}
			return "err"
		}
		end := func(r *tar.Reader) string {
			if _, err := r.Next(); err != nil {
				return how(err)
			}
			return "entry"
		}
		var sink bytes.Buffer
		w := tar.NewWriter(&sink)
		add(w, "a.txt", 0o644, text)
		add(w, "b/c.bin", 0o755, run)
		add(w, "empty", 0o600, nil)
		w.Close()
		data := bytes.Clone(sink.Bytes())
		// each entry's end: the program's own bytes are the archive's where it prints these
		block := func(n int) int { return 512 + (n+511)/512*512 }
		p1 := block(len(text))
		p2 := p1 + block(len(run))
		p3 := p2 + block(0)
		p(p1, p2, p3, bytes.Equal(data[p3:], make([]byte, len(data)-p3)), len(data))
		r := tar.NewReader(bytes.NewReader(data))
		p(next(r, "a.txt", 0o644, text), next(r, "b/c.bin", 0o755, run), next(r, "empty", 0o600, nil), end(r))
		var s1 bytes.Buffer
		w1 := tar.NewWriter(&s1)
		add(w1, "x", 0o644, text)
		w1.Flush()
		w2 := tar.NewWriter(&s1)
		add(w2, "x", 0o644, run)
		w2.Close()
		q := tar.NewReader(&s1)
		p(next(q, "x", 0o644, text), next(q, "x", 0o644, run), end(q))
		bent := bytes.Clone(data)
		bent[3] ^= 1
		p(end(tar.NewReader(bytes.NewReader(bent))))
		w3 := tar.NewWriter(io.Discard)
		w3.WriteHeader(&tar.Header{Name: "y", Mode: 0o644, Size: 4})
		m, err := w3.Write(text)
		p(m, how(err))
		w4 := tar.NewWriter(io.Discard)
		w4.WriteHeader(&tar.Header{Name: "y", Mode: 0o644, Size: 4})
		p(how(w4.Close()))
	})
}

// netipReference is acceptance/netip.oro's expected output: the same sections in Go.
func netipReference() []string {
	return lines(func(p func(a ...any)) {
		ival := func(a netip.Addr) int {
			r := a.As4()
			return int(r[0])<<24 | int(r[1])<<16 | int(r[2])<<8 | int(r[3])
		}
		addrOf := func(n int) netip.Addr {
			return netip.AddrFrom4([4]byte{byte(n >> 24), byte(n >> 16), byte(n >> 8), byte(n)})
		}
		back := 0
		for i := range 256 {
			b := [4]byte{byte(i), byte(i * 7 % 256), byte(i * 13 % 256), byte(i * 29 % 256)}
			if netip.AddrFrom4(b).As4() == b {
				back++
			}
		}
		p(back)
		succ := 0
		for i := range 512 {
			n := i * 8388593 % 4294967295
			a := addrOf(n)
			if ival(a.Next()) == n+1 && a.Next().Prev().Compare(a) == 0 && a.Less(a.Next()) {
				succ++
			}
		}
		p(succ, netip.AddrFrom4([4]byte{10, 0, 0, 255}).Next().String())
		base := 10<<24 | 1<<16 | 2<<8
		pf := netip.PrefixFrom(netip.AddrFrom4([4]byte{10, 1, 2, 3}), 24).Masked()
		inside := 0
		for n := base - 56; n <= base+311; n++ {
			if pf.Contains(addrOf(n)) {
				inside++
			}
		}
		p(inside, pf.String(), pf.Bits())
		p16 := netip.PrefixFrom(netip.AddrFrom4([4]byte{10, 1, 2, 3}), 16).Masked()
		q := netip.PrefixFrom(netip.AddrFrom4([4]byte{10, 1, 3, 0}), 24).Masked()
		p(p16.Contains(pf.Addr()), p16.Overlaps(pf), pf.Overlaps(p16), pf.Overlaps(q), p16.Contains(q.Addr()))
	})
}

// netip6Reference is acceptance/netip6.oro's expected output: the same sections in Go, an address's integer a *big.Int.
func netip6Reference() []string {
	return lines(func(p func(a ...any)) {
		pow := func(e uint) *big.Int { return new(big.Int).Lsh(big.NewInt(1), e) }
		addr := func(n *big.Int) netip.Addr {
			var b [16]byte
			n.FillBytes(b[:])
			return netip.AddrFrom16(b)
		}
		num := func(a netip.Addr) *big.Int { b := a.As16(); return new(big.Int).SetBytes(b[:]) }
		at := func(v int64, e uint) netip.Addr { return addr(new(big.Int).Lsh(big.NewInt(v), e)) }
		one := big.NewInt(1)
		mix := new(big.Int).Mul(new(big.Int).Add(pow(64), one), new(big.Int).SetUint64(0x9E3779B97F4A7C15))
		last := new(big.Int).Sub(pow(128), one)
		same := 0
		for i := range 200 {
			n := new(big.Int).Mul(big.NewInt(int64(i)), mix)
			a := addr(n.Mod(n, last))
			if num(a).Cmp(n) == 0 && num(a.Next()).Cmp(new(big.Int).Add(n, one)) == 0 && a.Next().Prev() == a {
				same++
			}
		}
		top := addr(last).Next()
		p(same, addr(new(big.Int).Sub(pow(64), one)).Next(), top.IsValid(), top.BitLen(), addr(new(big.Int)).BitLen())
		parsed := func(s string) string {
			if a, err := netip.ParseAddr(s); err == nil {
				return a.String()
			}
			return "no address"
		}
		agree := 0
		for m := range 256 {
			var b [16]byte
			for i := range 8 {
				if m>>i&1 == 1 {
					v := (m*259+i*4099)%65535 + 1
					b[2*i], b[2*i+1] = byte(v>>8), byte(v)
				}
			}
			if a := netip.AddrFrom16(b); parsed(a.String()) == a.String() {
				agree++
			}
		}
		p(agree, parsed("2001:DB8:0:0:1:0:0:1"), parsed("0:0:0:0:0:0:0:0"), parsed("1::2::3"), parsed("::ffff:c000:0201"), netip.IPv6Loopback().StringExpanded())
		v4 := netip.AddrFrom4([4]byte{192, 0, 2, 1})
		emb := netip.AddrFrom16(v4.As16())
		p(emb.Is4In6() && emb.As4() == v4.As4() && emb.Unmap().As4() == v4.As4(), emb.Unmap().Compare(v4), emb.Compare(v4), v4.Is4In6(), num(v4).Cmp(num(emb)) == 0)
		in := func(q string, a netip.Addr) bool { return netip.MustParsePrefix(q).Contains(a) }
		classes := 0
		for i := range 256 {
			a := netip.AddrFrom16([16]byte{byte(i), byte(i * 37), 15: 1})
			if a.IsMulticast() == in("ff00::/8", a) && a.IsPrivate() == in("fc00::/7", a) && a.IsLinkLocalUnicast() == in("fe80::/10", a) && a.IsLoopback() == in("::1/128", a) {
				classes++
			}
		}
		p(classes, at(1, 0).IsLoopback(), at(0xfd, 120).IsPrivate(), at(0, 0).IsUnspecified(), at(0x2001, 112).IsGlobalUnicast())
		base := new(big.Int).Add(new(big.Int).Lsh(big.NewInt(0x20010db8), 96), new(big.Int).Lsh(big.NewInt(0x1234567), 40))
		q, _ := addr(base).Prefix(61)
		lo := num(q.Addr())
		hi := new(big.Int).Sub(new(big.Int).Add(lo, pow(67)), one)
		p(q, new(big.Int).Mod(lo, pow(67)).Sign() == 0, q.Contains(addr(lo)), q.Contains(addr(hi)), q.Contains(addr(new(big.Int).Sub(lo, one))), q.Contains(addr(new(big.Int).Add(hi, one))), q.IsSingleIP())
		plain := netip.MustParseAddr("fe80::1")
		z := plain.WithZone("eth0")
		p(z, z.Zone(), netip.PrefixFrom(z, 64), netip.PrefixFrom(z, 129).IsValid(), z.Compare(plain))
		e := netip.AddrPortFrom(netip.IPv6Loopback(), 8080)
		f, _ := netip.ParseAddrPort(e.String())
		_, five := netip.AddrFromSlice([]byte{1, 2, 3, 4, 5})
		p(e, e.Port(), e.Compare(f), five, len(e.Addr().AsSlice()))
	})
}

// listReference is acceptance/list.oro's expected output: the same sections in Go.
func listReference() []string {
	return lines(func(p func(a ...any)) {
		label := func(e *list.Element) int {
			if k, ok := e.Value.(int); ok {
				return k
			}
			return -1
		}
		forward := func(l *list.List, want []int) bool {
			i := 0
			for e := l.Front(); e != nil; e = e.Next() {
				if i >= len(want) || label(e) != want[i] {
					return false
				}
				i++
			}
			return i == len(want)
		}
		backward := func(l *list.List, want []int) bool {
			i := 0
			for e := l.Back(); e != nil; e = e.Prev() {
				if i >= len(want) || label(e) != want[len(want)-1-i] {
					return false
				}
				i++
			}
			return i == len(want)
		}
		pushed := func(n int, front bool) *list.List {
			l := list.New()
			for i := range n {
				if front {
					l.PushFront(i)
				} else {
					l.PushBack(i)
				}
			}
			return l
		}
		a, b := pushed(5, false), pushed(5, true)
		p(forward(a, []int{0, 1, 2, 3, 4}), backward(a, []int{0, 1, 2, 3, 4}), forward(b, []int{4, 3, 2, 1, 0}), a.Len())
		c, d := pushed(3, false), list.New()
		d.PushBack(3)
		d.PushBack(4)
		c.PushBackList(d)
		p(forward(c, []int{0, 1, 2, 3, 4}), c.Len(), forward(d, []int{3, 4}))
		q := list.New()
		q.PushBack(0)
		q.PushBack(1)
		two := q.PushBack(2)
		three := q.PushBack(3)
		q.PushBack(4)
		q.MoveToFront(three)
		moved := forward(q, []int{3, 0, 1, 2, 4})
		gone := -1
		if k, ok := q.Remove(q.Front()).(int); ok {
			gone = k
		}
		removed := forward(q, []int{0, 1, 2, 4})
		q.InsertBefore(9, two)
		p(moved, gone, removed, forward(q, []int{0, 1, 9, 2, 4}))
	})
}

// ringReference is acceptance/ring.oro's expected output: the same sections in Go.
func ringReference() []string {
	return lines(func(p func(a ...any)) {
		r := ring.New(7)
		cur := r
		for i := range 7 {
			cur.Value = i
			cur = cur.Next()
		}
		pos := func(e *ring.Ring) int {
			if k, ok := e.Value.(int); ok {
				return k
			}
			return -1
		}
		acts := 0
		for i := range 196 {
			if pos(r.Move(i/14).Move(i%14)) == (i/14+i%14)%7 {
				acts++
			}
		}
		p(acts, pos(r.Move(7)), pos(r.Prev()) == pos(r.Move(-1)), pos(r.Next()), r.Len())
		s := ring.New(3)
		r.Link(s)
		joined := r.Len()
		out := r.Unlink(3)
		p(joined, out.Len(), r.Len())
	})
}

// pemReference is acceptance/pem.oro's expected output: the same sections in Go.
func pemReference() []string {
	return lines(func(p func(a ...any)) {
		payload := func(k int) []byte {
			b := make([]byte, 100)
			for j := range b {
				b[j] = byte((k + 3*j) % 256)
			}
			return b
		}
		e := pem.EncodeToMemory(&pem.Block{Type: "MESSAGE", Bytes: payload(1)})
		if q, rest := pem.Decode(e); q != nil {
			p(q.Type, bytes.Equal(q.Bytes, payload(1)), len(rest))
		} else {
			p("none")
		}
		var w bytes.Buffer
		pem.Encode(&w, &pem.Block{Type: "ONE", Bytes: payload(2)})
		pem.Encode(&w, &pem.Block{Type: "TWO", Bytes: payload(3)})
		two := pem.EncodeToMemory(&pem.Block{Type: "TWO", Bytes: payload(3)})
		if q1, rest1 := pem.Decode(bytes.Clone(w.Bytes())); q1 != nil {
			p(q1.Type, bytes.Equal(q1.Bytes, payload(2)), bytes.Equal(rest1, two))
			if q2, rest2 := pem.Decode(rest1); q2 != nil {
				p(q2.Type, bytes.Equal(q2.Bytes, payload(3)), len(rest2))
			} else {
				p("none")
			}
		} else {
			p("none")
		}
		top := 0
		for _, line := range bytes.Split(pem.EncodeToMemory(&pem.Block{Type: "X", Bytes: payload(4)}), []byte{10}) {
			top = max(top, len(line))
		}
		p(top)
		junk := []byte("no block here")
		if q3, rest3 := pem.Decode([]byte("no block here")); q3 != nil {
			p("some")
		} else {
			p("none", bytes.Equal(rest3, junk))
		}
	})
}

// suffixarrayReference is acceptance/suffixarray.oro's expected output: the same sections in Go.
func suffixarrayReference() []string {
	return lines(func(p func(a ...any)) {
		t := []byte("banana bandana")
		x := suffixarray.New([]byte("banana bandana"))
		count := func(pat []byte) int {
			k := 0
			for i := 0; i+len(pat) <= len(t); i++ {
				if bytes.Equal(t[i:i+len(pat)], pat) {
					k++
				}
			}
			return k
		}
		law := func(x *suffixarray.Index, pat []byte) {
			l := x.Lookup(pat, -1)
			sort.Ints(l)
			ok, prev := true, -1
			for _, v := range l {
				ok = ok && v > prev && v+len(pat) <= len(t) && bytes.Equal(t[v:v+len(pat)], pat)
				prev = v
			}
			p(len(l), count(pat), ok)
		}
		for _, pat := range []string{"an", "ana", "band", "a", "x"} {
			law(x, []byte(pat))
		}
		p(len(x.Lookup([]byte("a"), 0)), len(x.Lookup([]byte("a"), 1)) <= 1)
		p(bytes.Equal(x.Bytes(), t))
		b := bytes.NewBufferString("")
		x.Write(b)
		y := new(suffixarray.Index)
		y.Read(b)
		law(y, []byte("an"))
	})
}

// cipherReference is acceptance/cipher.oro's expected output: the same sections in Go.
func cipherReference() []string {
	return lines(func(p func(a ...any)) {
		key, pt := make([]byte, 16), make([]byte, 16)
		for k := range 16 {
			key[k], pt[k] = byte(k), byte(17*k)
		}
		b, err := aes.NewCipher(key)
		if err != nil {
			p("a key of 16 bytes")
			return
		}
		ct, back := make([]byte, 16), make([]byte, 16)
		b.Encrypt(ct, pt)
		b.Decrypt(back, ct)
		p(b.BlockSize(), hex.EncodeToString(ct), bytes.Equal(back, pt))
		for _, n := range []int{15, 16, 24, 32, 33} {
			if _, err := aes.NewCipher(make([]byte, n)); err != nil {
				p(n, err)
			} else {
				p(n, "ok")
			}
		}
		a, err := cipher.NewGCM(b)
		if err != nil {
			p("a block of 16 bytes")
			return
		}
		v := make([]byte, 12)
		for k := range 12 {
			v[k] = byte(7 * k)
		}
		msg, ad := []byte("attack at dawn"), []byte("header")
		c := a.Seal(nil, v, msg, ad)
		p(a.NonceSize(), a.Overhead(), len(msg), len(c), hex.EncodeToString(c))
		if q, err := a.Open(nil, v, c, ad); err != nil {
			p(err)
		} else {
			p("opened", bytes.Equal(q, msg))
		}
		bent := bytes.Clone(c)
		bent[0]++
		for _, t := range [][2][]byte{{bent, ad}, {c, []byte("footer")}} {
			if _, err := a.Open(nil, v, t[0], t[1]); err != nil {
				p(err)
			} else {
				p("forged")
			}
		}
		iv := make([]byte, 16)
		for k := range 16 {
			iv[k] = byte(255 - k)
		}
		s := []byte("a stream of any length")
		x, y := make([]byte, len(s)), make([]byte, len(s))
		cipher.NewCTR(b, iv).XORKeyStream(x, s)
		cipher.NewCTR(b, iv).XORKeyStream(y, x)
		p(hex.EncodeToString(x), bytes.Equal(y, s))
		// cbc: Go's modes against the fold written from Encrypt alone
		civ, p4 := make([]byte, 16), make([]byte, 64)
		for k := range 16 {
			civ[k] = byte(3 * k)
		}
		for k := range 64 {
			p4[k] = byte((7*k + 1) % 256)
		}
		cc := make([]byte, 64)
		cipher.NewCBCEncrypter(b, civ).CryptBlocks(cc, p4)
		o, prev := make([]byte, 64), civ
		for i := range 4 {
			xb := make([]byte, 16)
			for k := range 16 {
				xb[k] = p4[16*i+k] ^ prev[k]
			}
			b.Encrypt(o[16*i:16*i+16], xb)
			prev = o[16*i : 16*i+16]
		}
		cq := make([]byte, 64)
		cipher.NewCBCDecrypter(b, civ).CryptBlocks(cq, cc)
		halves := cipher.NewCBCEncrypter(b, civ)
		h1, h2 := make([]byte, 32), make([]byte, 32)
		halves.CryptBlocks(h1, p4[:32])
		halves.CryptBlocks(h2, p4[32:])
		p(hex.EncodeToString(cc), bytes.Equal(o, cc), bytes.Equal(cq, p4), hex.EncodeToString(h1)+hex.EncodeToString(h2) == hex.EncodeToString(cc))
		cbent := bytes.Clone(cc)
		cbent[19] ^= 64
		cr := make([]byte, 64)
		cipher.NewCBCDecrypter(b, civ).CryptBlocks(cr, cbent)
		flip := bytes.Clone(p4[32:48])
		flip[3] ^= 64
		p(bytes.Equal(cr[:16], p4[:16]), !bytes.Equal(cr[16:32], p4[16:32]), bytes.Equal(cr[32:48], flip), bytes.Equal(cr[48:], p4[48:]))
		// counter: CTR's keystream against E of the counter blocks
		iv2 := make([]byte, 16)
		for k := range 16 {
			if k >= 14 {
				iv2[k] = 255
			} else {
				iv2[k] = byte(k)
			}
		}
		counter := func(i int) []byte {
			out, carry := make([]byte, 16), i
			for k := 15; k >= 0; k-- {
				t := int(iv2[k]) + carry
				out[k], carry = byte(t%256), t/256
			}
			return out
		}
		cmsg := []byte("forty bytes of a message, not a block's")
		xs := make([]byte, len(cmsg))
		cipher.NewCTR(b, iv2).XORKeyStream(xs, cmsg)
		csame := true
		for j := range cmsg {
			ks := make([]byte, 16)
			b.Encrypt(ks, counter(j/16))
			csame = csame && xs[j] == cmsg[j]^ks[j%16]
		}
		p(len(cmsg), hex.EncodeToString(counter(1)), csame)
		key, nonce := make([]byte, 32), make([]byte, 12)
		kn, _ := crand.Read(key)
		vn, _ := crand.Read(nonce)
		kb, err := aes.NewCipher(key)
		if err != nil {
			p("a key of 32 bytes")
			return
		}
		g, err := cipher.NewGCM(kb)
		if err != nil {
			p("a block of 16 bytes")
			return
		}
		m := []byte("no one chose these")
		sealed := g.Seal(nil, nonce, m, m)
		p(kn, vn, len(sealed)-len(m))
		if q, err := g.Open(nil, nonce, sealed, m); err != nil {
			p(err)
		} else {
			p("opened", bytes.Equal(q, m))
		}
		t := crand.Text()
		p(len(t) >= 26, t != crand.Text())
	})
}
