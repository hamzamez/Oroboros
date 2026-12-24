package stdlib

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// NET/HTTP AND ITS CHILDREN, EXPVAR, AND TESTING AND ITS (golib-http-2026-12-22): the rows of the declarations made there.

const (
	partLiteral = "a struct's literal at some of its fields, or at none; the survey generates the literal with every field"
	hostMap     = "a Go map keyed by strings, its literal, its index and its assignment, which are no names of a package's"
	overMap     = "a function over a Go map keyed by strings, which the survey does not generate"
	callback    = "a callback during the call (ADR 0143): the survey generates no function-typed parameter"
	functionOf  = "a function as a value, or a function's own result, which the survey does not generate"
	keptByHost  = "a callback the host keeps (ADR 0193): the survey generates no function-typed parameter"
	bareCall    = "a statement of no arguments, which the survey does not generate"
)

// httpRow is one file's row: its package's module, those of its types, its interfaces', and what the survey does not have, by reason.
func httpRow(file, children, ifaces string, exempt map[string]string) {
	module := "go/" + strings.TrimSuffix(file, ".oro")
	row := handEntry{host: "go", dir: "targets/go", generated: file, modules: []string{module}, partial: true, exempt: map[string]string{}}
	for _, c := range strings.Fields(children) {
		row.modules = append(row.modules, module+"/"+c)
	}
	for _, c := range strings.Fields(ifaces) {
		row.ifaces = append(row.ifaces, module+"/"+c)
	}
	for names, why := range exempt {
		for _, n := range strings.Fields(names) {
			if strings.HasPrefix(n, "/") {
				row.exempt[module+n] = why
			} else {
				row.exempt[module+"."+n] = why
			}
		}
	}
	handDeclared = append(handDeclared, row)
}

func init() {
	httpRow("net/http.oro", "Header KeySet Cookie Client ClientConn Transport Protocols HTTP2Config Request Response PushOptions ResponseController ServeMux Server "+
		"CrossOriginProtection Dir ConnState MaxBytesError ProtocolError",
		"CookieJar RoundTripper Handler ResponseWriter Flusher Hijacker Pusher FileSystem File", map[string]string{
			"/HTTP2Config.ref /PushOptions.ref CookieOf NewClient NewProtocols NewTransport ServerOf": partLiteral,
			"NewHeader /KeySet": hostMap,
			"HandleFunc /ServeMux.HandleFunc HandlerOf /Client.SetCheckRedirect /ClientConn.SetStateHook /Transport.SetOnProxyConnectResponse /Transport.SetDialContext /Transport.SetDialTLSContext /Transport.SetProxyFunc /Transport.SetGetProxyConnectHeader /HTTP2Config.SetCountError " +
				"/Server.SetConnState /Server.SetBaseContext /Server.SetConnContext /Server.RegisterOnShutdown": keptByHost,
			"/Header.WriteSubset": overMap,
			"/Cookie.Name /Cookie.Value /Cookie.Quoted /Cookie.Path /Cookie.Domain /Cookie.Expires /Cookie.RawExpires /Cookie.MaxAge /Cookie.Secure " +
				"/Cookie.HttpOnly /Cookie.SameSite /Cookie.Partitioned /Cookie.Raw /Cookie.Unparsed /Request.Method /Request.URL /Request.Proto " +
				"/Request.ProtoMajor /Request.ProtoMinor /Request.Header /Request.Body /Request.ContentLength /Request.TransferEncoding /Request.Close " +
				"/Request.Host /Request.Form /Request.PostForm /Request.Trailer /Request.RemoteAddr /Request.RequestURI /Request.Response /Request.Pattern " +
				"/Response.Status /Response.StatusCode /Response.Proto /Response.ProtoMajor /Response.ProtoMinor /Response.Header /Response.Body " +
				"/Response.ContentLength /Response.TransferEncoding /Response.Close /Response.Uncompressed /Response.Trailer /Response.Request /Server.Addr " +
				"/Server.Handler /MaxBytesError.Limit /ProtocolError.ErrorString /Request.TLS /Request.MultipartForm /Response.TLS /Transport.TLSClientConfig /Server.TLSConfig": fieldRead,
			"/Cookie.SetPath /Cookie.SetDomain /Cookie.SetExpires /Cookie.SetMaxAge /Cookie.SetSecure /Cookie.SetHttpOnly /Cookie.SetSameSite " +
				"/Transport.SetTLSClientConfig /Server.SetTLSConfig /Cookie.SetPartitioned /Cookie.SetQuoted /Client.SetTimeout /Client.SetTransport /Client.SetJar /Transport.SetProxy " +
				"/Transport.SetTLSHandshakeTimeout /Transport.SetResponseHeaderTimeout /Transport.SetExpectContinueTimeout /Transport.SetIdleConnTimeout " +
				"/Transport.SetDisableKeepAlives /Transport.SetDisableCompression /Transport.SetForceAttemptHTTP2 /Transport.SetMaxIdleConns " +
				"/Transport.SetMaxIdleConnsPerHost /Transport.SetMaxConnsPerHost /Transport.SetMaxResponseHeaderBytes /Transport.SetProxyConnectHeader " +
				"/Transport.SetWriteBufferSize /Transport.SetReadBufferSize /Transport.SetProtocols /Transport.SetHTTP2 /Request.SetMethod /Request.SetURL " +
				"/Request.SetHeader /Request.SetBody /Request.SetGetBody /Request.SetContentLength /Request.SetClose /Request.SetHost /Request.SetRequestURI /Request.SetTrailer " +
				"/Server.SetReadTimeout /Server.SetReadHeaderTimeout /Server.SetWriteTimeout /Server.SetIdleTimeout /Server.SetMaxHeaderBytes " +
				"/Server.SetMaxHeaderValueCount /Server.SetErrorLog /Server.SetProtocols /Server.SetHTTP2 /Server.SetDisableGeneralOptionsHandler " +
				"/Server.SetDisableClientPriority": fieldWrite,
			"DirOf":                             conversion,
			"ProxyFromEnvironmentFunc ProxyURL": functionOf,
		})
	httpRow("net/http/cgi.oro", "Env Handler", "", map[string]string{"HandlerOf": partLiteral,
		"/Handler.SetArgs /Handler.SetDir /Handler.SetEnv /Handler.SetInheritEnv /Handler.SetLogger /Handler.SetPathLocationHandler /Handler.SetStderr": fieldWrite, "RequestFromMap": overMap, "/Env": hostMap})
	httpRow("net/http/cookiejar.oro", "Jar", "", map[string]string{"NewOptions": partLiteral})
	httpRow("net/http/fcgi.oro", "", "", map[string]string{"ProcessEnv": overMap})
	httpRow("net/http/httptest.oro", "ResponseRecorder Server", "", map[string]string{
		"/ResponseRecorder.Body /ResponseRecorder.Code /ResponseRecorder.Flushed /Server.Config /Server.EnableHTTP2 /Server.Listener /Server.URL /Server.TLS": fieldRead,
		"/Server.SetEnableHTTP2 /Server.SetTLS": fieldWrite})
	httpRow("net/http/httptrace.oro", "GotConnInfo DNSStartInfo DNSDoneInfo WroteRequestInfo ClientTrace", "", map[string]string{
		"NewClientTrace": partLiteral,
		"/ClientTrace":   keptByHost,
		"/GotConnInfo.Conn /GotConnInfo.IdleTime /GotConnInfo.Reused /GotConnInfo.WasIdle /DNSStartInfo.Host /DNSDoneInfo.Addrs /DNSDoneInfo.Coalesced " +
			"/DNSDoneInfo.Err /WroteRequestInfo.Err": fieldRead})
	httpRow("net/http/httputil.oro", "ReverseProxy ProxyRequest ClientConn ServerConn", "BufferPool", map[string]string{
		"/ReverseProxy.SetBufferPool /ReverseProxy.SetErrorLog /ReverseProxy.SetFlushInterval /ReverseProxy.SetTransport": fieldWrite,
		"NewReverseProxy /ReverseProxy.SetModifyResponse /ReverseProxy.SetErrorHandler /ReverseProxy.SetDirector":         keptByHost,
		"/ProxyRequest.In /ProxyRequest.Out": fieldRead})
	httpRow("net/http/pprof.oro", "", "", nil)
	httpRow("expvar.oro", "IntVar FloatVar StringVar MapVar KeyValue Func", "Var", map[string]string{
		"/IntVar /FloatVar /StringVar /MapVar": "Go's Int, Float, String and Map under a name the language leaves free (ADR 0159), compared by TestExpvarsRenamedTypesAgree",
		"/KeyValue.Key /KeyValue.Value":        fieldRead, "Do": callback, "FuncOf /Func.Value": keptByHost})
	httpRow("testing.oro", "T B PB F M BenchmarkResult Metrics InternalTest InternalBenchmark InternalExample InternalFuzzTarget", "TB", map[string]string{
		"AllocsPerRun Benchmark /B.Run /B.RunParallel /F.Fuzz":                                                                                callback,
		"MatcherOf /InternalTest.Of /InternalBenchmark.Of /InternalExample.Of /InternalFuzzTarget.Of /T.Run /T.Cleanup /B.Cleanup /F.Cleanup": keptByHost,
		"RegexpMatcher Main RunTests RunBenchmarks RunExamples":                                                                               functionOf,
		"Init": bareCall, "/Metrics": hostMap,
		"/B.N /BenchmarkResult.Bytes /BenchmarkResult.Extra /BenchmarkResult.MemAllocs /BenchmarkResult.MemBytes /BenchmarkResult.N /BenchmarkResult.T": fieldRead})
	httpRow("testing/fstest.oro", "MapFS MapFile", "", map[string]string{
		"/": "", "/MapFS.put /MapFS.remove": hostMap, "/MapFile.ref": partLiteral, "/MapFile.Data /MapFile.Mode /MapFile.ModTime": fieldRead})
	httpRow("testing/iotest.oro", "", "", nil)
	httpRow("testing/quick.oro", "Config CheckError CheckEqualError SetupError", "", map[string]string{
		"NewConfig": partLiteral, "Check CheckEqual": callback,
		"/Config.SetMaxCount /Config.SetMaxCountScale /Config.SetRand":                                             fieldWrite,
		"/CheckError.Count /CheckError.In /CheckEqualError.CheckError /CheckEqualError.Out1 /CheckEqualError.Out2": fieldRead,
		"/SetupError.new": conversion})
	httpRow("testing/synctest.oro", "", "", map[string]string{"Test": callback, "Wait": bareCall})
	// the package's one function is variadic, which the survey generates nothing for, so its module is compared by TestTestFSAgrees
	fst := &handDeclared[len(handDeclared)-4]
	delete(fst.exempt, "go/testing/fstest/")
	fst.exempt["go/testing/fstest.NewMapFS"] = hostMap
	fst.exempt["go/testing/fstest"] = "its one function is variadic, compared with the manifest by TestTestFSAgrees"
}

// EXPVAR'S FOUR TYPES WHOSE NAMES ARE THE LANGUAGE'S are declared under others, and each is compared with the host's own type. The fault: a
// method that calls another.
func TestExpvarsRenamedTypesAgree(t *testing.T) {
	s := surveyOf(t, "go")
	hostTg, err := emit.LoadTarget(filepath.Join(s.runs[0].emit, "expvar.oro"))
	if err != nil {
		t.Fatal(err)
	}
	handTg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	differ := func(goName string, hand map[string]emit.Prim) (out []error) {
		for _, e := range agreeAll(hostTg.Word, hand, modulePrims(hostTg, "go/expvar/"+goName), realization(handTg), realizationOver(hostTg, handTg), hostTg) {
			if e.Error() != "Do is declared by hand and the host has no such name" { // a callback, which the survey does not generate
				out = append(out, e)
			}
		}
		return out
	}
	for _, n := range []string{"Int", "Float", "String", "Map"} {
		hand := modulePrims(handTg, "go/expvar/"+n+"Var")
		if len(hand) < 3 {
			t.Errorf("%sVar declares %d names", n, len(hand))
		}
		for _, e := range differ(n, hand) {
			t.Errorf("%s: %v", n, e)
		}
	}
	hand := modulePrims(handTg, "go/expvar/IntVar")
	p := hand["Add"]
	p.Form = strings.Replace(p.Form, "Add", "Set", 1)
	hand["Add"] = p
	if len(differ("Int", hand)) != 1 {
		t.Error("planted: an Add that calls Set agreed")
	}
}

// TestTestFSAgrees compares fstest's variadic TestFS with the manifest's line; the fault is a table of another element.
func TestTestFSAgrees(t *testing.T) {
	tg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	p, ok := modulePrims(tg, "go/testing/fstest")["TestFS"]
	if !ok {
		t.Fatal("TestFS is not declared")
	}
	if err := agreeSpread(tg.Word, "go/testing/fstest", "TestFS", p, realization(tg)); err != nil {
		t.Error(err)
	}
	p.Args = []string{p.Args[0], "array int 0 255"}
	if err := agreeSpread(tg.Word, "go/testing/fstest", "TestFS", p, realization(tg)); err == nil {
		t.Error("planted: TestFS over a table of bytes agreed")
	}
}

// THE CHECK'S TWO READINGS ADDED WITH THESE ROWS. A statement into ∅ agrees with a host function that answers nothing (FailNow), and not
// with one that answers something; a variable that is a pointer to another package's type (httputil.ErrClosed) agrees with the set spelled
// so, and with no other.
func TestAStatementThatNeverReturnsAgrees(t *testing.T) {
	same := func(s string) string { return s }
	g := emit.Prim{Kind: "stmt", Form: "%s.FailNow()", Args: []string{"*testing.T"}, Result: "*testing.T"}
	h := g
	h.Result = "empty"
	if err := agreeOne(core.Word{}, "FailNow", h, g, same, same, nil); err != nil {
		t.Error(err)
	}
	w := emit.Prim{Kind: "stmt", Form: "subtle.ConstantTimeCopy(%s, %s)", Args: []string{"int", "buffer int 0 255"}, Result: "buffer int 0 255"}
	x := w
	x.Args, x.Result = []string{"int", "array int 0 255"}, "int"
	if err := agreeOne(core.Word{}, "ConstantTimeCopy", w, x, same, same, nil); err != nil {
		t.Error(err)
	}
	w.Result = "buffer int 0 1"
	if agreeOne(core.Word{}, "ConstantTimeCopy", w, x, same, same, nil) == nil {
		t.Error("planted: a statement that answers a buffer it was not given agreed")
	}
	g.Kind, g.Result = "expr", "bool"
	if agreeOne(core.Word{}, "FailNow", h, g, same, same, nil) == nil {
		t.Error("planted: a host function that answers a Boolean agreed with ∅")
	}
	const m = "go/net/http/httputil"
	v := emit.Prim{Form: "httputil.ErrClosed", Result: "*http.ProtocolError"}
	if err := agreeVariable(m, "ErrClosed", v, "*http.ProtocolError", same); err != nil {
		t.Error(err)
	}
	if got := goToHand("[]os.FileInfo"); got != "array fs.FileInfo" {
		t.Errorf("os.FileInfo, an alias, is read as %s", got)
	}
	if p := manifestInterfaces()["go/testing/TB.Chdir"]; len(p.Results) != 0 {
		t.Errorf("TB.Chdir answers %q: a proposal's number is no result", p.Results)
	}
	v.Result = "*http.Request"
	if agreeVariable(m, "ErrClosed", v, "*http.ProtocolError", same) == nil {
		t.Error("planted: ErrClosed as another type of http's agreed")
	}
}

// manifestFields is the type of each exported field of Go's manifest, `pkg net/http, type Request struct, Method string`, by the type as Go
// spells it outside and the field, "http.Request.Method". Two packages of one name (text/template, html/template) share their keys, so each
// has every type listed.
func manifestFields(t *testing.T) map[string][]string {
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	files := goManifests(strings.TrimSpace(string(out)))
	re := regexp.MustCompile(`(?m)^pkg ([^, ]+), type (\w+) struct, (?:embedded )?(\w+)(?: ([^#/\n]+?))?(?: #\d+)?\r?$`)
	fields := map[string][]string{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			base := pathBase(m[1])
			if m[4] == "" { // an embedded field's type is its name
				m[4] = m[3]
			}
			k := base + "." + m[2] + "." + m[3]
			fields[k] = append(fields[k], goToHandIn(base, m[4]))
		}
	}
	return fields
}

// namedRange is whether a hand range lies in a named integer type of Go's manifest, `token.Pos` an int: the printer converts what a host
// answers to the program's integer, so what is asked is the set.
func namedRange(word core.Word, hand, host string) bool {
	manifestSlices()
	i := strings.Index(host, ".")
	for k, def := range manifestType {
		m := strings.LastIndex(k, ".")
		if i < 0 || pathBase(k[:m]) != host[:i] || k[m+1:] != host[i+1:] {
			continue
		}
		if r := goToHand(def); (def == "int" || strings.HasPrefix(r, "int ")) && rangeWithin(word, hand, r) {
			return true
		}
	}
	if b, ok := strings.CutPrefix(host, "unreadable int"); ok { // int8 and int16, which a survey does not read
		if n, err := strconv.Atoi(b); err == nil && n < 64 {
			return rangeWithin(word, hand, fmt.Sprintf("int %d %d", int64(-1)<<(n-1), int64(1)<<(n-1)-1))
		}
	}
	return false
}

// A FIELD READ IS THE FIELD'S TYPE. The survey generates a struct's literal and not its projections, so each is exempt from the check
// against it, and a program compiles only those it reads. Here every template `%s.F` of the hand layer is compared with the manifest's line
// of F: the type, a range inside it, or a named type's integer under a conversion. The fault: a field said to be another set.
func TestEveryFieldReadIsTheFieldsType(t *testing.T) {
	tg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	fields, hres := manifestFields(t), realization(tg)
	re := regexp.MustCompile(`^(int\()?(\(&)?%s\.([A-Z]\w*)\)?$`)
	wrong := func(p emit.Prim) string {
		m := re.FindStringSubmatch(p.Form)
		types := fields[strings.TrimPrefix(hres(p.Args[0]), "*")+"."+m[3]]
		hr := hres(resultsOf(p)[0])
		for _, ty := range types {
			if m[2] != "" {
				ty = "*" + ty
			}
			if hr == ty || ty == "unreadable "+goSpelled(hr) || rangeWithin(tg.Word, hr, ty) || rangeIs(tg.Word, hr, ty) || namedTable(tg.Word, hr, strings.Replace(ty, ".", "-", 1)) || namedRange(tg.Word, hr, ty) {
				return ""
			}
			if m[1] != "" && strings.HasPrefix(hr, "int ") && !strings.HasPrefix(ty, "*") {
				return "" // int(%s.F), which Go compiles for a number alone
			}
		}
		return strings.Join(types, " or ")
	}
	n := 0
	var method emit.Prim
	for k, p := range tg.Prims.All() {
		if p.Kind == "stmt" || p.LendOf != "" || strings.Contains(k, "#") || len(p.Args) != 1 || !re.MatchString(p.Form) {
			continue
		}
		n++
		if k == "go/net/http/Request.Method" {
			method = p
		}
		if w := wrong(p); w != "" {
			t.Errorf("%s, %s of a %s, is said to be %s, and Go's is %s", k, p.Form, hres(p.Args[0]), hres(resultsOf(p)[0]), w)
		}
	}
	if n < 100 || method.Form == "" {
		t.Fatalf("%d field reads: the check reads nothing", n)
	}
	method.Result, method.Results = "bool", nil
	if wrong(method) == "" {
		t.Error("planted: Request.Method said to be a Boolean was accepted")
	}
}
