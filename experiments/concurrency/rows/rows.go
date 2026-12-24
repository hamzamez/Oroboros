//go:build ignore

// A process's record as one row of memory, a struct, or as columns, a table a slot (docs/lowering-research.md §3): n processes, each asked in an order no cache guesses; a step reads its place and three of its eight slots and writes two.
package main

import (
	"fmt"
	"sort"
	"time"
)

type row struct{ at, a, b, c, d, e, f, g int64 }

const turns = 24

func main() {
	for _, n := range []int{100, 1000, 10000, 100000, 1000000} {
		order := make([]int32, 1<<20)
		x := uint32(12345)
		for i := range order {
			x ^= x << 13
			x ^= x >> 17
			x ^= x << 5
			order[i] = int32(x % uint32(n))
		}
		rows := make([]row, n)
		cols := [8][]int64{}
		for k := range cols {
			cols[k] = make([]int64, n)
		}
		flat := make([]int64, 8*n)
		var sum [3]int64
		forms := []func(){
			func() {
				s := int64(0)
				for _, i := range order {
					r := &rows[i]
					switch r.at {
					case 0:
						r.a, r.at = r.a+r.b+int64(i), 1
					default:
						r.c, r.at = r.c+r.a^r.d, 0
					}
					s += r.a
				}
				sum[0] = s
			},
			func() {
				s := int64(0)
				at, a, b, c, d := cols[0], cols[1], cols[2], cols[3], cols[4]
				for _, i := range order {
					switch at[i] {
					case 0:
						a[i], at[i] = a[i]+b[i]+int64(i), 1
					default:
						c[i], at[i] = c[i]+a[i]^d[i], 0
					}
					s += a[i]
				}
				sum[1] = s
			},
			func() { // one table of words, a row eight of them: what a language of tables writes for the struct
				s := int64(0)
				for _, i := range order {
					o := int(i) * 8
					r := flat[o : o+8 : o+8]
					switch r[0] {
					case 0:
						r[1], r[0] = r[1]+r[2]+int64(i), 1
					default:
						r[3], r[0] = r[3]+r[1]^r[4], 0
					}
					s += r[1]
				}
				sum[2] = s
			},
		}
		names := []string{"a struct a row", "columns", "one table, a row a segment"}
		var took [3][]float64
		for round := 0; round < 9; round++ {
			for k, f := range forms {
				t := time.Now()
				for range turns { // long beside the clock's step, half a millisecond here and more
					f()
				}
				took[k] = append(took[k], float64(time.Since(t).Nanoseconds())/float64(turns*len(order)))
			}
		}
		for k := range forms {
			sort.Float64s(took[k])
			fmt.Printf("n=%-8d %-28s %6.2f ns a step (min %.2f max %.2f)\n", n, names[k], took[k][4], took[k][0], took[k][8])
		}
		if sum[0] != sum[1] || sum[0] != sum[2] {
			panic("the forms differ")
		}
	}
}
