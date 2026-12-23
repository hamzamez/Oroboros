// The ring of experiments/concurrency/ring.go on Tokio: N tasks, T tokens, each passed M times round it. A task is an async
// block over a bounded mpsc channel of 16, as the goroutine is over a channel of 16. Modes: multi, current, stackless, mem.
use std::alloc::{GlobalAlloc, Layout, System};
use std::sync::atomic::{AtomicUsize, Ordering::Relaxed};
use std::time::Instant;
use tokio::sync::{mpsc, oneshot};

struct Counting;
static ON: AtomicUsize = AtomicUsize::new(0);
static LIVE: AtomicUsize = AtomicUsize::new(0);
unsafe impl GlobalAlloc for Counting {
    unsafe fn alloc(&self, l: Layout) -> *mut u8 { if ON.load(Relaxed) == 1 { LIVE.fetch_add(l.size(), Relaxed); } System.alloc(l) }
    unsafe fn dealloc(&self, p: *mut u8, l: Layout) { if ON.load(Relaxed) == 1 { LIVE.fetch_sub(l.size(), Relaxed); } System.dealloc(p, l) }
}
#[global_allocator]
static A: Counting = Counting;

async fn native(n: usize, t: usize, m: i64) -> f64 {
    let (mut txs, mut rxs) = (vec![], vec![]);
    for _ in 0..n { let (a, b) = mpsc::channel::<i64>(16); txs.push(a); rxs.push(Some(b)); }
    for i in 1..n {
        let (mut rx, tx) = (rxs[i].take().unwrap(), txs[(i + 1) % n].clone());
        tokio::spawn(async move { while let Some(v) = rx.recv().await { if tx.send(v).await.is_err() { return } } });
    }
    let (mut rx, tx) = (rxs[0].take().unwrap(), txs[1 % n].clone());
    drop(txs);
    let (done, wait) = oneshot::channel();
    let start = Instant::now();
    tokio::spawn(async move {
        for _ in 0..t { tx.send(m).await.unwrap(); }
        let mut live = t;
        while let Some(v) = rx.recv().await {
            if v == 1 { live -= 1; if live == 0 { let _ = done.send(()); return } continue }
            tx.send(v - 1).await.unwrap();
        }
    });
    wait.await.unwrap();
    start.elapsed().as_nanos() as f64
}

struct Actor { mbox: [i64; 16], head: usize, size: usize, next: usize }

fn stackless(n: usize, t: usize, m: i64) -> f64 {
    let mut a: Vec<Actor> = (0..n).map(|i| Actor { mbox: [0; 16], head: 0, size: 0, next: (i + 1) % n }).collect();
    let (mut q, mut rh, mut rs) = (vec![0usize; n], 0, 0);
    macro_rules! push { ($to:expr, $v:expr) => {{ let to = $to; let x = &mut a[to]; x.mbox[(x.head + x.size) % 16] = $v; x.size += 1;
        if x.size == 1 { q[(rh + rs) % n] = to; rs += 1; } }} }
    let start = Instant::now();
    for _ in 0..t { push!(1 % n, m); }
    let mut live = t;
    while rs > 0 {
        let k = q[rh]; rh = (rh + 1) % n; rs -= 1;
        while a[k].size > 0 {
            let x = &mut a[k];
            let mut v = x.mbox[x.head]; x.head = (x.head + 1) % 16; x.size -= 1;
            let to = x.next;
            if k == 0 { if v == 1 { live -= 1; continue } v -= 1; }
            push!(to, v);
        }
    }
    assert!(live == 0);
    start.elapsed().as_nanos() as f64
}

fn main() {
    let a: Vec<String> = std::env::args().collect();
    let num = |i: usize| a[i].parse::<usize>().unwrap();
    let rt = if a[1] == "multi" { tokio::runtime::Builder::new_multi_thread().build().unwrap() } else { tokio::runtime::Builder::new_current_thread().build().unwrap() };
    if a[1] == "mem" {
        let k = 100_000;
        rt.block_on(async {
            let mut txs = Vec::with_capacity(k);
            ON.store(1, Relaxed);
            for _ in 0..k { let (tx, mut rx) = mpsc::channel::<i64>(16); txs.push(tx); tokio::spawn(async move { rx.recv().await }); }
            tokio::task::yield_now().await;
            for _ in 0..2000 { tokio::task::yield_now().await; }
            println!("tokio: {} bytes per idle task", LIVE.load(Relaxed) / k);
            ON.store(0, Relaxed);
            drop(txs);
        });
        return;
    }
    let (n, t, m) = (num(2), num(3), num(4) as i64);
    let one = |m: i64| if a[1] == "stackless" { stackless(n, t, m) } else { rt.block_on(native(n, t, m)) };
    one(m / 10);
    let mut d: Vec<f64> = (0..7).map(|_| one(m) / (n * t) as f64 / m as f64).collect();
    d.sort_by(|x, y| x.partial_cmp(y).unwrap());
    println!("rust {} N={} T={} M={}: {:.1} ns/hop (min {:.1} max {:.1})", a[1], n, t, m, d[3], d[0], d[6]);
}
