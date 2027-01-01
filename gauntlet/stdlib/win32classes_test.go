package stdlib

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/gauntlet/stdlib/winhdr"
)

var (
	reTabled = regexp.MustCompile(`__builtin_offsetof\((\w+)Vtbl, (\w+)\) == (\d+) `)
	reEntry  = regexp.MustCompile(`^\s+(\d+) \| (.*?) (\w+)::(\w+)\((.*)\)( const)? \[pure\]\r?$`)
	reThunk  = regexp.MustCompile(`(?m)^define .*@said_(\d+)\(\).*\{\r?\n\s*ret ptr @"([^"]+)"`)
	reSaid   = regexp.MustCompile(`(?m)^declare (.*?)@"([^"]+)"\((.*?)\)(?: #| local|\r?$)`)
)

// inClasses says a question is of what C++ alone says: an interface of a header whose C has none, or anything of a header C does not read. Clang is asked of it in C++, of the header itself, and not of the C that the generator made of it.
func inClasses(units []winhdr.Unit, q question) bool {
	for _, u := range units {
		for _, h := range u.Whole {
			if winhdr.Module(h) == q.mod {
				return true
			}
		}
		for _, h := range u.Classes {
			if winhdr.Module(h) == q.mod && reTabled.MatchString(q.line) {
				return true
			}
		}
	}
	return false
}

// classesRefuse asks clang, in C++, of what the headers of a unit declare. A class's table is the one clang lays out for a class that extends it; and how a method is called is read of a method of another class that has its
// parameters and its answer, which clang declares and nobody defines.
func classesRefuse(t *testing.T, clang string, u winhdr.Unit, on string, qs []question) (bad []string) {
	type entry struct{ r, owner, name, args, tail string }
	dir := t.TempDir()
	head := ""
	for _, h := range u.Before {
		head += "#include <" + h + ">\n"
	}
	tabled := map[string]bool{}
	for _, q := range qs { // winuser.h: #define DrawText DrawTextA
		if m := reTabled.FindStringSubmatch(q.line); m != nil {
			tabled[m[1]] = true
			head += "#undef " + m[2] + "\n"
		}
	}
	for _, h := range append(append(slices.Clone(u.Read), u.Classes...), u.Whole...) {
		head += "#include <" + h + ">\n"
	}
	run := func(text string, args ...string) string {
		src := filepath.Join(dir, "ask.cpp")
		if err := os.WriteFile(src, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		var o, e bytes.Buffer
		c := exec.Command(clang, append([]string{"-w", "--target=" + winhdr.Triples[on], "-O1", "-S", "-emit-llvm", "-ferror-limit=0", "-fno-caret-diagnostics"}, append(args, src)...)...)
		c.Stdout, c.Stderr = &o, &e
		if err := c.Run(); err != nil {
			t.Fatalf("%s, %s: %v\n%s", u.Name, on, err, e.String()[:min(e.Len(), 1500)])
		}
		return o.String()
	}
	text := head
	for i := range tabled {
		text += fmt.Sprintf("struct X_%[1]s : %[1]s { X_%[1]s(); }; X_%[1]s::X_%[1]s() {}\n", i)
	}
	tables, in := map[string]map[string]entry{}, "" // an interface's, by the place
	for _, l := range strings.Split(run(text, "-o", filepath.Join(dir, "ask.ll"), "-Xclang", "-fdump-vtable-layouts"), "\n") {
		if strings.HasPrefix(l, "VFTable ") {
			if _, x, ok := strings.Cut(l, "'X_"); ok {
				in, _, _ = strings.Cut(x, "'")
				tables[in] = map[string]entry{}
			} else {
				in = ""
			}
		} else if m := reEntry.FindStringSubmatch(l); m != nil && in != "" {
			tables[in][m[1]] = entry{m[2], m[3], m[4], m[5], m[6]}
		}
	}
	text = head + `template<int N,class R,class...A> struct Said { R __stdcall call(A...); };
template<int N,class C,class R,class...A> void *said(R (__stdcall C::*)(A...)) { auto m = &Said<N,R,A...>::call; return *(void **)&m; }
template<int N,class C,class R,class...A> void *said(R (__stdcall C::*)(A...) const) { auto m = &Said<N,R,A...>::call; return *(void **)&m; }
`
	for k, q := range qs {
		m := reTabled.FindStringSubmatch(q.line)
		if m == nil {
			text += q.line + "\n"
			continue
		}
		place := 0
		fmt.Sscan(m[3], &place)
		e := tables[m[1]][fmt.Sprint(place+1)] // what the class is stands before its first function
		if e.name != m[2] {
			bad = append(bad, fmt.Sprintf("%s.%s: clang has %q at place %d", m[1], m[2], e.name, place))
		} else if q.sig != "" {
			text += fmt.Sprintf("extern \"C\" void *said_%d() { return said<%d>((%s (__stdcall %s::*)(%s)%s)&%s::%s); }\n", k, k, e.r, e.owner, e.args, e.tail, e.owner, e.name)
		}
	}
	out := run(text, "-o", "-")
	got, by := map[string]string{}, map[string]string{}
	for _, m := range reSaid.FindAllStringSubmatch(out, -1) {
		got[m[2]] = clangsSignature(m[1], m[3], on == "x86")
	}
	for _, l := range strings.Split(out, "\n") {
		if m := reDecl.FindStringSubmatch(strings.TrimRight(l, "\r")); m != nil {
			got[m[2]+m[3]] = clangsSignature(m[1], m[4], on == "x86")
		}
	}
	for _, m := range reThunk.FindAllStringSubmatch(out, -1) {
		by[m[1]] = got[m[2]]
	}
	for k, q := range qs {
		if q.sig == "" || slices.ContainsFunc(bad, func(b string) bool { return strings.HasPrefix(b, methodOf(q)) }) {
			continue
		}
		says := got[q.name]
		if reTabled.MatchString(q.line) {
			says = by[fmt.Sprint(k)]
		}
		if !sameSignature(q.sig, says, on == "x86") || says == "" {
			bad = append(bad, fmt.Sprintf("%s%s is %q, and clang's %q", methodOf(q), q.name, q.sig, says))
		}
	}
	return bad
}

func methodOf(q question) string {
	if m := reTabled.FindStringSubmatch(q.line); m != nil {
		return m[1] + "." + m[2] + ":"
	}
	return q.mod + "."
}

// A CLASS IS ITS TABLE (winhdr/classes.go). Direct2D's and DirectWrite's headers have their interfaces in C++ alone, and the generator makes the C of them that it reads. Clang reads the headers themselves, in C++, and each
// method is in the place the declaration calls and has its parameters, on both triples; so has each function and record of a header that C does not read at all. What a method answers as a struct it writes at an address, given after the object
// (ID2D1RenderTarget::GetSize). PLANTED: a method one place further, and a struct answered as C's functions answer one.
func TestAClassIsItsTable(t *testing.T) {
	clang, _, units := installed(t)
	m, _, err := winhdr.DraftOf(win32Dir(), filepath.Join(root, "targets"))
	if err != nil {
		t.Fatal(err)
	}
	for target, on := range map[string]string{"windows": "x64", "windows32": "x86"} {
		tg, err := emit.LoadTarget(filepath.Join(root, "targets", target))
		if err != nil {
			t.Fatal(err)
		}
		all := questions(t, target, tg, m)
		asked := 0
		for _, u := range units {
			qs := slices.DeleteFunc(slices.Clone(all), func(q question) bool { return !inClasses([]winhdr.Unit{u}, q) })
			if len(qs) == 0 {
				continue
			}
			asked += len(qs)
			if bad := classesRefuse(t, clang, u, on, qs); len(bad) > 0 {
				t.Errorf("%s, %s: %d refused by clang:\n%s", target, u.Name, len(bad), strings.Join(bad, "\n"))
			}
			if u.Name != "d2d1" {
				continue
			}
			for _, p := range [][4]string{
				{"ID2D1RenderTargetVtbl, GetSize) == 53 ", "== 53 ", "== 54 ", "ID2D1RenderTarget.GetSize: clang has \"GetPixelSize\""},
				{"ID2D1RenderTargetVtbl, GetSize) == 53 ", " void(ptr, ptr)", " i64(ptr)", "clang's \"stdcall void(ptr, ptr)\""},
			} {
				k := slices.IndexFunc(qs, func(q question) bool { return strings.Contains(q.line, p[0]) })
				if k < 0 {
					t.Fatalf("no %q to plant in", p[0])
				}
				q := qs[k]
				q.line, q.sig = strings.Replace(q.line, p[1], p[2], 1), strings.Replace(q.sig, p[1], p[2], 1)
				if bad := classesRefuse(t, clang, u, on, []question{q}); len(bad) != 1 || !strings.Contains(bad[0], p[3]) {
					t.Errorf("%s: planted %s: %q", target, p[2], bad)
				}
			}
		}
		t.Logf("%s: %d asked", target, asked)
		if asked < 60 {
			t.Errorf("%s: %d asked, fewer than there are", target, asked)
		}
	}
}
