package build

import (
	"strings"
	"testing"
)

// GO'S FUNCTIONS THAT ANSWER (T, error), GIVEN BY A PROGRAM (callbackanswers-2026-12-23): a compressor of zip's, a dial of a Transport's and a template's function that
// fails, whose error stops the execution. Each error the host is given is the host's own in what it prints.
func TestFunctionsThatMayFailAreGivenToGo(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"a template's function", templateFails, "x;  template: t:1:14: executing \"t\" at <first 1 2>: error calling first: first of 2"},
		{"zip's compressor", zipCompresses, "true"},
		{"a dial", dialRefuses, "Get \"http://a.example/\": no way to a.example:80 by tcp"},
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
