package ir

import (
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A TYPE'S NAME IS NOT OPEN BY ITS LETTERS: a host's set whose name has `any` in it was refused as a value of no known type.
func TestATypesNameIsNotOpenByItsLetters(t *testing.T) {
	planted.Beside(t)
	for ty, open := range map[string]bool{"any": true, "array any": true, "prod(int,any)": true, "map int any": true,
		"go/x.Company": false, "array go/x.many": false, "go/text/template.anyone": false, "int": false} {
		if openType(ty) != open {
			t.Errorf("%s: open is %v, want %v", ty, !open, open)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantOpenByItsLetters = true
	defer func() { PlantOpenByItsLetters = false }()
	if !openType("go/x.Company") {
		t.Error("PlantOpenByItsLetters: the letters are not found, the plant unseen")
	}
}
