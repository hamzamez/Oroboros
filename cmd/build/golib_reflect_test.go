package build

import (
	"cmp"
	"crypto/x509/pkix"
	"encoding/asn1"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// EVERY DECLARATION OF targets/go/reflect.oro OVER A TYPE, CALLED, AND ITS ANSWER GO'S.
func TestReflectsTypesAreGos(t *testing.T) {
	t.Parallel()
	got := golibEncoding(t, "testdata/golib-reflect/types.oro")("")
	var o strings.Builder
	p := func(a ...any) { fmt.Fprintln(&o, a...) }
	one := func(t reflect.Type) {
		p(t.String(), t.Name(), t.PkgPath(), t.Kind().String(), t.Size(), t.Align(), t.FieldAlign(), t.Comparable(), t.NumMethod(), t.CanSeq(), t.CanSeq2())
	}
	i, s := reflect.TypeFor[int](), reflect.TypeFor[string]()
	one(reflect.PointerTo(i))
	one(reflect.SliceOf(s))
	a := reflect.ArrayOf(3, i)
	one(a)
	p(a.Len(), a.Elem().String())
	m := reflect.MapOf(s, a)
	one(m)
	p(m.Key().String(), m.Elem().String())
	c := reflect.ChanOf(reflect.RecvDir, i)
	one(c)
	p(int(c.ChanDir()), c.ChanDir().String(), reflect.SendDir.String(), reflect.BothDir.String(), reflect.ChanDir(9).String())
	f := reflect.FuncOf([]reflect.Type{i, reflect.SliceOf(s)}, []reflect.Type{s, i}, true)
	one(f)
	p(f.IsVariadic(), f.NumIn(), f.NumOut())
	for k := range f.NumIn() {
		p("in", f.In(k).String())
	}
	for k := range f.NumOut() {
		p("out", f.Out(k).String())
	}
	for t := range f.Ins() {
		p("ins", t.String())
		break
	}
	for t := range f.Outs() {
		p("outs", t.String())
	}
	one(reflect.StructOf([]reflect.StructField{{Name: "Name", Type: s, Tag: `json:"name,omitempty" db:""`}, {Name: "Age", Type: reflect.TypeFor[uint8]()}}))

	e := reflect.TypeFor[pkix.Extension]()
	one(e)
	told := func(f reflect.StructField) {
		p(f.Name, f.PkgPath, f.Type.String(), f.Offset, len(f.Index), f.Anonymous, f.IsExported(), f.Tag.Get("asn1"), string(f.Tag))
		if v, ok := f.Tag.Lookup("asn1"); ok {
			p("asn1", v)
		}
	}
	for i := range e.NumField() {
		told(e.Field(i))
	}
	for f := range e.Fields() {
		p("field", f.Name)
	}
	for _, f := range reflect.VisibleFields(e) {
		told(e.FieldByIndex(f.Index))
	}
	critical, _ := e.FieldByName("Critical")
	told(critical)
	p("no Nope")
	v, _ := e.FieldByNameFunc(func(n string) bool { return strings.HasPrefix(n, "V") })
	told(v)

	stringer, tt := reflect.TypeFor[fmt.Stringer](), reflect.TypeFor[time.Time]()
	one(stringer)
	for _, t := range []reflect.Type{stringer, reflect.TypeFor[url.Values]()} {
		for i := range t.NumMethod() {
			m := t.Method(i)
			p(m.Name, m.PkgPath, m.Type.String(), m.Index, m.IsExported(), m.Func.IsValid())
		}
		for m := range t.Methods() {
			p("method", m.Name)
		}
		if m, ok := t.MethodByName("String"); ok {
			p(m.Index)
		} else {
			p("no String")
		}
	}
	p(tt.Implements(stringer), e.Implements(stringer))
	fl := reflect.TypeFor[float64]()
	p(tt.AssignableTo(stringer), stringer.AssignableTo(tt), i.ConvertibleTo(fl), tt.ConvertibleTo(i))
	i32, u8, cx := reflect.TypeFor[int32](), reflect.TypeFor[uint8](), reflect.TypeFor[complex128]()
	p(i32.Bits(), i32.OverflowInt(1<<31-1), i32.OverflowInt(1<<31))
	p(u8.Bits(), u8.OverflowUint(255), u8.OverflowUint(256))
	p(fl.Bits(), fl.OverflowFloat(1e20))
	p(cx.Bits(), cx.OverflowComplex(1+2i))
	ve := &reflect.ValueError{Method: "reflect.Value.Int", Kind: reflect.String}
	p(ve.Error(), ve.Method, uint(ve.Kind))
	p(reflect.DeepEqual([]string{"a"}, []string{"a"}), reflect.DeepEqual(any(1), any("1")))
	sameLines(t, got, o.String())
}

// EVERY DECLARATION OF IT OVER A VALUE, A MAP'S ITERATOR AND A CHOICE, CALLED, AND ITS ANSWER GO'S.
func TestReflectsValuesAreGos(t *testing.T) {
	t.Parallel()
	got := golibEncoding(t, "testdata/golib-reflect/values.oro")("")
	var o strings.Builder
	p := func(a ...any) { fmt.Fprintln(&o, a...) }
	show := func(v reflect.Value) {
		switch {
		case !v.IsValid():
			p("none")
		case v.CanInterface():
			p(v.Interface())
		default:
			p("kept to itself")
		}
	}
	asked := func(v reflect.Value) {
		p(uint(v.Kind()), v.Type().String(), v.CanSet(), v.CanAddr(), v.CanInterface(), v.CanInt(), v.CanUint(), v.CanFloat(), v.CanComplex(), v.IsZero(), v.Comparable(), v.NumMethod(), v.String())
	}
	for _, x := range []any{true, -7, uint8(200), 1.5, 1 + 2i, "text", []string{"a", "b", "c"}, []byte("hi")} {
		v := reflect.ValueOf(x)
		asked(v)
		switch v.Kind() {
		case reflect.Bool:
			p(v.Bool())
		case reflect.Int:
			p(v.Int(), v.OverflowInt(300))
		case reflect.Uint8:
			p(v.Uint(), v.OverflowUint(300))
		case reflect.Float64:
			p(v.Float(), v.OverflowFloat(1))
		case reflect.Complex128:
			p(imag(v.Complex()), v.OverflowComplex(1+1i))
		case reflect.String:
			p(v.Len(), v.Slice(1, v.Len()).String())
		case reflect.Slice:
			p(v.Len(), v.Cap(), v.IsNil(), v.Pointer() == 0)
			if v.Type().Elem().Kind() == reflect.Uint8 {
				p(string(v.Bytes()))
			}
			for i := range v.Len() {
				show(v.Index(i))
			}
			show(v.Slice3(0, 1, 1))
		}
	}

	set := func(x any, f func(v reflect.Value)) reflect.Value {
		v := reflect.New(reflect.TypeOf(x)).Elem()
		f(v)
		return v
	}
	show(set(true, func(v reflect.Value) { v.SetBool(true); show(v); v.SetZero() }))
	show(set(int16(1), func(v reflect.Value) { v.SetInt(70000) }))
	show(set(uint8(1), func(v reflect.Value) { v.SetUint(258) }))
	show(set(1.5, func(v reflect.Value) { v.SetFloat(2.25) }))
	show(set(1i, func(v reflect.Value) { v.SetComplex(1 + 2i) }))
	show(set("a", func(v reflect.Value) { v.SetString("written"); show(v); v.Set(reflect.ValueOf("given")) }))
	y := set([]byte{1}, func(v reflect.Value) {
		v.SetBytes([]byte("abcd"))
		v.SetLen(2)
		v.SetCap(3)
		p(v.Len(), v.Cap())
		v.Grow(10)
		p(v.Len(), v.Cap() >= 12)
		show(v)
		v.Clear()
	})
	show(y)
	asked(y.Addr())
	p(y.UnsafeAddr() != 0)

	strs := reflect.TypeFor[[]string]()
	a := reflect.MakeSlice(strs, 1, 4)
	b := reflect.Append(a, reflect.ValueOf("x"), reflect.ValueOf("y"))
	c := reflect.AppendSlice(b, b)
	show(c)
	p(reflect.Copy(c, a), c.Len())
	reflect.Swapper(c.Interface())(0, 1)
	show(c)
	show(reflect.Indirect(c))
	show(reflect.Indirect(reflect.New(strs)))
	show(reflect.Zero(strs))
	for i := range c.Seq() {
		show(i)
	}
	for i, e := range c.Seq2() {
		show(i)
		show(e)
		break
	}

	mt := reflect.TypeFor[map[string]int]()
	m := reflect.MakeMap(mt)
	m.SetMapIndex(reflect.ValueOf("one"), reflect.ValueOf(1))
	m.SetMapIndex(reflect.ValueOf("two"), reflect.ValueOf(2))
	p(m.Len())
	show(m)
	show(m.MapIndex(reflect.ValueOf("one")))
	show(m.MapIndex(reflect.ValueOf("three")))
	keys := m.MapKeys()
	slices.SortFunc(keys, func(a, b reflect.Value) int { return cmp.Compare(a.String(), b.String()) })
	p(len(keys), keys[0].String(), keys[1].String())
	it, sum := m.MapRange(), 0
	for it.Next() {
		sum += int(it.Value().Int()) + it.Key().Len()
	}
	p(sum)
	other := reflect.MakeMapWithSize(mt, 10)
	other.SetMapIndex(reflect.ValueOf("z"), reflect.ValueOf(26))
	it.Reset(other)
	it.Next()
	show(set("", func(v reflect.Value) { v.SetIterKey(it) }))
	show(set(0, func(v reflect.Value) { v.SetIterValue(it) }))
	m.SetMapIndex(reflect.ValueOf("one"), reflect.Value{})
	show(m)
	m.Clear()
	p(m.Len())

	v := reflect.ValueOf(pkix.Extension{Id: asn1.ObjectIdentifier{2, 5}, Critical: true, Value: []byte{1, 2}})
	asked(v)
	for i := range v.NumField() {
		show(v.Field(i))
	}
	for f, x := range v.Fields() {
		p(f.Name, x.CanSet())
	}
	show(v.FieldByIndex([]int{1}))
	first, _ := v.FieldByIndexErr([]int{0})
	show(first)
	show(v.FieldByName("Critical"))
	show(v.FieldByName("critical"))
	show(v.FieldByNameFunc(func(n string) bool { return strings.HasSuffix(n, "ue") }))
	page, _ := url.Parse("https://example.org/a%20b")
	f := reflect.ValueOf(page).Elem().FieldByName("Scheme")
	before, g, h := page.Scheme, f.String(), f.IsZero()
	f.SetString("")
	p(before, page.Scheme, g, h, f.String(), f.IsZero(), page.String())
	mu := reflect.ValueOf(new(http.Transport)).Elem().FieldByName("idleMu")
	asked(mu)
	show(mu)

	u := reflect.ValueOf(page)
	for i := range 2 {
		p(u.Method(i).Type().String())
	}
	for m, f := range u.Methods() {
		p(m.Name, f.Type().NumMethod())
		break
	}
	show(u.MethodByName("Nope"))
	show(u.MethodByName("EscapedPath").Call(nil)[0])
	joined := reflect.MakeFunc(reflect.TypeFor[func(int, ...string) string](), func(in []reflect.Value) []reflect.Value {
		return []reflect.Value{reflect.ValueOf(fmt.Sprint(in[1].Len(), in[0].String()))}
	})
	show(joined.Call([]reflect.Value{reflect.ValueOf(3), reflect.ValueOf("x"), reflect.ValueOf("y")})[0])
	show(joined.CallSlice([]reflect.Value{reflect.ValueOf(3), reflect.ValueOf([]string{"x", "y", "z"})})[0])

	n := reflect.ValueOf(65)
	show(n.Convert(reflect.TypeFor[float64]()))
	p(n.CanConvert(reflect.TypeFor[time.Time]()))
	p(n.Equal(reflect.ValueOf(65)), n.Equal(reflect.ValueOf("65")))
	at, _ := reflect.TypeAssert[time.Time](reflect.ValueOf(time.Unix(0, 0)))
	p(at.Unix())
	p("no URL")
	p("nothing")

	ch, hi := reflect.MakeChan(reflect.TypeFor[chan string](), 2), reflect.ValueOf("hi")
	cases := []reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: ch}, {Dir: reflect.SelectSend, Chan: ch, Send: hi}}
	k, _, _ := reflect.Select(cases)
	p(k, ch.Len(), int(cases[1].Dir), cases[1].Send.IsValid(), cases[0].Send.IsValid(), cases[0].Chan.IsValid())
	ch.Send(hi)
	p(ch.TrySend(hi))
	x, _ := ch.Recv()
	show(x)
	_, x, ok := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: ch}, {Dir: reflect.SelectDefault}})
	show(x)
	p(ok)
	x, ok = ch.TryRecv()
	show(x)
	p(ok)
	ch.Close()
	x, ok = ch.TryRecv()
	show(x)
	p(ok)
	p("none")
	sameLines(t, got, o.String())
}
