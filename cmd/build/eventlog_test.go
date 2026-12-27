package build

import "testing"

// THE LOG "Application" COUNTED AND CLOSED: a log is winbase.EVENTLOG, which CloseEventLog ends (gauntlet/stdlib/win32/README.md, "What another function ends"). A change notification is waited for as an event is, and a heap of the program's own is locked,
// unlocked and destroyed: each end answers that it did what it was asked.
func TestAnEventLogIsCountedAndClosed(t *testing.T) {
	t.Parallel()
	answersOn(t, `use io
use windows/fileapi
use windows/heapapi
use windows/synchapi
use windows/winbase

fn said(what ∈ String, ok) { io.print_line(what ++ (if ok != 0 { " closed" } else { " not closed" })) }

export fn main() () {
    case winbase.OpenEventLogA_null("Application") {
        'some(log) -> {
            (n, ok) = winbase.GetNumberOfEventLogRecords(log)
            (first, asked) = winbase.GetOldestEventLogRecord(log)
            io.print_line(if ok == 0 || asked == 0 { "not counted" } else if n == 0 || first >= 1 { "counted" } else { "a first record 0" })
            said("log", winbase.CloseEventLog(log))
        }
        'none -> io.print_line("no log")
    }
    case fileapi.FindFirstChangeNotificationA(".", 0, 1) {
        'some(change) -> {
            io.print_line(decimal(synchapi.WaitForSingleObject_any(change, 0)))
            said("change", fileapi.FindCloseChangeNotification(change))
        }
        'none -> io.print_line("no change")
    }
    case heapapi.HeapCreate(0, 0, 0) {
        'some(heap) -> {
            io.print_line(if heapapi.HeapLock(heap) != 0 && heapapi.HeapUnlock(heap) != 0 { "locked" } else { "not locked" })
            said("heap", heapapi.HeapDestroy(heap))
        }
        'none -> io.print_line("no heap")
    }
}
`, "counted log closed 258 change closed locked heap closed", "windows")
}
