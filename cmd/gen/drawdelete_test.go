package gen

import (
	"strings"
	"testing"
)

// WHAT IS MADE TO DRAW WITH IS DELETED, ONCE, ON EVERY PATH (gauntlet/stdlib/win32/README.md, "What is drawn with"): a pen, a brush, a region, a bitmap, a memory device context, an icon and a metafile are owed as a file left open is.
// What another owns is not a program's to delete: a stock object, what SelectObject answers of it, a region that a window was given, the brush of a class. Each refusal is held to its reason.
func TestWhatIsDrawnWithIsDeleted(t *testing.T) {
	t.Parallel()
	const none = ""
	of := func(call string) func(string) string {
		return func(body string) string { return "case " + call + " { 'some(h) -> { " + body + " }; 'none -> () }" }
	}
	kept := func(maker, end string) string {
		return "what `windows/" + strings.Replace(maker, ".", "`.", 1) + " gives is not given up on every path: `windows/" + strings.Replace(end, ".", "`.", 1)
	}
	required := func(is, want string) string {
		return "a value is `windows/" + is + ", but `windows/" + want + " is required here"
	}
	pen, brush, rgn := of("wingdi.CreatePen(0, 1, 255)"), of("wingdi.CreateSolidBrush(255)"), of("wingdi.CreateRectRgn(0, 0, 9, 9)")
	dc := func(body string) string {
		return "case wingdi.CreateCompatibleDC('none) { 'some(d) -> { " + body + "; ignore(wingdi.DeleteDC(d)) }; 'none -> () }"
	}
	icon, meta := of(`winuser.LoadIconA('none, "x")`), of("wingdi.CreateMetaFileA_null()")
	const drawn = "case wingdi.SelectObject(d, h) { 'some(o) -> { ignore(wingdi.LineTo(d, 5, 5)); ignore(wingdi.SelectObject(d, o)) }; 'none -> () }"
	const desk = "winuser.GetDesktopWindow()"
	class := func(end string) string {
		return "ignore(winuser.RegisterClassA_brush(record { style : 0, lpfnWndProc : fn(w, m, a, b) { winuser.DefWindowProcA(w, m, a, b) }, cbClsExtra : 0, cbWndExtra : 0, hInstance : 'none, hIcon : 'none, hCursor : 'none, " +
			"hbrBackground : h, lpszClassName : \"OroBrush\" }))" + end
	}
	for _, c := range []struct{ name, body, want string }{
		{"a pen is drawn with and deleted", dc(pen(drawn + "; ignore(wingdi.DeleteObject(h))")), none},
		{"a pen is deleted by its kind's name", dc(pen(drawn + "; ignore(windowsx.DeletePen(h))")), none},
		{"a pen is forgotten", dc(pen(drawn)), kept("wingdi.CreatePen", "windowsx.DeletePen") + " or `windows/wingdi`.DeleteObject takes it"},
		{"a pen is forgotten, and windowsx is not used", pen("ignore(wingdi.GetObjectType(h))"), "what `windows/wingdi`.CreatePen gives is not given up on every path"},
		{"a pen is forgotten on one path", pen("if winuser.GetDoubleClickTime() > 5 { ignore(wingdi.DeleteObject(h)) } else { () }"), "what `windows/wingdi`.CreatePen gives is not given up on every path"},
		{"a pen is deleted twice", pen("ignore(wingdi.DeleteObject(h)); ignore(windowsx.DeletePen(h))"), "gives is given up again, by `windows/windowsx`.DeletePen, after `windows/wingdi`.DeleteObject, which takes it"},
		{"a pen is used after", dc(pen("ignore(wingdi.DeleteObject(h)); ignore(wingdi.SelectObject(d, h))")), "gives is read after `windows/wingdi`.DeleteObject, which takes it"},
		{"a pen is deleted as a brush", pen("ignore(windowsx.DeleteBrush(h))"), "`windows/windef`.HBRUSH is required here"},
		{"a stock object is deleted", of("wingdi.GetStockObject(0)")("ignore(wingdi.DeleteObject(h))"), "it is what `windows/wingdi`.GetStockObject answers, which does not say it gives it"},
		{"a pen is selected, and what was there deleted", dc(pen("case wingdi.SelectObject(d, h) { 'some(o) -> ignore(wingdi.DeleteObject(o)); 'none -> () }; ignore(wingdi.DeleteObject(h))")), "it is what `windows/wingdi`.SelectObject answers, which does not say it gives it"},
		{"a stock pen is selected, and what was there deleted", dc(of("windowsx.GetStockPen(7)")("case windowsx.SelectPen(d, h) { 'some(o) -> ignore(windowsx.DeletePen(o)); 'none -> () }")), "which does not say it gives it"},
		{"a device context is forgotten", of("wingdi.CreateCompatibleDC('none)")("ignore(wingdi.LineTo(h, 5, 5))"), kept("wingdi.CreateCompatibleDC", "wingdi.DeleteDC takes it")},
		{"a window's device context is deleted", of("winuser.GetDC('none)")("ignore(wingdi.DeleteDC(h))"), required("winuser`.WINDOWDC", "wingdi`.MADEDC")},
		{"a device context made is released", of("wingdi.CreateCompatibleDC('none)")("ignore(winuser.ReleaseDC('none, h))"), required("wingdi`.MADEDC", "winuser`.WINDOWDC")},
		{"a window's device context is asked and given back", of("winuser.GetDC('none)")("ignore(wingdi.GetDeviceCaps(h, 12)); ignore(winuser.ReleaseDC('none, h))"), none},
		{"a window's own is forgotten", of("winuser.GetWindowDC('none)")("ignore(wingdi.LineTo(h, 5, 5))"), kept("winuser.GetWindowDC", "winuser.ReleaseDC takes it")},

		{"a brush of a bitmap, each deleted by itself", of("wingdi.CreateBitmap_null(8, 8, 1, 1)")("case wingdi.CreatePatternBrush(h) { 'some(b) -> ignore(wingdi.DeleteObject(b)); 'none -> () }; ignore(wingdi.DeleteObject(h))"), none},
		{"a brush of a bitmap, the brush forgotten", of("wingdi.CreateBitmap_null(8, 8, 1, 1)")("case wingdi.CreatePatternBrush(h) { 'some(b) -> (); 'none -> () }; ignore(wingdi.DeleteObject(h))"), "what `windows/wingdi`.CreatePatternBrush gives is not given up on every path"},
		{"a brush fills", dc(brush("ignore(winuser.FillRect(d, record { left : 0, top : 0, right : 5, bottom : 5 }, h)); ignore(windowsx.DeleteBrush(h))")), none},
		{"a region is asked and deleted", rgn("ignore(wingdi.PtInRegion(h, 2, 2)); ignore(windowsx.DeleteRgn(h))"), none},
		{"a region is forgotten", rgn("ignore(wingdi.PtInRegion(h, 2, 2))"), kept("wingdi.CreateRectRgn", "windowsx.DeleteRgn")},
		{"a region is a window's shape, and not owed", rgn("ignore(winuser.SetWindowRgn(" + desk + ", 'some(h), 0))"), none},
		{"a region is a window's shape, and deleted", rgn("ignore(winuser.SetWindowRgn(" + desk + ", 'some(h), 0)); ignore(windowsx.DeleteRgn(h))"), "by `windows/windowsx`.DeleteRgn, after `windows/winuser`.SetWindowRgn, which takes it"},
		{"a brush is a class's, and not owed", brush(class("")), none},
		{"a brush is a class's, and deleted", brush(class("; ignore(windowsx.DeleteBrush(h))")), "by `windows/windowsx`.DeleteBrush, after `windows/winuser`.RegisterClassA_brush, which takes it"},
		{"a stock brush is given as one made", of("windowsx.GetStockBrush(0)")(class("")), "it is what `windows/wingdi`.GetStockObject answers, which does not say it gives it"},
		{"a window's shape is taken away", "ignore(winuser.SetWindowRgn(" + desk + ", 'none, 0))", none},

		{"an icon's two bitmaps are deleted", icon("(i, r) = winuser.GetIconInfo(h); if r != 0 { case i.hbmMask { 'some(b) -> ignore(windowsx.DeleteBitmap(b)); 'none -> () }; case i.hbmColor { 'some(b) -> ignore(windowsx.DeleteBitmap(b)); 'none -> () } } else { () }"), none},
		{"an icon's bitmap is forgotten", icon("(i, r) = winuser.GetIconInfo(h); if r != 0 { case i.hbmMask { 'some(b) -> ignore(windowsx.DeleteBitmap(b)); 'none -> () } } else { () }"), "what `windows/winuser`.GetIconInfo gives is not given up on every path"},
		{"an icon is copied and destroyed", icon("case winuser.CopyIcon(h) { 'some(c) -> ignore(winuser.DestroyIcon(c)); 'none -> () }"), none},
		{"an icon is copied and forgotten", icon("case winuser.CopyIcon(h) { 'some(c) -> (); 'none -> () }"), "what `windows/winuser`.CopyIcon gives is not given up on every path"},
		{"a brush of the system's is deleted", of("winuser.GetSysColorBrush(5)")("ignore(windowsx.DeleteBrush(h))"), "it is what `windows/winuser`.GetSysColorBrush answers, which does not say it gives it"},
		{"a shared icon is destroyed", icon("ignore(winuser.DestroyIcon(h))"), "it is what `windows/winuser`.LoadIconA answers, which does not say it gives it"},
		{"a shared cursor is destroyed", of(`winuser.LoadCursorA('none, "x")`)("ignore(winuser.DestroyCursor(h))"), "it is what `windows/winuser`.LoadCursorA answers, which does not say it gives it"},
		{"a metafile is drawn, closed and deleted", meta("ignore(wingdi.LineTo(h, 5, 5)); case wingdi.CloseMetaFile(h) { 'some(m) -> ignore(wingdi.DeleteMetaFile(m)); 'none -> () }"), none},
		{"a metafile is not deleted", meta("case wingdi.CloseMetaFile(h) { 'some(m) -> (); 'none -> () }"), kept("wingdi.CloseMetaFile", "wingdi.DeleteMetaFile takes it")},
		{"a metafile is not closed", meta("ignore(wingdi.LineTo(h, 5, 5))"), kept("wingdi.CreateMetaFileA_null", "wingdi.CloseMetaFile takes it")},

		{"a printer's context is deleted", "var pd := zero(commdlg.PRINTDLGA) with { Flags : 0x500 }; r = commdlg.PrintDlgA(pd); if r != 0 { case pd.hDC { 'some(d) -> ignore(wingdi.DeleteDC(d)); 'none -> () } } else { () }", none},
		{"a printer's context is forgotten on one path", "var pd := zero(commdlg.PRINTDLGA) with { Flags : 0x500 }; r = commdlg.PrintDlgA(pd); if r != 0 { case pd.hDC { 'some(d) -> if pd.nCopies > 1 { ignore(wingdi.DeleteDC(d)) } else { () }; 'none -> () } } else { () }", "what `windows/commdlg`.PrintDlgA gives is not given up on every path"},
		{"a printer's context is not asked for", "var pd := zero(commdlg.PRINTDLGA) with { Flags : 0x400 }; ignore(commdlg.PrintDlgA(pd))", "requires pd.Flags / 256 % 4 != 0, which is false"},
	} {
		var b strings.Builder
		b.WriteString("use io\n")
		for _, m := range []string{"wingdi", "windowsx", "winuser", "commdlg"} {
			if strings.Contains(c.body, m+".") {
				b.WriteString("use windows/" + m + "\n")
			}
		}
		b.WriteString("export fn main() () { " + c.body + " }\n")
		got := ""
		if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": b.String()}); err != nil {
			got = err.Error()
		}
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%s: want %q, got %q, of %s", c.name, c.want, got, c.body)
		}
	}
}
