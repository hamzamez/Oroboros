package stdlib

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// THE TENTH STAGE (winten-2026-12-26): what a handle is where the call failed, of what a person declared.
//
// A handle's set K is the values that are one. What Windows answers is K ⊎ {n}, n the value that is none, so a declaration into K alone is a claim that n is never answered, and one into
// Option(K) a claim of which n it is. Neither is in the prototype. The drafted say it by a row (TestAHandlesFailureIsReadByAPerson); a hand declaration says it here, off its page.

const (
	never = "never" // its page tells no failure, so a handle is what is answered
	lies  = "lies"  // it answers a handle by its declaration, and by its page may answer none: it stays for the reason at its line, and no other may join
)

// handAnswers are the hand declarations that answer a handle: what each says of its failure, and what its page says.
var handAnswers = map[string][2]string{
	"windows/bluetoothapis.BluetoothFindFirstRadio": {"NULL", "its page: NULL where it fails"},
	"windows/bstr.of":                                     {"NULL", "SysAllocStringByteLen's page: NULL where there is no memory"},
	"windows/commdlg.FindTextA":                           {"NULL", "its page: NULL where it fails"},
	"windows/commdlg.ReplaceTextA":                        {"NULL", "its page: NULL where it fails"},
	"windows/fileapi.CreateFileA":                         {"-1", "its page: INVALID_HANDLE_VALUE where it fails"},
	"windows/fileapi.FindFirstFileA":                      {"-1", "its page: INVALID_HANDLE_VALUE where it fails"},
	"windows/fileapi.FindFirstFileExA":                    {"-1", "its page: INVALID_HANDLE_VALUE where it fails"},
	"windows/fileapi.FindFirstFileNameW":                  {"-1", "its page: INVALID_HANDLE_VALUE where it fails"},
	"windows/fileapi.FindFirstStreamW":                    {"-1", "its page: INVALID_HANDLE_VALUE where it fails"},
	"windows/fileapi.FindFirstVolumeW":                    {"-1", "its page: INVALID_HANDLE_VALUE where it fails"},
	"windows/libloaderapi.GetModuleHandleA":               {"NULL", "its page: NULL where it fails"},
	"windows/libloaderapi.LoadLibraryA":                   {"NULL", "its page: NULL where it fails"},
	"windows/memoryapi.MapViewOfFile":                     {"NULL", "its page: NULL where it fails"},
	"windows/oleauto.SafeArrayCreate":                     {"NULL", "its page: NULL where the array could not be created"},
	"windows/oleauto.SafeArrayCreateEx":                   {"NULL", "its page: NULL where the array could not be created"},
	"windows/oleauto.SafeArrayCreateVector":               {"NULL", "its page: NULL where the array could not be created"},
	"windows/oleauto.SafeArrayCreateVectorEx":             {"NULL", "its page: NULL where the array could not be created"},
	"windows/richedit.Create":                             {"NULL", "CreateWindowExA's page: NULL where it fails"},
	"windows/winbase.FindFirstFileTransactedA":            {"-1", "its page: INVALID_HANDLE_VALUE where it fails"},
	"windows/winbase.FindFirstVolumeA":                    {"-1", "its page: INVALID_HANDLE_VALUE where it fails"},
	"windows/winbase.GlobalAlloc":                         {"NULL", "its page: NULL where it fails"},
	"windows/winbase.GlobalFree":                          {"NULL", "its page: NULL where the block is freed, and the block itself where it is not"},
	"windows/winbase.GlobalLock":                          {"NULL", "its page: NULL where it fails"},
	"windows/wincrypt.CertEnumCertificatesInStore":        {"NULL", "its page: NULL where there are no more, or it fails"},
	"windows/wingdi.CreateBitmap":                         {"NULL", "its page: NULL where it fails"},
	"windows/wingdi.CreateCompatibleBitmap":               {"NULL", "its page: NULL where it fails"},
	"windows/wingdi.CreateCompatibleDC":                   {"NULL", "its page: NULL where it fails"},
	"windows/wingdi.CreateFontIndirectA":                  {"NULL", "its page: NULL where it fails"},
	"windows/wingdi.CreatePalette":                        {"NULL", "its page: NULL where it fails"},
	"windows/wininet.first":                               {"NULL", "FindFirstUrlCacheEntryA's page: NULL where it fails"},
	"windows/winspool.FindFirstPrinterChangeNotification": {"-1", "its page: INVALID_HANDLE_VALUE where it fails"},
	"windows/winspool.GetSpoolFileHandle":                 {"-1", "its page: INVALID_HANDLE_VALUE where it fails"},
	"windows/winuser.BeginPaint":                          {"NULL", "its page: NULL where it fails"},
	"windows/winuser.CreateIcon":                          {"NULL", "its page: NULL where it fails"},
	"windows/winuser.CreateWindowExA":                     {"NULL", "its page: NULL where it fails"},
	"windows/winuser.GetClipboardData":                    {"NULL", "its page: NULL where it fails"},
	"windows/winuser.GetDC":                               {"NULL", "its page: NULL where it fails"},
	"windows/winuser.GetSysColorBrush":                    {"NULL", "its page: NULL where the system has no such color"},
	"windows/winuser.SetFocus":                            {"NULL", "its page: NULL where the window is none, or another thread's"},

	"windows/processenv.GetCommandLineA": {never, "its page: a pointer to the command line, and tells no failure"},
	"windows/shlwapi.StrCatBuffA":        {never, "its page: a pointer to the destination, and tells no failure"},
	"windows/shlwapi.StrNCatA":           {never, "its page: a pointer to psz1, and tells no failure"},
	"windows/winuser.GetDesktopWindow":   {never, "its page: a handle to the desktop window, and tells no failure"},

	// mended after the tenth stage; ShellExecuteA answers no handle, and is drafted
	"windows/processenv.standard":       {"-1", "GetStdHandle's page: INVALID_HANDLE_VALUE where it fails; NULL, where the program has none, is told apart in GetStdHandle's body"},
	"windows/shlwapi.PathAddBackslashA": {"NULL", "its page: NULL where the buffer has no room"},
	"windows/winuser.CreateMenu":        {"NULL", "its page: NULL where it fails"},
	"windows/winuser.CreatePopupMenu":   {"NULL", "its page: NULL where it fails"},
	"windows/winuser.GetMenu":           {"NULL", "its page: NULL where the window has no menu"},
	"windows/winuser.GetSystemMenu":     {"NULL", "its page: NULL where it is asked to put the menu back"},

	// THE SEVEN THAT STAY, each for its reason
	"llvm/os.std":                    {lies, "GetStdHandle's page, as above; it stays: WriteFile refuses either value, and write_err answers false"},
	"windows/heapapi.GetProcessHeap": {lies, "its page: NULL where it fails; it stays: a branch at each region would change every program's code"},
	"windows/winbase.HostTextCopy":   {lies, "lstrcpynA's page: NULL where it fails, and then the copy may have no zero; it stays: every program ignores the answer, and an Option renames what calls it in the emitted text"},
	"windows/winbase.HostWideCopy":   {lies, "lstrcpynW's page: NULL where it fails, and then the copy may have no zero; it stays: every program ignores the answer, and an Option renames what calls it in the emitted text"},
	"windows/winbase.LockedText":     {lies, "lstrcpynA's page: NULL where it fails, and then the copy may have no zero; it stays: every program ignores the answer, and an Option renames what calls it in the emitted text"},
	"windows/winbase.lstrcpynA":      {lies, "its page: NULL where it fails, and then the copy may have no zero; it stays: every program ignores the answer, and an Option renames what calls it in the emitted text"},
	"windows/winnt.lstrcpy":          {lies, "lstrcpynA's page: NULL where it fails, and then the copy may have no zero; it stays: every program ignores the answer, and an Option renames what calls it in the emitted text"},
}

// saidOf is each hand declaration that answers a handle, and what it says of a failure: NULL, -1, or "" where it says none.
func saidOf(tg *emit.Target, written func(string) bool) map[string]string {
	said := map[string]string{}
	for n, p := range tg.Prims.All() {
		full := declOf(n)
		d, _, _ := strings.Cut(full, "#")
		if p.CSym == "" || !strings.HasPrefix(d, "llvm/os.") && (!strings.HasPrefix(d, "windows/") || !written(d)) {
			continue
		}
		answers := emit.HostResults(p)
		for _, r := range answers {
			if !tg.HandleKind(r) {
				continue
			}
			s := p.Niche
			if len(answers) > 1 { // of several, the niche is of those that are an Option
				if _, ok := tg.Prims.Get("#niche:" + strings.ReplaceAll(full+":"+r, ".", ":")); !ok {
					s = ""
				}
			}
			switch was, ok := said[d]; { // a declaration is several calls, one for each text it may be given: one of them that says none is enough
			case !ok || s == "":
				said[d] = s
			case was != "" && was != s:
				said[d] = "NULL and -1"
			}
		}
	}
	return said
}

// handleFaults holds what is declared to what a person read of each.
func handleFaults(said map[string]string, read map[string][2]string) (bad []string) {
	for _, d := range slices.Sorted(maps.Keys(said)) {
		s := said[d]
		r, ok := read[d]
		switch {
		case !ok:
			bad = append(bad, fmt.Sprintf("%s answers a handle, and nobody says what it answers where it fails", d))
		case s != "" && r[0] == lies:
			bad = append(bad, fmt.Sprintf("%s says its failure now, %s: its line is to say so", d, s))
		case s != "" && r[0] != s:
			bad = append(bad, fmt.Sprintf("%s says %s where it fails, and it is said to be %s (%s)", d, s, r[0], r[1]))
		case s == "" && r[0] != never && r[0] != lies:
			bad = append(bad, fmt.Sprintf("%s says it always answers a handle, and %s", d, r[1]))
		}
	}
	for _, d := range slices.Sorted(maps.Keys(read)) {
		if _, ok := said[d]; !ok {
			bad = append(bad, fmt.Sprintf("%s is said to answer a handle, and no hand declaration does", d))
		}
	}
	return bad
}

func TestAHandDeclarationSaysWhatNoHandleIs(t *testing.T) {
	t.Parallel()
	tg, err := emit.LoadTarget(filepath.Join(root, "targets", "windows"))
	if err != nil {
		t.Fatal(err)
	}
	written := byHand(t)
	said := saidOf(tg, written)
	for _, b := range handleFaults(said, handAnswers) {
		t.Error(b)
	}
	n := 0
	for _, d := range slices.Sorted(maps.Keys(handAnswers)) {
		if handAnswers[d][0] == lies {
			n++
			t.Logf("it stays: %s, %s", d, handAnswers[d][1])
		}
	}
	if n > 7 {
		t.Errorf("%d hand declarations hide a failure, and there were 7: a new one is written right and not listed", n)
	}

	// planted, each on the target as it is loaded, and each must be the one thing found
	find := func(what, want string, hand func(string) bool, read map[string][2]string) {
		t.Helper()
		if bad := handleFaults(saidOf(tg, hand), read); len(bad) != 1 || !strings.Contains(bad[0], want) {
			t.Errorf("planted, %s: want one finding, %q, and got %q", what, want, bad)
		}
	}
	unlisted := maps.Clone(handAnswers)
	delete(unlisted, "windows/heapapi.GetProcessHeap")
	find("a lie nobody lists", "heapapi.GetProcessHeap answers a handle, and nobody says", written, unlisted)

	const bogus = "windows/winuser.CreateAcceleratorMenu"
	tg.SetPrim(bogus, tg.Prims.At("windows/winuser.GetDesktopWindow"))
	find("a new declaration that answers always a handle", bogus+" answers a handle, and nobody says", func(d string) bool { return d == bogus || written(d) }, handAnswers)
	tg.DeletePrim(bogus)

	file := emit.RawName("windows/fileapi.CreateFileA")
	p := tg.Prims.At(file)
	for _, c := range []struct{ niche, want string }{
		{"NULL", "CreateFileA says NULL and -1 where it fails, and it is said to be -1"}, // as eleven drafted ones were until the eighth stage
		{"", "CreateFileA says it always answers a handle"},
	} {
		q := p
		q.Niche = c.niche
		tg.SetPrim(file, q)
		find("CreateFileA with "+c.niche+" for its failure", c.want, written, handAnswers)
	}
	tg.SetPrim(file, p)

	const stays = "windows/heapapi.GetProcessHeap"
	heap := tg.Prims.At(stays)
	mended := heap
	mended.Niche = "NULL"
	tg.SetPrim(stays, mended)
	find("one that is mended, and still listed", "GetProcessHeap says its failure now", written, handAnswers)
	tg.SetPrim(stays, heap)
	if bad := handleFaults(saidOf(tg, written), handAnswers); len(bad) != 0 {
		t.Errorf("with the faults taken away: %q", bad)
	}
}
