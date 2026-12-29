package emit

import (
	"reflect"
	"slices"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A FIELD OF Prim MADE OF NUMBERS HOLDS PLACES, or it is said here what it holds: a claim that stays where it was in a derived declaration is said of another parameter.
func TestEveryPlaceOfAPrimIsMoved(t *testing.T) {
	planted.Beside(t)
	none := map[string]string{
		"New":        "the answer's components",
		"NewUnder":   "the answer's components, and one of them again",
		"TakesUnder": "of a body of the program's, which no declaration is derived from",
		"Arity":      "how many it answers",
		"CAt":        "words of memory",
		"SegAt":      "of the declaration's own segment call, which the derived one has taken (restricted)",
		"LendArg":    "made after, of a declaration that is no segment's (lendVariant)", "LendN": "how many are lent",
	}
	ints := func(ty reflect.Type) bool {
		return ty.Kind() == reflect.Int || ty.Kind() == reflect.Slice && ty.Elem().Kind() == reflect.Int || ty.Kind() == reflect.Map && ty.Key().Kind() == reflect.Int ||
			ty == reflect.TypeFor[[]InPlace]() || ty == reflect.TypeFor[[]Made]()
	}
	unmoved := func() (out []string) {
		var q Prim
		v := reflect.ValueOf(&q).Elem()
		for i := range v.NumField() {
			f, x := v.Type().Field(i), v.Field(i)
			if !f.IsExported() || !ints(f.Type) || none[f.Name] != "" || f.Type == reflect.TypeFor[When]() {
				continue
			}
			at := reflect.ValueOf(5)
			switch f.Type.Kind() {
			case reflect.Int:
				x.Set(at)
			case reflect.Map:
				x.Set(reflect.MakeMap(f.Type))
				el := reflect.New(f.Type.Elem()).Elem()
				if el.Type() == reflect.TypeFor[[]int]() {
					el.Set(reflect.ValueOf([]int{5, -1}))
				}
				x.SetMapIndex(at, el)
			}
			switch f.Type {
			case reflect.TypeFor[[]int]():
				x.Set(reflect.ValueOf([]int{5}))
			case reflect.TypeFor[[]InPlace]():
				x.Set(reflect.ValueOf([]InPlace{{Arg: 5}}))
			case reflect.TypeFor[[]Made]():
				x.Set(reflect.ValueOf([]Made{{At: []int{5}}}))
			}
		}
		q = q.movedTo(func(i int) int { return i + 2 })
		for i := range v.NumField() {
			f, x := v.Type().Field(i), v.Field(i)
			if !f.IsExported() || !ints(f.Type) || none[f.Name] != "" || f.Type == reflect.TypeFor[When]() {
				continue
			}
			ok := false
			switch p := x.Interface().(type) {
			case int:
				ok = p == 7
			case []int:
				ok = slices.Equal(p, []int{7})
			case map[int][]int:
				ok = len(p) == 1 && slices.Equal(p[7], []int{7, -1})
			case []InPlace:
				ok = len(p) == 1 && p[0].Arg == 7
			case []Made:
				ok = len(p) == 1 && slices.Equal(p[0].At, []int{7})
			default:
				ok = x.Len() == 1 && x.MapIndex(reflect.ValueOf(7)).IsValid()
			}
			if !ok {
				out = append(out, f.Name)
			}
		}
		return out
	}
	if left := unmoved(); len(left) > 0 {
		t.Errorf("left where they were by movedTo: %v; move them there, or say here what they hold", left)
	}
	if !planted.Due(t) {
		return
	}
	PlantPlacesUnmoved = true
	defer func() { PlantPlacesUnmoved = false }()
	if left := unmoved(); len(left) != 11 {
		t.Errorf("PlantPlacesUnmoved: %v alone are seen left where they were", left)
	}
}
