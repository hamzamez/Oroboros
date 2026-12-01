package eval_test

import (
	"os"
	"testing"
)

func TestDbg(t *testing.T) {
	f := os.Getenv("ORO_F")
	if f == "" {
		t.Skip()
	}
	tg := os.Getenv("ORO_T")
	if tg == "" {
		tg = "go"
	}
	us, err := compile(tg, f, "", "a", false)
	if err != nil {
		t.Log(err)
	}
	for _, u := range us {
		t.Log("\n" + u.Code)
	}
}
