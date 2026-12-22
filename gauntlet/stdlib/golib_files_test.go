package stdlib

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// filesPackages is the packages whose every template TestEveryTemplateIsGos gives to Go's compiler (golib-files-2026-12-22).
var filesPackages = []string{"go/embed", "go/io/ioutil", "go/os/signal", "go/flag", "go/io", "go/io/fs", "go/log/slog", "go/os", "go/os/exec", "go/os/user", "go/path/filepath"}

const (
	aField    = "a field read, the struct's projection; the survey generates its literal, not its projections"
	aFieldSet = "a field written, which the survey does not generate"
	aCallback = "a callback during the call (ADR 0143): the survey generates no function-typed parameter"
	overAny   = "a function over Go's `any`, which the survey does not generate"
	aNew      = "new(T): Go's zero value is a construct, not a name"
)

// exempts is one reason for several names of a module.
func exempts(into map[string]string, module, why string, names ...string) {
	for _, n := range names {
		into[module+"."+n] = why
	}
}

func init() {
	slogEx := map[string]string{"go/log/slog.NewRecord": "its pc is a uintptr, which the survey does not generate"}
	exempts(slogEx, "go/log/slog", "one of Go's conversions between a Level and its integer, which have no name", "LevelOf", "LevelInt")
	exempts(slogEx, "go/log/slog", "a record's address or its copy, &r and *r, which the survey does not generate", "RefOf", "RecordOf")
	exempts(slogEx, "go/log/slog/HandlerOptions", aNew, "zero")
	exempts(slogEx, "go/log/slog/HandlerOptions", aFieldSet, "SetAddSource", "SetLevel")
	exempts(slogEx, "go/log/slog", overAny, "Any", "AnyValue")
	exempts(slogEx, "go/log/slog/Value", overAny, "Any")
	exempts(slogEx, "go/log/slog/Attr", aField, "Key", "Value")
	exempts(slogEx, "go/log/slog/Record", aField, "Time", "Message", "Level", "PC")
	exempts(slogEx, "go/log/slog/Record", aCallback, "Attrs")
	exempts(slogEx, "go/log/slog/Source", aField, "File", "Function", "Line")
	exempts(slogEx, "go/log/slog/LevelVar", aNew, "new")
	handDeclared = append(handDeclared, handEntry{"go", "targets/go", "log/slog.oro",
		[]string{"go/log/slog", "go/log/slog/Logger", "go/log/slog/TextHandler", "go/log/slog/JSONHandler", "go/log/slog/MultiHandler", "go/log/slog/HandlerOptions",
			"go/log/slog/Level", "go/log/slog/Kind", "go/log/slog/LevelVar", "go/log/slog/Attr", "go/log/slog/Value", "go/log/slog/Record", "go/log/slog/Source"},
		nil, true, slogEx, []string{"go/log/slog/Handler", "go/log/slog/Leveler", "go/log/slog/LogValuer"}, nil})
}

func init() {
	handDeclared = append(handDeclared,
		handEntry{"go", "targets/go", "os/signal.oro", []string{"go/os/signal"}, nil, true, nil, nil, nil},
		handEntry{"go", "targets/go", "io/ioutil.oro", []string{"go/io/ioutil"}, nil, true, nil, nil, nil},
		handEntry{"go", "targets/go", "embed.oro", []string{"go/embed/FS"}, nil, true, map[string]string{"go/embed/FS.zero": aNew}, nil, nil})
}

// EVERY TEMPLATE IS GO'S. The check against the host compares a declaration's sets with Go's signature, and a program compiles the templates
// it calls. A template no program calls, its conversion wrong or its import missing, was compiled by nothing. Here each is the body of a Go
// function of its parameters, a file each so that an import is its own, and Go's compiler reads them all. A callback's argument is nil.
func TestEveryTemplateIsGos(t *testing.T) {
	tg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module templates\n\ngo 1.27\n")
	write("used.go", "package templates\n\nfunc used(...any) {}\n")
	n, names := 0, map[string]string{}
	var keys []string
	prims := map[string]emit.Prim{}
	for k, p := range tg.Prims.All() {
		prims[k], keys = p, append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		p, name := prims[k], k
		if p.LendOf != "" || strings.Contains(k, "#lend") {
			continue
		}
		if d, ok := emit.DeclaredName(k); ok {
			name = d
		} else if strings.Contains(k, "#") {
			continue // a variant the compiler derives
		}
		mine := false
		for _, g := range filesPackages {
			mine = mine || strings.HasPrefix(name, g+".") || regexp.MustCompile(`^`+g+`/[A-Z]\w*\.`).MatchString(name)
		}
		if !mine || p.Spec || p.Form == "" {
			continue
		}
		file := fmt.Sprintf("t%d.go", n)
		names[file] = name
		write(file, templateFile(n, p, tg))
		n++
	}
	if n < 60 {
		t.Fatalf("%d templates: the check reads nothing", n)
	}
	build := func() string {
		cmd := exec.Command("go", "build", "-gcflags=-e", "./...")
		cmd.Dir = dir
		out, _ := cmd.CombinedOutput()
		return string(out)
	}
	if out := build(); out != "" {
		t.Errorf("a template is not Go's:\n%s", regexp.MustCompile(`t\d+\.go`).ReplaceAllStringFunc(out, func(f string) string { return names[f] }))
	}
	// THE FAULT: a conversion left out, an int given where Go asks an int64
	p := prims["go/flag.Int64"]
	p.Form = strings.Replace(p.Form, "int64(%s)", "%s", 1)
	write("planted.go", templateFile(n, p, tg))
	if out := build(); !strings.Contains(out, "planted.go") {
		t.Errorf("planted: a template with its conversion left out was accepted: %q", out)
	}
}

// templateFile is a Go file whose one function's body is p's template, over parameters of the types p's sets are held as.
func templateFile(n int, p emit.Prim, tg *emit.Target) string {
	var params []string
	var holes []any
	paths := map[string]string{}
	for ty := range tg.Types { // a host type may be spelled with another package's name, `*time.Duration`
		if j := strings.LastIndex(ty, "."); j > 0 && strings.HasPrefix(ty, "go/") {
			paths[pathBase(ty[:j])] = strings.TrimPrefix(ty[:j], "go/")
		}
	}
	for i, a := range p.Args {
		if strings.HasPrefix(a, "callback ") {
			holes = append(holes, "nil")
			continue
		}
		for _, w := range strings.Fields(a) {
			if j := strings.LastIndex(w, "."); j > 0 && strings.HasPrefix(w, "go/") {
				paths[pathBase(w[:j])] = strings.TrimPrefix(w[:j], "go/")
			}
		}
		x := fmt.Sprintf("x%d", i)
		params, holes = append(params, x+" "+goTypeOf(a, tg)), append(holes, x)
	}
	for _, i := range append([]string{p.Import}, p.Externs...) {
		if i != "" {
			paths[pathBase(i)] = i
		}
	}
	body := fmt.Sprintf(p.Form, holes...)
	if p.Kind != "stmt" {
		body = "used(" + body + ")" // of any number of results
	}
	text := fmt.Sprintf("func f%d(%s) {\n\t%s\n}\n", n, strings.Join(params, ", "), body)
	head := "package templates\n\n"
	for q, path := range paths {
		if regexp.MustCompile(`\b` + q + `\.`).MatchString(text) {
			head += fmt.Sprintf("import %q\n", path)
		}
	}
	return head + text
}

// goTypeOf is the Go type a value of a declared set is held as: a scalar in int or, past it, uint64; an element in the narrowest width.
func goTypeOf(ty string, tg *emit.Target) string {
	for _, c := range []string{"array ", "buffer "} {
		if rest, ok := strings.CutPrefix(ty, c); ok {
			if lo, hi, ok := rangeOf(rest); ok {
				for _, w := range []struct{ lo, hi, ty string }{{"0", "255", "byte"}, {"0", "65535", "uint16"}, {"-2147483648", "2147483647", "int32"}} {
					if lo == w.lo && hi == w.hi {
						return "[]" + w.ty
					}
				}
			}
			return "[]" + goTypeOf(rest, tg)
		}
	}
	if rest, ok := strings.CutPrefix(ty, "cell "); ok {
		return "*" + goTypeOf(rest, tg)
	}
	if _, hi, ok := rangeOf(ty); ok {
		if len(hi) == 20 { // 2^63 - 1 has 19 digits
			return "uint64"
		}
		return "int"
	}
	return realization(tg)(ty)
}

func rangeOf(ty string) (lo, hi string, ok bool) {
	f := strings.Fields(ty)
	if len(f) != 3 || f[0] != "int" {
		return "", "", false
	}
	return f[1], f[2], true
}
