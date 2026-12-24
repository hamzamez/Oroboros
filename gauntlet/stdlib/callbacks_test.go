package stdlib

import (
	"archive/zip"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// AN `ordered` CALLBACK IS ITS HOST'S SENTENCE (ADR 0143). `ordered` is a claim
// about a host's promise that no compiler can verify, and its first reading
// went wrong 52 times in 64, a promise about a result taken for one about the
// calls. So the evidence is kept beside the survey: callbacks-go-markers.txt
// gives each function whose documentation states the order of its calls the
// sentence that states it. Checked both ways:
//   - every host function in targets/go whose callback claim is `ordered` has a
//     row marked S, and its sentence is in `go doc` of the function;
//   - every function marked S that targets/go declares is declared `ordered`.
//
// The fault is a sentence no document says, which must be refused.
func TestEveryOrderedCallbackIsItsHostsSentence(t *testing.T) {
	rows, err := markerRows(filepath.Join(root, "gauntlet", "stdlib", "callbacks-go-markers.txt"))
	if err != nil {
		t.Fatal(err)
	}
	tg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	if errs := checkOrdered(tg, rows, goDoc); len(errs) > 0 {
		for _, e := range errs {
			t.Error(e)
		}
	}
	// the fault: the evidence for slices.EqualFunc replaced by a sentence Go's
	// documentation does not contain
	bad := map[string]markerRow{}
	for k, v := range rows {
		bad[k] = v
	}
	r := bad["slices.EqualFunc"]
	r.sentence = "the elements are compared in random order"
	bad["slices.EqualFunc"] = r
	if errs := checkOrdered(tg, bad, goDoc); len(errs) == 0 {
		t.Error("a sentence go doc does not contain was accepted as the evidence: the check cannot fail")
	}
}

// A `kept` CALLBACK IS CALLED LATER, ON THE PROGRAM'S OWN THREAD (kept-research §3): the places it touches are plain variables, so one the host called on a
// goroutine of its own would race, a wrong answer no compiler could see. The markers file says which are, and the evidence is of two kinds: the
// document's sentence saying when f is called, and the package's source, which starts no goroutine. Checked both ways:
//   - a callback the host keeps, declared `ordered` (ADR 0267), has a row marked P, its sentence in `go doc`, its package with no `go` statement; one not declared so may be
//     called whenever, and two calls at once, which promises nothing;
//   - a callback of a P, E or K row is not declared as one that is called during the call alone, and one of a C row, whose calls are on other
//     goroutines while the call waits, is only where it is called once or may write nothing.
//
// The faults: a row that says the thread is unread, a sentence no document says, a package that starts one, `kept` forgotten, and `ordered` said of a handler.
func TestEveryKeptCallbackIsCalledLater(t *testing.T) {
	rows, err := markerRows(filepath.Join(root, "gauntlet", "stdlib", "callbacks-go-markers.txt"))
	if err != nil {
		t.Fatal(err)
	}
	tg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	starts := map[string]bool{}
	source := func(pkg string) (bool, error) {
		if s, ok := starts[pkg]; ok {
			return s, nil
		}
		s, err := startsGoroutine(pkg)
		starts[pkg] = s
		return s, err
	}
	n, errs := checkKeptLater(tg, rows, goDoc, source)
	for _, e := range errs {
		t.Error(e)
	}
	if n == 0 {
		t.Fatal("no `kept` callback on Go: nothing is checked")
	}
	with := func(f func(r *markerRow)) map[string]markerRow {
		out := map[string]markerRow{}
		for k, v := range rows {
			out[k] = v
		}
		r := out["flag.Func"]
		f(&r)
		out["flag.Func"] = r
		return out
	}
	always := func(string) (bool, error) { return true, nil }
	for what, c := range map[string]struct {
		rows   map[string]markerRow
		source func(string) (bool, error)
	}{
		"a row whose thread is unread":        {with(func(r *markerRow) { r.escape = "E" }), source},
		"a sentence no document says":         {with(func(r *markerRow) { r.sentence = "fn is called at midnight" }), source},
		"no sentence":                         {with(func(r *markerRow) { r.sentence = "" }), source},
		"a package that starts goroutines":    {rows, always},
		"a callback declared as during alone": {with(func(r *markerRow) { r.escape = "L" }), source},
	} {
		if _, errs := checkKeptLater(tg, c.rows, goDoc, c.source); len(errs) == 0 {
			t.Errorf("%s was accepted: the check cannot fail", what)
		}
	}
	if c := tg.Callbacks["go/net/http.HandlerFunc"]; c.Ordered {
		t.Error("a handler's calls are ordered")
	} else {
		was := c
		c.Ordered = true
		tg.Callbacks["go/net/http.HandlerFunc"] = c
		if _, errs := checkKeptLater(tg, rows, goDoc, source); len(errs) == 0 {
			t.Error("a handler declared `ordered` was accepted")
		}
		tg.Callbacks["go/net/http.HandlerFunc"] = was
	}
	r := rows["flag.VisitAll"] // declared as during the call
	r.escape = "E"
	rows["flag.VisitAll"] = r
	if _, errs := checkKeptLater(tg, rows, goDoc, source); len(errs) == 0 {
		t.Error("a function the host keeps, declared as one it calls during the call, was accepted")
	}
	// called many times at once, and declared in no order: were it given one, its writes would race
	for n, p := range tg.Prims.All() {
		if markerKey(n) != "testing.B.RunParallel" || p.LendOf != "" {
			continue
		}
		for _, a := range p.Args {
			if q, ok := strings.CutPrefix(a, emit.CallbackPrefix); ok {
				c := tg.Callbacks[q]
				was := c
				c.Ordered = true
				tg.Callbacks[q] = c
				rows["flag.VisitAll"] = markerRow{escape: "L", order: "S"}
				if _, errs := checkKeptLater(tg, rows, goDoc, source); len(errs) == 0 {
					t.Error("a function called on many goroutines at once, declared `ordered`, was accepted")
				}
				tg.Callbacks[q] = was
			}
		}
	}
	// and the reader of the source finds one where there is one
	if s, err := startsGoroutine("net/http"); err != nil || !s {
		t.Errorf("net/http starts goroutines: %v, %v", s, err)
	}
}

// checkKeptLater is the check, and how many `kept` parameters it read.
func checkKeptLater(tg *emit.Target, rows map[string]markerRow, doc func(string) (string, error), starts func(string) (bool, error)) (int, []string) {
	var errs []string
	var names []string
	for n, p := range tg.Prims.All() {
		if p.LendOf == "" && !strings.Contains(n, "#seg") && !isSeq(p) {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	kept := 0
	bad := func(f string, xs ...any) { errs = append(errs, fmt.Sprintf(f, xs...)) }
	for _, n := range names {
		p := tg.Prims.At(n)
		for i, a := range p.Args {
			if !strings.HasPrefix(a, emit.CallbackPrefix) {
				continue
			}
			host := markerKey(n)
			r, ok := rows[host]
			if !p.Kept[i] {
				// ON OTHER GOROUTINES, THE CALL WAITING FOR THEM (C): sound where f is called once, or writes nothing, which a λ of no stated order
				// is held to (ADR 0143)
				if ok && r.escape == "C" && (r.count == "1" || !tg.Callbacks[strings.TrimPrefix(a, emit.CallbackPrefix)].InOrder()) {
					continue
				}
				if ok && r.escape != "L" {
					bad("%s's function is not called during the call alone (%s in the markers file), and its declaration does not say it is kept", host, r.escape)
				}
				continue
			}
			if !tg.Callbacks[strings.TrimPrefix(a, emit.CallbackPrefix)].Ordered {
				continue // whenever, and two at once: nothing is promised, and nothing is to be shown (ADR 0267)
			}
			kept++
			if !ok || r.escape != "P" || r.sentence == "" {
				bad("%s's function is not said to be given back, `ensure f' ↦ _`, so it is kept, its claim is `ordered`, and the markers file gives no sentence saying it is called within a later call", host)
				continue
			}
			at := host // a field the declaration sets is written of where Go declares it, the row's last column
			if r.at != "" {
				at = r.at
			}
			if text, err := doc(at); err != nil {
				bad("%v", err)
			} else if !strings.Contains(text, strings.Join(strings.Fields(r.sentence), " ")) {
				bad("%s: the markers file's sentence %q is not in go doc %s", host, r.sentence, at)
			}
			pkg := host[:strings.LastIndex(host, "/")+1] + strings.SplitN(host[strings.LastIndex(host, "/")+1:], ".", 2)[0]
			if s, err := starts(pkg); err != nil {
				bad("%v", err)
			} else if s {
				bad("%s's function is declared `kept`, and package %s starts goroutines: which calls it is not known", host, pkg)
			}
		}
	}
	return kept, errs
}

// startsGoroutine says whether a file of the host's package pkg, a test's aside, has a `go` statement.
func startsGoroutine(pkg string) (bool, error) {
	dir := filepath.Join(build.Default.GOROOT, "src", filepath.FromSlash(pkg))
	es, err := os.ReadDir(dir)
	if err != nil {
		return false, err
	}
	found := false
	for _, e := range es {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, e.Name()), nil, 0)
		if err != nil {
			return false, err
		}
		ast.Inspect(f, func(x ast.Node) bool {
			if _, ok := x.(*ast.GoStmt); ok {
				found = true
			}
			return true
		})
	}
	return found, nil
}

type markerRow struct {
	escape, count, order, sentence string
	at                             string // the entry of go doc the sentence is in, where it is not the function's
}

// markerRows reads the markers file: name, escape, count, order, sentence.
func markerRows(path string) (map[string]markerRow, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out := map[string]markerRow{}
	for _, line := range strings.Split(string(b), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) < 4 {
			return nil, fmt.Errorf("a markers row has name, escape, count and order: %q", line)
		}
		r := markerRow{escape: f[1], count: f[2], order: f[3]}
		if len(f) > 4 {
			r.sentence = f[4]
		}
		if len(f) > 5 {
			r.at = f[5]
		}
		out[f[0]] = r
	}
	return out, nil
}

// goDoc is `go doc NAME`'s text with its whitespace collapsed, or, of a NAME that is `src/…`, that file of Go's source: math/rand's Shuffle, whose
// document does not say that its swaps are one after another, and whose source is a loop.
func goDoc(name string) (string, error) {
	if strings.HasPrefix(name, "src/") {
		b, err := os.ReadFile(filepath.Join(build.Default.GOROOT, filepath.FromSlash(name)))
		return strings.Join(strings.Fields(string(b)), " "), err
	}
	if strings.HasPrefix(name, "doc/") { // the language's own specification, its marks taken off
		b, err := os.ReadFile(filepath.Join(build.Default.GOROOT, filepath.FromSlash(name)))
		return strings.Join(strings.Fields(regexp.MustCompile(`<[^>]*>`).ReplaceAllString(string(b), "")), " "), err
	}
	out, err := exec.Command("go", "doc", name).Output()
	if err != nil {
		return "", fmt.Errorf("go doc %s: %v", name, err)
	}
	return strings.Join(strings.Fields(string(out)), " "), nil
}

// declaredName is the name a declaration was written under: a raw call's is its
// declaration's (emit/retract.go), any other's its own.
func declaredName(n string) string {
	if d, ok := emit.DeclaredName(n); ok {
		return d
	}
	return n
}

// markerKey is a declared name as the markers file writes it, Go's: a method's module is its type's, `go/container/ring/Ring`,
// whose last segment begins with a capital, and Go names it `container/ring.Ring.Do`. Keyed by the module's path, a method's
// row was never found, and Ring.Do's `ordered` was refused with its sentence in the file (programnames-2026-12-21).
func markerKey(n string) string {
	host := strings.TrimPrefix(declaredName(n), "go/")
	if i := strings.LastIndex(host, "/"); i >= 0 && i+1 < len(host) && host[i+1] >= 'A' && host[i+1] <= 'Z' {
		return host[:i] + "." + host[i+1:]
	}
	return host
}

// checkOrdered is the check, both ways, with doc as the host's documentation.
func checkOrdered(tg *emit.Target, rows map[string]markerRow, doc func(string) (string, error)) []string {
	var errs []string
	declared := map[string]bool{}
	var names []string
	for n, p := range tg.Prims.All() {
		// a lending variant's promises are its operation's, derived from it
		// (emit/lend.go): its operation is checked in its place
		if p.LendOf != "" || strings.Contains(n, "#seg") { // derived of an operation
			continue
		}
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		p := tg.Prims.At(n)
		for i, a := range p.Args {
			q, ok := strings.CutPrefix(a, emit.CallbackPrefix)
			if !ok {
				continue
			}
			host := markerKey(n)
			declared[host] = true
			c := tg.Callbacks[q]
			if !c.Ordered || p.Kept[i] { // one it keeps is TestEveryKeptCallbackIsCalledLater's
				continue
			}
			r, ok := rows[host]
			// A SEQUENCE'S YIELD is iter.Seq's: the host's function answers the
			// sequence, whose own documentation states the order (seqs_test.go)
			at := host
			if isSeq(p) && a == p.Args[len(p.Args)-1] {
				r, ok, at = markerRow{order: "S", sentence: seqSentence}, true, "iter.Seq"
			}
			if !ok || r.order != "S" || r.sentence == "" {
				errs = append(errs, fmt.Sprintf("%s's callback %s is declared `ordered`, and the markers file "+
					"gives no sentence of its documentation stating the order", host, q))
				continue
			}
			if r.at != "" {
				at = r.at
			}
			text, err := doc(at)
			if err != nil {
				errs = append(errs, err.Error())
				continue
			}
			if !strings.Contains(text, strings.Join(strings.Fields(r.sentence), " ")) {
				errs = append(errs, fmt.Sprintf("%s: the markers file's sentence %q is not in go doc %s", host, r.sentence, at))
			}
		}
	}
	for host, r := range rows {
		if r.order == "S" && declared[host] {
			ordered := false
			for _, n := range names {
				if markerKey(n) != host {
					continue
				}
				for _, a := range tg.Prims.At(n).Args {
					if q, ok := strings.CutPrefix(a, emit.CallbackPrefix); ok && tg.Callbacks[q].Ordered {
						ordered = true
					}
				}
			}
			if !ordered {
				errs = append(errs, fmt.Sprintf("%s's documentation states its order, and targets/go does not declare it `ordered`", host))
			}
		}
	}
	return errs
}

// EVERY MARKER OF THE OTHER HOSTS IS ITS HOST'S SENTENCE (ADR 0143): `ordered`
// and `calls K` on targets/js, targets/java and the windows family, and `over
// a` (callbacks-buffer-research step 5) on those and targets/go, against
// callbacks-hosts-evidence.txt. Checked both ways:
//   - every callback claim declared `ordered`, or with a count other than the
//     default 0.., and every callback parameter declared `over`, has rows
//     giving that marker, and every row names a declaration carrying it;
//   - a row whose source is the JDK's src.zip has its sentence in that file's
//     javadoc, and one whose source is `go doc NAME` in Go's documentation of
//     NAME. ECMA-262's and Microsoft Learn's are web pages, kept as data.
//
// The faults: a JDK sentence its file does not contain, a marker with its
// rows removed, and an `over` with its rows removed, each of which must be
// refused.
func TestEveryCallbackMarkerIsItsHostsSentence(t *testing.T) {
	rows, err := evidenceRows(filepath.Join(root, "gauntlet", "stdlib", "callbacks-hosts-evidence.txt"))
	if err != nil {
		t.Fatal(err)
	}
	var tgs []*emit.Target
	for _, d := range []string{"browser", "js", "java", "windows", "go"} {
		tg, err := emit.LoadTarget(filepath.Join(root, "targets", d))
		if err != nil {
			t.Fatal(err)
		}
		tgs = append(tgs, tg)
	}
	src, err := jdkSource()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range checkMarkers(tgs, rows, src) {
		t.Error(e)
	}
	// the faults
	bad := append([]evidenceRow(nil), rows...)
	for i := range bad {
		if strings.HasPrefix(bad[i].source, "src.zip:") {
			bad[i].sentence = "the elements are processed in random order"
			break
		}
	}
	if len(checkMarkers(tgs, bad, src)) == 0 {
		t.Error("a sentence the JDK does not contain was accepted as the evidence: the check cannot fail")
	}
	var less []evidenceRow
	for _, r := range rows {
		if r.decl != "windows/synchapi.InitOnceExecuteOnce" {
			less = append(less, r)
		}
	}
	if len(checkMarkers(tgs, less, src)) == 0 {
		t.Error("a `calls 0..1` with no row was accepted: the check cannot fail")
	}
	less = nil
	for _, r := range rows {
		if r.decl != "browser/*" {
			less = append(less, r)
		}
	}
	if len(checkMarkers(tgs, less, src)) < 1000 {
		t.Error("the browser's functions with no row were accepted: the check cannot fail")
	}
	less = nil
	for _, r := range rows {
		if r.decl != "go/slices.EqualFunc" {
			less = append(less, r)
		}
	}
	if len(checkMarkers(tgs, less, src)) == 0 {
		t.Error("EqualFunc's `elems(a)`, `elems(b)` and `calls 0..len(a)` with no row were accepted: the check cannot fail")
	}
}

type evidenceRow struct {
	decl, marker, source, sentence string
}

func evidenceRows(path string) ([]evidenceRow, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []evidenceRow
	for _, line := range strings.Split(string(b), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 4 {
			return nil, fmt.Errorf("an evidence row has declaration, marker, source and sentence: %q", line)
		}
		out = append(out, evidenceRow{f[0], f[1], f[2], f[3]})
	}
	return out, nil
}

// markerOf is a claim's markers as an evidence row writes them: `ordered`,
// `calls K` for a count other than the default, K as a range.
func markerOf(c emit.CallbackSig) []string {
	var out []string
	if c.Ordered {
		out = append(out, "ordered")
	}
	if c.Calls != "" {
		f := strings.Fields(c.Calls) // "int lo hi" or "int lo"
		k := ""
		switch {
		case len(f) == 3 && f[1] == f[2]:
			k = f[1]
		case len(f) == 3:
			k = f[1] + ".." + f[2]
		case len(f) == 2:
			k = f[1] + ".."
		default:
			k = c.Calls
		}
		if k != "0.." {
			out = append(out, "calls "+k)
		}
	}
	return out
}

// overOf is a declaration's arrow markers over its tables as an evidence row
// writes them (ADR 0175): `elems(a)` for each claim parameter that is a's
// element, `calls 0..len(a)` for a count a's length bounds, in the
// declaration's parameter names.
func overOf(p emit.Prim) []string {
	name := func(k int) string {
		if k < len(p.Names) {
			return p.Names[k]
		}
		return fmt.Sprint(k)
	}
	seen := map[string]bool{}
	var out []string
	add := func(m string) {
		if !seen[m] {
			seen[m] = true
			out = append(out, m)
		}
	}
	for _, ks := range p.Over {
		for _, k := range ks {
			if k >= 0 {
				add("elems(" + name(k) + ")")
			}
		}
	}
	for _, ks := range p.CallsLen {
		for _, k := range ks {
			add("calls 0..len(" + name(k) + ")")
		}
	}
	sort.Strings(out)
	return out
}

func checkMarkers(tgs []*emit.Target, rows []evidenceRow, src func(string) (string, error)) []string {
	var errs []string
	declared := map[string]bool{} // decl + "\x00" + marker
	for _, tg := range tgs {
		var names []string
		for n, p := range tg.Prims.All() {
			if p.LendOf != "" || strings.Contains(n, "#seg") { // derived of an operation
				continue // a lending variant: its operation's sentence (emit/lend.go)
			}
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			for _, m := range overOf(tg.Prims.At(n)) {
				declared[n+"\x00"+m] = true
			}
			if strings.HasPrefix(declaredName(n), "go/") {
				continue // Go's `ordered` is callbacks-go-markers.txt's
			}
			for _, a := range tg.Prims.At(n).Args {
				q, ok := strings.CutPrefix(a, emit.CallbackPrefix)
				if !ok {
					continue
				}
				for _, m := range markerOf(tg.Callbacks[q]) {
					declared[declaredName(n)+"\x00"+m] = true
				}
			}
		}
	}
	// A row of `HOST/*` is of every declaration of the host: ECMAScript's sentence is of the agent, where whatever function a page is given is run.
	given, whole := map[string]bool{}, map[string]bool{}
	for k := range declared {
		d, m, _ := strings.Cut(k, "\x00")
		host, _, _ := strings.Cut(d, "/")
		whole[host+"/*\x00"+m] = true
	}
	for _, r := range rows {
		given[r.decl+"\x00"+r.marker] = true
		if !declared[r.decl+"\x00"+r.marker] && !whole[r.decl+"\x00"+r.marker] {
			errs = append(errs, fmt.Sprintf("the evidence gives %s `%s`, and no claim it takes is declared so", r.decl, r.marker))
		}
		if file, ok := strings.CutPrefix(r.source, "src.zip:"); ok {
			text, err := src(file)
			if err != nil {
				errs = append(errs, err.Error())
				continue
			}
			if !strings.Contains(text, strings.Join(strings.Fields(r.sentence), " ")) {
				errs = append(errs, fmt.Sprintf("%s: the sentence %q is not in the JDK's %s", r.decl, r.sentence, file))
			}
		} else if name, ok := strings.CutPrefix(r.source, "go doc "); ok {
			text, err := goDoc(name)
			if err != nil {
				errs = append(errs, err.Error())
				continue
			}
			if !strings.Contains(text, strings.Join(strings.Fields(r.sentence), " ")) {
				errs = append(errs, fmt.Sprintf("%s: the sentence %q is not in go doc %s", r.decl, r.sentence, name))
			}
		} else if !strings.HasPrefix(r.source, "https://") {
			errs = append(errs, fmt.Sprintf("%s: a source is the JDK's src.zip, `go doc NAME` or a page's URL, not %q", r.decl, r.source))
		}
	}
	var keys []string
	for k := range declared {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		d, m, _ := strings.Cut(k, "\x00")
		host, _, _ := strings.Cut(d, "/")
		if !given[k] && !given[host+"/*\x00"+m] {
			errs = append(errs, fmt.Sprintf("%s's callback is declared `%s`, and callbacks-hosts-evidence.txt gives "+
				"no sentence of its host stating it", d, m))
		}
	}
	return errs
}

// jdkSource reads a file of the JDK's src.zip, the java on PATH's own, as its
// javadoc's text: each line's leading `*` dropped and whitespace collapsed.
func jdkSource() (func(string) (string, error), error) {
	out, err := exec.Command("java", "-XshowSettings:properties", "-version").CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("java -XshowSettings: %v", err)
	}
	home := ""
	for _, line := range strings.Split(string(out), "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(line), "="); ok && strings.TrimSpace(k) == "java.home" {
			home = strings.TrimSpace(v)
		}
	}
	if home == "" {
		return nil, fmt.Errorf("java reports no java.home")
	}
	z, err := zip.OpenReader(filepath.Join(home, "lib", "src.zip"))
	if err != nil {
		return nil, fmt.Errorf("the JDK's source archive, the JVM markers' evidence: %v", err)
	}
	return func(name string) (string, error) {
		f, err := z.Open(name)
		if err != nil {
			return "", fmt.Errorf("%s in the JDK's src.zip: %v", name, err)
		}
		defer f.Close()
		b, err := io.ReadAll(f)
		if err != nil {
			return "", err
		}
		var words []string
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			line = strings.TrimPrefix(line, "*")
			words = append(words, strings.Fields(line)...)
		}
		return strings.Join(words, " "), nil
	}, nil
}
