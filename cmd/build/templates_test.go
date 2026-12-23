package build

import (
	"bytes"
	"encoding/json"
	"fmt"
	htmltemplate "html/template"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"text/template"
	"text/template/parse"
)

// ranOver is one run of a built program: its output, its standard error and its status.
func ranOver(t *testing.T, exe, in string, args ...string) (string, string, int) {
	t.Helper()
	cmd := program(exe, args...)
	cmd.Stdin = strings.NewReader(in)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if ee, ok := err.(*exec.ExitError); ok {
		return stdout.String(), stderr.String(), ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return stdout.String(), stderr.String(), 0
}

// builtExample is a program of examples/ for Go, and a file of the test's.
func builtExample(t *testing.T, src string) string {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the path")
	}
	exe := filepath.Join(t.TempDir(), "p.exe")
	if err := run("../../targets", "../../examples/"+src, "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	return exe
}

func fileOf(t *testing.T, name, text string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// examples/text/render.oro IS text/template OVER A JSON TEXT (golib-text-2026-12-22): what it writes, and whether it fails, are what Go's own Execute gives over the
// same data decoded with UseNumber.
func TestRenderIsGosTemplateOverJson(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "text/render.oro")
	for _, c := range []struct {
		tmpl, data string
		more       []string
	}{
		{"Dear {{.name}},\n{{range $i, $x := .items}}{{$i}}: {{$x.what}} at {{$x.price}}\n{{else}}nothing\n{{end}}", `{"name": "Ana <x>", "items": [{"what": "tea", "price": 10000000}, {"what": "日本", "price": 2.50}]}`, nil},
		{"{{range .}}[{{.}}]{{end}}", `[1, "b", null, true, 1e400, {"b": 2, "a": 1}]`, nil},
		{"{{template \"foot\" .who}}", `{"who": "us"}`, []string{`{{define "foot"}}-- {{. | printf "%q"}}{{end}}`}},
		{"{{.missing}}", `{"name": 1}`, nil},
		{"before {{.a.b}} after", `{"a": 3}`, nil},
		{"{{.", `{}`, nil},
		{"{{.}}", `{"a": `, nil},
		{"", ``, nil},
	} {
		paths := []string{fileOf(t, "main.tmpl", c.tmpl)}
		want, status := "", 0
		tm, err := template.New("main.tmpl").Option("missingkey=error").Parse(c.tmpl)
		for i, m := range c.more {
			n := fmt.Sprintf("more%d.tmpl", i)
			paths = append(paths, fileOf(t, n, m))
			template.Must(tm.New(n).Parse(m))
		}
		if err == nil {
			d := json.NewDecoder(strings.NewReader(c.data))
			d.UseNumber()
			var v any
			if err = d.Decode(&v); err == nil {
				var b strings.Builder
				err = tm.Execute(&b, v)
				want = b.String()
			}
		}
		if err != nil {
			status = 1
		}
		got, stderr, code := ranOver(t, exe, c.data, paths...)
		if got != want || code != status || status == 1 && !strings.Contains(stderr, err.Error()) {
			t.Errorf("%q over %q: %q, status %d (%s), want %q, %d (%v)", c.tmpl, c.data, got, code, stderr, want, status, err)
		}
	}
	if _, _, code := ranOver(t, exe, "{}"); code != 2 {
		t.Errorf("no template: status %d, want 2", code)
	}
}

// examples/text/rows.oro IS html/template OVER EACH VALUE OF A STREAM: the page is the head, a row for each and the foot, each hole escaped for its context, and
// a wrong item is said by its number after the rows before it.
func TestRowsIsGosHtmlTemplateOverAStream(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "text/rows.oro")
	page := `{{define "head"}}<title>Orders</title><table>
{{end}}{{define "row"}}<tr title={{.name}}><td><a href="{{.url}}" onclick="f({{.}})">{{.name}}</a></td></tr>
{{end}}{{define "foot"}}</table><p>{{.}} rows</p>
{{end}}`
	var many strings.Builder
	for i := range 2000 {
		fmt.Fprintf(&many, `{"name": "n%d'\"<&>", "url": "/x?i=%d&y= z"}`+"\n", i, i)
	}
	for _, c := range []struct{ tmpl, in, says string }{
		{page, `{"name": "<script>alert(1)</script>", "url": "javascript:x"} {"name": 10000000, "url": "http://x.org/a b"}`, ""},
		{page, many.String(), ""},
		{page, "", ""},
		{page, `{"name": 1, "url": ""} {"name": 2}`, "rows: item 2:"},
		{page, `{"name": 1, "url": ""} {"name"`, "rows: item 2:"},
		{`{{define "head"}}h{{end}}`, `{}`, "rows: item 1:"},
		{`{{define "head"}}<a href='{{end}}`, `{}`, "rows: head:"},
	} {
		tm := htmltemplate.Must(htmltemplate.New("page.html").Option("missingkey=error").Parse(c.tmpl))
		var b strings.Builder
		status := 0
		if tm.ExecuteTemplate(&b, "head", "") != nil {
			status = 1
		}
		d := json.NewDecoder(strings.NewReader(c.in))
		d.UseNumber()
		for n := 0; status == 0; n++ {
			var v any
			if err := d.Decode(&v); err == io.EOF {
				if tm.ExecuteTemplate(&b, "foot", n) != nil {
					status = 1
				}
				break
			} else if err != nil || tm.ExecuteTemplate(&b, "row", v) != nil {
				status = 1
			}
		}
		got, stderr, code := ranOver(t, exe, c.in, fileOf(t, "page.html", c.tmpl))
		if got != b.String() || code != status || !strings.HasPrefix(stderr, c.says) || (stderr == "") != (c.says == "") {
			t.Errorf("over %.60q: status %d, %q, want %d, %q\n%.300s\n%.300s", c.in, code, stderr, status, c.says, got, b.String())
		}
	}
}

// asked is what uses writes of one file, by Go's own recursion over the trees.
func asked(name, text string) (out string, err error) {
	trees := map[string]*parse.Tree{}
	tr := parse.New(name)
	tr.Mode = parse.SkipFuncCheck
	if _, err := tr.Parse(text, "", "", trees); err != nil {
		return "", err
	}
	var names []string
	for n := range trees {
		names = append(names, n)
	}
	for i := range names { // in order
		for j := i + 1; j < len(names); j++ {
			if names[j] < names[i] {
				names[i], names[j] = names[j], names[i]
			}
		}
	}
	for _, n := range names {
		tr := trees[n]
		say := func(x parse.Node, what, s string) {
			at, _ := tr.ErrorContext(x)
			out += at + "\t" + what + "\t" + s + "\n"
		}
		var walk func(x parse.Node)
		branch := func(b parse.BranchNode) {
			walk(b.Pipe)
			walk(b.List)
			if b.ElseList != nil {
				walk(b.ElseList)
			}
		}
		walk = func(x parse.Node) {
			switch x := x.(type) {
			case *parse.ListNode:
				for _, y := range x.Nodes {
					walk(y)
				}
			case *parse.ActionNode:
				walk(x.Pipe)
			case *parse.IfNode:
				branch(x.BranchNode)
			case *parse.RangeNode:
				branch(x.BranchNode)
			case *parse.WithNode:
				branch(x.BranchNode)
			case *parse.PipeNode:
				for _, c := range x.Cmds {
					walk(c)
				}
			case *parse.CommandNode:
				for _, a := range x.Args {
					walk(a)
				}
			case *parse.ChainNode:
				say(x, "field", "."+strings.Join(x.Field, "."))
				walk(x.Node)
			case *parse.TemplateNode:
				say(x, "template", x.Name)
				if x.Pipe != nil {
					walk(x.Pipe)
				}
			case *parse.FieldNode:
				say(x, "field", x.String())
			case *parse.IdentifierNode:
				say(x, "function", x.String())
			case *parse.VariableNode:
				if len(x.Ident) > 1 {
					say(x, "field", x.String())
				}
			}
		}
		walk(tr.Root)
	}
	return out, nil
}

// examples/text/uses.oro WALKS A TEMPLATE'S TREE WITH NO RECURSION: a stack of the nodes that wait gives the leaves in the order Go's recursion does. A parenthesis nested
// 3,000 deep is read; a list wider than the stack is refused and not cut.
func TestUsesWalksATemplatesTree(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "text/uses.oro")
	texts := []string{
		`{{define "row"}}<td>{{.Name | upper}}</td>{{end}}
{{/* a comment */}}{{with $u := .User}}{{$u.Mail}}{{else}}{{.Guest.Name}}{{end}}
{{range $i, $x := .Items}}{{template "row" $x}}{{(index $x.Tags 0).Text.More}}{{break}}{{else}}{{template "none"}}{{end}}
{{if and .A (not .B) (lt 3 (len .C))}}x{{else if .D}}{{"s"}}{{nil | f true 1.5}}{{end}}{{block "last" .E}}{{.F}}{{end}}`,
		"", "plain", "{{" + strings.Repeat("(", 3000) + ".deep" + strings.Repeat(")", 3000) + "}}",
	}
	var paths []string
	want := ""
	for i, s := range texts {
		n := fmt.Sprintf("t%d.tmpl", i)
		w, err := asked(n, s)
		if err != nil {
			t.Fatal(err)
		}
		want += w
		paths = append(paths, fileOf(t, n, s))
	}
	if got, stderr, code := ranOver(t, exe, "", paths...); got != want || code != 0 || stderr != "" {
		t.Errorf("status %d, %s\n%s\nwant\n%s", code, stderr, got, want)
	}
	last, _ := asked("t0.tmpl", texts[0])
	got, stderr, code := ranOver(t, exe, "", fileOf(t, "bad.tmpl", "{{end}}"), fileOf(t, "wide.tmpl", strings.Repeat("{{.a}}", 1<<16+1)), paths[0])
	if got != last || code != 1 || !strings.Contains(stderr, "unexpected {{end}}") || !strings.Contains(stderr, "too deep") {
		t.Errorf("a file that does not parse and one too wide, then a right one: status %d, %q\n%.300s", code, stderr, got)
	}
}
