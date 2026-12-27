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
		dll, export, err := tg.dllOf(sym)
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
		if export != sym {
			name = fmt.Sprintf("%q == %s", name, export)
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

// A DLL'S FUNCTION IS A PAIR, THE DLL AND THE NAME IT EXPORTS (ADR 0169): raylib and user32 each export CloseWindow, and they are two functions. The module names one by its export alone, as C does, and
// by both, `user32!CloseWindow`, where the target has two of the name: its import library then says which export that is, so a program may call either, or both.

// CName is the name q's function has in the module.
func (tg *Target) CName(q Prim) string {
	names := tg.Printed().LLVMNames
	key := q.CSym + "!" + q.Lib
	if n, ok := names[key]; ok {
		return n
	}
	n := q.CSym
	if mine, err := tg.libOf(q); err == nil && !PlantSymbolIsItsName {
		for _, p := range tg.Prims.All() {
			if p.CSym != q.CSym && !declaresItself(p, q.CSym) {
				continue
			}
			if l, err := tg.libOf(p); err == nil && l != mine {
				n = mine + "!" + q.CSym
				break
			}
		}
	}
	names[key] = n
	return n
}

// PlantSymbolIsItsName names a DLL's function by its export alone, as before: a program calling raylib's CloseWindow was refused, user32 having one (TestTwoDLLsExportOneName).
var PlantSymbolIsItsName bool

// libOf is the DLL of a declaration that calls a C function: its `lib`, or the target's one `link` library.
func (tg *Target) libOf(p Prim) (string, error) {
	if p.Lib != "" {
		return strings.ToLower(p.Lib), nil
	}
	if len(tg.Link) != 1 {
		return "", fmt.Errorf("%s is declared with no `lib`, and the target links %d libraries, so no DLL is its (ADR 0169)", p.CSym, len(tg.Link))
	}
	return strings.ToLower(tg.Link[0]), nil
}

// dllOf is the DLL whose export sym is, and the export's name: said in the symbol where two have it (CName), and otherwise the `lib` of the declarations calling it, one DLL for all of them. A template
// whose `import` declares the symbol itself says its `lib` as they do.
func (tg *Target) dllOf(sym string) (lib, export string, err error) {
	if dll, name, ok := strings.Cut(sym, "!"); ok {
		return dll, name, nil
	}
	for _, p := range tg.Prims.All() {
		if p.CAt != nil || p.CSym != sym && !declaresItself(p, sym) || p.CSym == sym && tg.CName(p) != sym { // the other DLL's says so in its symbol
			continue
		}
		l, err := tg.libOf(p)
		if err != nil {
			return "", "", err
		}
		if lib != "" && lib != l {
			return "", "", fmt.Errorf("%s is declared in two DLLs, %s and %s (ADR 0169)", sym, min(lib, l), max(lib, l))
		}
		lib = l
	}
	if lib == "" {
		return "", "", fmt.Errorf("%s is imported, and no declaration of the target names its DLL (ADR 0169)", sym)
	}
	return lib, sym, nil
}

// importsSymbol says that a template's `import` declares sym as a DLL's.
// declaresItself says p's `import` declares the symbol and its `lib` is the symbol's DLL, as the target's own cosine does ucrtbase's.
func declaresItself(p Prim, sym string) bool {
	return p.CSym == "" && p.Lib != "" && strings.Contains(p.Import, "@"+sym) && importsSymbol(p.Import, sym)
}

func importsSymbol(text, sym string) bool {
	for _, m := range declareRe.FindAllStringSubmatch(text, -1) {
		if m[1] == sym {
			return true
		}
	}
	return false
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

// DLLFile is the file a declaration's `lib` names, by the rule of Windows' loader: .dll is added to a name that has no extension, and one that has one is the file's own, so `winspool.drv` is the
// printers' and Windows.Networking's is written whole.
func DLLFile(lib string) string {
	if strings.Contains(lib, ".") && !PlantEveryLibraryIsDll {
		return lib
	}
	return lib + ".dll"
}

// PlantEveryLibraryIsDll adds .dll to a name that has an extension: the program asks Windows for winspool.drv.dll, which is no file (TestALibrarysFileIsNamed).
var PlantEveryLibraryIsDll bool

// DefText is a DLL's module-definition file, as llvm-dlltool reads it.
func (d ImportDef) DefText() string {
	var b strings.Builder
	fmt.Fprintf(&b, "LIBRARY %s\nEXPORTS\n", DLLFile(d.DLL))
	for _, e := range d.Exports {
		fmt.Fprintf(&b, "  %s\n", e)
	}
	return b.String()
}
