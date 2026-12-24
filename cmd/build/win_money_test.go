package build

import (
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// ONE AMOUNT IN SEVEN COUNTRIES (examples/win/money.oro) is what Windows answers Go in UTF-16, which no code page has touched: narrow spaces, a rupee in lakhs, a yen with no decimals, Arabic. Germany's is written here by hand too.
func TestAnAmountIsWrittenAsEachCountryWritesIt(t *testing.T) {
	kernel := syscall.NewLazyDLL("kernel32.dll")
	b := make([]uint16, 256)
	at := func() uintptr { return uintptr(unsafe.Pointer(&b[0])) }
	const own = 0x80000000 // LOCALE_NOUSEROVERRIDE
	amount, err := syscall.UTF16PtrFromString("-1234567.891")
	if err != nil {
		t.Fatal(err)
	}
	said := func(f string, args ...uintptr) string {
		if r, _, err := kernel.NewProc(f).Call(args...); r == 0 {
			t.Fatal(f, err)
		}
		return syscall.UTF16ToString(b)
	}
	want := ""
	for _, l := range []uintptr{1033, 1036, 1031, 2055, 1041, 1081, 3073} {
		want += said("GetLocaleInfoW", l, own|8, at(), 256) + ": "
		want += said("GetNumberFormatW", l, own, uintptr(unsafe.Pointer(amount)), 0, at(), 256) + " | "
		want += said("GetCurrencyFormatW", l, own, uintptr(unsafe.Pointer(amount)), 0, at(), 256) + "\n"
	}
	if !strings.Contains(want, "Deutschland: -1.234.567,89 | -1.234.567,89 €\n") {
		t.Fatalf("Windows itself writes Germany's another way:\n%s", want)
	}
	for _, target := range []string{"windows", "windows32"} {
		if got := winRun(t, "money", target, "."); got != want {
			t.Errorf("%s:\n%s\nwant\n%s", target, got, want)
		}
	}
}
