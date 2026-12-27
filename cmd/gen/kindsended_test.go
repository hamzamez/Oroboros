package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A HANDLE ANOTHER FUNCTION THAN CloseHandle ENDS IS A KIND OF ITS OWN (gauntlet/stdlib/win32/README.md, "What another function ends"): the program that ends it is accepted, the one that forgets it is refused for that, and so are the one that
// gives it to CloseHandle and the one that gives it to another family's end. What can be waited for is what `WaitForSingleObject_any` takes, whatever ends it.
func TestEachHandleHasItsOwnEnd(t *testing.T) {
	t.Parallel()
	const none, forgotten = "", "is not given up on every path"
	of := func(call, body string) string {
		return "case " + call + " { 'some(h) -> { " + body + " }; 'none -> () }"
	}
	required := func(is, want string) string {
		return "a value is `windows/" + is + ", but `windows/" + want + " is required here"
	}
	log := func(body string) string { return of(`winbase.OpenEventLogA_null("Application")`, body) }
	watch := func(body string) string { return of(`fileapi.FindFirstChangeNotificationA(".", 0, 1)`, body) }
	heap := func(body string) string { return of("heapapi.HeapCreate(0, 0, 0)", body) }
	count := "(n, r) = winbase.GetNumberOfEventLogRecords(h); ignore(n); ignore(r)"
	uses := map[string]string{"winbase.": "windows/winbase", "handleapi.": "windows/handleapi", "fileapi.": "windows/fileapi", "synchapi.": "windows/synchapi", "waits.": "windows/waits", "heapapi.": "windows/heapapi",
		"winnetwk.": "windows/winnetwk", "winsock2.": "windows/winsock2", "wdsclientapi.": "windows/wdsclientapi"}
	enum := func(good, bad string) string {
		return "(e, r) = winnetwk.WNetOpenEnumA(1, 0, 0, 'none); if r == 0 { case e { 'some(h) -> " + good + "; 'none -> () } } else { " + bad + " }"
	}
	for _, c := range []struct{ name, body, want string }{
		{"a log is counted and closed", log(count + "; ignore(winbase.CloseEventLog(h))"), none},
		{"a log is forgotten", log(count), forgotten},
		{"a log is given to CloseHandle", log("ignore(handleapi.CloseHandle(h))"), required("winbase`.EVENTLOG", "winnt`.HANDLE")},
		{"a log is ended as a source", log("ignore(winbase.DeregisterEventSource(h))"), required("winbase`.EVENTLOG", "winbase`.EVENTSOURCE")},
		{"a log is used after its end", log("ignore(winbase.CloseEventLog(h)); " + count), "is read after `windows/winbase`.CloseEventLog, which takes it"},

		{"a change is waited for and closed", watch("ignore(synchapi.WaitForSingleObject_any(h, 0)); ignore(fileapi.FindCloseChangeNotification(h))"), none},
		{"a change is forgotten", watch("ignore(synchapi.WaitForSingleObject_any(h, 0))"), forgotten},
		{"a change is given to CloseHandle", watch("ignore(handleapi.CloseHandle(h))"), required("fileapi`.CHANGENOTIFICATION", "winnt`.HANDLE")},
		{"a change and an event are waited for", watch(
			"case synchapi.CreateEventA_null('none, 1, 1) { 'some(e) -> { ignore(waits.WaitForMultipleObjects_2_any(record { a : h, b : e }, 0, 0)); ignore(handleapi.CloseHandle(e)) }; 'none -> () }; ignore(fileapi.FindCloseChangeNotification(h))"), none},

		{"a heap is locked and destroyed", heap("ignore(heapapi.HeapLock(h)); ignore(heapapi.HeapUnlock(h)); ignore(heapapi.HeapDestroy(h))"), none},
		{"a heap is forgotten", heap("ignore(heapapi.HeapLock(h)); ignore(heapapi.HeapUnlock(h))"), forgotten},
		{"the process's heap is destroyed", "ignore(heapapi.HeapDestroy(heapapi.GetProcessHeap()))", "GetProcessHeap answers, which does not say it gives it"},

		{"a list of the network's is closed", enum("ignore(winnetwk.WNetCloseEnum(h))", "()"), none},
		{"a list of the network's is forgotten", enum("()", "()"), forgotten},

		{"a socket's event is set, waited for and closed", of("winsock2.WSACreateEvent()", "ignore(winsock2.WSASetEvent(h)); ignore(synchapi.WaitForSingleObject_any(h, 0)); ignore(winsock2.WSACloseEvent(h))"), none},
		{"an event is set as a socket's is", of("synchapi.CreateEventA_null('none, 1, 1)", "ignore(winsock2.WSASetEvent(h)); ignore(handleapi.CloseHandle(h))"), none},
		{"an event is closed as a socket's is", of("synchapi.CreateEventA_null('none, 1, 1)", "ignore(winsock2.WSACloseEvent(h))"), required("winnt`.HANDLE", "winsock2`.WSAEVENT")},

		{"one end of four kinds", "(s, r) = wdsclientapi.WdsCliCreateSession(array { 65, 0, 0, 0 }, 'none); if r >= 0 { case s { 'some(h) -> { (f, q) = wdsclientapi.WdsCliFindFirstImage(h); if q >= 0 { case f { 'some(x) -> ignore(wdsclientapi.WdsCliClose(x)); 'none -> () } } else { () }; ignore(wdsclientapi.WdsCliClose(h)) }; 'none -> () } } else { () }", none},
	} {
		var b strings.Builder
		b.WriteString("use io\n")
		for at, m := range uses {
			if strings.Contains(c.body, at) {
				b.WriteString("use " + m + "\n")
			}
		}
		b.WriteString("export fn main() () { " + c.body + " }\n")
		_, err := surfaceGen(t, "windows", map[string]string{"p.oro": b.String()})
		got := ""
		if err != nil {
			got = err.Error()
		}
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%s: want %q, got %q, of %s", c.name, c.want, got, c.body)
		}
	}
}

// A HANDLE READ OUT OF A RECORD THAT WINDOWS WROTE is of every kind its own is in, and of no other: the target is asked, as of any two sets of the host's.
func TestAHandleOfARecordIsOfAWiderKind(t *testing.T) {
	defer func(was bool) { ir.NoCache = was }(ir.NoCache)
	ir.NoCache = true
	program := func(body string) string {
		return `use io
use windows/shellapi
use windows/synchapi
use windows/handleapi
use windows/winbase
export fn main() () {
    var e := record { fMask : 1344, hwnd : 'none, lpVerb : 'none, lpFile : "cmd.exe", lpParameters : 'none, lpDirectory : 'none, nShow : 0, hProcess : 'none }
    r = shellapi.ShellExecuteExA(e)
    if r == 0 { () } else { case e.hProcess { 'some(h) -> { ` + body + `; ignore(handleapi.CloseHandle(h)) }; 'none -> () } }
}
`
	}
	const waited = "ignore(synchapi.WaitForSingleObject_any(h, 0))"
	said := func(body string) string {
		if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": program(body)}); err != nil {
			return err.Error()
		}
		return ""
	}
	if got := said(waited); got != "" {
		t.Errorf("a process's handle is waited for as anything is: %s", got)
	}
	if got := said("(n, q) = winbase.GetNumberOfEventLogRecords(h); ignore(n); ignore(q)"); !strings.Contains(got, "is `windows/winnt`.HANDLE, but `windows/winbase`.EVENTLOG is required here") {
		t.Errorf("a process's handle is no log: %q", got)
	}
	if !planted.Due(t) {
		return
	}
	got := ""
	planting(t, []*bool{&ir.PlantHandlesOrderUnasked}, func() { got = said(waited) })
	if !strings.Contains(got, "asked of nobody") {
		t.Errorf("with the order of two kinds unasked: %q, want the claim nobody is asked", got)
	}
}
