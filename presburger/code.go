package presburger

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"sync"
)

// THE PROCEDURES ARE CLOSED: beside Go's own library they read a counter's package and the planted faults, and neither is of an answer. So an answer is a function of its question and of this text, and one stored by a compiler is
// any other's that has the same (ir/answer.go). Every file of the package but its tests and the list of its faults is named here (TestTheCodeOfAnAnswerIsAllOfIt).
//
//go:embed code.go formula.go key.go lazy.go omega.go same.go simplex.go z.go
var source embed.FS

// Code names the text of the procedures.
var Code = sync.OnceValue(func() string {
	h := sha256.New()
	files, _ := source.ReadDir(".") // in the order of their names
	for _, f := range files {
		b, _ := source.ReadFile(f.Name())
		h.Write([]byte(f.Name() + "\x00"))
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil)[:16])
})
