package build

import (
	"strings"
	"testing"
)

// WHAT THE GO TARGET'S DECLARATIONS OF os, net, flag, log, reflect AND THEIR KIN SAY OF THE HOST (review-go-2026-12-24): a table given to Go is what it was, one
// the process holds is given as nobody's to write, a nil is 'none, and a call Go panics on is refused, beside the one it answers.
func TestTheHostsSystemPackagesDoWhatTheyAreSaidTo(t *testing.T) {
	t.Parallel()
	const head = "use go\nuse go/fmt\nuse result\n"
	uses := func(mods string) string {
		s := head
		for _, m := range strings.Fields(mods) {
			s += "use go/" + m + "\n"
		}
		return s
	}
	// into writes "zz" over the arguments of a Cmd, in place
	kept := uses("flag flag/FlagSet strings os os/exec os/exec/Cmd encoding/json") +
		"fn into(c ∈ exec.Cmd) () { var box := c; ignore(json.Unmarshal(go.bytes_of_string(\"{\\\"Args\\\":[\\\"zz\\\"]}\"), box)) }\n" +
		"fn first(v ∈ Array(go.bytestring)) () { ignore(fmt.Println(if len(v) > 0 { v[0] } else { \"none\" })) }\n" +
		"fn cmd() { exec.Command(\"x\", os.Environ()...) }\n"
	main := func(h, body string) string { return h + "export fn main() (Int) { " + body + "; 0 }\n" }
	bytes2 := "a = go.bytes_of_string(\"ab\"); b = go.bytes_of_string(\"cd\"); v = array { a, b }; "
	web := uses("bufio net net/http net/http/Hijacker net/http/Request net/http/Header net/http/cgi net/http/cgi/Env net/http/fcgi net/url net/url/Values")
	req := "r = case http.NewRequest(\"GET\", \"/?a=b\", http.NoBody()) { result.'ok(x) -> x; result.'err(_) -> abandon(\"no request\") }; "
	logs := uses("log/slog log/slog/Attr log/slog/Value")
	refl := uses("reflect reflect/Value reflect/Type errors net/url")
	cases := []struct{ name, src, out, refused string }{
		{"net.Buffers is over a copy", main(uses("io net net/Buffers"), bytes2+"s = Buffers.of(v); (n, r) = Buffers.WriteTo(s, io.Discard()); ignore(r); ignore(fmt.Println(n, len(v[0]), len(v[1])))"), "4 2 2", ""},
		{"os.Args is nobody's to write", main(kept, "c = cmd(); ignore(Cmd.SetArgs(c, os.Args())); into(c)"), "", "it is not this call's alone to give"},
		{"flag.Args is a copy", main(kept, "ignore(FlagSet.Parse(flag.CommandLine(), strings.Fields(\"a b\"))); c = cmd(); ignore(Cmd.SetArgs(c, flag.Args())); into(c); first(Cmd.Args(c)); first(flag.Args())"), "zz a", ""},
		{"a request not parsed has no form", main(web, req+"case Request.Form(r) { 'none -> ignore(fmt.Println(\"none\")); 'some(f) -> ignore(Values.Set(f, \"k\", \"v\")) }; ignore(Request.ParseForm(r)); "+
			"case Request.Form(r) { 'none -> ignore(fmt.Println(\"none\")); 'some(f) -> ignore(fmt.Println(Values.Get(f, \"a\"))) }"), "none b", ""},
		{"a form is written once it is there", main(web, req+"ignore(Values.Set(Request.Form(r), \"k\", \"v\"))"), "", "Option"},
		{"no process's variables", main(web, req+"case fcgi.ProcessEnv(r) { 'none -> ignore(fmt.Println(\"none\")); 'some(_) -> ignore(fmt.Println(\"some\")) }; case Request.Trailer(r) { 'none -> ignore(fmt.Println(\"none\")); 'some(_) -> ignore(fmt.Println(\"some\")) }"), "none none", ""},
		{"a connection not taken over is an error", main(uses("bufio net net/Conn net/http net/http/ResponseController net/http/httptest"), "case ResponseController.Hijack(http.NewResponseController(httptest.NewRecorder())) { "+
			"result.'ok((c, b)) -> { ignore(Conn.Close(c)); ignore(b) }; result.'err(_) -> ignore(fmt.Println(\"none\")) }"), "none", ""},
		{"an exit error is of a process that ended", main(uses("os os/exec os/exec/Cmd os/exec/ExitError"), "c = exec.Command(\"go\", \"nosuch\"); ignore(Cmd.Run(c)); case Cmd.ProcessState(c) { 'none -> (); "+
			"'some(s) -> { e = ExitError.of(s, go.bytes_of_string(\"ab\")); ignore(fmt.Println(ExitError.ExitCode(e), ExitError.Success(e), len(ExitError.Stderr(e)))) } }"), "2 false 2", ""},
		{"slog compares what Go does", main(logs, "ignore(fmt.Println(Value.Equal(slog.IntValue(1), slog.IntValue(1)), Attr.Equal(slog.Int(\"a\", 1), slog.String(\"a\", \"b\"))))"), "true false", ""},
		{"slog's any is not compared", main(logs, "v = slog.AnyValue(go.ints(array { 1 })); ignore(fmt.Println(Value.Equal(v, v)))"), "", "Kind"},
		{"a method of an interface that may be nil", refl + "fn f(v ∈ reflect.Value) () { case Value.MethodByName(v, \"Error\") { 'none -> (); 'some(_) -> () } }\nexport fn main() (Int) { case reflect.ValueOf(1) { 'none -> (); 'some(v) -> f(v) }; 0 }\n", "", "IsNil"},
		{"a function that may be nil is not walked", refl + "fn f(v ∈ reflect.Value) () { if Type.CanSeq(Value.Type(v)) { Value.Seq(v, fn(x) { true }); () } else { () } }\nexport fn main() (Int) { case reflect.ValueOf(1) { 'none -> (); 'some(v) -> f(v) }; 0 }\n", "", "exported"},
		{"a method of what is no interface", refl + "fn f(v ∈ reflect.Value) () { if Value.Kind(v) != reflect.Interface { case Value.MethodByName(v, \"Nope\") { 'none -> ignore(fmt.Println(\"none\")); 'some(_) -> () } } else { () } }\nexport fn main() (Int) { case reflect.ValueOf(1) { 'none -> (); 'some(v) -> f(v) }; 0 }\n", "none", ""},
	}
	for _, c := range cases {
		out, err := runOn(t, c.src, "go")
		switch {
		case c.refused == "" && (err != nil || out != c.out):
			t.Errorf("%s: want %q, got %q, %v", c.name, c.out, out, err)
		case c.refused != "" && (err == nil || !strings.Contains(err.Error(), c.refused)):
			t.Errorf("%s: want a refusal that says %q, got %v, %q", c.name, c.refused, err, out)
		}
	}
}
