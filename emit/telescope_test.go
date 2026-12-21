package emit_test

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// A STATIC PARAMETER'S BOUND MAY NAME AN EARLIER ONE: the parameters are a telescope, Π(I). Π(T ∈ 𝒫(I)). I → 1 + T, so
// `go.as(I, T ⊆ I)`, a type assertion as the retraction of an inclusion, asks T ⊆ σ(I) of its arguments: at (Color, Gray)
// it is image/color's `axiom Gray ⊆ Color`, and at (Color, image.Gray) there is none, refused naming the subset it asked.
// THE PLANTED FAULT: the bound read as written, a set named I, so the good instance is refused too.
// (A comma-ok declaration's raw call, `#raw:go:as`, carries the static parameters.)
func TestABoundNamingAnEarlierParameterIsItsArgument(t *testing.T) {
	tg := goNative(t)
	if _, err := tg.Instantiate("#raw:go:as", []string{"go/image/color.Color", "go/image/color.Gray"}); err != nil {
		t.Errorf("go.as at (Color, Gray): %v; want the instance, Gray ⊆ Color declared", err)
	}
	_, err := tg.Instantiate("#raw:go:as", []string{"go/image/color.Color", "go/image.Gray"})
	if err == nil || !strings.Contains(err.Error(), "is not a subset of") || !strings.Contains(err.Error(), "Color") {
		t.Errorf("go.as at (Color, image.Gray): %v; want it refused, the image no colour", err)
	}
	emit.PlantBoundUnsubstituted = true
	defer func() { emit.PlantBoundUnsubstituted = false }()
	tg = goNative(t)
	if _, err := tg.Instantiate("#raw:go:as", []string{"go/image/color.Color", "go/image/color.NRGBA"}); err == nil {
		t.Errorf("planted (the bound as written): go.as at (Color, NRGBA) instantiated, so this test cannot see it")
	}
}
