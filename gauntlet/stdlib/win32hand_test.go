package stdlib

import (
	"errors"
	"fmt"
	"io/fs"
	"math/big"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/gauntlet/stdlib/winhdr"
)

// A WIN32 DECLARATION WRITTEN BY HAND IS ITS PROTOTYPE (ADR 0094, 0126).
//
// Win32 is by header: `windows/H` in targets/win32 is header H.h, written by
// hand, and the survey emits the same header's declarable prototypes as `win/H`
// (ADR 0022: the generator is the checker of the mechanical half). Both are
// loaded into ONE target, the generated files a layer over targets/, so every
// type name resolves by the same definitions, the data model's among them, and
// a hand declaration agrees with the SDK's when:
//
//   - its callee, convention, library and kind are the generated one's;
//   - its C arguments, its parameters or its argument terms (ADR 0118), are as
//     many as the prototype's, and each is passed as the prototype's is: the
//     same LLVM type, and for an integer the same set, since a C integer's set
//     is its type's whole value set and so determines its width and its sign;
//   - a pointer it passes is a pointer the prototype takes: `ptr`, a cell for
//     an out-parameter (ADR 0048), a byte table's elements, or null, where the
//     SDK has a pointer or a C string; a C string only where the SDK has one;
//   - its result is the prototype's, an integer result a subset of it (a claim
//     a person justifies, ADR 0022), and ∅ where the SDK's is a void the
//     header marks DECLSPEC_NORETURN (ADR 0090).
//
// A name the generator cannot declare is EXEMPT, with its reason, and an
// exemption the generator could meet is refused, so none goes stale. A checker
// that cannot fail proves nothing: each of win32Mistakes is planted and must be
// caught.
func TestWin32DeclarationsAreTheirPrototypes(t *testing.T) {
	s := surveyOf(t, "win32")
	hand, err := emit.LoadTarget(filepath.Join(root, "targets", "windows"))
	if err != nil {
		t.Fatal(err)
	}
	written := byHand(t)
	modules := map[string]bool{}
	for n, p := range hand.Prims.All() {
		// a family's member (ADR 0141) is checked against the prototype of
		// the function it calls, in that function's header; a raw call (an
		// Option result or argument, ADR 0146) as its declaration
		n = declOf(n)
		if p.CSym != "" && strings.HasPrefix(n, "windows/") && written(n) && !isMember(n, p) {
			modules[n[:strings.LastIndex(n, ".")]] = true
		}
	}
	if len(modules) == 0 {
		t.Fatal("targets/windows declares no Win32 header module, so nothing is checked")
	}
	// THE GENERATED HEADERS AS A LAYER over the built-in targets, the way an
	// acceptance program loads them.
	layer := t.TempDir()
	if err := os.MkdirAll(filepath.Join(layer, "windows"), 0o755); err != nil {
		t.Fatal(err)
	}
	for m := range modules {
		h := strings.TrimPrefix(m, "windows/")
		b, err := os.ReadFile(filepath.Join(s.runs[0].emit, h+".oro"))
		if errors.Is(err, fs.ErrNotExist) { // a header the survey does not read: clang is asked of it (TestWin32sDraftsAreClangs)
			delete(modules, m)
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(layer, "windows", h+".oro"), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tg, err := emit.LoadTargetLayers("windows", []string{layer, filepath.Join(root, "targets")})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	members := 0
	raw := map[string]string{} // a declaration's name → its raw call's, where it has one
	for n, p := range tg.Prims.All() {
		if d := declOf(n); d != n {
			raw[d] = n
			n = d
		}
		// a segment variant is derived from its declaration, which is checked
		// against the prototype in its place (ADR 0132), as a lending variant is
		// (emit/lend.go)
		if p.CSym != "" && modules[moduleOfName(n)] && written(n) && !strings.Contains(n, "#seg") && p.LendOf == "" &&
			!isMember(n, p) { // a member is checked below, in its family's header or in another
			names = append(names, n)
		}
		// A FAMILY'S MEMBER (ADR 0084's P5, ADR 0141): its C arguments against
		// the SDK's declaration of the function it calls, a constant within the
		// prototype's set at its position.
		if p.CSym != "" && strings.HasPrefix(n, "windows/") && written(n) && isMember(n, p) {
			g, ok := sdkByCSym(tg, p.CSym)
			if _, macro := win32Exempt["windows/winnt."+p.CSym]; !ok && macro {
				continue // a reader of what a message lends: a macro in the SDK, checked by its prototype here
			}
			if !ok {
				t.Errorf("%s is a member of %s's family, and the SDK declares no %s", n, p.CSym, p.CSym)
				continue
			}
			if err := agreeC(tg, n, p, g); err != nil {
				t.Error(err)
			}
			members++
		}
	}
	sort.Strings(names)
	if members == 0 {
		t.Error("no family member is checked: SendMessageA's members (richedit) went unread")
	}
	// THE MEMBER CHECK CAN FAIL: a member one argument short, and one whose
	// constant is of another width than the prototype's, are each caught.
	if g, ok := sdkByCSym(tg, "SendMessageA"); ok {
		short := func(p *emit.Prim) { p.CArgs = p.CArgs[:len(p.CArgs)-1] }
		wide := func(p *emit.Prim) {
			for i := range p.CArgs {
				if p.CArgs[i].Kind == emit.CConst {
					p.CArgs[i].Set = "int 0 65535"
				}
			}
		}
		for what, f := range map[string]func(*emit.Prim){"one argument short": short, "a constant of another width": wide} {
			n, p := mutateC(tg, "windows/richedit.ExGetSel", f)
			if err := agreeC(tg, n, p, g); err == nil {
				t.Errorf("planted: a member %s (%s) was not caught", what, n)
			}
		}
	}
	prim := func(n string) emit.Prim {
		if r, ok := raw[n]; ok {
			return tg.Prims.At(r)
		}
		return tg.Prims.At(n)
	}
	rows, err := winhdr.ReadRows(win32Dir())
	if err != nil {
		t.Fatal(err)
	}
	evident := map[string]bool{}
	dll := map[string]string{} // the DLL each function is in, by the import library that binds it, or by exports.py where none of the SDK's names it
	for _, r := range rows {
		if r.Kind == "fn" {
			evident["windows/"+r.Header+"."+r.Name] = true
			dll["windows/"+r.Header+"."+r.Name] = r.Facts["dll"]
		}
	}
	checked, clangs := 0, 0
	for _, n := range names {
		g, inSDK := sdkPrim(tg, n)
		why, exempt := win32Exempt[n]
		switch {
		case exempt && inSDK:
			t.Errorf("%s is exempt (%s), and the survey declares it: the exemption is stale", n, why)
		case exempt:
		case !inSDK && evident["windows/"+strings.TrimPrefix(moduleOfName(n), "windows/")+"."+prim(n).CSym]:
			clangs++ // the survey cannot read its header's line, and its prototype is in the evidence: TestWin32sDraftsAreClangs asks clang of it
		case lacksPrototype(tg, n):
			t.Errorf("%s is declared by hand and the SDK's %s declares no such function", n, moduleOfName(n))
		default:
			// the evidence has the DLL, which a declaration names, and the survey the import library, whose name may be another: winspool.lib is winspool.drv's
			if d := dll["windows/"+strings.TrimPrefix(moduleOfName(n), "windows/")+"."+g.CSym]; g.Lib == "" || d != "" {
				g.Lib = d
			}
			if err := agreeC(tg, n, prim(n), g); err != nil {
				t.Error(err)
			}
			checked++
		}
	}
	// AN OPTIONAL HANDLE IS AN OPTION (ADR 0146 item 5), both ways: a hand
	// parameter is Option(K) exactly where the SDK marks the handle at its C
	// position `_opt_`, the generator's list (win32.go's optional-handles.txt)
	opt, err := optionalHandles(filepath.Join(s.runs[0].emit, "optional-handles.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range checkOptional(tg, names, prim, opt) {
		t.Error(e)
	}
	{
		// the faults: CreateFileA's template a bare HANDLE, CloseHandle's an Option
		bad := func(n string, f func(*emit.Prim)) func(string) emit.Prim {
			return func(m string) emit.Prim {
				q := prim(m)
				if m == n {
					q.OptArgs = append([]int(nil), q.OptArgs...)
					f(&q)
				}
				return q
			}
		}
		if len(checkOptional(tg, names, bad("windows/fileapi.CreateFileA", func(q *emit.Prim) { q.OptArgs = nil }), opt)) == 0 {
			t.Error("planted: an _In_opt_ handle declared bare was not caught")
		}
		// and a pointer the SDK lets be NULL, its security attributes, an address: no program could call it
		if len(checkOptional(tg, names, bad("windows/fileapi.CreateFileA", func(q *emit.Prim) { q.OptArgs = q.OptArgs[1:] }), opt)) == 0 {
			t.Error("planted: an _In_opt_ pointer declared bare was not caught")
		}
		if len(checkOptional(tg, names, bad("windows/handleapi.CloseHandle", func(q *emit.Prim) { q.OptArgs = []int{0} }), opt)) == 0 {
			t.Error("planted: an _In_ handle declared Option was not caught")
		}
	}
	for n, why := range win32Exempt {
		if prim(n).CSym == "" {
			t.Errorf("%s is exempt (%s), and no hand file declares it: the exemption is dead", n, why)
		}
	}
	if checked < len(names)-len(win32Exempt)-clangs || checked == 0 {
		t.Fatalf("%d of %d hand declarations checked", checked, len(names))
	}
	t.Logf("%d hand declarations in %d headers agree with their prototypes; %d exempt, %d clang's", checked, len(modules), len(win32Exempt), clangs)

	for what, plant := range win32Mistakes {
		n, p := plant(tg)
		if err := agreeC(tg, n, p, sdkOf(tg, n)); err == nil {
			t.Errorf("planted: %s (%s) was not caught", what, n)
		}
	}
	// A NAME THE SDK LACKS, the coverage half: planted in a hand module, the
	// loop above must have refused it.
	tg.SetPrim("windows/fileapi.Bogus", tg.Prims.At(emit.RawName("windows/fileapi.CreateFileA")))
	if _, ok := sdkPrim(tg, "windows/fileapi.Bogus"); ok || !lacksPrototype(tg, "windows/fileapi.Bogus") {
		t.Error("planted: a name the SDK lacks was not caught")
	}
	tg.DeletePrim("windows/fileapi.Bogus")
}

// byHand says a name is one a person declared, above the line below which gauntlet/stdlib/wingen.go drafts (win32draft_test.go checks those).
func byHand(t *testing.T) func(string) bool {
	hand, err := winhdr.ReadHand(filepath.Join(root, "targets"))
	if err != nil {
		t.Fatal(err)
	}
	return func(n string) bool {
		m, f, _ := strings.Cut(strings.TrimPrefix(n, "windows/"), ".")
		f, _, _ = strings.Cut(f, "#")
		h := hand[m]
		return h != nil && h.Fns[f]
	}
}

// lacksPrototype is the loop's refusal of a hand name: not exempt, and no
// generated declaration of the name.
func lacksPrototype(tg *emit.Target, n string) bool {
	_, inSDK := sdkPrim(tg, n)
	_, exempt := win32Exempt[n]
	return !inSDK && !exempt
}

// win32Exempt: the hand declarations the generator cannot produce, each with why.
var win32Exempt = map[string]string{
	"windows/winnt.RtlZeroMemory":  "winnt.h writes it as a macro over memset; kernel32 exports the function",
	"windows/winnt.MoveMemory":     "RtlMoveMemory by its C prototype, addresses, what a target's own terms call (ADR 0200)",
	"windows/winnt.Copy":           "RtlMoveMemory from an address, a target's own",
	"windows/winnt.lstrcpy":        "lstrcpynA from an address, a target's own",
	"windows/winnt.lstrlen":        "lstrlenA of an address, a target's own",
	"windows/winnt.lstrcpyW":       "lstrcpynW from an address, a target's own",
	"windows/winnt.lstrlenW":       "lstrlenW of an address, a target's own",
	"windows/dpapi.LocalFree":      "LocalFree of the address a DATA_BLOB holds, a target's own",
	"windows/dpapi.put":            "RtlMoveMemory into the heap, a target's own",
	"windows/winbase.LockedText":   "lstrcpynA from a locked block, whose address is a kind of its own (ADR 0261 item 6)",
	"windows/winbase.LockedLength": "lstrlenA of a locked block",
	"windows/winnt.RtlMoveMemory":  "winnt.h writes it as a macro over memmove; kernel32 exports the function",
	"windows/fileapi.ReadFile":     "the survey cannot resolve LPOVERLAPPED's typedef",
	"windows/heapapi.HeapFree":     "the survey cannot resolve the `__drv_freesMem(Mem) LPVOID` parameter",
	"windows/fileapi.SetFilePointerEx": "LARGE_INTEGER by value, a union the survey counts as a struct; " +
		"its eight bytes cross as an i64 does on both triples",
	"windows/winuser.PtInRect": "POINT by value, which the survey refuses; its passing is the ABI's, measured " +
		"against clang on both triples (ADR 0129, TestAStructIsPassedByValue)",
	"windows/winuser.EnumWindows": "a function pointer, WNDENUMPROC, which the survey refuses; its C signature is " +
		"`repr WNDENUMPROC c(h, ctx) stdcall`, run on both triples (ADR 0143, " +
		"TestACallbackCapturesItsEnvironmentThroughTheContextWord)",
	"windows/winuser.DialogBoxIndirectParamA": "a function pointer, DLGPROC, which the survey refuses; its C signature is " +
		"`repr DLGPROC c(h, m, w, l) stdcall`, run on both triples (TestTinyRetroPadsGoTo)",
	"windows/winnls.EnumSystemGeoID": "a function pointer, GEO_ENUMPROC, which the survey refuses; its C signature is " +
		"`repr GEO_ENUMPROC c(g) stdcall`, no context word, run on both triples (ADR 0143, " +
		"TestACallbackCapturesItsEnvironmentThroughTheContextWord)",
	"windows/synchapi.InitOnceExecuteOnce": "a function pointer, PINIT_ONCE_FN, which the survey refuses, and " +
		"INIT_ONCE a union of one pointer; its C signature is `repr INIT_ONCE_FN c(o, ctx, c) stdcall`, run " +
		"on both triples (ADR 0143, TestACellWrittenInACallbackOnEveryTarget)",
}

// win32Mistakes are the errors a person could make writing a header by hand,
// each planted on a copy of one declaration.
var win32Mistakes = map[string]func(tg *emit.Target) (string, emit.Prim){
	"a library not the SDK's": func(tg *emit.Target) (string, emit.Prim) {
		return mutateC(tg, "windows/fileapi.CreateFileA", func(p *emit.Prim) { p.Lib = "user32" })
	},
	"a callee not the SDK's": func(tg *emit.Target) (string, emit.Prim) {
		return mutateC(tg, "windows/fileapi.CreateFileA", func(p *emit.Prim) { p.CSym = "CreateFileW" })
	},
	"a convention not the SDK's": func(tg *emit.Target) (string, emit.Prim) {
		return mutateC(tg, "windows/winuser.ShowWindow", func(p *emit.Prim) { p.CConv = "cdecl" })
	},
	"an argument of another width": func(tg *emit.Target) (string, emit.Prim) {
		return mutateC(tg, "windows/fileapi.CreateFileA", func(p *emit.Prim) { p.Args[1] = "int 0 65535" })
	},
	"an argument of the other sign": func(tg *emit.Target) (string, emit.Prim) {
		return mutateC(tg, "windows/winuser.ShowWindow", func(p *emit.Prim) { p.Args[1] = "int 0 4294967295" })
	},
	"a 64-bit unsigned argument read as the word": func(tg *emit.Target) (string, emit.Prim) {
		return mutateC(tg, "windows/heapapi.HeapAlloc", func(p *emit.Prim) { p.Args[2] = "int" })
	},
	"a 64-bit unsigned argument narrowed to the word's naturals": func(tg *emit.Target) (string, emit.Prim) {
		return mutateC(tg, "windows/heapapi.HeapAlloc", func(p *emit.Prim) { p.Args[2] = "int 0 9223372036854775807" })
	},
	"a C argument dropped": func(tg *emit.Target) (string, emit.Prim) {
		return mutateC(tg, "windows/winuser.SetWindowPos", func(p *emit.Prim) { p.Args = p.Args[:len(p.Args)-1] })
	},
	"a C string where the SDK passes a pointer": func(tg *emit.Target) (string, emit.Prim) {
		return mutateC(tg, "windows/heapapi.HeapAlloc", func(p *emit.Prim) { p.Args[0] = "string" })
	},
	"a result of another width": func(tg *emit.Target) (string, emit.Prim) {
		return mutateC(tg, "windows/handleapi.CloseHandle", func(p *emit.Prim) { p.Result = "int 0 65535" })
	},
	"a result wider than the SDK's": func(tg *emit.Target) (string, emit.Prim) {
		return mutateC(tg, "windows/winuser.GetKeyState", func(p *emit.Prim) { p.Result = "int -2147483648 2147483647" })
	},
	"a statement where the SDK answers": func(tg *emit.Target) (string, emit.Prim) {
		return mutateC(tg, "windows/errhandlingapi.GetLastError", func(p *emit.Prim) { p.Kind = "stmt" })
	},
}

// mutateC copies a declaration, its slices included, and plants a mistake.
func mutateC(tg *emit.Target, n string, f func(*emit.Prim)) (string, emit.Prim) {
	p, ok := tg.Prims.Get(n)
	if !ok {
		p = tg.Prims.At(emit.RawName(n)) // a declaration with an Option, by its raw call (ADR 0146)
	}
	p.Args = append([]string(nil), p.Args...)
	p.CArgs = append([]emit.CArg(nil), p.CArgs...)
	f(&p)
	return n, p
}

// isMember says whether p is a member of a family its C function indexes by a
// constant (ADR 0141): a constant among its written C arguments.
func isMember(n string, p emit.Prim) bool {
	// a function declared under a name of its own, the C function at NULL: GetDateDefaultA is GetDateFormatA's (ADR 0141)
	if base := n[strings.LastIndex(n, ".")+1:]; base != p.CSym && p.CSym != "" && strings.HasSuffix(base, "DefaultA") {
		return true
	}
	for _, c := range p.CArgs {
		if c.Kind == emit.CConst || c.Kind == emit.CStr {
			return true
		}
	}
	return false
}

// sdkByCSym is the SDK's declaration of the C function sym, wherever its
// header is.
func sdkByCSym(tg *emit.Target, sym string) (emit.Prim, bool) {
	var names []string
	for n, g := range tg.Prims.All() {
		if strings.HasPrefix(declOf(n), "win/") && g.CSym == sym {
			names = append(names, n)
		}
	}
	if len(names) == 0 {
		return emit.Prim{}, false
	}
	sort.Strings(names)
	return tg.Prims.At(names[0]), true
}

// sdkName is a hand name's generated counterpart: windows/H.F is win/H.F.
func sdkName(n string) string { return "win/" + strings.TrimPrefix(n, "windows/") }

// sdkPrim is the generated declaration of a hand name, by its raw call where a pointer of it may be NULL.
func sdkPrim(tg *emit.Target, n string) (emit.Prim, bool) {
	p, ok := tg.Prims.Get(sdkName(n))
	if !ok {
		p, ok = tg.Prims.Get(emit.RawName(sdkName(n)))
	}
	return p, ok
}

func sdkOf(tg *emit.Target, n string) emit.Prim { p, _ := sdkPrim(tg, n); return p }

// declOf is a raw call's declaration, emit.RawName undone (a module path holds
// no `:`), and any other name itself.
func declOf(n string) string {
	if q, ok := strings.CutPrefix(n, "#raw:"); ok {
		return strings.ReplaceAll(q, ":", ".")
	}
	return n
}

// optionalHandles reads the generator's list: function → its C positions
// (1-based) whose handle the SDK marks _opt_.
func optionalHandles(path string) (map[string]map[int]bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out := map[string]map[int]bool{}
	for _, line := range strings.Split(string(b), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		var k int
		if len(f) != 2 {
			return nil, fmt.Errorf("an optional handle's row is a function and a position: %q", line)
		}
		if _, err := fmt.Sscan(f[1], &k); err != nil {
			return nil, err
		}
		if out[f[0]] == nil {
			out[f[0]] = map[int]bool{}
		}
		out[f[0]][k] = true
	}
	return out, nil
}

// checkOptional holds each hand declaration's Option parameters to the SDK's
// _opt_ handles, at the C position each parameter is passed at.
func checkOptional(tg *emit.Target, names []string, prim func(string) emit.Prim, opt map[string]map[int]bool) []string {
	var errs []string
	for _, n := range names {
		p := prim(n)
		if p.CSym == "" || isMember(n, p) {
			continue
		}
		isOpt := map[int]bool{}
		for _, i := range p.OptArgs {
			isOpt[i] = true
		}
		// the C position of each parameter: by the written arguments, or in order
		pos := map[int]int{}
		if len(p.CArgs) > 0 {
			for k, c := range p.CArgs {
				if c.Kind == emit.CParam {
					pos[c.I] = k + 1
				}
			}
		} else {
			for i := range p.Args {
				pos[i] = i + 1
			}
		}
		for i := range p.Args {
			k, passed := pos[i]
			if !passed {
				continue
			}
			sdkOpt := opt[p.CSym][k]
			switch {
			case sdkOpt && !isOpt[i] && tg.HandleKind(p.Args[i]):
				errs = append(errs, fmt.Sprintf("%s: C argument %d is a handle the SDK marks _opt_, and the declaration takes %s, not Option(%s) (ADR 0146)", n, k, p.Args[i], p.Args[i]))
			case sdkOpt && !isOpt[i] && p.Args[i] == "ptr" && onlyAddress(p, i):
				errs = append(errs, fmt.Sprintf("%s: C argument %d is a pointer the SDK lets be NULL, and the declaration takes ptr, not Option(ptr), so no program can call it (ADR 0084 item 9)", n, k))
			case isOpt[i] && !sdkOpt:
				errs = append(errs, fmt.Sprintf("%s: C argument %d is declared Option(%s), and the SDK does not mark it _opt_ (ADR 0146)", n, k, p.Args[i]))
			}
		}
	}
	return errs
}

// onlyAddress says parameter i is the declaration's one address: with another, only a target's own definitions
// call it (core/address.go), and they have NULL.
func onlyAddress(p emit.Prim, i int) bool {
	for j, a := range p.Args {
		opt := false
		for _, k := range p.OptArgs {
			opt = opt || k == j
		}
		if j != i && !opt && a == "ptr" {
			return false
		}
	}
	return p.Result != "ptr"
}

func moduleOfName(n string) string {
	if i := strings.LastIndex(n, "."); i > 0 {
		return n[:i]
	}
	return ""
}

// agreeC is the C half of a hand declaration's agreement with its prototype.
func agreeC(tg *emit.Target, n string, h, g emit.Prim) error {
	switch {
	case h.CSym != g.CSym:
		return fmt.Errorf("%s calls %q, and the SDK's is %q", n, h.CSym, g.CSym)
	case h.CConv != g.CConv:
		return fmt.Errorf("%s is %q, and the SDK's prototype is %q", n, h.CConv, g.CConv)
	case h.Lib != g.Lib:
		return fmt.Errorf("%s links %q, and the SDK's import libraries resolve it to %q", n, h.Lib, g.Lib)
	}
	// ∅ IS A VOID THAT NEVER RETURNS (ADR 0090): the generator writes the void
	// as a statement, the hand file as a function into ∅.
	noreturn := h.Kind == "expr" && h.Result == "empty" && g.Kind == "stmt"
	if h.Kind != g.Kind && !noreturn {
		return fmt.Errorf("%s is a %s, and the SDK's is a %s", n, h.Kind, g.Kind)
	}
	// THE C ARGUMENTS: the argument terms when the declaration writes them,
	// otherwise the parameters in order.
	var cs []string
	if len(h.CArgs) > 0 {
		for _, c := range h.CArgs {
			switch {
			case c.Set != "" && (c.Kind == emit.CParam || c.Kind == emit.CRef):
				// the integer carrying a pointer (P5): the call converts it to
				// the prototype's integer, which is what crosses
				cs = append(cs, c.Set)
				continue
			}
			switch c.Kind {
			case emit.CParam:
				cs = append(cs, h.Args[c.I])
			case emit.CElem:
				cs = append(cs, "elem")
			case emit.CNull:
				cs = append(cs, "null")
			case emit.CRef:
				cs = append(cs, h.Args[c.I]) // the copy's address: a struct's cell is ptr
			case emit.CStr:
				cs = append(cs, "string") // a C string, only where the prototype has one (ADR 0201)
			case emit.CConst:
				cs = append(cs, c.Set) // the prototype's own set, its value within it
			case emit.CLen:
				// len(s), the C integer its `where` bounds it in: its type's
				// whole value set, signed or not (ADR 0126, 0132)
				if c.Signed {
					half := new(big.Int).Lsh(big.NewInt(1), uint(c.J-1))
					cs = append(cs, fmt.Sprintf("int %s %s", new(big.Int).Neg(half), new(big.Int).Sub(half, big.NewInt(1))))
				} else {
					cs = append(cs, fmt.Sprintf("int 0 %s", new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(c.J)), big.NewInt(1))))
				}
			}
		}
	} else {
		cs = h.Args
	}
	if len(cs) != len(g.Args) {
		return fmt.Errorf("%s passes %d C argument(s), and its prototype takes %d", n, len(cs), len(g.Args))
	}
	for i, a := range cs {
		if err := agreeCArg(tg, a, g.Args[i]); err != nil {
			return fmt.Errorf("%s: argument %d: %v", n, i+1, err)
		}
	}
	if h.Kind == "stmt" || noreturn {
		return nil
	}
	// THE HOST'S OWN RESULT (ADR 0070): a write-borrow's table is the argument
	// handed back, not the C function's answer.
	hr := emit.HostResults(h)
	if len(hr) != 1 {
		return fmt.Errorf("%s answers %d value(s), and its prototype one", n, len(hr))
	}
	hll, _, _, _ := tg.CType(hr[0])
	gll, _, _, _ := tg.CType(g.Result)
	if hll != gll {
		return fmt.Errorf("%s answers %s (%s), and its prototype %s (%s)", n, hr[0], hll, g.Result, gll)
	}
	if strings.HasPrefix(hll, "i") && !rangeWithin(tg.Word, hr[0], g.Result) {
		return fmt.Errorf("%s answers %s, which is not the prototype's %s or a subset of it", n, hr[0], g.Result)
	}
	return nil
}

// agreeCArg: a hand argument is passed as the prototype's parameter is.
func agreeCArg(tg *emit.Target, hand, sdk string) error {
	gll, gcross, _, ok := tg.CType(sdk)
	if !ok {
		return fmt.Errorf("the SDK's %s is no C type", sdk)
	}
	if hand == "elem" || hand == "null" {
		if gll != "ptr" {
			return fmt.Errorf("%s is a pointer, and the prototype takes %s", hand, sdk)
		}
		return nil
	}
	hll, hcross, _, ok := tg.CType(hand)
	if !ok {
		return fmt.Errorf("%s is no C type", hand)
	}
	if hll != gll {
		return fmt.Errorf("%s is passed as %s, and the prototype's %s as %s", hand, hll, sdk, gll)
	}
	if hll == "ptr" {
		// A C STRING ONLY WHERE THE SDK HAS ONE: its bytes and its NUL are a
		// claim about what the callee reads (ADR 0091).
		if hcross == "cstr" && gcross != "cstr" {
			return fmt.Errorf("a C string where the prototype takes a pointer that is not one")
		}
		return nil
	}
	if hand != sdk && !sameRange(hand, sdk) {
		return fmt.Errorf("%s, and the prototype's C type is %s", hand, sdk)
	}
	return nil
}

func sameRange(a, b string) bool {
	al, ah, ok1 := core.IntRangeBig(a)
	bl, bh, ok2 := core.IntRangeBig(b)
	return ok1 && ok2 && al.Cmp(bl) == 0 && ah.Cmp(bh) == 0
}

// trpSurface is what acceptance/trp-surface.oro's calls print from C on both
// triples (tinyretropad-2026-11-17). The global heap's two lines left with it: GlobalAlloc and GlobalFree are the
// target's own since item 3 of assessment-2026-12-06b (targetpub-2026-12-07, set-aside-2026-12-01 item 1).
var trpSurface = []string{"1", "5", "1", "3", "1", "1", "1", "0", "8", "4294967295", "1", "5", "1", "1", "1"}

// THE SURVEY'S MODEL CALLS WHAT THE TARGET DECLARES (survey-2026-11-19). The
// published "callable" is canPass2's verdict, a model of what a program can
// pass, and a model that drifts from the compiler is a claim. So every C
// function the windows target declares by hand, each checked against its
// prototype above and called by a program, must be callable by it; and two
// UTF-16 functions, whose wide strings are not built, must not be: the model
// refuses something false before it is trusted to pass what is true.
//
// A PROTOTYPE WITH NO SAL is the one exception, and it is named: the SDK
// declares `BOOL GetOpenFileNameA(LPOPENFILENAMEA)` bare, so the model, which
// reads a pointer's direction off SAL alone, cannot say it is a cell, and
// counts it not callable. The target declares it `inout` from the function's
// page ("lpofn: A pointer to an OPENFILENAME structure that contains
// information used to initialize the dialog box. When GetOpenFileName
// returns, this structure contains information about the user's file
// selection"), written by hand (ADR 0022). The model is held to its own rule
// there: it must still say not callable, for no other reason than that argument.
var undirected = map[string]string{"GetOpenFileNameA": "LPOPENFILENAMEA", "GetSaveFileNameA": "LPOPENFILENAMEA", "ChooseFontA": "LPCHOOSEFONTA", "ChooseColorA": "LPCHOOSECOLORA",
	"PageSetupDlgA": "LPPAGESETUPDLGA"}

// readByAPerson are functions a person declared off their pages, which say what the prototype's annotations do not: the survey reads those alone, and calls none it cannot.
var readByAPerson = map[string]string{
	"CertCreateCertificateChainEngine":    "its record holds stores, which no page says it keeps; read here for an engine that ends before they do",
	"CertVerifyCertificateChainPolicy":    "two records that hold a `void *`, what lies there chosen by the policy asked for, which the target's are of one policy",
	"CryptQueryObject":                    "a `const void *` that is a path or a blob by its first argument, and a store and a message it gives where they are asked for",
	"CryptSignMessage":                    "its record holds tables of addresses, and what is signed is a table of pieces: the target's are of one",
	"CryptVerifyDetachedMessageSignature": "what was signed is a table of pieces, the target's of one, and the signer's certificate is given",

	"CreateXmlReader":                   "it answers an object of the interface its first argument names, a `void **`",
	"CreateDXGIFactory1":                "it answers an object of the interface its first argument names, a `void **`",
	"D2D1CreateFactory":                 "it answers an object of the interface its second argument names, a `void **`",
	"DWriteCreateFactory":               "it answers an object of the interface its second argument names, which its type says is an IUnknown",
	"GetSecurityDescriptorDacl":         "it answers where a list is inside the descriptor it is given, `_Outptr_` of a PACL, read by a fold and given to nobody",
	"DuplicateHandle":                   "a handle it writes, `_Outptr_` of an LPHANDLE, which the survey reads as an address",
	"DnsQuery_UTF8":                     "a list it makes, which DnsFree gives back, read here record by record",
	"GetAce":                            "an address in the list it was given, which is read here before the list is given back",
	"GetNamedSecurityInfoA":             "a block it makes, which LocalFree gives back, and two addresses in it, read here",
	"waveOutPrepareHeader":              "the header it is given is the driver's from this call to another, which its page says and no annotation does (windows/wave)",
	"waveOutUnprepareHeader":            "the header it is given is the driver's from this call to another, which its page says and no annotation does (windows/wave)",
	"waveOutWrite":                      "the header it is given is the driver's from this call to another, which its page says and no annotation does (windows/wave)",
	"GetMonitorInfoA":                   "either of two structs, by the size written in the first field, and the target declares the longer",
	"InitializeProcThreadAttributeList": "its list is as long as a first call with NULL says, `_Out_writes_bytes_to_opt_(*lpSize, *lpSize)`, and is made, used and given back in one body (CreateProcessA_on)",
	"LCMapStringA":                      "its length is of a second call that asks for it, `_Inexpressible_`",
	"SCardListReadersA":                 "its list allocated by the function or given to it, by the count's value before the call",
	"PathAddBackslashA":                 "it answers an address inside the text it is given, a kind of its own here",
	"StrCatBuffA":                       "it answers the text it is given, a kind of its own here",
	"StrNCatA":                          "it answers the text it is given, a kind of its own here",
	"DrawTextA":                         "its text read, or written where a flag asks, which its annotation says by a condition",
	"DrawTextExA":                       "its text read, or written where a flag asks, which its annotation says by a condition",
	"GetDIBits":                         "its header a BITMAPINFO that the annotation reads as a BITMAPINFOHEADER",
	"SetDIBitsToDevice":                 "its header a BITMAPINFO, a struct whose last field is as long as another says",
	"StretchDIBits":                     "its header a BITMAPINFO, a struct whose last field is as long as another says",
	"ReadConsoleOutputA":                "a table of cells whose count is a product of two fields of a struct given by value",
	"WriteConsoleOutputA":               "a table of cells whose count is a product of two fields of a struct given by value",
	"ReadConsoleOutputW":                "a table of cells whose count is a product of two fields of a struct given by value",
	"WriteConsoleOutputW":               "a table of cells whose count is a product of two fields of a struct given by value",
	"FindNextVolumeW":                   "UTF-16, read here as a table of its bytes and its length",
	"FindNextFileNameW":                 "UTF-16, read here as a table of its bytes and its length",
	"FindNextStreamW":                   "UTF-16, read here as a table of its bytes, its struct's",
	"lstrcpynW":                         "UTF-16, read here as a table of its bytes (winnt.HostWide)",
	"lstrlenW":                          "UTF-16, read here as a table of its bytes (winnt.HostWide)",
	"CryptProtectData":                  "its bytes in a struct of a length and an address, which its page says it reads",
	"EnumCalendarInfoExEx":              "a function it calls for each, whose text its page says is read before it answers",
	"EnumDateFormatsExEx":               "a function it calls for each, whose text its page says is read before it answers",
	"EnumSystemLocalesEx":               "a function it calls for each, whose text its page says is read before it answers",
	"EnumTimeFormatsEx":                 "a function it calls for each, whose text its page says is read before it answers",
	"EnumUILanguagesW":                  "a function it calls for each, whose text its page says is read before it answers",
	"EnumWindowStationsW":               "a function it calls for each, whose text its page says is read before it answers",
	"WinHttpQueryDataAvailable":         "its handle's type is of a header the survey does not read",
	"PrivilegeCheck":                    "a struct whose last field is as long as another says, taken here as its bytes",
	"CredReadA":                         "a block it makes, which CredFree gives back, read here at its address",
	"WTSEnumerateSessionsA":             "a block it makes, which WTSFreeMemory gives back, read here at its address",
	"WTSQuerySessionInformationA":       "a block it makes, which WTSFreeMemory gives back, read here at its address",
	"EvtNext":                           "handles written one after another, of which the target asks for one",
	"WinVerifyTrust":                    "a struct whose text is behind an address, which its page says it reads",
	"D3DCompile":                        "its macros, which end at an empty one, and who opens what its text includes: its page lets both be NULL, and both are",
	"EnumSystemCodePagesA":              "its page has it call the function for each, and answer after the last",
	"Wow64DisableWow64FsRedirection":    "a value through a pointer to an address, which its page says is nothing but what Wow64RevertWow64FsRedirection is given",
}

func TestTheSurveysModelCallsWhatTheTargetDeclares(t *testing.T) {
	surveyOf(t, "win32") // the SDK is installed, or the test is skipped
	hand, err := emit.LoadTarget(filepath.Join(root, "targets", "windows"))
	if err != nil {
		t.Fatal(err)
	}
	written := byHand(t)
	// what a program calls: an operation over addresses is the target's own (ADR 0084 item 3, finding 213), and
	// the process's command line, a pointer by its prototype, is a kind of its own here
	declared := map[string]bool{}
	own := map[string]bool{"GetCommandLineA": true, "lstrcpynA": true}
	for n, p := range hand.Prims.All() {
		if p.CSym != "" && strings.HasPrefix(n, "windows/") && written(declOf(n)) && !strings.Contains(n, "#seg") && hand.Address(declOf(n)) == "" && !own[p.CSym] {
			declared[p.CSym] = true
		}
	}
	if len(declared) == 0 {
		t.Fatal("the windows target declares no C function, so nothing is checked")
	}
	wide := []string{"SetWindowTextW", "CreateFileW"}
	var names []string
	for n := range declared {
		names = append(names, n)
	}
	sort.Strings(names)
	file := filepath.Join(t.TempDir(), "names.txt")
	if err := os.WriteFile(file, []byte(strings.Join(append(append([]string(nil), names...), wide...), "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := command(root, "go", "run", "gauntlet/stdlib/win32.go", "-names", file)
	if err != nil {
		t.Fatal(err)
	}
	verdict, reason := map[string]string{}, map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Split(line, "\t")
		switch {
		case len(f) == 6:
			verdict[f[0]], reason[f[0]] = f[5], f[2]
		case len(f) == 5 && strings.HasPrefix(f[2], "not among"):
			verdict[f[0]] = "absent"
		}
	}
	for _, n := range names {
		// a macro in the SDK (RtlZeroMemory is memset's) and an export of
		// its DLL: outside the survey's universe of declared functions
		if verdict[n] == "absent" {
			t.Logf("%s: not among the SDK's declared functions, outside the survey's universe", n)
			continue
		}
		if p := undirected[n]; p != "" {
			if verdict[n] != "not callable" || !strings.Contains(reason[n], "an argument it cannot pass, "+p) {
				t.Errorf("%s's prototype has no SAL, and the survey's model says %q (%s): it reads a direction it was not given",
					n, verdict[n], reason[n])
			}
			continue
		}
		if why := readByAPerson[n]; why != "" {
			if verdict[n] == "callable" {
				t.Errorf("the survey's model calls %s, and it is said that only a person can: %s", n, why)
			}
			continue
		}
		if verdict[n] != "callable" {
			t.Errorf("%s is declared by the windows target and called, and the survey's model says %q", n, verdict[n])
		}
	}
	for _, n := range wide {
		if verdict[n] != "not callable" {
			t.Errorf("%s passes a UTF-16 string, which is not built, and the survey's model says %q", n, verdict[n])
		}
	}
}
