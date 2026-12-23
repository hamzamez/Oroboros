package build

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// GO'S FUNCTIONS THAT ANSWER (T, error), GIVEN BY A PROGRAM (callbackanswers-2026-12-23): a compressor of zip's, a dial of a Transport's and a template's function that
// fails, whose error stops the execution. Each error the host is given is the host's own in what it prints.
func TestFunctionsThatMayFailAreGivenToGo(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"a template's function", templateFails, "x; template: t:1:14: executing \"t\" at <first 1 2>: error calling first: first of 2"},
		{"zip's compressor", zipCompresses, "true"},
		{"a dial", dialRefuses, "Get \"http://a.example/\": no way to a.example:80 by tcp"},
		{"a request's body again", bodyAgain, "200 got hello not sent again"},
	} {
		if out, err := runOn(t, c.src, "go"); err != nil || out != c.want {
			t.Errorf("%s: want %q, got %q, %v", c.name, c.want, out, err)
		}
	}
}

// examples/xml/latin.oro: a document in ISO-8859-1 printed in UTF-8, every byte of it, and a charset the program does not read, whose error is the decoder's.
func TestLatinReadsItsCharset(t *testing.T) {
	t.Parallel()
	prog := golibEncoding(t, "../../examples/xml/latin.oro")
	var in, want strings.Builder
	for b := 32; b < 256; b++ {
		if b == '<' || b == '&' || b >= 127 && b < 160 {
			continue
		}
		in.WriteByte(byte(b))
		want.WriteRune(rune(b))
	}
	if out := prog("<?xml version='1.0' encoding='ISO-8859-1'?><p>" + in.String() + "<b>\xe9</b></p>"); out != want.String()+"é" {
		t.Errorf("want %q, got %q", want.String()+"é", out)
	}
	if out := prog("<?xml version='1.0' encoding='koi8-r'?><p>x</p>"); out != "latin: xml: opening charset \"koi8-r\": no reader for \"koi8-r\"\nexit status 1\n" {
		t.Errorf("a charset it does not read: %q", out)
	}
}

const templateFails = `use go
use go/errors
use go/fmt
use go/os as gos
use go/strings
use go/text/template
use go/text/template/FuncMap
use go/text/template/Template
use result
export fn main() {
    m = FuncMap.new()
    ignore(FuncMap.putFallible(m, "first", fn(args) {
        if len(args) == 1 { result.'ok(args[0]) } else { result.'err(fmt.Errorf("first of %d", len(args))) }
    }))
    case Template.Parse(Template.Funcs(template.New("t"), m), "{{first .}};{{first 1 2}}") {
        result.'err(e) -> ignore(fmt.Println("parse", e))
        result.'ok(t) -> case Template.Execute(t, gos.Stdout(), "x") { result.'ok(_) -> ignore(fmt.Println()); result.'err(e) -> ignore(fmt.Println(" ", e)) }
    }
}
`

const zipCompresses = `use go
use go/archive/zip
use go/archive/zip/Reader
use go/archive/zip/Writer
use go/bytes
use go/bytes/Buffer
use go/compress/flate
use go/fmt
use go/io as gio
use go/io/Closer
use go/strings
use result
export fn main() {
    b = bytes.NewBufferString("")
    z = zip.NewWriter(b)
    ignore(Writer.RegisterCompressor(z, 8, fn(w) {
        case flate.NewWriter(w, 9) { result.'ok(f) -> result.'ok(f); result.'err(e) -> result.'err(e) }
    }))
    case Writer.Create(z, "a.txt") { result.'ok(w) -> ignore(gio.WriteString(w, strings.Repeat("ab", 1000))); result.'err(e) -> ignore(fmt.Println(e)) }
    ignore(Writer.Close(z))
    ignore(fmt.Println(Buffer.Len(b) < 200))
}
`

const dialRefuses = `use go
use go/errors
use go/fmt
use go/net/http
use go/net/http/Client
use go/net/http/Transport
use result
export fn main() {
    t = http.NewTransport()
    ignore(Transport.SetDialContext(t, fn(ctx, network, addr) { result.'err(fmt.Errorf("no way to %s by %s", addr, network)) }))
    c = http.NewClient()
    ignore(Client.SetTransport(c, t))
    case Client.Get(c, "http://a.example/") { result.'ok(_) -> ignore(fmt.Println("answered")); result.'err(e) -> ignore(fmt.Println(e)) }
}
`

const bodyAgain = `use go
use go/errors
use go/fmt
use go/io
use go/strings
use go/net/http
use go/net/http/httptest
use go/net/http/httptest/Server
use go/net/http/Request
use go/net/http/Client
use go/net/http/Response
use result
// a POST that is redirected with 307 is sent again, its body asked of the program; asked and refused, the request is not
fn post(url, again ∈ Bool) {
    case http.NewRequest("POST", url, io.LimitReader(strings.NewReader("hello"), 5)) {
        result.'err(e) -> ignore(fmt.Println(e))
        result.'ok(q) -> {
            ignore(Request.SetGetBody(q, fn() { if again { result.'ok(io.NopCloser(strings.NewReader("hello"))) } else { result.'err(errors.New("only once")) } }))
            case Client.Do(http.DefaultClient(), q) {
                result.'err(_) -> ignore(fmt.Println("not sent again"))
                result.'ok(a) -> { (b, e) = io.ReadAll(Response.Body(a)); ignore(e); ignore(fmt.Printf("%d %s\n", Response.StatusCode(a), go.string_of_bytes(b))) }
            }
        }
    }
}
export fn main() {
    http.HandleFunc("/old", fn(w, r) { http.Redirect(w, r, "/new", 307) })
    http.HandleFunc("/new", fn(w, r) { case Request.Body(r) { 'some(b) -> { (t, e) = io.ReadAll(b); ignore(e); ignore(fmt.Fprintf(w, "got %s", go.string_of_bytes(t))) }; 'none -> () } })
    s = httptest.NewServer(http.DefaultServeMux())
    url = fmt.Sprintf("%s/old", Server.URL(s))
    post(url, true)
    post(url, false)
    ignore(Server.Close(s))
}
`

// examples/image/topng.oro: a format of the program's own, which Go's image.Decode asks as it asks its own, and a file cut short, refused by the program's error.
func TestTopngReadsAPPM(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "p.exe")
	if err := run("../../targets", "../../examples/image/topng.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	ask := func(file []byte) (image.Image, string) {
		in := filepath.Join(dir, "in")
		os.WriteFile(in, file, 0o600)
		var out, said bytes.Buffer
		c := exec.Command(exe, in)
		c.Stdout, c.Stderr = &out, &said
		c.Run()
		m, _ := png.Decode(&out)
		return m, said.String()
	}
	want := image.NewRGBA(image.Rect(0, 0, 3, 2))
	ppm := []byte("P6 # width\n3\n2 255\n")
	for i := 0; i < 6; i++ {
		c := color.RGBA{uint8(40 * i), uint8(255 - i), uint8(i * i), 255}
		want.SetRGBA(i%3, i/3, c)
		ppm = append(ppm, c.R, c.G, c.B)
	}
	same := func(m image.Image) bool {
		if m == nil || m.Bounds() != want.Bounds() {
			return false
		}
		for i := 0; i < 6; i++ {
			if color.RGBAModel.Convert(m.At(i%3, i/3)) != want.At(i%3, i/3) {
				return false
			}
		}
		return true
	}
	if m, said := ask(ppm); !same(m) {
		t.Errorf("a PPM: %v, %s", m, said)
	}
	var known bytes.Buffer
	png.Encode(&known, want)
	if m, said := ask(known.Bytes()); !same(m) {
		t.Errorf("a PNG: %v, %s", m, said)
	}
	for in, want := range map[string]string{
		string(ppm[:len(ppm)-1]): "ppm unexpected EOF",
		"P6 3 2 65535\n......":   "ppm: not a P6 of",
		"P6":                     "ppm: not a P6 of",
		"P5 1 1 255\n.":          "image: unknown format",
	} {
		if m, said := ask([]byte(in)); m != nil || !strings.Contains(said, want) {
			t.Errorf("%q: want %q, got %v, %q", in, want, m, said)
		}
	}
}
