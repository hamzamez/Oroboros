package ir_test

import (
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
	"testing"
)

// THE UNIT IS WRITTEN AS THE EMPTY PRODUCT (ir/types.go's TypeText; golibflag-2026-12-17): a host statement's value is the unit,
// `flag.Parse()` in head.oro, and the text writes its type `(prod)`, which the reader reads back as the unit. Written as its
// spelling, `prod()`, the text did not read back ("empty list is not a term"), so a program calling a host statement failed the
// check's round trip. THE PLANTED FAULT writes the spelling again.
func TestTheUnitIsWrittenAsTheEmptyProduct(t *testing.T) {
	planted.Beside(t)
	roundTrip := func() error {
		p, _, err := finalText("../examples/lines/head.oro", "go") // which prints the text and reads it back itself
		if err != nil {
			return err
		}
		text := ir.Print(p)
		q, err := ir.Read(text)
		if err != nil {
			return err
		}
		if again := ir.Print(q); again != text {
			t.Errorf("head.oro's text read back prints otherwise")
		}
		return nil
	}
	if err := roundTrip(); err != nil {
		t.Errorf("head.oro's text does not read back: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantUnitUnwritten = true
	err := roundTrip()
	ir.PlantUnitUnwritten = false
	if err == nil {
		t.Error("with the unit written by its spelling: want the text not to read back, the test sees nothing")
	}
}
