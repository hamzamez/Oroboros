package build

import "testing"

// A DUPLICATE IN ONE'S OWN PROCESS IS A HANDLE OF ITS OWN (ADR 0306): the event is there after its first handle is closed, and WaitForSingleObject answers 0, that it is set; and a port no other has.
func TestADuplicateOutlivesItsFirst(t *testing.T) {
	t.Parallel()
	answersOn(t, `use io
use windows/handleapi
use windows/fileapi
use windows/ioapiset
use windows/synchapi

fn shut(h) { ignore(handleapi.CloseHandle(h)) }

export fn main() () {
    case synchapi.CreateEventA_null('none, 1, 1) {
        'some(e) -> {
            (copy, ok) = handleapi.DuplicateHandle_own(e, 0, 0, 2)
            shut(e)
            if ok == 0 { io.print_line("no copy") } else {
                case copy {
                    'some(c) -> { io.print_line(decimal(synchapi.WaitForSingleObject(c, 0))); shut(c) }
                    'none -> io.print_line("none")
                }
            }
        }
        'none -> io.print_line("no event")
    }
    f = fileapi.CreateFileA("nul", 2^31, 3, 'none, 3, 2^30, 'none)
    case f {
        'some(h) -> {
            case ioapiset.CreateIoCompletionPort_null(h, 7, 0) {
                'some(p) -> { io.print_line("a port"); shut(p) }
                'none -> io.print_line("no port")
            }
            shut(h)
        }
        'none -> io.print_line("no file")
    }
}
`, "0 a port", "windows")
}
