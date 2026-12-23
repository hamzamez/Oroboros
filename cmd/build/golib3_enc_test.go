//go:build go1.27

package build

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

// WHAT json, jsontext AND json/v2 DECLARE SINCE golib3-enc-2026-12-23, called, and each answer Go's: a value's four forms on a copy, a setting read back by its setter, and the four
// functions at a type the program names.
func TestJsonAtATypeIsGos(t *testing.T) {
	t.Parallel()
	got := golibEncoding(t, "testdata/golib3-enc/json.oro")("")
	var o strings.Builder
	p := func(a ...any) { fmt.Fprintln(&o, a...) }
	ended := func(err error) {
		if err == nil {
			p("ok")
		} else {
			p(err)
		}
	}
	said := func(b []byte, err error) {
		if err == nil {
			p(string(b))
		} else {
			p(err)
		}
	}
	for _, s := range []string{`{"b" : 1.50, "a":[1e3, "\u0041<", 12345678901234567890 ] }`, `{"b":1, "b":2}`, `[1`} {
		form := func(f func(v *jsontext.Value) error) {
			v := jsontext.Value(s)
			if err := f(&v); err != nil {
				p(err, len(s))
			} else {
				p(string(v))
			}
		}
		form(func(v *jsontext.Value) error {
			return v.Format(jsontext.SpaceAfterColon(true), jsontext.ReorderRawObjects(true))
		})
		form(func(v *jsontext.Value) error { return v.Format() })
		form(func(v *jsontext.Value) error { return v.Compact() })
		form(func(v *jsontext.Value) error { return v.Indent(jsontext.WithIndent(" ")) })
		form(func(v *jsontext.Value) error { return v.Canonicalize(jsontext.CanonicalizeRawInts(false)) })
		p(s)
	}
	for _, opts := range []jsontext.Options{jsonv2.JoinOptions(jsonv2.Deterministic(true), jsontext.WithIndent("  ")), jsonv2.DefaultOptionsV2(), jsonv2.Deterministic(false)} {
		if b, ok := jsonv2.GetOption(opts, jsonv2.Deterministic); ok {
			p("deterministic", b)
		} else {
			p("deterministic, not said")
		}
		if s, ok := jsonv2.GetOption(opts, jsontext.WithIndent); ok {
			p("indent", len(s))
		} else {
			p("indent, not said")
		}
	}
	at := time.Unix(86400, 0).UTC()
	f := map[string]any{"at": at, "n": 5}
	said(jsonv2.Marshal(f, jsonv2.Deterministic(true), jsonv2.WithMarshalers(jsonv2.MarshalFunc(func(x time.Time) ([]byte, error) { return []byte(fmt.Sprint(x.Unix())), nil }))))
	said(jsonv2.Marshal(f, jsonv2.Deterministic(true), jsonv2.WithMarshalers(jsonv2.MarshalFunc(func(x time.Time) ([]byte, error) { return []byte("no JSON"), nil }))))
	said(jsonv2.Marshal(f, jsonv2.WithMarshalers(jsonv2.MarshalFunc(func(x time.Time) ([]byte, error) { return nil, errors.New("no time today") }))))
	second := jsonv2.MarshalToFunc(func(enc *jsontext.Encoder, x time.Time) error {
		if _, ok := jsonv2.GetOption(enc.Options(), jsonv2.Deterministic); !ok {
			return errors.ErrUnsupported
		}
		return enc.WriteToken(jsontext.Int(x.Unix()))
	})
	said(jsonv2.Marshal(at, jsonv2.WithMarshalers(second)))
	said(jsonv2.Marshal(at, jsonv2.WithMarshalers(second), jsonv2.Deterministic(true)))
	clock := jsonv2.WithUnmarshalers(jsonv2.UnmarshalFunc(func(b []byte, x *time.Time) error {
		v, err := time.Parse("\"15:04\"", string(b))
		if err == nil {
			*x = v
		}
		return err
	}))
	for _, s := range []string{`"10:20"`, `["10:20"]`} {
		var x time.Time
		ended(jsonv2.Unmarshal([]byte(s), &x, clock))
		p(x)
	}
	var g any
	ended(jsonv2.Unmarshal([]byte(`[1, 2.50, true, {"a": 12345678901234567890}]`), &g, jsonv2.WithUnmarshalers(jsonv2.UnmarshalFromFunc(func(d *jsontext.Decoder, x *any) error {
		if d.PeekKind() != jsontext.KindNumber {
			return errors.ErrUnsupported
		}
		tok, err := d.ReadToken()
		if err == nil {
			*x = tok.String()
		}
		return err
	}))))
	p(g)
	var n int
	var a *jsonv2.SemanticError
	if errors.As(jsonv2.Unmarshal([]byte(`"x"`), &n), &a) {
		p(a.GoType)
	}
	var b *json.UnmarshalTypeError
	if errors.As(json.Unmarshal([]byte(`"x"`), &n), &b) {
		p(b.Type)
	}
	var buf bytes.Buffer
	enc := jsontext.NewEncoder(&buf)
	room, err := jsontext.AppendQuote(enc.AvailableBuffer(), "a\"b")
	ended(err)
	ended(enc.WriteValue(room))
	fmt.Fprint(&o, buf.String())
	enc.Reset(&buf, jsontext.SpaceAfterComma(true), jsontext.Multiline(false))
	ended(enc.WriteValue(jsontext.Value("[1,2]")))
	fmt.Fprint(&o, buf.String())
	// json/v2 says "cannot" or "unable to", drawn once a process so that nobody reads it
	one := strings.NewReplacer("unable to ", "cannot ").Replace
	sameLines(t, one(got), one(o.String()))
}
