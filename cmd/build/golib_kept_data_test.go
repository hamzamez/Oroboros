//go:build go1.27

package build

import (
	"archive/zip"
	"bytes"
	"compress/bzip2"
	"encoding"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"encoding/json/jsontext"
	json2 "encoding/json/v2"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// bzipped is "bzip2 " twenty times and a line's end by libbz2, since Go has no writer of it.
const bzipped = "425a68393141592653599aa8c9fc00001e5980001040001000102040102000310c0052a069ad93c4dd1cc261309f1772453850909aa8c9fc"

// anArchive is one entry a method, each content as it is given, compressed already.
func anArchive(t *testing.T, entries []zip.FileHeader, contents [][]byte) string {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for i, h := range entries {
		h.CompressedSize64 = uint64(len(contents[i]))
		w, err := z.CreateRaw(&h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(contents[i]); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(t.TempDir(), "a.zip")
	if err := errors.Join(z.Close(), os.WriteFile(file, b.Bytes(), 0o644)); err != nil {
		t.Fatal(err)
	}
	return file
}

func bzip2Entry(t *testing.T, name string) (zip.FileHeader, []byte) {
	t.Helper()
	raw, err := hex.DecodeString(bzipped)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Repeat("bzip2 ", 20) + "\n"
	return zip.FileHeader{Name: name, Method: 12, CRC32: crc32.ChecksumIEEE([]byte(text)), UncompressedSize64: uint64(len(text))}, raw
}

// THE FUNCTIONS A PROGRAM GIVES json/v2 AND archive/zip, each called later by the host, and the names beside them, against Go's own. No other test of the package registers a zip method.
func TestKeptDataFunctionsAreGos(t *testing.T) {
	h, raw := bzip2Entry(t, "b")
	file := anArchive(t, []zip.FileHeader{h, {Name: "n", Method: 99, CRC32: crc32.ChecksumIEEE([]byte("mine")), UncompressedSize64: 4}}, [][]byte{raw, []byte("??")})
	got := golibEncoding(t, "testdata/golib-data/kept.oro")("", file)

	var o strings.Builder
	p := func(a ...any) { fmt.Fprintln(&o, a...) }
	said := func(b []byte, e error) {
		if e != nil {
			p(e)
		} else {
			p(string(b))
		}
	}
	ended := func(e error) {
		if e != nil {
			p(e)
		} else {
			p("ok")
		}
	}
	texts := json2.MarshalToFunc(func(enc *jsontext.Encoder, v any) error {
		if s, ok := v.(fmt.Stringer); ok {
			return enc.WriteToken(jsontext.String(s.String()))
		}
		return errors.ErrUnsupported
	})
	never := json2.MarshalToFunc(func(*jsontext.Encoder, any) error { return errors.New("not here") })
	home, err := url.Parse("http://a.example/b?c=d")
	if err != nil {
		t.Fatal(err)
	}
	f := map[string]any{"home": home, "wait": int(time.Second), "n": 5}
	said(json2.Marshal(f, json2.Deterministic(true), json.FormatDurationAsNano(true)))
	said(json2.Marshal(f, json2.Deterministic(true), json2.WithMarshalers(texts)))
	said(json2.Marshal(f, json2.WithMarshalers(json2.JoinMarshalers(texts, never))))
	said(json2.Marshal(5, json2.WithMarshalers(json2.JoinMarshalers())))
	byToken := json2.UnmarshalFromFunc(func(dec *jsontext.Decoder, v any) error {
		u, ok := v.(encoding.BinaryUnmarshaler)
		if !ok {
			return errors.ErrUnsupported
		}
		k, err := dec.ReadToken()
		if err != nil {
			return err
		}
		return u.UnmarshalBinary([]byte(k.String()))
	})
	var u *url.URL
	ended(json2.Unmarshal([]byte(`"http://b.example/x"`), &u, json2.WithUnmarshalers(byToken)))
	p(u.Host, u.Path)
	ended(json2.Unmarshal([]byte(`"http://b.example/x"`), &u, json2.WithUnmarshalers(json2.JoinUnmarshalers(byToken, byToken))))
	p(u)
	var n int
	ended(json2.Unmarshal([]byte("7"), &n, json2.WithUnmarshalers(byToken)))
	p(n)

	d := jsontext.NewDecoder(strings.NewReader("12.50 true"))
	x := json.Number("1")
	ended(x.UnmarshalJSONFrom(d))
	p(x)
	ended(x.UnmarshalJSONFrom(d))

	n, bad := strconv.Atoi("x1")
	var it *strconv.NumError
	found := errors.As(bad, &it)
	p(found, it.Num, n)
	var no *url.Error
	p(errors.As(bad, &no))

	b := []byte{7}
	b, err = binary.Append(b, binary.BigEndian, uint16(258))
	ended(err)
	b, err = binary.Append(b, binary.LittleEndian, int32(-2))
	ended(err)
	p(hex.EncodeToString(b))
	k, err := binary.Encode(b, binary.LittleEndian, uint16(258))
	if err != nil {
		t.Fatal(err)
	}
	p(k)
	p(hex.EncodeToString(b))
	k, err = binary.Encode(b, binary.LittleEndian, 5)
	p(k, err)
	var small uint16
	k, err = binary.Decode([]byte{1, 2, 3}, binary.BigEndian, &small)
	p(small)
	if err != nil {
		t.Fatal(err)
	}
	p(k)
	var large uint64
	_, err = binary.Decode([]byte{1, 2, 3}, binary.BigEndian, &large)
	p(large)
	p(err)
	b, err = binary.Append(b, binary.BigEndian, 5)
	ended(err)
	p(len(b))

	z, err := zip.OpenReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	each := func() {
		for _, e := range z.File {
			c, err := e.Open()
			if err != nil {
				p(err)
				continue
			}
			b, err := io.ReadAll(c)
			p(hex.EncodeToString(b))
			ended(err)
			ended(c.Close())
		}
	}
	z.RegisterDecompressor(12, func(r io.Reader) io.ReadCloser { return io.NopCloser(bzip2.NewReader(r)) })
	each()
	z.RegisterDecompressor(12, func(r io.Reader) io.ReadCloser { return io.NopCloser(io.LimitReader(r, 3)) })
	z.RegisterDecompressor(99, func(r io.Reader) io.ReadCloser { return io.NopCloser(strings.NewReader("mine")) })
	each()
	one := strings.NewReplacer("json: cannot ", "json: unable to ").Replace // Go draws which of the two it says, once a process (errorModalVerb)
	sameLines(t, one(got), one(o.String()))
	// the comparison is of something: the two methods' contents, read by the program's functions
	for _, want := range []string{hex.EncodeToString([]byte("bzip2 bzip2 ")), hex.EncodeToString([]byte("mine")), zip.ErrAlgorithm.Error(), io.ErrUnexpectedEOF.Error()} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
}

// examples/os/zipcat.oro READS A METHOD GO HAS NOT, bzip2, by a function of its own, and the later of two entries of one name.
func TestZipcatReadsBzip2(t *testing.T) {
	t.Parallel()
	prog := golibEncoding(t, "../../examples/os/zipcat.oro")
	stored := func(name, text string) (zip.FileHeader, []byte) {
		return zip.FileHeader{Name: name, CRC32: crc32.ChecksumIEEE([]byte(text)), UncompressedSize64: uint64(len(text))}, []byte(text)
	}
	h1, c1 := stored("a", "old\n")
	h2, c2 := bzip2Entry(t, "b")
	h3, c3 := stored("a", "new\n")
	h4, c4 := stored("broken", "sound\n")
	h4.CRC32++
	h5, c5 := stored("other", "x")
	h5.Method = 14
	file := anArchive(t, []zip.FileHeader{h1, h2, h3, h4, h5}, [][]byte{c1, c2, c3, c4, c5})
	text := strings.Repeat("bzip2 ", 20) + "\n"
	for _, c := range []struct{ args, says string }{
		{"a b a", "new\n" + text + "new\n"},
		{"b nothing", text + "zipcat: nothing not in the archive\nexit status 1\n"},
		{"broken other b", "sound\nzipcat: broken zip: checksum error\nzipcat: other zip: unsupported compression algorithm\n" + text + "exit status 1\n"},
		{"", "usage: zipcat ARCHIVE NAME...\nexit status 2\n"},
	} {
		if got := prog("", append([]string{file}, strings.Fields(c.args)...)...); got != c.says {
			t.Errorf("%s: got\n%swant\n%s", c.args, got, c.says)
		}
	}
	if got := prog("", file+"x", "a"); !strings.HasPrefix(got, "zipcat: the archive: ") || !strings.HasSuffix(got, "exit status 2\n") {
		t.Errorf("no archive: %s", got)
	}
}
