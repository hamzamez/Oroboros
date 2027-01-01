package stdlib

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/gauntlet/stdlib/winhdr"
)

// WHAT WIN32 KEEPS OF WHAT IT IS GIVEN IS TRUSTED, AND NOTHING HERE PROVES IT. `P' ↦ _` says that the call keeps no part of P, so the compiler frees P after it: a false one is memory Windows reads after it is another's.
// So each is held to its evidence: a row of win32/lends.tsv, or a `back` of prose*.tsv; and each row to its declaration, and to the premises of its rule that a program can read off the headers.

// lentParam is a table or a text a declaration of windows takes, and whether the call may keep it.
type lentParam struct {
	fn, param, decl string // module.Function, as the header names it; the parameter; the declaration
	text, keeps     bool
}

func lentParams(t *testing.T) (ps []lentParam) {
	tg, err := emit.LoadTarget(filepath.Join(root, "targets", "windows"))
	if err != nil {
		t.Fatal(err)
	}
	for n, p := range tg.Prims.All() {
		n = declOf(n)
		mod, name, ok := strings.Cut(strings.TrimPrefix(n, "windows/"), ".")
		if !ok || !strings.HasPrefix(n, "windows/") || strings.Contains(n, "#") || p.CSym == "" || !p.HostCall() || p.LendOf != "" {
			continue
		}
		for i, a := range p.Args {
			if i < len(p.Names) && (a == "string" || emit.Holds(p, i)) {
				ps = append(ps, lentParam{mod + "." + p.CSym, p.Names[i], name, a == "string", p.Left(i) != emit.LeftBack})
			}
		}
	}
	return ps
}

// Microsoft's page says that the ANSI function translates its strings; these are the DLLs whose functions are taken at that word. wininet's, shlwapi's, wldap32's, dbghelp's and tapi32's are not: some of theirs do not.
var translates = strings.Fields("kernel32 user32 advapi32 gdi32 setupapi cfgmgr32 msi winscard mpr secur32 sspicli credui crypt32 rasapi32 rpcrt4 rpcns4 shell32 comdlg32 comctl32 pdh ntdsapi dsparse version lz32 newdev netapi32 wtsapi32 userenv ws2_32")

var (
	netMods   = strings.Fields("lmjoin lmaccess lmshare lmmsg lmat atacct lmserver lmuse lmwksta lmaudit")
	comMods   = strings.Fields("combaseapi objbase coml2api oleauto ole2")
	reMethod  = regexp.MustCompile(`\.This\[0\]\[\d+\]$`)
	reVerdict = regexp.MustCompile(`^(lends|keeps|keeps until \S.*|silent|before)$`)
	reWhy     = regexp.MustCompile(`^(A|G|NET|COM|T|C: \S.*|P: \S.*|page: \S.*)$`)
	reOverlap = regexp.MustCompile(`OVERLAPPED|COMPLETION_ROUTINE`)
)

// checkLends holds the declarations, lends.tsv and the evidence together. evidence is a function's row by module.Function; back, the functions prose*.tsv says it of.
func checkLends(ps []lentParam, lends []winhdr.Lend, back, tested map[string]bool, evidence map[string]winhdr.Row) (bad []string) {
	say := func(f string, a ...any) { bad = append(bad, fmt.Sprintf(f, a...)) }
	key := func(fn, p string) string { return fn + "(" + p + ")" }
	names := map[string]bool{}
	for _, r := range evidence {
		names[r.Name] = true
	}
	at, decls := map[string]winhdr.Lend{}, map[string][]lentParam{}
	for _, p := range ps {
		decls[key(p.fn, p.param)] = append(decls[key(p.fn, p.param)], p)
	}
	for _, l := range lends {
		if !reVerdict.MatchString(l.Verdict) {
			say("%s: no verdict is %q", l.Name, l.Verdict)
		}
		lent := l.Verdict == "lends" || l.Verdict == "before"
		row, known := evidence[l.Name]
		for _, p := range l.Params {
			k := key(l.Name, p)
			if _, twice := at[k]; twice {
				say("%s has two rows", k)
			}
			at[k] = l
			ds := decls[k]
			if len(ds) == 0 && (lent || !known || !regexp.MustCompile(`\b`+regexp.QuoteMeta(p)+`\b`).MatchString(row.Text)) {
				say("%s: no declaration takes it", k)
			}
			for _, d := range ds {
				if d.keeps == lent {
					say("%s is %s, and %s says otherwise", k, l.Verdict, d.decl)
				}
				if l.Why == "A" && !d.text && !regexp.MustCompile(`(STR|CH|CHAR \*|char \*)\s*`+regexp.QuoteMeta(p)+`\b`).MatchString(row.Text) {
					say("%s: rule A, and it is no text", k)
				}
			}
		}
		if l.Verdict != "lends" {
			continue
		}
		mod, fn, _ := strings.Cut(l.Name, ".")
		rule, _, _ := strings.Cut(l.Why, ":")
		if !reWhy.MatchString(l.Why) {
			say("%s: no rule is %q", l.Name, l.Why)
		}
		if rule != "C" && !strings.HasPrefix(l.Where, "https://learn.microsoft.com/") {
			say("%s: %s, and no page", l.Name, rule)
		}
		switch rule {
		case "A":
			twin := names[strings.TrimSuffix(fn, "A")+"W"] // another header may declare it
			if !strings.HasSuffix(fn, "A") || !twin || !slices.Contains(translates, row.Facts["dll"]) {
				say("%s: rule A, and it is not the ANSI form of a function of those DLLs", l.Name)
			}
		case "T":
			if !tested[fn] {
				say("%s: rule T, and win32/keeps.c does not ask it", l.Name)
			}
		case "NET":
			if !slices.Contains(netMods, mod) {
				say("%s: rule NET, and it is no network management function", l.Name)
			}
		case "COM":
			if !slices.Contains(comMods, mod) {
				say("%s: rule COM, and it is not COM's", l.Name)
			}
		}
		if rule != "page" && reOverlap.MatchString(row.Text) && !strings.Contains(row.Text, "Reserved") {
			say("%s: rule %s, and it may answer before it is done", l.Name, rule)
		}
	}
	for _, p := range ps {
		if reMethod.MatchString(p.fn) { // rule COM, of every method of an interface: the generator says it of each (winhdr/fn.go), and no method has a row
			continue
		}
		if l, ok := at[key(p.fn, p.param)]; !p.keeps && !(ok && (l.Verdict == "lends" || l.Verdict == "before")) && !back[p.fn] && !back[strings.Split(p.fn, ".")[0]+"."+p.decl] {
			say("%s: %s says it is not kept, and there is no evidence", key(p.fn, p.param), p.decl)
		}
	}
	return bad
}

// testedKept are the functions win32/keeps.c asks (TestWhatIsLentIsNotReadAfterTheCall runs it).
func testedKept(t *testing.T) map[string]bool {
	b, err := os.ReadFile(filepath.Join(win32Dir(), "keeps.c"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`static const char \*name\[\] = \{([^}]*)\}`).FindSubmatch(b)
	if m == nil {
		t.Fatal("keeps.c does not list what it asks")
	}
	tested := map[string]bool{}
	for _, q := range regexp.MustCompile(`"(\w+)"`).FindAllSubmatch(m[1], -1) {
		tested[string(q[1])] = true
	}
	return tested
}

func TestWhatWin32IsLentHasItsEvidence(t *testing.T) {
	ps := lentParams(t)
	lends, err := winhdr.ReadLends(filepath.Join(win32Dir(), "lends.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	claims, err := winhdr.ReadClaims(win32Dir())
	if err != nil {
		t.Fatal(err)
	}
	back := map[string]bool{}
	for _, c := range claims {
		if c.Says == "back" {
			back[c.Name] = true
		}
	}
	rows, err := winhdr.ReadRows(win32Dir())
	if err != nil {
		t.Fatal(err)
	}
	evidence := map[string]winhdr.Row{}
	for _, r := range rows {
		if r.Kind == "fn" {
			evidence[r.Header+"."+r.Name] = r
		}
	}
	tested := testedKept(t)
	if bad := checkLends(ps, lends, back, tested, evidence); len(bad) > 0 {
		t.Errorf("%d: %s", len(bad), strings.Join(bad[:min(len(bad), 30)], "\n"))
	}
	kept, fns := map[string]bool{}, map[string]bool{}
	for _, p := range ps {
		fns[p.fn] = true
		if p.keeps {
			kept[p.fn] = true
		}
	}
	for _, l := range lends {
		if l.Verdict != "lends" && l.Verdict != "before" {
			delete(kept, l.Name)
		}
	}
	t.Logf("%d functions take a table or a text; %d are not settled, and what they are given is never freed", len(fns), len(kept))

	// PLANTED: each is one thing changed, and is refused for it
	row := func(name string, change func(*winhdr.Lend)) []winhdr.Lend {
		ls, found := slices.Clone(lends), false
		for i := range ls {
			if ls[i].Name == name {
				change(&ls[i])
				found = true
			}
		}
		if !found {
			t.Fatalf("no row of %s to plant in", name)
		}
		return ls
	}
	claimed := func(fn string) []lentParam {
		qs := slices.Clone(ps)
		for i := range qs {
			if qs[i].fn == fn {
				qs[i].keeps = false
			}
		}
		return qs
	}
	for _, c := range []struct {
		what string
		ps   []lentParam
		ls   []winhdr.Lend
		says string
	}{
		{"a claim with no row", claimed("winhttp.WinHttpOpen"), lends, "there is no evidence"},
		{"a claim of what is kept until later", claimed("processthreadsapi.UpdateProcThreadAttribute"), lends, "says otherwise"},
		{"a row taken away", ps, row("wingdi.StretchDIBits", func(l *winhdr.Lend) { l.Verdict = "silent" }), "says otherwise"},
		{"a row of nothing declared", ps, row("wingdi.StretchDIBits", func(l *winhdr.Lend) { l.Name = "wingdi.StretchDIBitsEx" }), "no declaration takes it"},
		{"a row of another parameter", ps, row("wingdi.StretchDIBits", func(l *winhdr.Lend) { l.Params = []string{"rop"} }), "no declaration takes it"},
		{"rule A of a function with no UTF-16 form", ps, row("winbase.OpenFile", func(l *winhdr.Lend) { l.Why = "A" }), "not the ANSI form"},
		{"rule A of bytes", ps, row("winbase.ReportEventA", func(l *winhdr.Lend) { l.Why = "A" }), "it is no text"},
		{"rule C of what may be overlapped", ps, row("winusb.WinUsb_WritePipe", func(l *winhdr.Lend) { l.Why = "C: writes" }), "before it is done"},
		{"rule T of what nobody tested", ps, row("wingdi.StretchDIBits", func(l *winhdr.Lend) { l.Why = "T" }), "does not ask it"},
		{"a page not named", ps, row("winsock2.bind", func(l *winhdr.Lend) { l.Where = "-" }), "and no page"},
	} {
		if bad := checkLends(c.ps, c.ls, back, tested, evidence); !slices.ContainsFunc(bad, func(s string) bool { return strings.Contains(s, c.says) }) {
			t.Errorf("planted, %s: %v", c.what, bad)
		}
	}
}
