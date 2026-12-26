package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// AN ADDRESS IS A NAME, AND MAY BE HELD ANYWHERE, whatever may be sent to it: of a module's set, `Address(result.Result(Int, Int))`, it was read as a type of that module's, and a goroutine might not have it. PlantAddressByItsMessages.
func TestAnAddressIsSharedWhateverItsMessages(t *testing.T) {
	planted.Beside(t)
	const src = `use go
use go/fmt
use result
export fn main() () receive result.Result(Int, Int) {
    me = self
    go.go(fn() { send(me, result.'ok(3)) })
    receive { result.'ok(n) -> fmt.Println(n); result.'err(e) -> fmt.Println(e) }
}
`
	answersOn(t, src, "3", "go")
	if !planted.Due(t) {
		return
	}
	emit.PlantAddressByItsMessages = true
	_, err := runOnMayFail(t, src, "go")
	emit.PlantAddressByItsMessages = false
	if err == nil || !strings.Contains(err.Error(), "only what every call may hold at once") {
		t.Errorf("read by its messages: want it refused, got %v", err)
	}
}
