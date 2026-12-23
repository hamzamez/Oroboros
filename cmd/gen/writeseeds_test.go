package gen

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The random programs of seeds FROM … FROM+N−1 written into a directory, each with what it prints and answers at 0 … 9, for a
// compiler beside this one to be run on (eval's TestSeeds): ORO_WRITE_SEEDS=DIR,FROM,N.
func TestWriteRandomPrograms(t *testing.T) {
	t.Parallel()
	spec := os.Getenv("ORO_WRITE_SEEDS")
	if spec == "" {
		t.Skip("ORO_WRITE_SEEDS")
	}
	p := strings.Split(spec, ",")
	from, _ := strconv.ParseInt(p[1], 10, 64)
	n, _ := strconv.Atoi(p[2])
	for k := 0; k < n; k++ {
		seed := from + int64(k)
		src, val := randomProgram(seed)
		var want []string
		for i := 0; i < 10; i++ {
			want = append(want, val(i))
		}
		f := filepath.Join(p[0], fmt.Sprintf("p%d", seed))
		if err := os.WriteFile(f+".oro", []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f+".want", []byte(strings.Join(want, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
