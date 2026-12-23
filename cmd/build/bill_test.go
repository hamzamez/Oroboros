package build

import (
	"bytes"
	"encoding/json"
	"fmt"
	htmltemplate "html/template"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"text/template"
	"unicode/utf8"
)

// examples/text/bill.oro WRITES WHAT THE SAME TEMPLATE DOES WITH THE SAME FUNCTIONS IN GO, as text and as a page: the functions are the program's, put in Go's
// FuncMap and called by Go's reflection while the template runs (targets/go/text/template.oro, golib-hosted-2026-12-23).
func TestBillIsGosTemplateWithTheSameFunctions(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "text/bill.oro")
	dir := t.TempDir()
	file := func(name, text string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	bill := file("bill.tmpl", `For {{.name}}
{{$sum := 0}}{{range .lines}}{{$cost := times .price .count}}{{$sum = add $sum $cost}}{{pad 14 .what}}|{{left 14 (money $cost)}}
{{end}}{{pad 14 "To pay"}}|{{$sum | money | left 14}}
{{money 5}} {{money -123456789}} {{money 100000}} {{money "x"}} {{money 1 2}} {{add 1}} {{times 9999999999 9999999999}} {{money 1000000000000000}} {{pad -3 "é"}}|{{left 3 "é"}}|
`)
	page := file("page.tmpl", `<p title="{{pad 12 .name}}">{{pad 12 .name}}</p><script>var due = {{money (times 3 .due)}}</script><a href="?q={{left 4 "&"}}">x</a>`)
	bad := file("bad.tmpl", `{{shout .name}}`)
	const data = `{"name": "Ann <b>& Söhne</b>", "due": 150000, "lines": [
		{"what": "bolts, 8 mm", "price": 1205, "count": 40}, {"what": "Schlüssel", "price": 1999999, "count": 7}, {"what": "returned", "price": -350, "count": 3}]}`

	whole := func(v any) (int64, bool) {
		n, err := strconv.ParseInt(fmt.Sprint(v), 10, 64)
		return n, err == nil && n >= -1e15 && n <= 1e15
	}
	said := func(n int64, ok bool) string {
		if !ok || n < -1e15 || n > 1e15 {
			return "?"
		}
		return strconv.FormatInt(n, 10)
	}
	two := func(a []any) (x, y int64, ok bool) {
		if len(a) != 2 {
			return 0, 0, false
		}
		x, p := whole(a[0])
		y, q := whole(a[1])
		return x, y, p && q
	}
	spaces := func(a []any, before bool) any {
		if len(a) != 2 {
			return "?"
		}
		w, ok := whole(a[0])
		if !ok {
			return "?"
		}
		s := fmt.Sprint(a[1])
		fill := strings.Repeat(" ", max(0, int(w)-utf8.RuneCountInString(s)))
		if before {
			return fill + s
		}
		return s + fill
	}
	theirs := template.FuncMap{
		"add": func(a ...any) any { x, y, ok := two(a); return said(x+y, ok) },
		"times": func(a ...any) any {
			x, y, ok := two(a)
			return said(x*y, ok && float64(x)*float64(y) < 1e16)
		},
		"money": func(a ...any) any {
			if len(a) != 1 {
				return "?"
			}
			n, ok := whole(a[0])
			if !ok {
				return "?"
			}
			sign := ""
			if n < 0 {
				sign, n = "-", -n
			}
			s := strconv.FormatInt(n/100, 10)
			for i := len(s) - 3; i > 0; i -= 3 {
				s = s[:i] + "," + s[i:]
			}
			return fmt.Sprintf("%s%s.%02d", sign, s, n%100)
		},
		"pad":  func(a ...any) any { return spaces(a, false) },
		"left": func(a ...any) any { return spaces(a, true) },
	}
	var v any
	dec := json.NewDecoder(strings.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		file string
		html bool
	}{{bill, false}, {page, true}, {page, false}} {
		var want bytes.Buffer
		var run interface{ Execute(io.Writer, any) error }
		args := []string{c.file}
		if c.html {
			args = []string{"-html", c.file}
			run = htmltemplate.Must(htmltemplate.New(filepath.Base(c.file)).Funcs(theirs).ParseFiles(c.file))
		} else {
			run = template.Must(template.New(filepath.Base(c.file)).Funcs(theirs).ParseFiles(c.file))
		}
		if err := run.Execute(&want, v); err != nil {
			t.Fatal(err)
		}
		out, errs, status := ranFor(t, exe, data, args...)
		if out != want.String() || errs != "" || status != 0 {
			t.Errorf("%q: status %d %q\n%s\nwant\n%s", args, status, errs, out, want.String())
		}
	}
	if out, errs, status := ranFor(t, exe, data, bad); out != "" || status != 1 || !strings.Contains(errs, `function "shout" not defined`) {
		t.Errorf("a function nobody gave: status %d, %q and %q", status, out, errs)
	}
	if _, _, status := ranFor(t, exe, data); status != 2 {
		t.Errorf("no template: status %d", status)
	}
}
