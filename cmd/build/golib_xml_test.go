package build

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// THE DECLARATIONS OF encoding/xml THAT THE PROGRAMS OF examples/xml DO NOT CALL, each called and its answer Go's.
func TestXmlIsGos(t *testing.T) {
	t.Parallel()
	got := golibEncoding(t, "testdata/golib-data/xml.oro")("")
	var o strings.Builder
	p := func(a ...any) { fmt.Fprintln(&o, a...) }
	whatis := func(e error) {
		if e == nil {
			p("no error")
			return
		}
		p(e)
		if s := (*xml.SyntaxError)(nil); errors.As(e, &s) {
			p("syntax", s.Line, s.Msg, s.Error())
		}
		if s := xml.UnmarshalError(""); errors.As(e, &s) {
			p("unmarshal", s.Error())
		}
		if s := (*xml.UnsupportedTypeError)(nil); errors.As(e, &s) {
			p("type", s.Error())
		}
	}
	show := func(b []byte, e error) {
		if e != nil {
			p("error:", e)
		} else {
			p(string(b))
		}
	}
	walk := func(d *xml.Decoder) {
		for {
			t, err := d.Token()
			if err != nil {
				whatis(err)
				return
			}
			named := func(n xml.Name) { p(" name", n.Space, n.Local) }
			switch t := t.(type) {
			case xml.StartElement:
				p("start")
				named(t.Name)
				for _, a := range t.Attr {
					named(a.Name)
					p(" value", a.Value)
				}
			case xml.EndElement:
				p("end")
				named(t.Name)
			case xml.CharData:
				p("text", string(t), len(t), string(t))
			case xml.Comment:
				p("comment", string(t), len(t), string(t))
			case xml.Directive:
				p("directive", string(t), len(t), string(t))
			case xml.ProcInst:
				p("order", t.Target, string(t.Inst), string(t.Inst))
			}
			line, col := d.InputPos()
			p("at", line, col, d.InputOffset())
		}
	}
	walk(xml.NewDecoder(strings.NewReader("<?xml version=\"1.0\"?>\n<!DOCTYPE a>\n<a xmlns=\"u:a\" xmlns:p=\"u:p\" p:k=\"1 &lt; 2\"><!-- c --><p:b/>t&amp;<![CDATA[<x>]]></a>")))
	walk(xml.NewDecoder(strings.NewReader("<a>\n<b></a>")))
	h := xml.NewDecoder(strings.NewReader("<p>one<br>two &eacute; &mine;"))
	h.Strict, h.AutoClose, h.DefaultSpace, h.Entity = false, xml.HTMLAutoClose, "u:html", xml.HTMLEntity
	walk(h)
	p(len(xml.HTMLAutoClose))
	p(xml.HTMLEntity["eacute"])
	i := xml.NewTokenDecoder(xml.NewDecoder(strings.NewReader("<p>&mine;</p>")))
	i.Entity = map[string]string{"mine": "yours"}
	walk(i)

	var n int
	var s string
	var f float64
	a, b, c := xml.Unmarshal([]byte("<n> 42 </n>"), &n), xml.Unmarshal([]byte("<n>a<b>no</b>&#99;</n>"), &s), xml.Unmarshal([]byte("<n>-2.5</n>"), &f)
	p(n, a == nil, s, b == nil, f, c == nil)
	whatis(xml.Unmarshal([]byte("<n>x</n>"), &n))
	whatis(xml.Unmarshal([]byte("<n>1"), &n))
	d := xml.NewDecoder(strings.NewReader("<l><x>1</x><x>2</x></l>"))
	_, err := d.Token()
	whatis(err)
	var u, w int
	v := d.Decode(&u)
	x := d.Decode(&w)
	p(u, v == nil, w, x == nil)
	show(xml.Marshal("a<b"))
	show(xml.Marshal([]int{1, 2}))
	show(xml.Marshal([]byte("A&")))
	show(xml.MarshalIndent([]string{"x", "y"}, "> ", "  "))
	_, err = xml.Marshal(map[string]any{})
	whatis(err)

	var out bytes.Buffer
	en := xml.NewEncoder(&out)
	for _, t := range []xml.Token{xml.ProcInst{Target: "xml", Inst: []byte(`version="1.0"`)}, xml.Directive("DOCTYPE t"),
		xml.StartElement{Name: xml.Name{Space: "u:t", Local: "t"}, Attr: []xml.Attr{{Name: xml.Name{Space: "u:k", Local: "k"}, Value: "v\""}}}, xml.Comment(" c "), xml.CharData("a\t&\nb")} {
		p(en.EncodeToken(t) == nil)
	}
	whatis(en.EncodeToken(xml.Comment("-->")))
	whatis(en.EncodeToken(5))
	whatis(en.EncodeToken(xml.EndElement{Name: xml.Name{Local: "z"}}))
	whatis(en.Encode(7))
	p(out.String())
	p(en.Flush() == nil)
	whatis(en.Close())
	p(out.String())
	var esc bytes.Buffer
	p(xml.EscapeText(&esc, []byte("a\t<\"'&>\n\x01")) == nil)
	xml.Escape(&esc, []byte("<"))
	p(esc.String())
	sameLines(t, got, o.String())
}

// examples/xml/sitemap.oro AGAINST THE SAME BY GO'S REFLECTION: the map read whole into structs, the pages picked, and written by one Encode. The program reads and writes
// it element by element, and must give the same bytes.
func TestSitemapKeepsWhatChanged(t *testing.T) {
	t.Parallel()
	const space = "http://www.sitemaps.org/schemas/sitemap/0.9"
	type page struct {
		Loc  string  `xml:"loc"`
		Day  string  `xml:"lastmod"`
		Most float64 `xml:"priority"`
	}
	prog := golibEncoding(t, "../../examples/xml/sitemap.oro")
	var in strings.Builder
	in.WriteString(xml.Header + "<urlset xmlns='" + space + "'>\n<!-- <url> -->")
	for i := range 300 {
		fmt.Fprintf(&in, "<url>\n<loc>\thttps://a.example/?p=%d&amp;q=\"é\"</loc>", i)
		if i%7 != 0 {
			fmt.Fprintf(&in, "<lastmod>20%02d-%02d-%02d</lastmod>", 10+i%17, 1+i%12, 1+i%28)
		}
		in.WriteString("<image><loc>not this</loc><b/></image>")
		if i%3 != 0 {
			fmt.Fprintf(&in, "<priority> 0.%d </priority>", i%10)
		}
		in.WriteString("</url>")
	}
	whole := in.String() + "</urlset>\n"
	file := filepath.Join(t.TempDir(), "map.xml")
	put := func(s string) {
		if err := os.WriteFile(file, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put(whole)
	var all struct {
		Pages []page `xml:"url"`
	}
	if err := xml.Unmarshal([]byte(whole), &all); err != nil {
		t.Fatal(err)
	}
	want := struct {
		XMLName xml.Name `xml:"urlset"`
		Space   string   `xml:"xmlns,attr"`
		Pages   []page   `xml:"url"`
	}{Space: space}
	for i, x := range all.Pages {
		if x.Loc = strings.TrimSpace(x.Loc); i%3 == 0 {
			x.Most = 0.5
		}
		if x.Day != "" && x.Day >= "2020" {
			want.Pages = append(want.Pages, x)
		}
	}
	b, err := xml.MarshalIndent(want, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if len(want.Pages) == 0 || len(want.Pages) == 300 {
		t.Fatalf("%d pages of 300: nothing is asked", len(want.Pages))
	}
	sameLines(t, prog("", "2020", file), xml.Header+string(b)+"\n")
	// what is no map: cut short, a priority that is no number
	put(in.String())
	if got := prog("", "2020", file); !strings.Contains(got, "sitemap: XML syntax error on line") || !strings.HasSuffix(got, "exit status 1\n") {
		t.Errorf("a map cut short: %.300q", got[max(0, len(got)-300):])
	}
	put("<urlset><url><priority>much</priority></url></urlset>")
	if got := prog("", "2020", file); !strings.Contains(got, `sitemap: strconv.ParseFloat: parsing "much": invalid syntax`) || !strings.HasSuffix(got, "exit status 1\n") {
		t.Errorf("a priority that is no number: %q", got)
	}
}

// minified is what examples/xml/xmlmin.oro says of a document, by Go: its raw tokens, the ones it drops dropped.
func minified(doc string) (string, error) {
	var o strings.Builder
	e, d, kept := xml.NewEncoder(&o), xml.NewDecoder(strings.NewReader(doc)), []bool{false}
	whole := func(n xml.Name) xml.Name {
		if n.Space != "" {
			n = xml.Name{Local: n.Space + ":" + n.Local}
		}
		return n
	}
	for {
		tok, err := d.RawToken()
		if err == io.EOF {
			err = e.Close()
			return o.String() + "\n", err
		} else if err != nil {
			e.Close()
			return o.String() + "\n", err
		}
		switch x := tok.(type) {
		case xml.StartElement:
			k := kept[len(kept)-1]
			for i, a := range x.Attr {
				if a.Name.Space == "xml" && a.Name.Local == "space" {
					k = a.Value == "preserve"
				}
				x.Attr[i].Name = whole(a.Name)
			}
			x.Name, kept = whole(x.Name), append(kept, k)
			tok = x
		case xml.EndElement:
			kept, tok = kept[:max(1, len(kept)-1)], xml.EndElement{Name: whole(x.Name)}
		case xml.CharData:
			if len(bytes.TrimSpace(x)) == 0 && !kept[len(kept)-1] {
				continue
			}
		case xml.Comment:
			continue
		}
		if err := e.EncodeToken(tok); err != nil {
			e.Close()
			return o.String() + "\n", err
		}
	}
}

func TestXmlminDropsWhatSaysNothing(t *testing.T) {
	t.Parallel()
	prog := golibEncoding(t, "../../examples/xml/xmlmin.oro")
	file := filepath.Join(t.TempDir(), "a.xml")
	for _, doc := range []string{
		"<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<!DOCTYPE a [<!ENTITY x \"y\">]>\n<!-- c -->\n<a xmlns:x=\"u:x\" x:k=\"1 &amp; 2\">\n <x:b>café &lt; </x:b>\n <?go fmt?><![CDATA[ <raw> ]]>\n</a>\n",
		"<a xml:space=\"preserve\"> <b> <c xml:space=\"default\"> <d/> </c> </b> </a>",
		"<a> <b xml:space='preserve'>\t</b> </a>",
		"<a><b></a>", // what the encoder refuses, since the raw lexer does not
		"</a>",
		"<a>",
		"<a b></a>",
	} {
		if err := os.WriteFile(file, []byte(doc), 0o644); err != nil {
			t.Fatal(err)
		}
		want, err := minified(doc)
		if err != nil {
			want += "xmlmin: " + err.Error() + "\nexit status 1\n"
		}
		if got := prog("", file); got != want {
			t.Errorf("%s\n%q, and Go's is\n%q", doc, got, want)
		}
	}
}
