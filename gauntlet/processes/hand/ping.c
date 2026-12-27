// ping by hand (../ping.oro). FORM: queue, two steps on one thread's queue; calls, a function called; threads, two, a lock and a condition each way.
#include "queue.h"
#define WIN32_LEAN_AND_MEAN
#include <windows.h>

#define P 2147483647

static int64_t queue(int64_t n) {
	enum { MAIN, SERVER };
	int64_t i = 0, x = 1, c = 0;
	if (i < n) send(SERVER, MAIN, x, 0);
	while (head != tail) {
		msg m = next();
		switch (m.to) {
		case SERVER:
			send(m.from, SERVER, (m.x * 48271 + c) % P, 0);
			c = (c + 1) % 1000;
			break;
		case MAIN:
			x = m.x;
			if (++i < n) send(SERVER, MAIN, x, 0);
			break;
		}
	}
	return x;
}

static __declspec(noinline) int64_t ask(int64_t *c, int64_t x) {
	int64_t y = (x * 48271 + *c) % P;
	*c = (*c + 1) % 1000;
	return y;
}
static int64_t calls(int64_t n) {
	int64_t c = 0, x = 1;
	for (int64_t i = 0; i < n; i++) x = ask(&c, x);
	return x;
}

typedef struct { SRWLOCK lock; CONDITION_VARIABLE full; int there; int64_t x; } box;
static void put(box *b, int64_t x) {
	AcquireSRWLockExclusive(&b->lock);
	b->x = x;
	b->there = 1;
	ReleaseSRWLockExclusive(&b->lock);
	WakeConditionVariable(&b->full);
}
static int64_t take(box *b) {
	AcquireSRWLockExclusive(&b->lock);
	while (!b->there) SleepConditionVariableSRW(&b->full, &b->lock, INFINITE, 0);
	b->there = 0;
	int64_t x = b->x;
	ReleaseSRWLockExclusive(&b->lock);
	return x;
}
static box to_server, to_main;
static DWORD WINAPI server(void *_) {
	(void)_;
	int64_t c = 0;
	for (int64_t x; (x = take(&to_server)) >= 0;) put(&to_main, ask(&c, x));
	return 0;
}
static int64_t threads(int64_t n) {
	HANDLE s = CreateThread(0, 0, server, 0, 0, 0);
	if (!s) abort();
	int64_t x = 1;
	for (int64_t i = 0; i < n; i++) {
		put(&to_server, x);
		x = take(&to_main);
	}
	put(&to_server, -1);
	WaitForSingleObject(s, INFINITE);
	CloseHandle(s);
	return x;
}

int main(int argc, char **argv) { return run((form[]){{"queue", queue}, {"calls", calls}, {"threads", threads}, {0}}, argc, argv); }
