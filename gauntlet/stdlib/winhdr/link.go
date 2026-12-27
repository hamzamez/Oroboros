package winhdr

import (
	"debug/pe"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// WHICH DLL A FUNCTION IS IN, read off the SDK's import libraries (linkline-2026-09-13; moved here from the survey, which reads it too).

// NewestSDK is the include folder of the newest Windows SDK installed.
func NewestSDK() (string, error) {
	for _, root := range []string{
		`C:\Program Files (x86)\Windows Kits\10\Include`,
		`C:\Program Files\Windows Kits\10\Include`,
	} {
		ents, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		var vs []string
		for _, e := range ents {
			if e.IsDir() {
				vs = append(vs, e.Name())
			}
		}
		if len(vs) == 0 {
			continue
		}
		sort.Strings(vs)
		return filepath.Join(root, vs[len(vs)-1]), nil
	}
	return "", fmt.Errorf("no Windows SDK found; pass -sdk")
}

// archSymbols returns every symbol name an import library exports.
func archSymbols(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(b) < 68 || string(b[:8]) != "!<arch>\n" {
		return nil, fmt.Errorf("%s: not a COFF archive", filepath.Base(path))
	}
	if nm := strings.TrimSpace(string(b[8:24])); nm != "/" {
		return nil, fmt.Errorf("%s: first member is %q, not the linker member", filepath.Base(path), nm)
	}
	size, err := strconv.Atoi(strings.TrimSpace(string(b[56:66])))
	if err != nil || 68+size > len(b) {
		return nil, fmt.Errorf("%s: bad linker member size", filepath.Base(path))
	}
	c := b[68 : 68+size]
	if len(c) < 4 {
		return nil, fmt.Errorf("%s: empty linker member", filepath.Base(path))
	}
	n := int(binary.BigEndian.Uint32(c[:4]))
	if 4+4*n > len(c) {
		return nil, fmt.Errorf("%s: symbol count %d does not fit", filepath.Base(path), n)
	}
	names := c[4+4*n:]
	out := make([]string, 0, n)
	for s := 0; s < len(names) && len(out) < n; {
		e := s
		for e < len(names) && names[e] != 0 {
			e++
		}
		out = append(out, string(names[s:e]))
		s = e + 1
	}
	return out, nil
}

// LibIndex reads every import library in the SDK and returns three things the
// host states about itself:
//
//	idx    symbol -> the libraries whose linker member lists it
//	bind   symbol -> for each library, the DLL that library binds it to
//	dlls   library -> how many DLLs it binds to in all
//
// `bind` is the one that decides anything. A Windows import library is an
// archive of SHORT IMPORT objects, each an IMPORT_OBJECT_HEADER (Sig1 0x0000,
// Sig2 0xFFFF) followed by the symbol name and the DLL name, NUL-terminated —
// so which DLL a name resolves to through which library is not inferred, it is
// read. linkline-2026-09-13 first decided by counting a library's
// `__IMPORT_DESCRIPTOR_`s, called the split bimodal, and was wrong twice: 20
// libraries sit between 2 and 428 DLLs, and an "umbrella" like `onecore`
// binds `MulDiv` to kernel32.dll exactly as kernel32.lib does.
func LibIndex(sdkInclude string) (map[string][]string, map[string][]Binding, map[string]int, int, error) {
	return LibIndexOf(sdkInclude, "x64")
}

// LibIndexOf is LibIndex of one machine's libraries, x64 or x86, where a symbol is decorated: `_CreateFileA@28`.
func LibIndexOf(sdkInclude, machine string) (map[string][]string, map[string][]Binding, map[string]int, int, error) {
	root := filepath.Dir(filepath.Dir(sdkInclude)) // …/10/Include/<ver> -> …/10
	ver := filepath.Base(sdkInclude)
	idx := map[string][]string{}
	bind := map[string][]Binding{}
	dlls := map[string]int{}
	nlib := 0
	for _, sub := range []string{"um", "ucrt"} {
		dir := filepath.Join(root, "Lib", ver, sub, machine)
		libs, _ := filepath.Glob(filepath.Join(dir, "*"))
		sort.Strings(libs)
		for _, l := range libs {
			if e := strings.ToLower(filepath.Ext(l)); e != ".lib" {
				continue
			}
			syms, err := archSymbols(l)
			if err != nil {
				continue
			}
			nlib++
			base := strings.ToLower(strings.TrimSuffix(filepath.Base(l), filepath.Ext(l)))
			seen := map[string]bool{}
			for _, s := range syms {
				if strings.HasPrefix(s, "__IMPORT_DESCRIPTOR_") {
					dlls[base]++
					continue
				}
				// __imp_X is the same entry point; the plain name is enough.
				if strings.HasPrefix(s, "__imp_") || strings.HasPrefix(s, "__NULL_IMPORT") ||
					strings.HasSuffix(s, "_NULL_THUNK_DATA") || seen[s] {
					continue
				}
				seen[s] = true
				idx[s] = append(idx[s], base)
			}
			shortImports(l, func(sym, dll string, named bool) {
				bind[sym] = append(bind[sym], Binding{base, strings.ToLower(dll), named})
			})
		}
	}
	if nlib == 0 {
		return nil, nil, nil, 0, fmt.Errorf("no import libraries under %s", filepath.Join(root, "Lib", ver))
	}
	return idx, bind, dlls, nlib, nil
}

// Binding is one library's statement of which DLL a symbol resolves to.
// Named says the DLL exports the function by its name; an import by number alone is one no `declare` can name.
type Binding struct {
	Lib, DLL string
	Named    bool
}

// shortImports walks every member of an archive and reports each short import
// object's symbol and DLL. A member is 60 bytes of header, then its size in
// bytes, padded to an even offset.
func shortImports(path string, fn func(sym, dll string, named bool)) {
	b, err := os.ReadFile(path)
	if err != nil || len(b) < 8 || string(b[:8]) != "!<arch>\n" {
		return
	}
	for p := 8; p+60 <= len(b); {
		size, err := strconv.Atoi(strings.TrimSpace(string(b[p+48 : p+58])))
		if err != nil || p+60+size > len(b) {
			return
		}
		d := b[p+60 : p+60+size]
		if len(d) >= 20 && binary.LittleEndian.Uint16(d[0:]) == 0 && binary.LittleEndian.Uint16(d[2:]) == 0xFFFF {
			if n := int(binary.LittleEndian.Uint32(d[12:])); 20+n <= len(d) {
				if parts := strings.SplitN(string(d[20:20+n]), "\x00", 3); len(parts) >= 2 && parts[0] != "" {
					fn(parts[0], parts[1], binary.LittleEndian.Uint16(d[18:])>>2&7 != 0)
				}
			}
		}
		p += 60 + size
		if p%2 == 1 {
			p++
		}
	}
}

// APISet says whether a DLL name is an API SET contract rather than a DLL —
// `api-ms-win-core-…` and `ext-ms-win-…`, the host's own documented prefixes. A
// binding to one is resolved by the loader to whatever implements the contract
// on the machine it runs on.
func APISet(dll string) bool {
	return strings.HasPrefix(dll, "api-ms-win-") || strings.HasPrefix(dll, "ext-ms-win-")
}

// Linkage answers, for a generated declaration, which import library it may
// name. It is nil when the SDK's libraries could not be read, and then no
// declaration names one.
type Linkage struct {
	Idx  map[string][]string
	Bind map[string][]Binding
	DLLs map[string]int
	Base map[string]bool
	NLib int
	dec  map[string]string // rows.go's bytes86
}

// Resolve says which library a declaration of `name` may carry as its `lib`,
// and why when it may carry none. The question is which DLL the name MEANS, and
// the libraries answer it:
//
//	base      a library the target links into every program exports it: the
//	          program already imports from that library, so naming it binds
//	          nothing new — which is also how `kernel32` settles against
//	          `vertdll` without anyone choosing.
//	lib       every library that binds it names ONE real DLL. The library
//	          named is the one binding the fewest DLLs, so kernel32.lib over
//	          onecore.lib and avifil32.lib over vfw32.lib — the same DLL at run
//	          time either way, and the narrower library on the line.
//	tied      libraries bind it to DIFFERENT DLLs — `AbortPrinter` to
//	          winspool.drv and to spoolss.dll, which is the client API and the
//	          spooler's own side. The headers do not say which is meant, so this
//	          names neither and the linker refuses the call.
//	apiset    it is reachable only through an API set contract.
//	unbound   a library lists it and no short import object binds it — a
//	          static library, code rather than a DLL call.
//	none      no library in the SDK lists it at all.
func (lk *Linkage) Resolve(name string) (lib, why string) {
	if lk == nil {
		return "", "unmeasured"
	}
	libs := append([]string(nil), lk.Idx[name]...)
	sort.Strings(libs)
	for _, l := range libs {
		if lk.Base[l] {
			return l, "base"
		}
	}
	real := map[string][]string{}
	viaAPI := false
	for _, x := range lk.Bind[name] {
		if APISet(x.DLL) {
			viaAPI = true
			continue
		}
		real[x.DLL] = append(real[x.DLL], x.Lib)
	}
	switch {
	case len(real) == 1:
		for _, cands := range real {
			sort.Slice(cands, func(i, j int) bool {
				if lk.DLLs[cands[i]] != lk.DLLs[cands[j]] {
					return lk.DLLs[cands[i]] < lk.DLLs[cands[j]]
				}
				return cands[i] < cands[j]
			})
			return cands[0], "lib"
		}
	case len(real) > 1:
		var ds []string
		for d := range real {
			ds = append(ds, d)
		}
		sort.Strings(ds)
		return "", "tied:" + strings.Join(ds, " + ")
	case viaAPI:
		return "", "apiset"
	case len(libs) > 0:
		return "", "unbound"
	}
	return "", "none"
}

// libOf is a DLL's file as a declaration's `lib` writes it: without its .dll, which the loader adds to a name with no extension, and whole where it has a dot of its own (emit.DLLFile).
func libOf(file string) string {
	if stem, ok := strings.CutSuffix(file, ".dll"); ok && !strings.Contains(stem, ".") {
		return stem
	}
	return file
}

// DLLOf is the DLL that has the function, without its `.dll`, or why none can be named. It is Resolve's answer said as a declaration says it (ADR 0169): the
// DLL and not the library, which are not always one name (winspool.lib is winspool.drv's), and an API set's contract where nothing else has the function, which
// the loader resolves as it does a DLL.
func (lk *Linkage) DLLOf(name string) (dll, why string) {
	var got map[string]bool
	for pass := 0; pass < 2 && len(got) == 0; pass++ { // the DLLs, and then the API sets
		got = map[string]bool{}
		numbered := false
		base := ""
		for _, b := range lk.Bind[name] {
			if APISet(b.DLL) != (pass == 1) {
				continue
			}
			if !b.Named {
				numbered = true
				continue
			}
			got[b.DLL] = true
			if lk.Base[b.Lib] {
				base = b.DLL
			}
		}
		if base != "" {
			got = map[string]bool{base: true}
		}
		if len(got) == 0 && numbered {
			return "", "its DLL exports it by a number alone"
		}
	}
	var ds []string
	for d := range got {
		ds = append(ds, d)
	}
	sort.Strings(ds)
	switch {
	case len(ds) == 0 && len(lk.Idx[name]) > 0:
		return "", "it is a static library's, and no DLL's"
	case len(ds) == 0:
		return "", "no import library has it"
	case len(ds) > 1:
		return "", "it is in several DLLs, " + strings.Join(ds, " and ")
	}
	return libOf(ds[0]), ""
}

// dllExports are the names a DLL exports, read off its export table; none where it cannot be read.
func dllExports(path string) map[string]bool {
	out := map[string]bool{}
	f, err := pe.Open(path)
	if err != nil {
		return out
	}
	defer f.Close()
	h, ok := f.OptionalHeader.(*pe.OptionalHeader64)
	if !ok || h.NumberOfRvaAndSizes == 0 {
		return out
	}
	at := h.DataDirectory[0].VirtualAddress
	for _, s := range f.Sections {
		if at < s.VirtualAddress || at >= s.VirtualAddress+s.VirtualSize {
			continue
		}
		b, err := s.Data()
		if err != nil {
			return out
		}
		u32 := func(rva uint32) uint32 {
			if o := rva - s.VirtualAddress; int(o)+4 <= len(b) {
				return binary.LittleEndian.Uint32(b[o:])
			}
			return 0
		}
		n, names := u32(at+24), u32(at+32)
		for i := uint32(0); i < n; i++ {
			o := int(u32(names+4*i) - s.VirtualAddress)
			if o < 0 || o >= len(b) {
				continue
			}
			e := o
			for e < len(b) && b[e] != 0 {
				e++
			}
			out[string(b[o:e])] = true
		}
	}
	return out
}
