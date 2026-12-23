//go:build go1.27

package build

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// EVERY DECLARATION OF encoding/json/jsontext, CALLED, AND ITS ANSWER GO'S.
func TestJsontextIsGos(t *testing.T) {
	t.Parallel()
	got := golibEncoding(t, "testdata/golib-encoding/jsontext.oro")("")
	var o strings.Builder
	p := func(a ...any) { fmt.Fprintln(&o, a...) }
	pr := func(a ...any) { fmt.Fprint(&o, a...) }
	token := func(t jsontext.Token) {
		k := t.Kind()
		pr(k.String(), " ", t.String())
		if k == jsontext.KindTrue || k == jsontext.KindFalse {
			pr(" ", t.Bool())
		}
		if k == jsontext.KindNumber {
			i, a := t.Int()
			u, b := t.Uint()
			f, c := t.Float()
			g, d := t.Float32()
			pr(" ", i, " ", a == nil, " ", u, " ", b == nil, " ", f, " ", c == nil, " ", float64(g), " ", d == nil)
		}
		p(" ", t.Clone().String())
	}
	formats := func(b string) {
		v := jsontext.Value(b)
		p(v.IsValid(), v.IsValid(jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true)), v.Kind().String())
		for range 3 {
			p(v)
		}
		f := []byte{':'}
		for _, opts := range [][]jsontext.Options{{},
			{jsontext.AllowDuplicateNames(true), jsontext.SpaceAfterColon(true), jsontext.SpaceAfterComma(true)},
			{jsontext.AllowDuplicateNames(true), jsontext.EscapeForHTML(true), jsontext.EscapeForJS(true), jsontext.PreserveRawStrings(false)},
			{jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true), jsontext.WithIndent("  "), jsontext.WithIndentPrefix("\t"), jsontext.Multiline(true)},
			{jsontext.AllowDuplicateNames(true), jsontext.CanonicalizeRawInts(true), jsontext.CanonicalizeRawFloats(true), jsontext.ReorderRawObjects(true)},
		} {
			var err error
			f, err = jsontext.AppendFormat(f, b, opts...)
			p(err == nil)
		}
		p(string(f))
	}
	reads := func(d *jsontext.Decoder) {
		for range 100 {
			pr(d.PeekKind().String(), " ")
			t, err := d.ReadToken()
			var s *jsontext.SyntacticError
			if errors.As(err, &s) {
				p(s.Error(), s.ByteOffset, string(s.JSONPointer), errors.Is(err, jsontext.ErrDuplicateName), errors.Is(err, jsontext.ErrNonStringName), fmt.Sprint(s.Unwrap()))
				return
			}
			if err != nil {
				p("end", err)
				return
			}
			token(t)
			k, n := d.StackIndex(d.StackDepth())
			p(d.InputOffset(), d.StackDepth(), k.String(), n, string(d.StackPointer()))
		}
	}
	formats("{\"b\" : 1.50, \"a\":[1e3, \"\\u0041<\" ], \"c\" : null}")
	formats("{\"b\":1, \"b\":2}")
	d := jsontext.NewDecoder(strings.NewReader("{\"a\\n\":[1, -2.5, 1e400, true], \"b\":{\"a/~\":\"x\"}} null 7"))
	reads(d)
	d.Reset(strings.NewReader("{\"a\":1,\"a\":2}"))
	reads(d)
	d.Reset(strings.NewReader("{1:1}"), jsontext.AllowDuplicateNames(true))
	reads(d)
	e := jsontext.NewDecoder(strings.NewReader("[{\"x\":[1,2]}, 3]xyz"), d.Options())
	e.ReadToken()
	v, _ := e.ReadValue()
	p(v)
	skipped := e.SkipValue()
	p(skipped == nil, len(e.UnreadBuffer()))
	b := bytes.NewBufferString("")
	w := jsontext.NewEncoder(b, jsontext.SpaceAfterColon(true))
	wrote := func(err error) {
		k, n := w.StackIndex(w.StackDepth())
		p(err == nil, w.OutputOffset(), w.StackDepth(), k.String(), n, string(w.StackPointer()))
	}
	for _, t := range []jsontext.Token{jsontext.BeginObject, jsontext.Int(-5), jsontext.String("a<\u2028"), jsontext.BeginArray, jsontext.Int(-5), jsontext.Uint(math.MaxUint64), jsontext.Float(0.1),
		jsontext.Float32(0.1), jsontext.Null, jsontext.True, jsontext.False, jsontext.Bool(true)} {
		wrote(w.WriteToken(t))
	}
	wrote(w.WriteValue(jsontext.Value("{\"x\" : [ ] }")))
	wrote(w.WriteToken(jsontext.EndArray))
	wrote(w.WriteToken(jsontext.EndObject))
	pr(b.String())
	c := bytes.NewBufferString("")
	w.Reset(c, w.Options(), jsontext.EscapeForJS(true))
	wrote(w.WriteToken(jsontext.String("\u2028")))
	pr(c.String())
	q := jsontext.Pointer("/a").AppendToken("b/c")
	p(string(q), q.IsValid(), jsontext.Pointer("x").IsValid(), q.Parent().Contains(q), q.Contains(q.Parent()), q.LastToken())
	for t := range q.Tokens() {
		p(t)
	}
	x := []byte{62}
	x = jsontext.AppendFloat(x, 1.5, 64)
	x = jsontext.AppendFloat(x, 0.1, 32)
	x, err := jsontext.AppendQuote(x, "a\"b")
	p(err == nil)
	x, err = jsontext.AppendUnquote(x, "\"\\u0041\"")
	x, bad := jsontext.AppendUnquote(x, "x")
	p(err == nil, bad == nil)
	x, err = jsontext.AppendFormat(x, "[ 1 , 2 ]", jsontext.SpaceAfterComma(true))
	p(err == nil)
	p(string(x))
	sameLines(t, got, o.String())
}

// What encoding/json declares since golib-encoding-2026-12-22, and every declaration of encoding/json/v2, both in one program.
func TestJsonAndItsVersion2AreGos(t *testing.T) {
	t.Parallel()
	got := golibEncoding(t, "testdata/golib-encoding/json.oro")("")
	var o strings.Builder
	p := func(a ...any) { fmt.Fprintln(&o, a...) }
	text := func(err error) string {
		if err == nil {
			return ""
		}
		return err.Error()
	}
	whatis := func(e error) {
		if s := (*json.SyntaxError)(nil); errors.As(e, &s) {
			p("syntax", s.Offset, s.Error())
		}
		if s := (*json.UnmarshalTypeError)(nil); errors.As(e, &s) {
			p("type", s.Offset, s.Value, s.Struct, s.Field, s.Error(), text(s.Unwrap()))
		}
		if s := (*json.UnsupportedValueError)(nil); errors.As(e, &s) {
			p("value", s.Str, s.Error())
		}
		if s := (*json.MarshalerError)(nil); errors.As(e, &s) {
			p("marshaler", s.Error(), text(s.Unwrap()))
		}
		if s := (*jsonv2.SemanticError)(nil); errors.As(e, &s) {
			p("semantic", s.ByteOffset, string(s.JSONPointer), s.JSONKind.String(), s.JSONValue.String(), text(s.Unwrap()), s.Error())
		}
	}
	var v any
	whatis(json.Unmarshal([]byte("{\"x\": [1, 2,]}"), &v))
	var i int
	whatis(json.Unmarshal([]byte("\"abc\""), &i))
	_, err := json.Marshal(math.Inf(1))
	whatis(err)
	_, err = json.Marshal(jsontext.Value("[1"))
	whatis(err)
	for _, s := range []json.Number{"1.5", "1e999"} {
		if f, err := s.Float64(); err != nil {
			p(err)
		} else {
			p(f)
		}
	}
	w := bytes.NewBufferString("")
	d, e := jsontext.NewDecoder(strings.NewReader("-12.50 3")), jsontext.NewEncoder(w)
	var n json.Number
	z := jsonv2.UnmarshalDecode(d, &n)
	p(z == nil, n.String(), n.MarshalJSONTo(e) == nil, n.MarshalJSONTo(e) == nil)
	p(w.String())
	show := func(b []byte, err error) {
		if err != nil {
			p("error:", err)
		} else {
			p(string(b))
		}
	}
	m := map[string]any{"b": []int{1, 2}, "a": 7, "s": "<\u2028>"}
	show(json.Marshal(m))
	show(jsonv2.Marshal(m, jsonv2.Deterministic(true)))
	show(jsonv2.Marshal(m, json.DefaultOptionsV1()))
	show(jsonv2.Marshal(m, json.DefaultOptionsV1(), jsonv2.DefaultOptionsV2(), jsonv2.Deterministic(true), jsontext.Multiline(true)))
	show(jsonv2.Marshal(m, jsonv2.Deterministic(true), jsonv2.StringifyNumbers(true)))
	show(jsonv2.Marshal([]byte{1, 2}, json.FormatByteArrayAsArray(true), json.FormatBytesWithLegacySemantics(true)))
	b := bytes.NewBufferString("")
	p(jsonv2.MarshalWrite(b, m, jsonv2.Deterministic(true)) == nil, jsonv2.MarshalEncode(jsontext.NewEncoder(b), 5) == nil)
	p(b.String())
	var j, l int
	var k any
	var s string
	r := jsontext.NewDecoder(strings.NewReader("1 \"two\" \"three\""))
	a, c := jsonv2.Unmarshal([]byte("12"), &j), jsonv2.UnmarshalRead(strings.NewReader(" [1, true] "), &k)
	f, g := jsonv2.UnmarshalDecode(r, &l), jsonv2.UnmarshalDecode(r, &s)
	p(j, a == nil, k, c == nil, l, f == nil, s, g == nil)
	whatis(jsonv2.UnmarshalDecode(r, &j))
	p(jsonv2.ErrUnknownName)
	// GO SAYS ONE OF TWO WORDS, chosen anew by each process so that no program reads its text (encoding/json/v2, errors.go): one of them here
	one := strings.NewReplacer("json: cannot ", "json: unable to ").Replace
	sameLines(t, one(got), one(o.String()))
}

// examples/json/redact.oro, against the same transducer written with Go's jsontext.
func TestRedact(t *testing.T) {
	t.Parallel()
	redact := golibEncoding(t, "../../examples/json/redact.oro")
	in := `{"user":"a","password":{"password":1,"x":[1,2]},"xs":[{"token":[1,2]},"password",{"password":"a"}],"n":1.50} [1] "password" {"tok\u0065n":null}`
	sameLines(t, redact(in, "password", "token"), `{"user":"a","password":"***","xs":[{"token":"***"},"password",{"password":"***"}],"n":1.50}
[1]
"password"
{"token":"***"}
redact: 4 taken out
`)
	// an Encoder holds a value until it is whole, so nothing of a wrong one is written
	sameLines(t, redact(`{"a":1,"a":2}`, "b"), `redact: byte 7, at "/a": jsontext: duplicate object member name "a"
redact: 0 taken out
exit status 1
`)
}

// examples/json/jlint.oro: the line and the column of what is wrong.
func TestJlint(t *testing.T) {
	t.Parallel()
	jlint := golibEncoding(t, "../../examples/json/jlint.oro")
	dir := t.TempDir()
	file := func(name, text string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	right := file("right", "{\"a\": [1, 2]}\n")
	comma := file("comma", "{\"a\": 1,\r\n  \"b\": [1, 2,],\r\n \"c\": 3}")
	short := file("short", "[\n{\"a\": 1}\n")
	empty := file("empty", "")
	sameLines(t, jlint("", right), "")
	sameLines(t, jlint("", comma, right, short, empty), comma+":2:14: invalid character ']' looking for beginning of value\n      \"b\": [1, 2,],\n"+
		short+":2:9: unexpected end of JSON input\n    {\"a\": 1}\njlint: "+empty+" unexpected end of JSON input\nexit status 1\n")
}
