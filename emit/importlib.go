package emit

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// AN IMPORT LIBRARY IS A FUNCTION OF THE PROGRAM (ADR 0169).
//
// A linked program's undefined symbols are exactly the module's `declare
// dllimport` lines, and an import library is the set of triples (symbol, DLL,
// export name) that resolves them. Each declaration states its DLL (`lib`, or
// the target's one `link` library) and its symbol (`call F`), and on i686 the
// symbol stdcall decorates is F@N, N the bytes its parameters take on the
// stack, a function of the declared LLVM types; the export the DLL has is F,
// the decoration killed (`llvm-dlltool -k`). So the libraries are computed from
// the emitted module, one `.def` per DLL, and the build reads nothing installed
// but LLVM.

// ImportDef is one DLL's module-definition file: its name and its exports.
type ImportDef struct {
	DLL     string
	Exports []string
}

var declareRe = regexp.MustCompile(`(?m)^declare dllimport (?:\S+cc )?\S+ @"?([^"(\s]+)"?\((.*)\)\s*$`)

// ImportDefs are the import libraries the module code needs on triple, one
// per DLL, sorted, each export decorated as the triple's convention names it.
// A symbol no declaration of the target gives a DLL is refused, as is a
// parameter whose stack size the convention does not state.
func (tg *Target) ImportDefs(triple, code string) ([]ImportDef, error) {
	i686 := strings.HasPrefix(triple, "i686") || strings.HasPrefix(triple, "i386")
	by := map[string][]string{}
	for _, m := range declareRe.FindAllStringSubmatch(code, -1) {
		sym, params := m[1], m[2]
		dll, err := tg.dllOf(sym)
		if err != nil {
			return nil, err
		}
		name := sym
		if i686 && strings.Contains(m[0], "x86_stdcallcc") {
			n, err := stdcallBytes(params)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", sym, err)
			}
			if PlantDecorationShort && n > 0 {
				n -= 4
			}
			name = fmt.Sprintf("%s@%d", sym, n)
		}
		by[dll] = append(by[dll], name)
	}
	// Σ_RT(t)'s DLL half (ADR 0194): what the code generator may leave free in
	// any object, in every program's libraries, where the linker takes a symbol
	// only if an object names it, so a program with none imports none
	if !PlantRuntimeDLLUnlinked {
		for sym, lib := range tg.RuntimeDLL {
			by[strings.ToLower(lib)] = append(by[strings.ToLower(lib)], sym)
		}
	}
	dlls := make([]string, 0, len(by))
	for d := range by {
		dlls = append(dlls, d)
	}
	sort.Strings(dlls)
	out := make([]ImportDef, len(dlls))
	for i, d := range dlls {
		ex := by[d]
		sort.Strings(ex)
		out[i] = ImportDef{DLL: d, Exports: ex}
	}
	return out, nil
}

// RuntimeSymbols is Σ_RT(t) as the target declares it (ADR 0123, 0194), each symbol
// as the triple's objects spell it: its runtime module's exports and the DLLs', C's
// underscore before each on i686.
func (tg *Target) RuntimeSymbols() (map[string]bool, error) {
	under := ""
	if strings.HasPrefix(tg.Triple, "i686") || strings.HasPrefix(tg.Triple, "i386") {
		under = "_"
	}
	out := map[string]bool{}
	for s := range tg.RuntimeDLL {
		out[under+s] = true
	}
	if tg.Runtime != "" {
		text, err := tg.RuntimeText()
		if err != nil {
			return nil, err
		}
		for _, m := range runtimeExportRe.FindAllSubmatch(text, -1) {
			out[string(m[1])] = true
		}
	}
	return out, nil
}

var runtimeExportRe = regexp.MustCompile(`(?m)^define .*@"\\01([^"]+)"\(`)

// PlantRuntimeDLLUnlinked leaves the code generator's symbols out of the import
// libraries, as before ADR 0194: a frame past a page, or a double, does not link
// (TestASymbolTheCodeGeneratorNeedsIsADLLs).
var PlantRuntimeDLLUnlinked bool

// PlantDecorationShort decorates each stdcall symbol four bytes short: the
// import library then names symbols the module does not call, and the link
// fails (TestAnImportLibraryIsAFunctionOfTheProgram).
var PlantDecorationShort bool

// dllOf is the DLL whose export sym is: the `lib` of the declarations calling
// it, one DLL for all of them, or the target's one `link` library for a
// declaration with none.
func (tg *Target) dllOf(sym string) (string, error) {
	lib := ""
	for _, p := range tg.Prims.All() {
		if p.CSym != sym {
			continue
		}
		l := p.Lib
		if l == "" {
			if len(tg.Link) != 1 {
				return "", fmt.Errorf("%s is declared with no `lib`, and the target links %d libraries, so no DLL is its (ADR 0169)", sym, len(tg.Link))
			}
			l = tg.Link[0]
		}
		if lib != "" && !strings.EqualFold(lib, l) {
			return "", fmt.Errorf("%s is declared in two DLLs, %s and %s (ADR 0169)", sym, lib, l)
		}
		lib = l
	}
	if lib == "" {
		return "", fmt.Errorf("%s is imported, and no declaration of the target names its DLL (ADR 0169)", sym)
	}
	return strings.ToLower(lib), nil
}

var byvalRe = regexp.MustCompile(`^ptr byval\(\[(\d+) x i8\]\)`)

// stdcallBytes is N in F@N: each parameter's stack slots in bytes on i686,
// a 32-bit or narrower integer or a pointer 4, a 64-bit integer or a double
// 8, a struct by value its size rounded up to 4 (the callee pops them, and the
// decoration names the count).
func stdcallBytes(params string) (int, error) {
	n := 0
	for _, p := range strings.Split(params, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if m := byvalRe.FindStringSubmatch(p); m != nil {
			k, _ := strconv.Atoi(m[1])
			n += (k + 3) / 4 * 4
			continue
		}
		ty := strings.Fields(p)[0]
		switch ty {
		case "ptr", "i1", "i8", "i16", "i32", "float":
			n += 4
		case "i64", "double":
			n += 8
		default:
			return 0, fmt.Errorf("a parameter of LLVM type %s, whose stdcall size is not stated (ADR 0169)", p)
		}
	}
	return n, nil
}

// DefText is a DLL's module-definition file, as llvm-dlltool reads it.
func (d ImportDef) DefText() string {
	var b strings.Builder
	fmt.Fprintf(&b, "LIBRARY %s.dll\nEXPORTS\n", d.DLL)
	for _, e := range d.Exports {
		fmt.Fprintf(&b, "  %s\n", e)
	}
	return b.String()
}
