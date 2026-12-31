// calendar by hand: the days counted from the year 1, in 400, 100, 4 and 1 years, as the library does (oro/calendar.oro).
package main

import "library/hand/bench"

const (
	first  = -62135596800000
	day    = 86400000
	before = 719162
)

type moment struct{ year, month, day, weekday, hour, minute, second, ms int }

func leap(y int) bool { return y%4 == 0 && (y%100 != 0 || y%400 == 0) }

func length(y, m int) int {
	switch {
	case m == 2 && leap(y):
		return 29
	case m == 2:
		return 28
	case m == 4 || m == 6 || m == 9 || m == 11:
		return 30
	}
	return 31
}

func of(t int) moment {
	s := t + before*day
	z, r := s/day, s%day
	a, e := z/146097, z%146097
	c := min(e/36524, 3)
	f := e - 36524*c
	q, g := f/1461, f%1461
	x := min(g/365, 3)
	n, l := g-365*x, 0
	if x == 3 && (q != 24 || c == 3) {
		l = 1
	}
	k := n
	if n >= 59+l {
		k += 2 - l
	}
	m := (12*k+6)/367 + 1
	return moment{1 + 400*a + 100*c + 4*q + x, m, k - (367*m-362)/12 + 1, z%7 + 1, r / 3600000, r / 60000 % 60, r / 1000 % 60, r % 1000}
}

func weekday(y, m, d int) int {
	n := y - 1
	k := 365*n + n/4 - n/100 + n/400 + (367*m-362)/12 + d - 1
	if m > 2 {
		k -= 2
		if leap(y) {
			k++
		}
	}
	return k%7 + 1
}

func text(m moment) string {
	b := []byte("0000-00-00 00:00:00")
	two := func(i, n int) { b[i], b[i+1] = byte('0'+n/10), byte('0'+n%10) }
	two(0, m.year/100)
	two(2, m.year%100)
	two(5, m.month)
	two(8, m.day)
	two(11, m.hour)
	two(14, m.minute)
	two(17, m.second)
	return string(b)
}

func number(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return -1
		}
		n = n*10 + int(s[i]-'0')
	}
	return n
}

func read(s string) (q moment, ok bool) {
	if len(s) != 10 && len(s) != 19 || s[4] != '-' || s[7] != '-' {
		return q, false
	}
	q.year, q.month, q.day = number(s[:4]), number(s[5:7]), number(s[8:10])
	if len(s) == 19 {
		if s[10] != ' ' || s[13] != ':' || s[16] != ':' {
			return q, false
		}
		q.hour, q.minute, q.second = number(s[11:13]), number(s[14:16]), number(s[17:])
	}
	if q.year < 1 || q.month < 1 || q.month > 12 || q.day < 1 || q.day > length(q.year, q.month) || q.hour < 0 || q.hour > 23 || q.minute < 0 || q.minute > 59 || q.second < 0 || q.second > 59 {
		return q, false
	}
	q.weekday = weekday(q.year, q.month, q.day)
	return q, true
}

func main() {
	n := bench.Size()
	bench.Times(func(r int) int {
		s, a := 1+r%1000, 0
		for i := 0; i < n; i++ {
			s = bench.Next(s)
			m := of(first + s*146000 + s%1000)
			q, ok := read(text(m))
			if !ok {
				return -1
			}
			a = (a*3 + ((q.year*12+q.month)*31+q.day)*7 + q.weekday + q.hour + q.minute + q.second + m.ms) & bench.Mod31
		}
		return a
	})
}
