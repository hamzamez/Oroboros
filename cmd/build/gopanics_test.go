package build

import (
	"strings"
	"testing"
)

// WHAT GO ANSWERS NIL OF, OR PANICS ON, targets/go SAYS: a nil is none or an error, a panic's condition is a `where`, a new object is not pure, and what Go accepts is
// accepted. One program goes through those that are accepted, and each of the others is refused, for its reason.
func TestGosNilsAndPanicsAreSaid(t *testing.T) {
	t.Parallel()
	const uses = `use go
use go/archive/zip
use go/archive/zip/FileHeader
use go/bytes
use go/bytes/Buffer
use go/container/list
use go/container/list/List
use go/encoding/base32
use go/encoding/base32/Encoding as e32
use go/encoding/base64
use go/encoding/base64/Encoding as e64
use go/encoding/json/jsontext
use go/encoding/json/jsontext/Decoder
use go/encoding/json/jsontext/Token
use go/encoding/json/jsontext/Value
use go/errors
use go/fmt
use go/image
use go/image/Config
use go/image/Image as picture
use go/image/color
use go/io
use go/math
use go/math/big/` + "`Int`" + ` as bi
use go/math/rand
use go/regexp
use go/regexp/Regexp
use go/strconv
use go/strings
use go/text/tabwriter
use result

`
	const accepted = `
fn decode(src ∈ Array(0..255)) {
    enc = base64.StdEncoding()
    var dst := array { 0 : _ ∈ 0..e64.DecodedLen(enc, len(src)) - 1 }
    (n, r) = e64.Decode(enc, dst, src)
    case r { result.'ok(_) -> ignore(fmt.Println(n, go.string_of_bytes(dst[0:n]))); result.'err(e) -> ignore(fmt.Println(e)) }
}

fn decode32(src ∈ Array(0..255)) {
    enc = base32.StdEncoding()
    var dst := array { 0 : _ ∈ 0..e32.DecodedLen(enc, len(src)) - 1 }
    (n, r) = e32.Decode(enc, dst, src)
    case r { result.'ok(_) -> ignore(fmt.Println(n, go.string_of_bytes(dst[0:n]))); result.'err(e) -> ignore(fmt.Println(e)) }
}

export fn main() {
    // no image, and no model
    (m, format, e) = image.Decode(strings.NewReader("no image"))
    ignore(fmt.Println(case m { 'some(_) -> "an image"; 'none -> "no image" }, format, case e { result.'ok(_) -> "and no error"; result.'err(_) -> "an error" }))
    (c, _, f) = image.DecodeConfig(strings.NewReader("no image"))
    ignore(f)
    ignore(fmt.Println(case Config.ColorModel(c) { 'some(_) -> "a model"; 'none -> "no model" }))
    // a mark of another list
    other = List.PushBack(list.New(), 1)
    ignore(fmt.Println(case List.InsertBefore(list.New(), 2, other) { 'some(_) -> "inserted"; 'none -> "not inserted" }))
    // a Go uint64
    h = zip.FileHeaderOf("a", 0)
    ignore(FileHeader.SetUncompressedSize64(h, 7))
    ignore(fmt.Println(FileHeader.UncompressedSize64(h), Token.String(jsontext.Uint(9))))
    // Go's own sizing of a buffer
    decode(array { 97, 71, 107, 61 })
    decode32(array { 78, 66, 85, 81, 61, 61, 61, 61 })
    // a value read stays as it was read
    d = jsontext.NewDecoder(strings.NewReader("11 22 33"))
    first = Decoder.ReadValue(d)
    ignore(Decoder.ReadValue(d))
    ignore(Decoder.ReadValue(d))
    case first { result.'ok(v) -> ignore(fmt.Println(Value.String(v))); result.'err(x) -> ignore(fmt.Println(x)) }
    // two errors, each its own
    a = errors.New("a")
    case errors.Join(a) {
        'some(x) -> case errors.Join(a) { 'some(y) -> ignore(fmt.Println(go.` + "`==`" + `(x, y))); 'none -> () }
        'none -> ()
    }
    // guards
    b = bytes.NewBufferString("hello")
    if Buffer.Len(b) >= 2 { ignore(Buffer.Truncate(b, 2)) } else { ignore(b) }
    ignore(fmt.Println(Buffer.String(b), strings.Repeat("ab", 2)))
    case bi.ModSqrt(2, 7) { 'some(r) -> ignore(fmt.Println(bi.String(r))); 'none -> () }
    s = "x-y"
    case regexp.Compile("(.)-(.)") {
        result.'ok(re) -> { var b := array { 61 }; Regexp.ExpandString(re, b, "$2$1", s, Regexp.FindStringSubmatchIndex(re, s)); ignore(fmt.Println(go.string_of_bytes(b))) }
        result.'err(x) -> ignore(fmt.Println(x))
    }
}
`
	got, err := runOn(t, uses+accepted, "go")
	if err != nil {
		t.Fatal(err)
	}
	const want = `no image  an error
no model
not inserted
7 9
2 hi
2 hi
11
false
he abab
4
=yx
`
	if want := strings.Join(strings.Fields(want), " "); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	for _, c := range []struct{ body, why string }{
		{`(m, _, e) = image.Decode(strings.NewReader("x")); ignore(e); ignore(picture.Bounds(m))`, "Option"},
		{`ignore(color.PaletteOf(array {}))`, "PaletteOf requires len(cs) >= 1"},
		{`ignore(image.NewRGBA(image.Rect(0, 0, 2^29, 2^29)))`, "NewRGBA requires"},
		{`ignore(bi.ModSqrt(1, 4))`, "ModSqrt requires p % 2 != 0, which is false"},
		{`ignore(rand.NewZipf(rand.New(rand.NewSource(1)), math.NaN(), 1, 10))`, "F64 is required here"},
		{`ignore(strconv.FormatFloat(1.5, 255, -1, 64))`, "FormatFloat requires fmt < 128"},
		{`ignore(tabwriter.NewWriter(io.Discard(), -1, 8, 2, 32, 0))`, "NewWriter requires minwidth >= 0"},
		{`ignore(jsontext.WithIndent("x"))`, "WithIndent requires"},
		{`b = bytes.NewBufferString("hello"); ignore(Buffer.Truncate(b, 2))`, "Truncate requires"},
		{`ignore(strings.Repeat("ab", 2^62))`, "Repeat requires"},
		{`case regexp.Compile("x") { result.'ok(re) -> { var b := array { 61 }; Regexp.ExpandString(re, b, "$0", "x", array { 0, 100 }); ignore(fmt.Println(len(b))) }; result.'err(_) -> () }`, "ExpandString requires"},
	} {
		_, err := runOn(t, uses+"export fn main() { "+c.body+"; () }\n", "go")
		if err == nil {
			t.Errorf("accepted: %s", c.body)
		} else if !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s\n  refused for %v\n  and not for %q", c.body, err, c.why)
		}
	}
}
