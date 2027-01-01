package winhdr

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// A HEADER THAT SAYS ITS INTERFACES IN C++ ALONE (d2d-2027-01-01). MIDL writes an interface twice, a class for C++ and a struct of one table for C, and com.go reads the second. Direct2D's and DirectWrite's headers have the
// first alone:
//
//	interface DX_DECLARE_INTERFACE("…") I : public B { STDMETHOD(m)(args) PURE; STDMETHOD_(R, n)(args) CONST PURE; … inline functions … };
//
// A class is its table: a table of B's functions and then of I's own, in their order, each given the object first. So the C that MIDL would have written is made here from the class's text, and everything after reads that. What the
// two do not share, and is said here:
//
//	a struct answered   C answers one that is as long as a register in it, and a method never does: it is given, after its object, the address of what it writes (com.go's byAddress). Microsoft's own C of Direct3D 12 says so too,
//	                    `D3D12_HEAP_DESC *(*GetDesc)(ID3D12Heap *This, D3D12_HEAP_DESC *RetVal)`
//	two methods of a name   Microsoft's compiler puts them in the table together and last first, and C has one field of a name: no table is written of such a class, nor of what extends it
//	a default, `= 1.0f`, a reference    C has neither: the one is left out, and the other is an address
//
// headers.txt says which: `classes d2d1.h`, whose C half has the rest, and `cplusplus dwrite.h`, of which C reads nothing and whose structs and enumerations are written as C's here too. That the C so made is the header's, clang is asked in C++,
// of the header itself (TestAClassIsItsTable).

var (
	reSlashes   = regexp.MustCompile(`//[^\n]*`)
	reClass     = regexp.MustCompile(`(?ms)^interface\s+\w+\(` + guid + `\)\s+(\w+)\s*:\s*public\s+(\w+)\s*\{(.*?)^\}\s*;`)
	reVirtual   = regexp.MustCompile(`(?s)\bSTDMETHOD(?:_\(([^()]+),\s*(\w+)\)|\((\w+)\))\s*\((.*?)\)\s*(?:CONST|const)?\s*PURE\s*;`)
	reDefault   = regexp.MustCompile(`([^<>=!])=\s*[\w.\-]+\s*(,|$)`)
	reForwardI  = regexp.MustCompile(`(?m)^interface\s+(\w+)\s*;`)
	reBareTag   = regexp.MustCompile(`(?ms)^(struct|enum|union)\s+(\w+)\s*\{(.*?)^\}\s*;`)
	reCast      = regexp.MustCompile(`static_cast<(\w+)>`)
	threeOfBase = "HRESULT (STDMETHODCALLTYPE *QueryInterface)(I *This, REFIID riid, _COM_Outptr_ void **ppvObject);\nULONG (STDMETHODCALLTYPE *AddRef)(I *This);\nULONG (STDMETHODCALLTYPE *Release)(I *This);\n"
)

// Tables is the C of a unit's C++ headers, each in its file's name.
func Tables(sdk string, classes, whole []string) (string, error) {
	var b strings.Builder
	own := map[string]string{"IUnknown": threeOfBase} // an interface's fields, the one it extends first
	for i, name := range append(append([]string(nil), classes...), whole...) {
		p := filepath.Join(sdk, "um", name)
		text, err := os.ReadFile(p)
		if err != nil {
			return "", err
		}
		c, err := CofClasses(string(text), i >= len(classes), own)
		if err != nil {
			return "", fmt.Errorf("%s: %v", name, err)
		}
		fmt.Fprintf(&b, "#line 1 \"%s\"\n%s\n", filepath.ToSlash(p), c)
	}
	return b.String(), nil
}

// CofClasses is a C++ header's interfaces in C; and, whole, all it has.
func CofClasses(text string, whole bool, own map[string]string) (string, error) {
	text = reSlashes.ReplaceAllString(strings.ReplaceAll(text, "\r", ""), "")
	var tables strings.Builder
	n := 0
	text = reClass.ReplaceAllStringFunc(text, func(s string) string {
		m := reClass.FindStringSubmatch(s)
		n++
		t := table(m[2], m[3], m[4], own)
		tables.WriteString(t)
		return t
	})
	if n == 0 {
		return "", fmt.Errorf("no interface is read in it")
	}
	if !whole {
		return tables.String(), nil
	}
	text = reForwardI.ReplaceAllString(text, "typedef struct $1 $1;")
	text = reBareTag.ReplaceAllString(text, "typedef $1 $2 {$3} $2;")
	text = reCast.ReplaceAllString(text, "($1)")
	return text, nil
}

func table(i, up, body string, own map[string]string) string {
	head := "typedef struct " + i + " " + i + ";\n"
	fields, ok := own[up]
	if !ok {
		return head
	}
	var b, undef strings.Builder
	b.WriteString(fields)
	seen := map[string]bool{}
	for _, f := range regexp.MustCompile(`\(STDMETHODCALLTYPE \*(\w+)\)`).FindAllStringSubmatch(fields, -1) {
		seen[f[1]] = true
	}
	for _, m := range reVirtual.FindAllStringSubmatch(body, -1) {
		r, name, args := "HRESULT", m[3], strings.Join(strings.Fields(m[4]), " ")
		if m[2] != "" {
			r, name = strings.TrimSpace(m[1]), m[2]
		}
		if seen[name] {
			return head
		}
		seen[name] = true
		args = strings.ReplaceAll(reDefault.ReplaceAllString(strings.ReplaceAll(args, ",", " ,"), "$1$2"), "&", "*")
		if args != "" {
			args = ", " + args
		}
		fmt.Fprintf(&b, "%s (STDMETHODCALLTYPE *%s)(I *This%s);\n", r, name, args)
		fmt.Fprintf(&undef, "#undef %s\n", name) // winuser.h: #define DrawText DrawTextA
	}
	own[i] = b.String()
	return head + undef.String() + "typedef struct " + i + "Vtbl {\n" + strings.ReplaceAll(b.String(), "(I *This", "("+i+" *This") + "} " + i + "Vtbl;\n"
}
