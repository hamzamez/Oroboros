// calendar by Go's time (oro/calendar.oro).
package main

import (
	"time"

	"library/hand/bench"
)

func main() {
	n := bench.Size()
	const form = "2006-01-02 15:04:05"
	bench.Times(func(r int) int {
		s, a := 1+r%1000, 0
		for i := 0; i < n; i++ {
			s = bench.Next(s)
			m := time.UnixMilli(int64(-62135596800000 + s*146000 + s%1000)).UTC()
			q, err := time.Parse(form, m.Format(form))
			if err != nil {
				return -1
			}
			y, mo, d := q.Date()
			h, mi, se := q.Clock()
			a = (a*3 + ((y*12+int(mo))*31+d)*7 + (int(q.Weekday())+6)%7 + 1 + h + mi + se + m.Nanosecond()/1000000) & bench.Mod31
		}
		return a
	})
}
