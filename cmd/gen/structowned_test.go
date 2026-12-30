package gen

import (
	"strings"
	"sync"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT A C STRUCT OWNS (ADR 0305): what its parts own, own(S × T) = own(S) ∗ own(T), each part's claim said of it by its path. A texture is a name and some numbers: it is forgotten, given back twice, used after, or
// given back when its numbers have been changed; and a font's texture is given back alone, and its table after.
func TestWhatACStructOwns(t *testing.T) {
	planted.Beside(t)
	const pic = `provides windows pic {
    pub set Word = -2^31..2^31-1
    pub set TextureId = host "TEXTURE__*"
    pub set Glyphs = host "GLYPHS__*"
    pub set Texture = record { id ∈ TextureId, width ∈ Word, height ∈ Word }
    repr Texture c(id, width, height)
    pub set Font = record { size ∈ Word, texture ∈ Texture, glyphs ∈ Option(Glyphs) }
    repr Font c(size, texture, glyphs)
    pub fn load(w ∈ Word) (t ∈ Texture) ensure t.id ↦ _ { host expr call LoadTexture(w) lib "pic" }
    pub fn show(t ∈ Texture) () ensure t' ↦ _ { host stmt call ShowTexture(t) lib "pic" }
    pub fn keep(t ∈ Texture) () { host stmt call KeepTexture(t) lib "pic" }
    pub fn unload(t ∈ Texture) () where t.id ↦ _ { host stmt call UnloadTexture(t) lib "pic" }
    pub fn crop(t ∈ Texture inout) () where t.id ↦ _ ensure t'.id ↦ _ { host stmt call CropTexture(t) lib "pic" }
    fn kernel(t ∈ Texture) () where t.id ↦ _ { host stmt call KernelTexture(t) lib "pic" }
    pub fn end(id ∈ TextureId) () where id ↦ _ { host stmt call EndTexture(id) lib "pic" }
    pub fn font(w ∈ Word) (f ∈ Font) ensure f.texture.id ↦ _ && f.glyphs ↦ _ { host expr call LoadFont(w) lib "pic" }
    pub fn glyphs_end(g ∈ Glyphs) () where g ↦ _ { host stmt call EndGlyphs(g) lib "pic" }
    pub fn made(w ∈ Word) (t ∈ Texture, ok ∈ Word) ensure t.id ↦ _ { host expr call MakeTexture(w, &t) lib "pic" }
}
`
	asked := func(decl, body string) (string, string) {
		defs, body, is := strings.Cut(body, " in ")
		if !is {
			defs, body = "", defs
		}
		got, err := surfaceGen(t, "windows", map[string]string{"pic/windows.oro": decl, "p.oro": "use pic\nuse io\n" + defs + "\nexport fn main() () { " + body + " }\n"})
		if err != nil {
			return "", err.Error()
		}
		return got, ""
	}
	var wg sync.WaitGroup
	at := make(chan bool, 4)
	for _, c := range [][2]string{
		{"t = pic.load(3); pic.show(t); pic.unload(t)", "call void @UnloadTexture("},
		{"t = pic.load(3); pic.show(t)", "!what pic.load gives is not given up on every path: pic.end or pic.unload takes it"},
		{"t = pic.load(3); pic.keep(t); pic.unload(t)", "!what pic.load gives is given to pic.keep in a struct, which may keep it, its declaration not saying `ensure t' ↦ _`"},
		{"t = pic.load(3); pic.unload(t); pic.unload(t)", "!is read after pic.unload, which takes it"},
		{"t = pic.load(3); pic.unload(t); pic.show(t)", "!is read after pic.unload, which takes it"},
		{"t = pic.load(3); u = t with { width : 7 }; pic.show(u); pic.unload(u)", "call void @UnloadTexture("},
		{"t = pic.load(3); u = t with { width : 7 }; pic.unload(u); pic.show(t)", "!is read after pic.unload, which takes it"},
		{"fn wide(w ∈ 1..9) (t ∈ pic.Texture) ensure t.id ↦ _ { u = pic.load(2 * w); if u.width > 4 { u } else { u with { height : 2 } } } in t = wide(3); pic.unload(t)", "call void @UnloadTexture("},
		{"fn wide(w ∈ 1..9) (t ∈ pic.Texture) ensure t.name ↦ _ { pic.load(2 * w) } in t = wide(3); pic.unload(t)", "!wide claims t.name ↦ _, and what it answers has no part of that name"},
		{"fn same(t ∈ pic.Texture) (u ∈ pic.Texture) ensure u.id ↦ _ { t } in t = pic.load(3); pic.unload(same(t))", "!u.id ↦ _"},
		{"var t := pic.load(3); pic.crop(t); pic.unload(t)", "call void @UnloadTexture("}, // C puts another in its place (the raylib session's wall 41)
		{"var t := pic.load(3); pic.crop(t); ()", "!what pic.crop gives is not given up on every path"},
		{"var t := pic.load(3); was = t; pic.crop(t); pic.unload(was); pic.unload(t)", "!is read after pic.crop, which takes it"},
		{"var t := pic.load(3); pic.unload(t); pic.crop(t); pic.unload(t)", "!is read after pic.unload, which takes it"},
		{"t = pic.load(3); pic.end(t.id)", "call void @EndTexture("},
		{"if pic.load(3).width > 4 { () } else { () }", "!pic.load"},
		{"t = pic.load(3); if t.width > 4 { pic.unload(t) } else { () }", "!pic.load"},
		{"(t, ok) = pic.made(3); if ok == 1 { pic.show(t); pic.unload(t) } else { pic.unload(t) }", "call void @UnloadTexture("},
		{"(t, ok) = pic.made(3); if ok == 1 { pic.show(t) } else { pic.unload(t) }", "!pic.made"},
		{"f = pic.font(9); pic.show(f.texture); pic.unload(f.texture); case f.glyphs { 'some(g) -> pic.glyphs_end(g); 'none -> () }", "call void @EndGlyphs("},
		{"f = pic.font(9); pic.show(f.texture); pic.unload(f.texture)", "!pic.font"},
	} {
		wg.Add(1)
		go func() {
			at <- true
			defer func() { <-at; wg.Done() }()
			got, bad := asked(pic, c[0])
			if want, no := strings.CutPrefix(c[1], "!"); no && !strings.Contains(bad, want) || !no && !strings.Contains(got, want) {
				t.Errorf("%s: want %s, got %s", c[0], c[1], bad)
			}
		}()
	}
	wg.Wait()
	for _, c := range [][3]string{
		{"ensure t.id ↦ _ {", "ensure t.width ↦ _ {", "no name of a thing that is given back"},
		{"ensure t.id ↦ _ {", "ensure t.name ↦ _ {", "has no part of that name"},
		{"where t.id ↦ _ {", "where t.height ↦ _ {", "no name of a thing that is given back"},
	} {
		if _, bad := asked(strings.Replace(pic, c[0], c[1], 1), "()"); !strings.Contains(bad, c[2]) {
			t.Errorf("%s: want %q, got %s", c[1], c[2], bad)
		}
	}
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&emit.PlantPartOfANumber}, func() {
		if _, bad := asked(strings.Replace(pic, "ensure t.id ↦ _ {", "ensure t.width ↦ _ {", 1), "()"); strings.Contains(bad, "no name of a thing") {
			t.Errorf("planted, the claim of a number is refused all the same: %s", bad)
		}
	})
	planting(t, []*bool{&emit.PlantTakersAll}, func() {
		if _, bad := asked(pic, "t = pic.load(3); pic.show(t)"); !strings.Contains(bad, "pic.crop or pic.end or pic.kernel or pic.unload takes it") {
			t.Errorf("planted, each call that takes it is to be named, what gives another in its place and the module's own: %s", bad)
		}
	})
	planting(t, []*bool{&emit.PlantStructKeepsNothing}, func() {
		if _, bad := asked(pic, "t = pic.load(3); pic.keep(t); pic.unload(t)"); bad != "" {
			t.Errorf("planted, a call that may keep a part is refused all the same: %s", bad)
		}
	})
	planting(t, []*bool{&eval.PlantPartTakenOfTheAddress}, func() {
		if _, bad := asked(pic, "var t := pic.load(3); pic.crop(t); pic.unload(t)"); bad == "" {
			t.Error("planted, what is taken of a struct C writes in place is found all the same")
		}
	})
	planting(t, []*bool{&ir.PlantCellHoldsTheOld}, func() {
		if _, bad := asked(pic, "var t := pic.load(3); pic.crop(t); pic.unload(t)"); bad == "" {
			t.Error("planted, what the call puts in the struct is no other than was there, and may be read")
		}
	})
	planting(t, []*bool{&eval.PlantPartsNotTaken}, func() {
		if _, bad := asked(pic, "t = pic.load(3); pic.unload(t); pic.show(t)"); strings.Contains(bad, "is read after") {
			t.Errorf("planted, what a call takes forgotten, the texture used after is refused as used after: %s", bad)
		}
	})
}
