package winhdr

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// THE SDK'S HEADERS, READ. The preprocessor is clang's, on the triple a program is built for, so what a header says under `#if` is what a program gets; SAL's names are defined nowhere (`sal.h` below), so
// they are left standing in the text, where the header wrote them, and the reader takes them with what they annotate.

// Triples are the two members of the windows family.
var Triples = map[string]string{"x64": "x86_64-pc-windows-msvc", "x86": "i686-pc-windows-msvc"}

// Unit is one text given to clang: headers.txt.
type Unit struct {
	Name                  string
	Defines, Before, Read []string
	Classes, Whole        []string // the headers whose interfaces C++ alone has, and those C reads nothing of (classes.go)
	Tables                string   // those in C
}

// Units reads headers.txt.
func Units(path string) ([]Unit, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []Unit
	for n, l := range strings.Split(string(b), "\n") {
		if l == "" || l[0] == '#' {
			continue
		}
		k, v, _ := strings.Cut(l, " ")
		if k != "unit" && len(out) == 0 {
			return nil, fmt.Errorf("%s:%d: %q before a unit", path, n+1, l)
		}
		switch k {
		case "unit":
			out = append(out, Unit{Name: v})
		case "define":
			out[len(out)-1].Defines = append(out[len(out)-1].Defines, v)
		case "before":
			out[len(out)-1].Before = append(out[len(out)-1].Before, v)
		case "read":
			out[len(out)-1].Read = append(out[len(out)-1].Read, v)
		case "classes":
			out[len(out)-1].Classes = append(out[len(out)-1].Classes, v)
		case "cplusplus":
			out[len(out)-1].Whole = append(out[len(out)-1].Whole, v)
		default:
			return nil, fmt.Errorf("%s:%d: %q is no line of a unit's", path, n+1, l)
		}
	}
	for i, u := range out {
		if len(u.Classes)+len(u.Whole) == 0 {
			continue
		}
		sdk, err := NewestSDK()
		if err != nil {
			return nil, err
		}
		if out[i].Tables, err = Tables(sdk, u.Classes, u.Whole); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Source is the unit's C text.
func (u Unit) Source() string {
	var b strings.Builder
	for _, d := range u.Defines {
		b.WriteString("#define " + d + "\n")
	}
	for _, h := range append(append([]string(nil), u.Before...), u.Read...) {
		b.WriteString("#include <" + h + ">\n")
	}
	if u.Tables != "" { // lines after it are counted again as they stand, in a file of this name
		b.WriteString(u.Tables)
		fmt.Fprintf(&b, "#line %d \"after.c\"\n", strings.Count(b.String(), "\n")+2)
	}
	return b.String()
}

// Clang is where LLVM's clang is.
func Clang() (string, error) {
	c := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "LLVM", "bin", "clang.exe")
	if _, err := os.Stat(c); err != nil {
		return "", fmt.Errorf("no clang at %s", c)
	}
	return c, nil
}

// Module is a header's name as a module's, case-folded (ADR 0126).
func Module(path string) string {
	path = strings.ReplaceAll(path, "\\", "/")
	return strings.ToLower(strings.TrimSuffix(path[strings.LastIndex(path, "/")+1:], ".h"))
}

// Macro is an object-like `#define`, or an enumerator.
type Macro struct {
	Name, Body string
	Mod        string
	Enum       bool // an enumerator
	Unit       int  // the unit it was read in
}

// Header is a unit read: its declarations, and its macros in their order.
type Header struct {
	*Reader
	Macros []Macro
	IsSDK  []bool // of each file, that it is of the SDK's um or shared
}

// IN, OUT and OPTIONAL are defined as nothing by a dozen headers, most of them where nobody has: each stands for itself before every header read. And ddraw.h
// defines IUnknown as void, which every header after it was read with: an object was any address.
var standing = regexp.MustCompile(`(?m)^#include `)

const words3 = "#undef IUnknown\n#undef IN\n#define IN IN\n#undef OUT\n#define OUT OUT\n#undef OPTIONAL\n#define OPTIONAL OPTIONAL\n"

// Preprocess is the unit after clang's preprocessor, its macros kept.
func Preprocess(clang, sdk, triple string, u Unit) ([]byte, error) {
	dir, err := os.MkdirTemp("", "winhdr")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	// specstrings.h ends in specstrings_strict.h, which defines the family of _Outptr_ and SAL's first names as nothing, and it is not read; it is no_sal2.h that follows where nobody defines _Outptr_, and it stands for
	// itself here
	for name, text := range map[string]string{"sal.h": "#pragma once\n#define _Outptr_ _Outptr_\n", "specstrings_strict.h": "", "unit.c": standing.ReplaceAllString(u.Source(), words3+"$0")} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			return nil, err
		}
	}
	src := filepath.Join(dir, "unit.c")
	var out, errs bytes.Buffer
	c := exec.Command(clang, "-E", "-dD", "-w", "--target="+triple, "-I", dir, "-isystem", filepath.Join(sdk, "um"), "-isystem", filepath.Join(sdk, "shared"), src)
	c.Stdout, c.Stderr = &out, &errs
	if err := c.Run(); err != nil {
		return nil, fmt.Errorf("%s: %v\n%s", u.Name, err, errs.String())
	}
	return out.Bytes(), nil
}

// ReadUnit reads a unit's declarations on a triple.
func ReadUnit(clang, sdk, triple string, u Unit) (*Header, error) {
	text, err := Preprocess(clang, sdk, triple, u)
	if err != nil {
		return nil, err
	}
	h := &Header{Reader: NewReader()}
	files := map[string]int{}
	last := map[string]int{} // a macro's place in Macros, for what undefines it
	var toks []Tok
	file, pack := 0, 0
	var stack []int
	isSDK := func(p string) bool {
		p = strings.ToLower(filepath.Clean(p))
		for _, d := range []string{"um", "shared"} {
			if strings.HasPrefix(p, strings.ToLower(filepath.Join(sdk, d))+string(filepath.Separator)) {
				return true
			}
		}
		return false
	}
	for len(text) > 0 {
		line := text
		if i := bytes.IndexByte(text, '\n'); i >= 0 {
			line, text = text[:i], text[i+1:]
		} else {
			text = nil
		}
		s := strings.TrimRight(string(line), "\r")
		if !strings.HasPrefix(strings.TrimLeft(s, " \t"), "#") {
			toks = Lex(toks, s, file, pack)
			continue
		}
		f := strings.Fields(s)
		switch {
		case f[0] == "#" && len(f) > 2 && f[1][0] >= '0' && f[1][0] <= '9':
			q := s[strings.Index(s, "\"") : strings.LastIndex(s, "\"")+1]
			name, err := strconv.Unquote(q)
			if err != nil {
				return nil, err
			}
			k, ok := files[name]
			if !ok {
				k = len(h.Files)
				files[name], h.Files, h.IsSDK = k, append(h.Files, name), append(h.IsSDK, isSDK(name))
			}
			file = k
		case f[0] == "#define" && len(f) > 1:
			rest := strings.TrimSpace(s[strings.Index(s, "#define")+7:])
			j := 0
			for j < len(rest) && (isWord(rest[j:j+1]) && rest[j] != '"' && rest[j] != '\'') {
				j++
			}
			if j < len(rest) && rest[j] == '(' || file >= len(h.IsSDK) || !h.IsSDK[file] {
				continue
			}
			last[rest[:j]] = len(h.Macros)
			h.Macros = append(h.Macros, Macro{Name: rest[:j], Body: strings.TrimSpace(rest[j:]), Mod: Module(h.Files[file])})
		case f[0] == "#undef" && len(f) > 1:
			if k, ok := last[f[1]]; ok {
				h.Macros[k].Name = ""
			}
		case f[0] == "#pragma" && len(f) > 1 && strings.HasPrefix(f[1], "pack"):
			args := strings.Split(strings.Trim(strings.Join(f[1:], "")[4:], "()"), ",")
			for _, a := range args {
				switch n, err := strconv.Atoi(a); {
				case a == "push":
					stack = append(stack, pack)
				case a == "pop" && len(stack) > 0:
					pack, stack = stack[len(stack)-1], stack[:len(stack)-1]
				case a == "":
					pack = 0
				case err == nil:
					pack = n
				}
			}
		}
	}
	h.Read(toks)
	return h, nil
}
