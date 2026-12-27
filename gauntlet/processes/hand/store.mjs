// store by hand (../store.oro), a hundred that ask. FORM: mailbox, async functions, one of which has the Map; calls, the Map asked by a hundred in turn.
import { Mailbox, run } from "./mailbox.mjs";

class Counts {
	#m = new Map();
	count(key) {
		const v = ((this.#m.get(key) ?? 0) + 1) % 1000003;
		this.#m.set(key, v);
		return v;
	}
}

async function store(me) {
	const counts = new Counts();
	for (;;) {
		const m = await me.receive();
		if (m === null) return;
		m.from.send(counts.count(m.key));
	}
}

async function client(c, n, s, main) {
	const me = new Mailbox();
	let r = c + 1, sum = 0;
	for (let i = 0; i < n; i++) {
		r = r * 48271 % (2 ** 31 - 1);
		s.send({ key: r % 50000 * 40009, from: me });
		sum = (sum + await me.receive()) % 1000003;
	}
	main.send(sum);
}

async function mailbox(n) {
	const s = new Mailbox(), me = new Mailbox();
	store(s);
	for (let c = 0; c < 100; c++) client(c, Math.floor(n / 100), s, me);
	let sum = 0;
	for (let c = 0; c < 100; c++) sum = (sum + await me.receive()) % 1000003;
	s.send(null);
	return sum;
}

function calls(n) {
	const counts = new Counts();
	const r = Array.from({ length: 100 }, (_, c) => c + 1);
	let sum = 0;
	for (let i = 0; i < Math.floor(n / 100); i++)
		for (let c = 0; c < 100; c++) {
			r[c] = r[c] * 48271 % (2 ** 31 - 1);
			sum = (sum + counts.count(r[c] % 50000 * 40009)) % 1000003;
		}
	return sum;
}

await run({ mailbox, calls });
