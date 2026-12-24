package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

func productPage(uses, body string) string {
	return "use js\nuse browser\nuse browser/Request\nuse browser/VideoEncoder\nuse browser/EncodedVideoChunk\nuse js/console\nuse result\n" + uses + "export fn main() {\n" + body + "\n}\n"
}

const productAsk = "case Request.new_String(\"https://example.com/\", %s) { result.'ok(r) -> console.log(Request.method(r)); result.'err(e) -> ignore(e) }"

// A RECORD IS A HOST'S PRODUCT (ADR 0285): where a dictionary of the web's is taken, a record of its members is one, made as the program's own calls of new and set_l would make it.
func TestARecordIsAHostsProduct(t *testing.T) {
	planted.Beside(t)
	ask := func(r string) string { return strings.Replace(productAsk, "%s", r, 1) }
	gen := func(src string) (string, error) {
		return surfaceGen(t, "browser", map[string]string{"p.oro": src})
	}
	written := `record { method : "POST", body : "hello", keepalive : true }`
	byHand := "i = RequestInit.new()\nRequestInit.set_body_String(i, \"hello\")\nRequestInit.set_keepalive(i, true)\nRequestInit.set_method(i, \"POST\")\n"
	for _, c := range []struct{ what, uses, a, b string }{
		{"its members", "use browser/RequestInit\n", ask(written), byHand + ask("i")},
		{"with a name", "use browser/RequestInit\n", "h = " + written + "\n" + ask("h"), byHand + ask("i")},
		{"a table of texts, and one of octets", "use browser/RequestInit\n", ask(`record { headers : array { array { "a", "b" } }, body : array { 1, 2 } }`),
			"i = RequestInit.new()\nRequestInit.set_body_Ints(i, array { 1, 2 })\nRequestInit.set_headers(i, array { array { \"a\", \"b\" } })\n" + ask("i")},
		{"functions it must have", "use browser/VideoEncoderInit\n",
			`case VideoEncoder.new(record { error : fn(_) { console.log("no") }, output : fn(c, _) { console.log(decimal(EncodedVideoChunk.byteLength(c))) } }) { result.'ok(e) -> ignore(VideoEncoder.close(e)); result.'err(e) -> ignore(e) }`,
			`case VideoEncoder.new(VideoEncoderInit.new(fn(c, _) { console.log(decimal(EncodedVideoChunk.byteLength(c))) }, fn(_) { console.log("no") })) { result.'ok(e) -> ignore(VideoEncoder.close(e)); result.'err(e) -> ignore(e) }`},
	} {
		a, err := gen(productPage("", c.a))
		if err != nil {
			t.Errorf("%s: %v", c.what, err)
			continue
		}
		b, err := gen(productPage(c.uses, c.b))
		if err != nil {
			t.Fatalf("%s, by hand: %v", c.what, err)
		}
		if a != b {
			t.Errorf("%s: a record gives\n%s\nand by hand\n%s", c.what, a, b)
		}
	}
	for _, c := range []struct{ src, want string }{
		{ask(`record { metod : "a" }`), "a record with metod is given as browser.RequestInit, which has no such member"},
		{ask(`record { set : "a" }`), "a record with `set` is given as browser.RequestInit, which has no such member"},
		{ask(`record { method : 7 }`), "in method of browser.RequestInit: an integer literal is Int, but String is required here"},
		{ask(`record { body : 7 }`), "body of browser.RequestInit is Int, and what may be there is one of "},
		{`case VideoEncoder.new(record { output : fn(_, _) { () } }) { result.'ok(e) -> ignore(VideoEncoder.close(e)); result.'err(e) -> ignore(e) }`, "a record with no error is given as browser.VideoEncoderInit, which must have one"},
		{`console.log(Request.method(record { method : "a" }))`, "a record where one value is wanted"},
	} {
		if _, err := gen(productPage("", c.src)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s\n  want %q\n  got  %v", c.src, c.want, err)
		}
	}
	// Go's structs of options, made with nothing in them and each field set
	goes := func(uses, o string) (string, error) {
		return surfaceGen(t, "go", map[string]string{"p.oro": "use go\nuse go/os as gos\nuse go/log/slog\nuse go/log/slog/LevelVar\nuse go/log/slog/Logger\n" + uses +
			"export fn main() {\nlevel = LevelVar.new()\nlog = slog.New(slog.NewTextHandler(gos.Stderr(), " + o + "))\nLogger.Info(log, \"on\")\n}\n"})
	}
	a, err := goes("", "record { AddSource : true, Level : level }")
	if err != nil {
		t.Fatal(err)
	}
	b, err := goes("use go/log/slog/HandlerOptions\n", "HandlerOptions.setLevel(HandlerOptions.setAddSource(HandlerOptions.zero(), true), level)")
	if err != nil || a != b {
		t.Errorf("a record gives\n%s\nand by hand\n%s%v", a, b, err)
	}
	if _, err := goes("", "record { Source : true }"); err == nil || !strings.Contains(err.Error(), "a record with Source is given as `go/log/slog`.HandlerOptions, which has no such member") {
		t.Errorf("a field it has not: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	for name, p := range map[string]*bool{"no object put for a record": &eval.PlantRecordNoProduct, "what writes a member left out of the part": &emit.PlantProductUnread} {
		*p = true
		_, err := gen(productPage("", ask(written)))
		*p = false
		if err == nil {
			t.Errorf("planted, %s: accepted", name)
		}
	}
}
