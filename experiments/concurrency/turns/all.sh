#!/bin/bash
# The timings docs/parallel-research.md owes, on a quiet machine: two passes, each case its own process. all.sh DIR, DIR holding turns.exe, table.exe and known/server.go's server.exe:
#   go build -o DIR/turns.exe turns.go; go build -o DIR/table.exe table.go; go build -o DIR/server.exe ../known/server.go
D=$1
for pass in 1 2; do
  echo "== pass $pass: a table"
  for n in 1000 10000 100000 1000000; do
    "$D/table.exe" time $n 1 0
    for p in 2 4 8 16; do for k in 0 1 4; do "$D/table.exe" time $n $p $k; done; done
  done
  echo "== pass $pass: turns. The work of a step 0, 30, 300 and 3000 multiplications"
  for prog in ask jobs chain; do for w in 0 30 300 3000; do
    "$D/turns.exe" time $prog 1 $w 0 0 0   # one queue, a turn all there is
    "$D/turns.exe" time $prog 1 $w 0 256 0 # and a process's share kept count of: what the share costs one thread
    for p in 2 4 8 16; do for k in 0 2; do for any in 0 1; do "$D/turns.exe" time $prog $p $w $k 256 $any; done; done; done
  done; done
  echo "== pass $pass: first come first done, and goroutines, by the server of conc-known"
  for b in 0 4096 65536; do
    r=400; [ $b = 65536 ] && r=60
    "$D/server.exe" goroutines 1000 $r $b; "$D/server.exe" locks 1000 $r $b
    for p in 1 2 4 8 16; do "$D/server.exe" steps 1000 $r $b $p; done
  done
done
