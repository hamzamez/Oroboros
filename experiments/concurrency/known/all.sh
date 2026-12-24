#!/bin/bash
# The measurements of gauntlet/results/conc-known: two passes, each case its own process. all.sh DIR, DIR holding server.exe, turn.exe and server.beam; ERL runs Erlang's emulator.
D=$1; ERL=${ERL:-erl}
for pass in 1 2; do
  echo "== pass $pass"
  "$D/turn.exe"
  for c in "1 100000" "100 4000" "10000 60"; do "$D/server.exe" apart $c 0; "$D/server.exe" steps $c 0 1; "$D/server.exe" goroutines $c 0; done # a message to another thread
  for b in 0 4096 65536; do
    r=400; [ $b = 65536 ] && r=60
    "$D/server.exe" goroutines 1000 $r $b; "$D/server.exe" locks 1000 $r $b
    for p in 1 2 4 8 16; do "$D/server.exe" steps 1000 $r $b $p; done
    $ERL -noshell -s server main 1000 $r $b
  done
done
