package stdlib

import (
	"bytes"
	"cmp"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/gauntlet/stdlib/winhdr"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT gauntlet/stdlib/wingen.go DRAFTS IS HELD TO THREE THINGS, by three tests, each of which refuses something false first:
// the declarations are the evidence's (win32/*.tsv) and what a person wrote; the evidence is the SDK's headers'; and clang, which reads the headers itself and none of the generator's work, gives each function
// the signature the loader does, each constant its value and each record its layout, on both triples.

func win32Dir() string { return filepath.Join(root, "gauntlet", "stdlib", "win32") }

// draftDiffers are the modules whose file is not what the evidence drafts, and the names of rows neither declared nor left out.
func draftDiffers(t *testing.T, change func([]winhdr.Row), read func(string) ([]byte, error)) (bad []string) {
	rows, err := winhdr.ReadRows(win32Dir())
	if err != nil {
		t.Fatal(err)
	}
	if change != nil {
		change(rows)
	}
	claims, err := winhdr.ReadClaims(win32Dir())
	if err != nil {
		t.Fatal(err)
	}
	targets := filepath.Join(root, "targets")
	hand, err := winhdr.ReadHand(targets)
	if err != nil {
		t.Fatal(err)
	}
	m := winhdr.NewModel(rows, claims, hand)
	m.Draft()
	files := m.Files()
	drafts := map[string]string{}
	for _, mod := range slices.Sorted(maps.Keys(files)) {
		drafts[winhdr.FileOf(mod)] = files[mod]
		p := filepath.Join(targets, "win32", winhdr.FileOf(mod))
		b, err := read(p)
		if err != nil || string(b) != winhdr.Merge(p, files[mod]) {
			bad = append(bad, mod+".oro is not its draft: go run gauntlet/stdlib/wingen.go")
		}
	}
	old, _ := filepath.Glob(filepath.Join(targets, "win32", "*.oro"))
	for _, p := range old {
		if drafts[filepath.Base(p)] == "" && winhdr.OnlyDraft(p) {
			bad = append(bad, filepath.Base(p)+" is of a header nothing is drafted of")
		}
	}
	ok := map[string]bool{}
	for mod, fs := range m.Drafted() {
		for _, f := range fs {
			ok[mod+"."+f] = true
		}
	}
	for _, r := range rows {
		n := r.Header + "." + r.Name
		if r.Kind != "fn" || ok[n] || m.Left()[r.Header][r.Name] != "" {
			continue
		}
		if h := hand[r.Header]; h == nil || !h.Fns[r.Name] {
			bad = append(bad, n+" is neither declared nor left out")
		}
	}
	for _, c := range m.Unused() {
		bad = append(bad, "a claim nothing asks for: "+c.Name+" "+c.Says)
	}
	return bad
}

func TestWin32sDraftsAreTheirEvidences(t *testing.T) {
	if bad := draftDiffers(t, nil, os.ReadFile); len(bad) > 0 {
		t.Errorf("%d: %s", len(bad), strings.Join(bad[:min(len(bad), 20)], "\n"))
	}
	// PLANTED: a declaration changed in its file, and a direction in its row
	at := filepath.Join(root, "targets", "win32", "sysinfoapi.oro")
	edited := func(p string) ([]byte, error) {
		b, err := os.ReadFile(p)
		if p == at {
			b = bytes.Replace(b, []byte("GetTickCount64() (r ∈ winnt.ULONGLONG)"), []byte("GetTickCount64() (r ∈ minwindef.DWORD)"), 1)
		}
		return b, err
	}
	if bad := draftDiffers(t, nil, edited); len(bad) != 1 || !strings.HasPrefix(bad[0], "sysinfoapi.oro") {
		t.Errorf("planted, GetTickCount64 answering a DWORD: %v", bad)
	}
	turned := func(rows []winhdr.Row) {
		for i, r := range rows {
			if r.Name == "GetSystemTimeAsFileTime" {
				rows[i].Text = strings.Replace(r.Text, "_Out_", "_In_", 1)
			}
		}
	}
	if bad := draftDiffers(t, turned, os.ReadFile); len(bad) != 1 || !strings.HasPrefix(bad[0], "sysinfoapi.oro") {
		t.Errorf("planted, GetSystemTimeAsFileTime given its FILETIME: %v", bad)
	}
}

// drafted is the draft of the evidence with rows and claims changed: a function's line, or why it is left out.
func drafted(t *testing.T, row func(*winhdr.Row), keep func(winhdr.Claim) bool) func(mod, fn string) string {
	rows, err := winhdr.ReadRows(win32Dir())
	if err != nil {
		t.Fatal(err)
	}
	for i := range rows {
		row(&rows[i])
	}
	claims, err := winhdr.ReadClaims(win32Dir())
	if err != nil {
		t.Fatal(err)
	}
	hand, err := winhdr.ReadHand(filepath.Join(root, "targets"))
	if err != nil {
		t.Fatal(err)
	}
	m := winhdr.NewModel(rows, slices.DeleteFunc(claims, func(c winhdr.Claim) bool { return !keep(c) }), hand)
	m.Draft()
	files := m.Files()
	return func(mod, fn string) string {
		if why := m.Left()[mod][fn]; why != "" {
			return "left out, " + why
		}
		for l := range strings.Lines(files[mod]) {
			if strings.HasPrefix(l, "    pub fn "+fn+"(") {
				return l
			}
		}
		if base, _, form := strings.Cut(fn, "_"); form && m.Left()[mod][base] != "" { // a form of it, and it has none
			return "left out, " + m.Left()[mod][base]
		}
		return ""
	}
}

// TestAMethodIsThroughItsTable: a method of an interface that is asked for is called through its place, and the object it leaves is held with its own; a function of a library that is given an object says nothing of
// whose it is, COM's rules being of methods (com-research §4). PLANTED: a place that is another's, and the method read as a library's function.
func TestAMethodIsThroughItsTable(t *testing.T) {
	t.Parallel()
	all := func(winhdr.Claim) bool { return true }
	line := drafted(t, func(*winhdr.Row) {}, all)
	const load = "This[0][5](This, pszFileName, dwMode) stdcall"
	if l := line("objidl/IPersistFile", "Load"); !strings.Contains(l, load) || !strings.Contains(l, "ensure This' ↦ _") {
		t.Errorf("Load is not through the sixth place of its table, its object the caller's still: %s", l)
	}
	if l := line("shlwapi", "SHSetThreadRef"); !strings.Contains(l, "punk ∈ Option(ptr)") || strings.Contains(l, "punk'") {
		t.Errorf("SHSetThreadRef keeps an object with no owner of its own, and is drafted so: %s", l)
	}
	const made = "renderTarget ↦ target_ {"
	if l := line("d2d1/ID2D1Factory", "CreateWicBitmapRenderTarget"); !strings.Contains(l, made) {
		t.Errorf("a target is not held with the bitmap it draws on: %s", l)
	}
	unsaid := drafted(t, func(*winhdr.Row) {}, func(c winhdr.Claim) bool { return c.Says != "keeps" })
	if l := unsaid("d2d1/ID2D1Factory", "CreateWicBitmapRenderTarget"); strings.Contains(l, made) || !strings.Contains(l, "renderTarget ↦ This {") {
		t.Errorf("planted, nobody says what a target keeps: %s", l)
	}
	moved := drafted(t, func(r *winhdr.Row) {
		if r.Kind == "method" && r.Name == "Load" {
			r.Facts["place"] = "6"
		}
	}, all)
	if l := moved("objidl/IPersistFile", "Load"); strings.Contains(l, load) {
		t.Errorf("planted, a place that is another's: %s", l)
	}
}

// TestWhatADraftDoesNotSay holds the rules that leave a function out, or narrow it, to one function each: what stands is refused or bounded, and with the claim taken away, or the row changed, it is not.
func TestWhatADraftDoesNotSay(t *testing.T) {
	const gone = "no such declaration" // of a form that is not there at all once the fault is planted
	cases := []struct {
		mod, fn, says string // what its line says, or its reason
		planted       string // and what it says once the fault is planted
		claim         string // the claim taken away, or every claim of its name,
		from, to      string // or what is changed in its row
	}{
		// a record that says how much room it has is given as the bytes it lies in, and a function that sets one is not (wineleven-2026-12-26)
		{"tapi", "lineGetCountryA", "2^24 * lpLineCountryList[3] <= len(lpLineCountryList)", "whose direction the header does not say", "tapi.lineGetCountryA", "", ""},
		{"tapi", "lineGetDevCapsA", "2^24 * lpLineDevCaps[3] <= len(lpLineDevCaps)", "lpLineDevCaps ∈ LINEDEVCAPS inout", "tapi.LINEDEVCAPS", "", ""},
		{"tapi", "lineGetAgentCapsA", "filled after the call has answered", "whose direction the header does not say", "tapi.lineGetAgentCapsA", "", ""},
		{"msacm", "acmStreamOpen", "fdwOpen / 2 % 2 == 0", "r ∈ mmsyscom.MMRESULT) { host", "msacm.acmStreamOpen where", "", ""},
		{"tapi", "lineTranslateAddressA", "2^24 * lpTranslateOutput[3] <= len(lpTranslateOutput)", "whose direction the header does not say", "tapi.lineTranslateAddressA", "", ""},
		{"tapi", "lineSetAgentGroup", "whose direction the header does not say", "", "", "", ""},
		{"tapi", "lineGetNumRings", "(lpdwNumRings ∈ minwindef.DWORD, r", "whose direction the header does not say", "tapi.lineGetNumRings", "", ""},
		{"tapi", "lineAccept", "lineAccept(hCall, lpsUserUserInfo, len(lpsUserUserInfo))", "lpsUserUserInfo ∈ String, dwSize ∈", "tapi.lineAccept", "", ""},
		{"synchapi", "InitializeSRWLock", "neither moved nor copied", "pub fn", "winnt.RTL_SRWLOCK", "", ""},
		{"wingdi", "PolyPolygon", "as many as its counts add to", "pub fn", "wingdi.PolyPolygon", "", ""},
		{"ktmw32", "CreateTransaction", "niche -1", "nobody says what it answers where it fails", "ktmw32.CreateTransaction niche", "", ""},
		{"mmeapi", "waveOutOpen", "fdwOpen / 65536 % 8 != 3", "pub fn", "mmeapi.waveOutOpen", "", ""},
		{"processenv", "FreeEnvironmentStringsA", "left out", "pub fn", "processenv.FreeEnvironmentStringsA", "", ""},
		{"wingdi", "Polygon", "apt ∈ Array(windef.POINT)) (r ∈ minwindef.BOOL) where len(apt) <= 2^31-1 ensure", "IN or OUT of it, and not that it is one", "", "_In_reads_(cpt)", "IN"},
		{"winevt", "EvtSetChannelConfigProperty", "one member of which is an address", "", "", "", ""},
		{"winbase", "BuildCommDCBA", "lpDCB ∈ DCB", "", "", "", ""},
		{"evntprov", "EventWrite", "UserDataCount == 0", "16 * UserDataCount <= len(UserData)", "evntprov.EVENT_DATA_DESCRIPTOR", "", ""},
		{"winsvc", "StartServiceA", "dwNumServiceArgs == 0", "a table of addresses", "", "_In_reads_opt_(dwNumServiceArgs)", "_In_reads_(dwNumServiceArgs)"},
		{"webservices", "WsWriteText", "the head of a longer one", "pub fn", "webservices.WS_XML_TEXT", "", ""},
		{"processthreadsapi", "CreateProcessA", "dwCreationFlags / 524288 % 2 == 0", "pub fn", "processthreadsapi.CreateProcessA where", "", ""},
		{"sqlext", "SQLParamOptions", "after the call has answered", "whose direction", "sqlext.SQLParamOptions", "", ""},
		{"memoryapi", "ReadProcessMemory", "lpBaseAddress ∈ basetsd.ULONG_PTR", "a pointer to what the header does not say", "memoryapi.ReadProcessMemory", "", ""},
		{"sql", "SQLRowCount", "RowCount ∈ sqltypes.SQLLEN", "differs between x86_64 and i686", "sqltypes.SQLLEN", "", ""},
		{"tdh", "TdhSetDecodingParameter", "address", "pub fn", "tdh.TDH_CONTEXT", "", ""},
		{"wingdi", "CreateBrushIndirect", "plbrush.lbStyle <= 3", "pub fn", "wingdi.CreateBrushIndirect where", "", ""},
		{"shlobj_core", "SHGetFolderPathA", "lib \"shell32\"", "in several DLLs", "shlobj_core.SHGetFolderPathA", "", ""},
		{"wingdi", "CreateFontW", "pszFaceName[len(pszFaceName)-2] == 0", "", "", "", ""},
		{"combaseapi", "CLSIDFromString", "lpsz[len(lpsz)-1] == 0 && lpsz[len(lpsz)-2] == 0", "", "", "", ""},
		{"shlwapi", "PathRemoveArgsA", "pszPath ∈ Array(0..255) inout", "how much it may write", "shlwapi.PathRemoveArgsA", "", ""},
		{"winternl", "RtlInitUnicodeString", "is not the one another header has by that name", "", "", "", ""},
		{"shlobj_core", "SHGetKnownFolderPath", "held.once(ppszPath, r >= 0, true, held.wide, fn(p) { CoTaskMemFree_block(p) })", "an address answered through a pointer", "shlobj_core.SHGetKnownFolderPath", "", ""},
		{"winnls", "GetLocaleInfoW", "fn GetLocaleInfoW(", "the UTF-16 form of a function whose other form", "winnls.GetLocaleInfoW apart", "", ""}, // A answers in the language's code page
		{"consoleapi2", "SetConsoleTitleA", "left out, its page says that its text is in another code page", "lpConsoleTitle ∈ String", "consoleapi2.SetConsoleTitleW apart", "", ""},
		{"winnls", "GetNumberFormatA", "left out, its page says that its text is in another code page", "lpValue ∈ String", "winnls.GetNumberFormatW apart", "", ""},
		{"lmuse", "NetUseGetInfo_null_1", "held.once(bufptr, r == 0, false", "nobody says which of its answers", "lmuse.NetUseGetInfo good", "", ""}, // a block read where the call failed
		{"lmaccess", "NetUserEnum_null_1", "fn NetUserEnum_null_1(", "a count written _Inexpressible_", "lmaccess.NetUserEnum made", "", ""},
		{"lmshare", "NetShareEnum_null_1", "held.rows(bufptr, r == 0 || r == 234, false, entriesread, 3 * basetsd.POINTER_BYTES", "false, totalentries, 3 *", "", "_When_(level == 1, _Outptr_result_bytebuffer_(*entriesread", "_When_(level == 1, _Outptr_result_bytebuffer_(*totalentries"},
		{"datetimeapi", "GetDateFormatEx_lpDate", "cchDate, NULL)", "pub fn", "datetimeapi.GetDateFormatEx", "", ""},
		{"urlmon", "FindMimeFromData", "pBuffer ∈ Array(0..255) inout", "pub fn", "urlmon.FindMimeFromData is", "", ""},
		{"fileapi", "CreateFile2", "niche -1", "nobody says what it answers where it fails", "fileapi.CreateFile2 niche", "", ""}, // -1 was a file
		{"namedpipeapi", "CreateNamedPipeW", "niche -1", "nobody says what it answers where it fails", "namedpipeapi.CreateNamedPipeW niche", "", ""},
		{"shellapi", "FindExecutableA", "(r ∈ basetsd.ULONG_PTR)", "nobody says what it answers where it fails", "shellapi.FindExecutableA number", "", ""}, // 2, an error, was an instance
		{"shellapi", "ExtractIconA", "nIconIndex < 2^32-1", "niche NULL", "shellapi.ExtractIconA where", "", ""},                                            // of -1 it answers how many there are
		{"wincrypt", "CryptSetKeyParam", "&& (dwParam == 1 ||", "", "", "", ""},                                                                             // a claim of an or is one conjunct,
		{"wingdi", "ExtTextOutA", "options / 8192 % 2 == 0", "pub fn", "wingdi.ExtTextOutA where", "", ""},                                                  // pairs, of which SAL counts half
		{"consoleapi3", "GetConsoleAliasesW", "len(AliasBuffer) <= 2^32-1", "2 * AliasBufferLength <= len(AliasBuffer)", "consoleapi3.GetConsoleAliasesW is", "", ""},
		{"icmpapi", "IcmpSendEcho_RequestOptions", "&RequestOptions", gone, "ipexport.IP_OPTION_INFORMATION", "", ""}, // an address where nothing lies is NULL, and the record holds none
		{"wtsapi32", "WTSEnumerateProcessesA", "hServer ∈ Option(WTSSERVER)", "hServer ∈ WTSSERVER", "wtsapi32.WTSEnumerateProcessesA sal", "", ""},
		{"wtsapi32", "WTSEnumerateProcessesExA", "left out, Windows answers half of each name", "an address answered through a pointer", "wtsapi32.WTSEnumerateProcessesExA left", "", ""},
		// a record that holds a table's address is given as the table (winthirteen-2026-12-27), where a person read that the host only reads it
		{"wincrypt", "CertCompareIntegerBlob", "pInt1 ∈ CRYPT_INTEGER_BLOB_given", "it holds an address, and a program has none to give", "wincrypt.CertCompareIntegerBlob reads", "", ""},
		{"wincrypt", "CertComparePublicKeyInfo", "pPublicKey1 ∈ CERT_PUBLIC_KEY_INFO_given", "it holds an address, and a program has none to give", "wincrypt.CRYPT_BIT_BLOB bytes", "", ""},             // whose count no annotation says
		{"wincrypt", "CryptVerifyMessageSignature", "pVerifyPara ∈ CRYPT_VERIFY_MESSAGE_PARA", "it holds an address, and a program has none to give", "wincrypt.CRYPT_VERIFY_MESSAGE_PARA zero", "", ""}, // its callback's address
		{"winsock2", "WSARecvDisconnect", "lpInboundDisconnectData ∈ Option(ptr)", "", "", "", ""},                                                                                                       // _In_opt_, and written through: no row, no record
		// the fourteenth stage's (winfourteen-2026-12-27)
		{"winspool", "OpenPrinterA", "(r != 0 ⇒ phPrinter ↦ _)", "where nulfree(pPrinterName) {", "winspool.OpenPrinterA gives", "", ""},
		{"winspool", "GetCorePrinterDriversA", "left out, ", "pub fn", "winspool.GetCorePrinterDriversA left", "", ""},                    // a String for a list that two zeros end
		{"winsock2", "WSAConnect", "lpCallerData, NULL, lpSQOS, NULL)", "lpCalleeData ∈ ws2def.WSABUF", "winsock2.WSAConnect is", "", ""}, // written through an address nobody set
		{"webservices", "WsCreateHeap", "where propertyCount == 0", "properties ∈ Option(ptr)", "webservices.WsCreateHeap is", "", ""},
		{"wincrypt", "CryptImportPublicKeyInfo", "pInfo ∈ CERT_PUBLIC_KEY_INFO_given", "it holds an address, and a program has none to give", "wincrypt.CryptImportPublicKeyInfo reads", "", ""},
		{"oleauto", "SysStringLen", "pbstr ∈ Option(wtypes.BSTR)", "", "wtypes.BSTR", "", ""},
		// the fifteenth stage's (winfifteen-2026-12-27)
		{"d2d1_1", "D2D1Vec3Length", "z ∈ minwindef.FLOAT) (r ∈ minwindef.FLOAT) {", "", "", "", ""},
		{"wingdi", "CombineTransform", "call CombineTransform(&lpxfOut, &lpxf1, &lpxf2)", "", "", "", ""},                                                                                     // a record of six floats
		{"mfapi", "MFConvertToFP16Array", "pSrc ∈ Array(llvm.float), dwCount ∈ minwindef.DWORD) (r ∈ winnt.HRESULT) where 2 * dwCount <= len(pDest) && dwCount <= len(pSrc)", "", "", "", ""}, // C's floats, four bytes an entry (ADR 0323)
		{"d3d11/ID3D11DeviceContext", "IAGetVertexBuffers", "it answers nothing and writes two tables", "", "", "", ""},
		{"oleauto", "VarR8FromCy", "(pdblOut ∈ wtypesbase.DOUBLE, r ∈ winnt.HRESULT)", "whose direction the header does not say", "oleauto.VarR8FromCy sal", "", ""},
		{"oleauto", "VarBstrFromDate", "ensure pbstrOut ↦ _ {", "", "", "", ""}, // on every path, for the compiler ends it on every path (planted in cmd/build/win32fifteen_test.go)
		{"oleauto", "SysFreeString", "() where bstrString ↦ _ {", "", "", "", ""},
	}
	same := drafted(t, func(*winhdr.Row) {}, func(winhdr.Claim) bool { return true })
	faulty := drafted(t, func(r *winhdr.Row) {
		for _, c := range cases {
			if c.from != "" && r.Kind == "fn" && (r.Name == c.fn || strings.HasPrefix(c.fn, r.Name+"_")) {
				r.Text = strings.Replace(r.Text, c.from, c.to, 1)
			}
		}
	}, func(k winhdr.Claim) bool {
		for _, c := range cases {
			if c.claim == k.Name || c.claim == k.Name+" "+k.Says {
				return false
			}
		}
		return true
	})
	for _, c := range cases {
		if got := same(c.mod, c.fn); !strings.Contains(got, c.says) {
			t.Errorf("%s.%s: %q does not say %q", c.mod, c.fn, got, c.says)
		}
		if c.planted == "" {
			continue
		}
		if got := cmp.Or(faulty(c.mod, c.fn), gone); !strings.Contains(got, c.planted) || strings.Contains(got, c.says) {
			t.Errorf("planted, %s.%s: %q", c.mod, c.fn, got)
		}
	}
}

// TestAnArrayOfStructsIsATableOfThem: what C reads as an array of structs is a table of them where every field is of one C type (ADR 0323), its length how many. So is one that C writes, lent `inout`. One of several C types and one counted in bytes are bytes. PLANTED: Polygon's points
// written, and counted in bytes; and a color whose last field is of two bytes.
func TestAnArrayOfStructsIsATableOfThem(t *testing.T) {
	t.Parallel()
	all := func(winhdr.Claim) bool { return true }
	line := drafted(t, func(*winhdr.Row) {}, all)
	for _, c := range [][3]string{
		{"wingdi", "Polyline", "apt ∈ Array(windef.POINT)) (r ∈ minwindef.BOOL) where len(apt) <= 2^31-1 ensure apt' == apt && apt' ↦ _ && hdc' ↦ _ { host expr call Polyline(hdc, apt, len(apt))"},
		{"wingdi", "PolyDraw", "where cpt >= 0 && cpt <= len(apt) && cpt >= 0 && cpt <= len(aj) ensure"}, // two tables of one count
		{"wingdi", "PlgBlt", "lpPoint ∈ Array(windef.POINT)"},
		{"wingdi", "PlgBlt", "len(lpPoint) >= 3"},
		{"wingdi", "SetPaletteEntries", "pPalEntries ∈ Array(PALETTEENTRY)) (r ∈ minwindef.UINT) where len(pPalEntries) <= 2^32-1"},
		{"restartmanager", "RmRegisterResources", "rgApplications ∈ Array(RM_UNIQUE_PROCESS)"}, // a struct in a struct, of one type still
		{"wingdi", "DPtoLP", "lppt ∈ Array(windef.POINT) inout) (r ∈ minwindef.BOOL) where len(lppt) <= 2^31-1"},
		{"wingdi", "GetPaletteEntries", "pPalEntries ∈ Array(PALETTEENTRY) inout"},
	} {
		if l := line(c[0], c[1]); !strings.Contains(l, c[2]) {
			t.Errorf("%s.%s: %q does not say %q", c[0], c[1], l, c[2])
		}
	}
	for _, c := range []struct{ kind, name, from, to, fn, says string }{
		{"fn", "Polygon", "_In_reads_(cpt)", "_Inout_updates_(cpt)", "Polygon", "apt ∈ Array(windef.POINT) inout) (r ∈ minwindef.BOOL) where len(apt) <= 2^31-1"},
		{"fn", "Polygon", "_In_reads_(cpt)", "_In_reads_bytes_(cpt)", "Polygon", "apt ∈ Array(0..255)) (r ∈ minwindef.BOOL) where len(apt) <= 2^31-1"},
		{"type", "PALETTEENTRY", "BYTE peFlags", "WORD peFlags", "SetPaletteEntries", "where 6 * cEntries <= len(pPalEntries)"},
	} {
		done := 0
		faulty := drafted(t, func(r *winhdr.Row) {
			if r.Kind == c.kind && strings.HasPrefix(r.Name+",", c.name+",") && strings.Contains(r.Text, c.from) {
				r.Text = strings.Replace(r.Text, c.from, c.to, 1)
				done++
			}
		}, all)
		if l := faulty("wingdi", c.fn); done != 1 || !strings.Contains(l, c.says) {
			t.Errorf("planted %d times, %s of %s: %q does not say %q", done, c.to, c.name, l, c.says)
		}
	}
}

// installed is clang and the SDK, or the test is skipped.
func installed(t *testing.T) (clang, sdk string, units []winhdr.Unit) {
	if testing.Short() {
		t.Skip("the SDK's headers are slow to read; -short skips them")
	}
	clang, err := winhdr.Clang()
	if err != nil {
		t.Skip(err)
	}
	if sdk, err = winhdr.NewestSDK(); err != nil {
		t.Skip(err)
	}
	if units, err = winhdr.Units(filepath.Join(win32Dir(), "headers.txt")); err != nil {
		t.Fatal(err)
	}
	return clang, sdk, units
}

// rowsDiffer are the headers whose rows of functions and types are not alike.
func rowsDiffer(kept, read []winhdr.Row) (bad []string) {
	by := func(rows []winhdr.Row) map[string]string {
		out := map[string]string{}
		var fs []winhdr.Row
		for _, r := range rows {
			if r.Kind != "const" {
				fs = append(fs, r)
			}
		}
		for h, s := range winhdr.FileRows(fs) {
			out[h] = s
		}
		return out
	}
	a, b := by(kept), by(read)
	for h := range b {
		if a[h] != b[h] {
			bad = append(bad, h)
		}
	}
	for h := range a {
		if b[h] == "" {
			bad = append(bad, h)
		}
	}
	slices.Sort(bad)
	return bad
}

func TestWin32sEvidenceIsTheSDKs(t *testing.T) {
	clang, sdk, units := installed(t)
	lk, lk86, err := winhdr.Libraries(sdk, filepath.Join(win32Dir(), "dlls.txt"))
	if err != nil {
		t.Fatal(err)
	}
	claims, err := winhdr.ReadClaims(win32Dir())
	if err != nil {
		t.Fatal(err)
	}
	coms, err := winhdr.ReadWanted(win32Dir())
	if err != nil {
		t.Fatal(err)
	}
	read, _, _, err := winhdr.Gather(units, func(u winhdr.Unit, on string) (*winhdr.Header, error) {
		return winhdr.ReadUnit(clang, sdk, winhdr.Triples[on], u)
	}, lk, lk86, winhdr.TypesSaid(claims), coms)
	if err != nil {
		t.Fatal(err)
	}
	kept, err := winhdr.ReadRows(win32Dir())
	if err != nil {
		t.Fatal(err)
	}
	if bad := rowsDiffer(kept, read); len(bad) > 0 {
		t.Errorf("%d headers' rows are not the SDK's: %v (go run gauntlet/stdlib/wingen.go -sdk)", len(bad), bad[:min(len(bad), 20)])
	}
	for i, r := range kept {
		if r.Name == "GetSystemInfo" {
			kept[i].Text = strings.Replace(r.Text, "_Out_", "_Inout_", 1)
		}
	}
	if bad := rowsDiffer(kept, read); !slices.Equal(bad, []string{"sysinfoapi"}) {
		t.Errorf("planted, a direction the header does not say: %v", bad)
	}
}

// asked is what clang is asked of: a name of a header, and the C line that is an error where a declaration is wrong, or a function's signature.
type question struct{ mod, name, line, sig string }

var (
	reConst = regexp.MustCompile(`(?m)^    pub (\w+) = (-?\d+)$`)
	reDecl  = regexp.MustCompile(`^(?:declare|define) (.*?)@(?:"\\01_?([^"@]+)(?:@\d+)?"|([\w$.]+))\((.*?)\)(?: #| local|$)`)
	reBits  = regexp.MustCompile(`(^|\.)bits\d*$`)
	reHeld  = regexp.MustCompile(`(?m)^    // (\w+)\.(bits\d*), by its bits: (.*)$`)
	reLaid  = regexp.MustCompile(`^\s*(\d+):(\d+)-(\d+) \| .*?(\w+)\r?$`)
	reError = regexp.MustCompile(`(?:ask|after)\.c:(\d+):\d+: (?:fatal )?error: (.*)`)
)

// questions are those of a target: its functions, its drafted records, and the constants of its files.
func questions(t *testing.T, target string, tg *emit.Target, m *winhdr.Model) (out []question) {
	rows, err := winhdr.ReadRows(win32Dir())
	if err != nil {
		t.Fatal(err)
	}
	rowed, headered, drafted := map[string]bool{}, map[string]bool{}, map[string]bool{} // the functions and headers read, and the records asked of as drafted
	methods := map[string][]string{}                                                    // an interface's
	header := map[string]string{}                                                       // a function's
	for _, r := range rows {
		headered[r.Header] = true
		if r.Kind == "method" {
			methods[r.Header] = append(methods[r.Header], r.Name)
		}
		if rowed[r.Header+"."+r.Name] = r.Kind == "fn"; r.Kind == "fn" {
			header[r.Name] = r.Header
		}
	}
	seen := map[string]bool{}
	for n, p := range tg.Prims.All() {
		if n = declOf(n); p.CSym == "" || !strings.HasPrefix(n, "windows/") || strings.Contains(n, "#") || p.LendOf != "" {
			continue
		}
		mod, base, _ := strings.Cut(strings.TrimPrefix(n, "windows/"), ".")
		if p.CAt != nil { // AN INTERFACE'S METHOD, `windows/HEADER/I.m`: its place in I's table, and its type, both the header's
			h, of, _ := strings.Cut(mod, "/")
			m, said := "", strings.ReplaceAll(base, "-", "_")
			for _, x := range append(methods[mod], "QueryInterface", "AddRef", "Release") { // get_Item is one, and m_raw, m_null are m, given otherwise
				if (said == x || strings.HasPrefix(said, x+"_")) && len(x) > len(m) {
					m = x
				}
			}
			sig, err := signature(tg, p)
			if err != nil {
				t.Fatalf("%s: %v", n, err)
			}
			if len(p.CAt) != 2 || p.CAt[0] != 0 || p.COf != 0 {
				t.Errorf("%s is called through %s, and a method is through the table at the first word of its object, the first argument", n, p.CSym)
				continue
			}
			if p.Kind == "stmt" && len(p.Args) == 1 { // Release, whose count is not kept: its place alone
				sig = ""
			}
			as := fmt.Sprintf("%s_%s_%d", of, m, len(out))
			out = append(out, question{h, as, fmt.Sprintf(`_Static_assert(__builtin_offsetof(%[1]sVtbl, %[2]s) == %[3]d * sizeof(void *), "place"); extern __typeof__(*((%[1]sVtbl *)0)->%[2]s) %[4]s; void *a_%[5]d(void) { return (void *)%[4]s; }`,
				of, m, p.CAt[1], as, len(out)), sig})
			continue
		}
		if strings.HasSuffix(base, "-block") { // what frees a block, declared again where the block is made
			mod, seen[base] = header[p.CSym], false
		}
		if p.CSym == "SendMessageA" && base != "SendMessageA" { // a message's own function: what its LPARAM holds is an address of the message's kind, `&c`, which C casts
			continue
		}
		if !slices.Contains(m.Drafted()[mod], p.CSym) && !rowed[mod+"."+p.CSym] || seen[base] { // what a person wrote of a header read, too
			continue
		}
		seen[base] = true
		if strings.HasPrefix(p.CSym, "_rot") { // an operation of the compiler's own, whose address clang does not give
			continue
		}
		sig, err := signature(tg, p)
		if err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		if ns := m.Numbers(mod, p.CSym); len(ns) > 0 { // an address given as a number crosses as an integer of its width, in the same register or the same place of the stack
			front, args, _ := strings.Cut(strings.TrimSuffix(sig, ")"), "(")
			as, width := strings.Split(args, ", "), map[string]string{"windows": "i64", "windows32": "i32"}[target]
			for _, i := range ns {
				if as[i] != width {
					t.Errorf("%s: address %d is %s, and an address is %s", n, i, as[i], width)
				}
				as[i] = "word"
			}
			sig = front + "(" + strings.Join(as, ", ") + ")"
		}
		if width := map[string]string{"windows": "i64", "windows32": "i32"}[target]; m.AnswersABlock(mod, p.CSym) { // its address, in the register an integer of its width is answered in
			front, args, _ := strings.Cut(sig, "(")
			if !strings.HasSuffix(front, " "+width) {
				t.Errorf("%s: an address is answered as %s, and an address is %s", n, front, width)
			}
			sig = strings.TrimSuffix(front, width) + "ptr(" + args
		}
		out = append(out, question{mod, p.CSym, "void *a_" + strconv.Itoa(len(out)) + "(void) { return (void *)" + p.CSym + "; }", sig})
	}
	for _, a := range m.Asks { // a length a block is walked by, and where a list's count and rows are
		is := a.Is[0]
		if target == "windows32" {
			is = a.Is[1]
		}
		out = append(out, question{a.Mod, a.Name, "_Static_assert(" + fmt.Sprintf(a.C, is) + `, "a block's");`, ""})
	}
	for _, n := range slices.Sorted(maps.Keys(m.CName)) {
		in := "windows/" + n[:strings.Index(n, ".")+1] + core.Unspell(n[strings.Index(n, ".")+1:])
		if _, ok := tg.Layouts[in]; !ok {
			continue
		}
		drafted[in] = true
		labels, offs, size, align, err := tg.FieldLayout(in)
		if err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		c := m.CName[n]
		if mod := n[:strings.Index(n, ".")]; mod == "ras" && (strings.HasSuffix(c, " RASIPADDR") || strings.HasSuffix(c, " RASCTRYINFO")) { // ras.h: #define RASIPADDR struct RASIPADDR
			c = strings.TrimPrefix(c, "struct ")
		}
		var b strings.Builder
		fmt.Fprintf(&b, `_Static_assert(sizeof(%s) == %d, "size"); _Static_assert(_Alignof(%s) == %d, "alignment");`, c, size, c, align)
		for i, l := range labels {
			l = strings.ReplaceAll(strings.ReplaceAll(l, "-", "_"), "`", "")
			if path := m.CPath[n][l]; path != "" && !reBits.MatchString(path) { // an integer that holds bits is no member of C's: bitsRefused
				fmt.Fprintf(&b, ` _Static_assert(__builtin_offsetof(%s, %s) == %d, "%s");`, c, path, offs[i], l)
			}
		}
		mod, base, _ := strings.Cut(n, ".")
		out = append(out, question{mod, base, b.String(), ""})
	}
	// AND EACH RECORD A PERSON WROTE, of a header read: two fields of one length put one for the other pass every other test there is
	for _, n := range slices.Sorted(maps.Keys(tg.Layouts)) {
		q, ok := strings.CutPrefix(n, "windows/")
		mod, base, _ := strings.Cut(q, ".")
		if !ok || strings.Contains(q, "#") || drafted[n] || !headered[mod] || strings.HasSuffix(base, "Methods") { // the last is an object of the program's own, whose fields no header names
			continue
		}
		c := func(s string) string {
			s = strings.ReplaceAll(strings.Trim(s, "`"), "-", "_")
			if as := handSaid[s]; as != "" {
				return as
			}
			return s
		}
		base, head := c(base), ""
		if of, ok := handHeads[base]; ok {
			base, head = of[0], of[1]
		}
		labels, offs, size, align, err := tg.FieldLayout(n)
		if err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		if base == "VARIANT" && target == "windows32" { // eight there, of its union's widest: it goes by value alone, and a stdcall of i686 has its arguments at four, clang's own `byval align 4`
			align = 8
		}
		var b strings.Builder
		if head == "" {
			fmt.Fprintf(&b, `_Static_assert(sizeof(%s) == %d, "size"); _Static_assert(_Alignof(%s) == %d, "alignment");`, base, size, base, align)
		} else {
			fmt.Fprintf(&b, `_Static_assert(__builtin_offsetof(%s, %s) == %d, "size");`, base, head, size)
		}
		for i, l := range labels {
			fmt.Fprintf(&b, ` _Static_assert(__builtin_offsetof(%s, %s) == %d, "%s");`, base, c(l), offs[i], l)
		}
		out = append(out, question{mod, base, b.String(), ""})
	}
	fs, _ := filepath.Glob(filepath.Join(root, "targets", "win32", "*.oro"))
	for _, f := range fs {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		_, draft, _ := strings.Cut(string(b), winhdr.Mark)
		mod := strings.TrimSuffix(filepath.Base(f), ".oro")
		for _, c := range reConst.FindAllStringSubmatch(draft, -1) {
			out = append(out, constant(mod, c[1], c[2]))
		}
	}
	return out
}

// handHeads are the records of a person's that are what comes before a field, a union's, of the header's.
var handHeads = map[string][2]string{"DNS_RECORDA_head": {"DNS_RECORDA", "Data"}, "ACMSTREAMHEADER_head": {"ACMSTREAMHEADER", "dwReservedDriver"}}

// handSaid is what C calls the few names a person gave otherwise: a field of an array's, taken apart.
var handSaid = map[string]string{
	"lo": "llVal", "hi": "pRecInfo", // a VARIANT's two words, the second a record's second address
	"WNDCLASSA_brush": "WNDCLASSA", "VARIANT_owned": "VARIANT", "held": "byref", "LONG_2": "struct { LONG first; LONG second; }", "SAFEARRAYBOUND_2": "struct { SAFEARRAYBOUND first; SAFEARRAYBOUND second; }", // and the first as what its value owns
	"LOCALGROUP_INFO_1_given": "LOCALGROUP_INFO_1", "ONE_PATH": "struct { LPCWSTR path; }", "STARTUPINFOA_told": "STARTUPINFOA", "STARTUPINFOA_within": "STARTUPINFOA", "EVENT_FILE": "struct { HANDLE hFile; }", "ONE_PIECE": "struct { const BYTE *piece; }", "ONE_LENGTH": "struct { DWORD n; }", "ONE_CERTIFICATE": "struct { PCCERT_CONTEXT c; }", "ONE_USAGE": "struct { LPSTR oid; }",
	"D3D11_INPUT_ELEMENT_DESC_two": "struct { D3D11_INPUT_ELEMENT_DESC first; D3D11_INPUT_ELEMENT_DESC second; }", "ONE_BUFFER": "struct { ID3D11Buffer *buffer; }", "ONE_VIEW": "struct { ID3D11RenderTargetView *view; }", "ONE_NUMBER": "struct { UINT n; }",
	"CTL_USAGE_one": "CTL_USAGE", "CERT_USAGE_MATCH_one": "CERT_USAGE_MATCH", "CERT_CHAIN_PARA_one": "CERT_CHAIN_PARA", "CRYPT_SIGN_MESSAGE_PARA_one": "CRYPT_SIGN_MESSAGE_PARA", "CERT_CHAIN_POLICY_PARA_ssl": "CERT_CHAIN_POLICY_PARA", "CERT_CHAIN_POLICY_STATUS_plain": "CERT_CHAIN_POLICY_STATUS",
	"INTERNET_CACHE_ENTRY_INFOA_told": "INTERNET_CACHE_ENTRY_INFOA", "STARTUPINFOW_shown": "STARTUPINFOW",
	"WINHTTP_AUTOPROXY_OPTIONS_network": "WINHTTP_AUTOPROXY_OPTIONS", "WINHTTP_AUTOPROXY_OPTIONS_script": "WINHTTP_AUTOPROXY_OPTIONS",
	"Written": "CREDENTIALA", "LastWrittenLow": "LastWritten.dwLowDateTime", "LastWrittenHigh": "LastWritten.dwHighDateTime", "COPYDATA": "COPYDATASTRUCT", "HashPart1": "dwData[0]", "HashPart2": "dwData[1]", "HashPart3": "dwData[2]", "HashPart4": "dwData[3]"}

func constant(mod, name, v string) question {
	if v[0] == '-' {
		return question{mod, name, fmt.Sprintf(`_Static_assert((%s) < 0 && (long long)(%s) == %sLL - 1, "value");`, name, name, minusOne(v)), ""}
	}
	return question{mod, name, fmt.Sprintf(`_Static_assert((%s) >= 0 && (unsigned long long)(%s) == %sULL, "value");`, name, name, v), ""}
}

// minusOne is a negative number and one more, since −2⁶³ is no literal of C's.
func minusOne(v string) string {
	n, _ := strconv.ParseInt(v, 10, 64)
	return strconv.FormatInt(n+1, 10)
}

// signature is a declaration as the loader reads it, in clang's words: its convention, its answer, its arguments.
func signature(tg *emit.Target, p emit.Prim) (string, error) {
	x86 := tg.Name == "windows32"
	ty := func(set string, value bool) string {
		if _, _, size, _, err := tg.FieldLayout(core.CellElem(set)); err == nil && value { // a record by value: in a register where it is as long as one
			switch {
			case x86:
				return "record"
			case size == 1 || size == 2 || size == 4 || size == 8:
				return fmt.Sprintf("i%d", 8*size)
			}
			return "ptr"
		}
		ll, _, signed, ok := tg.CType(set)
		if !ok {
			return "no C type (" + set + ")"
		}
		if (ll == "i8" || ll == "i16") && x86 { // what clang says of the sign, where the ABI asks: a wider integer's is its row's
			if signed {
				return ll + " signext"
			}
			return ll + " zeroext"
		}
		return ll
	}
	count := func(bits int, signed bool) string {
		s := fmt.Sprintf("i%d", bits)
		if bits < 32 && x86 {
			if signed {
				return s + " signext"
			}
			return s + " zeroext"
		}
		return s
	}
	var as []string
	if p.CArgs == nil {
		for i, a := range p.Args {
			as = append(as, ty(a, slices.Contains(p.ByValue, i)))
		}
	}
	for _, c := range p.CArgs {
		switch c.Kind {
		case emit.CParam:
			if c.Set != "" {
				as = append(as, ty(c.Set, false))
			} else {
				as = append(as, ty(p.Args[c.I], slices.Contains(p.ByValue, c.I)))
			}
		case emit.CElem, emit.CNull, emit.CRef, emit.CStr:
			as = append(as, "ptr")
		case emit.CCtx:
			as = append(as, "word")
		case emit.CLen:
			as = append(as, count(c.J, c.Signed))
		case emit.CDiff:
			as = append(as, count(c.K, c.Signed))
		case emit.CConst:
			as = append(as, ty(c.Set, false))
		default:
			return "", fmt.Errorf("a C argument of a kind this check does not read")
		}
	}
	r := "void"
	if p.Kind != "stmt" {
		h := emit.HostResults(p)
		if len(h) != 1 {
			return "", fmt.Errorf("%d answers of a C function", len(h))
		}
		r = ty(h[0], false)
	}
	return p.CConv + " " + r + "(" + strings.Join(as, ", ") + ")", nil
}

// clangsSignature is a line of clang's LLVM text in the same words.
func clangsSignature(front, args string, x86 bool) string {
	ty := func(s string) string {
		out, sign := "", ""
		for _, w := range strings.Fields(s) {
			switch {
			case w == "signext" || w == "zeroext":
				sign = " " + w
			case w == "ptr" || w == "void" || w == "float" || w == "double" || regexp.MustCompile(`^i\d+$`).MatchString(w):
				out = w
			}
		}
		return out + sign
	}
	conv := ""
	if strings.Contains(front, "x86_stdcallcc") || !x86 {
		conv = "stdcall" // one convention on x86_64, whatever the header says
	}
	var as []string
	if strings.Contains(args, " byval(") { // a record on i686's stack, or an integer read out of one: LARGE_INTEGER
		return "record"
	}
	depth, from := 0, 0
	for i, c := range args + "," {
		switch {
		case c == '(':
			depth++
		case c == ')':
			depth--
		case c == ',' && depth == 0:
			if a := strings.TrimSpace(args[from:i]); a != "" {
				as = append(as, ty(a))
			}
			from = i + 1
		}
	}
	return conv + " " + ty(front) + "(" + strings.Join(as, ", ") + ")"
}

// sameSignature lets a callback's context cross as an address where the header says an integer of its width.
func sameSignature(ours, clangs string, x86 bool) bool {
	if !x86 {
		ours = "stdcall" + ours[strings.Index(ours, " "):]
	}
	if ours, ok := strings.CutPrefix(ours, "cdecl"); ok {
		return sameSignature(ours, clangs, x86)
	}
	if strings.Contains(ours, "record") || clangs == "record" { // i686's stack holds its bytes, which clang writes as its fields: emit's TestAStructIsPassedByValue measures it
		return true
	}
	a, b := strings.Split(ours, ", "), strings.Split(clangs, ", ")
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if x := strings.TrimSuffix(a[i], ")"); !strings.HasSuffix(x, "word") && a[i] != b[i] {
			return false
		}
	}
	return true
}

// clangRefuses asks clang each question in the first unit that reads its header, and is what it refused.
func clangRefuses(t *testing.T, clang string, units []winhdr.Unit, of [][]string, on string, qs []question) (bad []string) {
	dir := t.TempDir()
	left := qs
	for i, u := range units {
		var here, rest []question
		for _, q := range left {
			if slices.Contains(of[i], q.mod) {
				here = append(here, q)
			} else {
				rest = append(rest, q)
			}
		}
		left = rest
		if len(here) == 0 {
			continue
		}
		var b strings.Builder
		b.WriteString(u.Source())
		for _, q := range here {
			if q.sig != "" { // multimon.h: #define GetSystemMetrics xGetSystemMetrics
				b.WriteString("#undef " + q.name + "\n")
			}
		}
		first := strings.Count(b.String(), "\n") + 1
		for _, q := range here {
			b.WriteString(q.line + "\n")
		}
		src := filepath.Join(dir, "ask.c")
		gone := map[int]bool{}
		lines := strings.Split(b.String(), "\n")
		for round := 0; ; round++ {
			if err := os.WriteFile(src, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
				t.Fatal(err)
			}
			var o, e bytes.Buffer
			c := exec.Command(clang, "-w", "--target="+winhdr.Triples[on], "-S", "-emit-llvm", "-ferror-limit=0", "-fno-caret-diagnostics", "-o", "-", src)
			c.Stdout, c.Stderr = &o, &e
			err := c.Run()
			if err == nil {
				got := map[string]string{}
				for _, l := range strings.Split(o.String(), "\n") {
					if m := reDecl.FindStringSubmatch(strings.TrimRight(l, "\r")); m != nil {
						got[m[2]+m[3]] = clangsSignature(m[1], m[4], on == "x86")
					}
				}
				for k, q := range here {
					if q.sig != "" && !gone[k] && !sameSignature(q.sig, got[q.name], on == "x86") {
						bad = append(bad, fmt.Sprintf("%s.%s is %q, and clang's %q", q.mod, q.name, q.sig, got[q.name]))
					}
				}
				break
			}
			n := len(gone)
			for _, m := range reError.FindAllStringSubmatch(e.String(), -1) {
				l, _ := strconv.Atoi(m[1])
				if k := l - first; k >= 0 && k < len(here) && !gone[k] {
					gone[k] = true
					lines[l-1] = ""
					bad = append(bad, fmt.Sprintf("%s.%s: %s", here[k].mod, here[k].name, m[2]))
				}
			}
			if len(gone) == n || round > 3 {
				t.Fatalf("%s, %s: %v\n%s", u.Name, on, err, e.String()[:min(e.Len(), 800)])
			}
		}
	}
	for _, q := range left {
		bad = append(bad, q.mod+"."+q.name+": no unit reads its header")
	}
	return bad
}

// held is what a drafted file says of an integer that holds bits: whose are which.
type held struct{ mod, rec, field, says string }

// bitsHeld are those of every file.
func bitsHeld(t *testing.T) (out []held) {
	fs, _ := filepath.Glob(filepath.Join(root, "targets", "win32", "*.oro"))
	for _, f := range fs {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range reHeld.FindAllStringSubmatch(string(b), -1) {
			out = append(out, held{strings.TrimSuffix(filepath.Base(f), ".oro"), c[1], c[2], c[3]})
		}
	}
	return out
}

// bitsRefused holds them to where clang lays each field: the byte of its integer, and its bits there.
func bitsRefused(t *testing.T, clang string, units []winhdr.Unit, of [][]string, on string, tg *emit.Target, m *winhdr.Model, hs []held) (bad []string) {
	dir := t.TempDir()
	asked := make([]bool, len(hs))
	for i, u := range units {
		var b strings.Builder
		b.WriteString(u.Source())
		n := 0
		for k, h := range hs {
			if _, ok := tg.Layouts["windows/"+h.mod+"."+h.rec]; !ok { // no function reaches it
				asked[k] = true
			}
			if !asked[k] && slices.Contains(of[i], h.mod) {
				asked[k] = true
				n++
				fmt.Fprintf(&b, "struct oro_%d { %s r; }; _Static_assert(sizeof(struct oro_%d) > 0, \"\");\n", k, m.CName[h.mod+"."+h.rec], k)
			}
		}
		if n == 0 {
			continue
		}
		src := filepath.Join(dir, "bits.c")
		if err := os.WriteFile(src, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		o, err := exec.Command(clang, "-w", "--target="+winhdr.Triples[on], "-fsyntax-only", "-Xclang", "-fdump-record-layouts", src).Output()
		if err != nil {
			t.Fatalf("%s: %v", u.Name, err)
		}
		for _, block := range strings.Split(string(o), "*** Dumping AST Record Layout")[1:] {
			ls := strings.Split(strings.TrimLeft(block, "\r\n"), "\n")
			var k int
			if _, name, _ := strings.Cut(ls[0], "| struct oro_"); name == "" {
				continue
			} else if k, err = strconv.Atoi(strings.TrimSpace(name)); err != nil {
				t.Fatal(err)
			}
			laid := map[string]bool{}
			for _, l := range ls {
				if f := reLaid.FindStringSubmatch(l); f != nil {
					at, _ := strconv.Atoi(f[1])
					lo, _ := strconv.Atoi(f[2])
					hi, _ := strconv.Atoi(f[3])
					laid[fmt.Sprintf("%s %d..%d", f[4], 8*at+lo, 8*at+hi)] = true
				}
			}
			h := hs[k]
			labels, offs, _, _, err := tg.FieldLayout("windows/" + h.mod + "." + h.rec)
			at := slices.Index(labels, h.field)
			if err != nil || at < 0 {
				t.Fatalf("%v has no layout: %v %v", h, labels, err)
			}
			for _, f := range strings.Split(h.says, ", ") {
				name, r, _ := strings.Cut(f, " ")
				from, to, two := strings.Cut(r, "..")
				if !two {
					to = from
				}
				lo, _ := strconv.Atoi(from)
				hi, _ := strconv.Atoi(to)
				if !laid[fmt.Sprintf("%s %d..%d", name, 8*int(offs[at])+lo, 8*int(offs[at])+hi)] {
					bad = append(bad, fmt.Sprintf("%s.%s: %s is not its bits %s", h.mod, h.rec, name, r))
				}
			}
		}
	}
	for k, h := range hs {
		if !asked[k] {
			bad = append(bad, h.mod+"."+h.rec+": no unit reads its header")
		}
	}
	return bad
}

// headersOf are the modules each unit reads, by clang's own list of what it opened.
func headersOf(t *testing.T, clang string, units []winhdr.Unit) (out [][]string) {
	for _, u := range units {
		src := filepath.Join(t.TempDir(), "unit.c")
		if err := os.WriteFile(src, []byte(u.Source()), 0o644); err != nil {
			t.Fatal(err)
		}
		c := exec.Command(clang, "-w", "--target="+winhdr.Triples["x64"], "-H", "-fsyntax-only", src)
		var e bytes.Buffer
		c.Stderr = &e
		if err := c.Run(); err != nil {
			t.Fatalf("%s: %v", u.Name, err)
		}
		var ms []string
		for _, l := range strings.Split(e.String(), "\n") {
			if s := strings.TrimLeft(l, "."); s != l && s != "" {
				ms = append(ms, winhdr.Module(strings.TrimSpace(s)))
			}
		}
		out = append(out, ms)
	}
	return out
}

func TestWin32sDraftsAreClangs(t *testing.T) {
	clang, _, units := installed(t)
	m, _, err := winhdr.DraftOf(win32Dir(), filepath.Join(root, "targets"))
	if err != nil {
		t.Fatal(err)
	}
	of := headersOf(t, clang, units)
	for target, on := range map[string]string{"windows": "x64", "windows32": "x86"} {
		tg, err := emit.LoadTarget(filepath.Join(root, "targets", target))
		if err != nil {
			t.Fatal(err)
		}
		qs := questions(t, target, tg, m)
		fns, consts := 0, 0
		for _, q := range qs {
			if q.sig != "" {
				fns++
			} else if strings.Contains(q.line, `"value"`) {
				consts++
			}
		}
		t.Logf("%s: %d declarations, %d constants, %d records", target, fns, consts, len(qs)-fns-consts)
		if fns < 5000 || consts < 50000 || len(qs)-fns-consts < 700 {
			t.Errorf("%s: fewer than there are", target)
		}
		qs = slices.DeleteFunc(qs, func(q question) bool { return inClasses(units, q) }) // TestAClassIsItsTable asks those
		if bad := clangRefuses(t, clang, units, of, on, qs); len(bad) > 0 {
			t.Errorf("%s: %d refused by clang:\n%s", target, len(bad), strings.Join(bad[:min(len(bad), 40)], "\n"))
		}
		hs := bitsHeld(t)
		if len(hs) < 20 {
			t.Errorf("%d integers of bits, fewer than there are", len(hs))
		}
		if bad := bitsRefused(t, clang, units, of, on, tg, m, hs); len(bad) > 0 {
			t.Errorf("%s: %d fields of bits elsewhere for clang:\n%s", target, len(bad), strings.Join(bad[:min(len(bad), 40)], "\n"))
		}
		// PLANTED: a method one place further
		hot := slices.IndexFunc(qs, func(q question) bool { return strings.Contains(q.line, "IShellLinkWVtbl, SetHotkey) == 13 ") })
		if hot < 0 {
			t.Fatal("no SetHotkey at its place to plant in")
		}
		further := []question{qs[hot]}
		further[0].line = strings.Replace(further[0].line, "== 13 ", "== 14 ", 1)
		if bad := clangRefuses(t, clang, units, of, on, further); len(bad) != 1 || !strings.Contains(bad[0], "SetHotkey") {
			t.Errorf("%s: planted, SetHotkey one place further: %v", target, bad)
		}
		// PLANTED: a field of bits one further
		one := slices.IndexFunc(hs, func(h held) bool { return h.rec == "DCB" })
		if one < 0 || !strings.Contains(hs[one].says, "fDtrControl 4..5") {
			t.Fatal("no fDtrControl to plant in")
		}
		moved := []held{hs[one]}
		moved[0].says = strings.Replace(moved[0].says, "fDtrControl 4..5", "fDtrControl 5..6", 1)
		if bad := bitsRefused(t, clang, units, of, on, tg, m, moved); len(bad) != 1 || !strings.Contains(bad[0], "fDtrControl") {
			t.Errorf("%s: planted, fDtrControl one bit further: %v", target, bad)
		}
		// PLANTED, each caught: a parameter too few, one of another width, an answer of none, another convention, a constant one off, a constant of the other sign, a field moved, a record too long, a name the header has not
		var plants []question
		add := func(name string, change func(*question)) {
			for _, q := range qs {
				if q.name == name {
					change(&q)
					plants = append(plants, q)
					return
				}
			}
			t.Fatalf("no %s to plant in", name)
		}
		swap := func(a, b string) func(*question) {
			return func(q *question) {
				if !strings.Contains(q.sig+q.line, a) {
					t.Fatalf("%s has no %q: %s %s", q.name, a, q.sig, q.line)
				}
				q.sig, q.line = strings.Replace(q.sig, a, b, 1), strings.Replace(q.line, a, b, 1)
			}
		}
		add("GetSystemTimeAdjustment", swap("ptr, ptr, ptr", "ptr, ptr"))
		add("IsProcessorFeaturePresent", swap("(i32)", "(i64)"))
		add("GetTickCount64", swap("i64(", "void("))
		add("SYSTEM_INFO", swap("== 4", "== 8"))
		add("SYSTEM_POWER_STATUS", swap(") == 12", ") == 16"))
		blocks := 0
		for _, q := range qs {
			if strings.Contains(q.line, "a block's") {
				blocks++
			}
		}
		if blocks < 100 {
			t.Errorf("%s: %d lengths and places of blocks asked of, fewer than there are", target, blocks)
		}
		add("WLAN_PROFILE_INFO_LIST", swap("== 0", "== 4"))                                               // where a block says how many it holds
		add("JOBOBJECT_BASIC_ACCOUNTING_INFORMATION", swap("TotalUserTime) == 0", "TotalUserTime) == 8")) // written by hand
		plants = append(plants, constant("winerror", "ERROR_FILE_NOT_FOUND", "3"), constant("winnt", "GENERIC_READ", "-2147483648"), constant("winnt", "GENERIC_READER", "1"))
		want := len(plants)
		if on == "x86" { // x86_64 has one convention
			add("GetTickCount", swap("stdcall", "cdecl"))
			want++
		}
		got := map[string]bool{}
		for _, b := range clangRefuses(t, clang, units, of, on, plants) {
			n, _, _ := strings.Cut(b, " ")
			got[strings.TrimSuffix(n, ":")] = true
		}
		names := map[string]bool{}
		for _, p := range plants {
			names[p.mod+"."+p.name] = true
		}
		if len(got) != len(names) {
			t.Errorf("%s: planted %v, and caught %v", target, slices.Sorted(maps.Keys(names)), slices.Sorted(maps.Keys(got)))
		}
	}
}

// A FUNCTION HAS ONE WIDTH AT EACH PLACE, whoever declares it: one that is a macro in the SDK, RtlMoveMemory, is asked of no header, and was given a length of 32 bits by one module and of 64 by the others, whose
// upper half is then what the register held (2026-12-26).
func TestAFunctionHasOneWidthAtAPlace(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"windows", "windows32"} {
		tg, err := emit.LoadTarget(filepath.Join(root, "targets", target))
		if err != nil {
			t.Fatal(err)
		}
		if bad := widthsApart(t, tg); len(bad) > 0 {
			t.Errorf("%s: %s", target, strings.Join(bad, "; "))
		}
		if target == "windows" && planted.Due(t) {
			for n, p := range tg.Prims.All() {
				if p.CSym == "RtlMoveMemory" && strings.HasSuffix(n, "windows/bstr.copy") {
					p.Name = n + "-planted"
					p.Args, p.CArgs = slices.Clone(p.Args), nil
					p.Args[len(p.Args)-1] = "int 0 4294967295"
					tg.SetPrim(p.Name, p)
					break
				}
			}
			if bad := widthsApart(t, tg); len(bad) != 1 {
				t.Errorf("planted, a length of 32 bits: %q, and this test sees nothing", bad)
			}
		}
	}
}

func widthsApart(t *testing.T, tg *emit.Target) (bad []string) {
	word := "i64"
	if tg.Name == "windows32" {
		word = "i32"
	}
	type at struct {
		name   string
		places []string
	}
	first := map[string]at{}
	names := slices.Collect(maps.Keys(maps.Collect(tg.Prims.All())))
	slices.Sort(names)
	asked := 0
	for _, n := range names {
		p := tg.Prims.At(n)
		if p.CSym == "" || p.CAt != nil || p.LendOf != "" || strings.Contains(n, "#") {
			continue
		}
		sig, err := signature(tg, p)
		if err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		_, list, _ := strings.Cut(strings.TrimSuffix(sig, ")"), "(")
		ps := strings.Split(strings.ReplaceAll(list, "ptr", word), ", ")
		was, ok := first[p.CSym]
		if !ok {
			first[p.CSym] = at{n, ps}
			continue
		}
		asked++
		for i := range ps {
			if len(ps) != len(was.places) || ps[i] != was.places[i] && !strings.HasSuffix(ps[i], "word") && !strings.HasSuffix(was.places[i], "word") && ps[i] != "record" && was.places[i] != "record" {
				bad = append(bad, fmt.Sprintf("%s is given (%s) by %s and (%s) by %s", p.CSym, strings.Join(was.places, ", "), was.name, strings.Join(ps, ", "), n))
				break
			}
		}
	}
	if asked < 100 {
		t.Fatalf("%d functions are declared twice, and there are hundreds", asked)
	}
	return bad
}
