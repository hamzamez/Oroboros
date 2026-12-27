// pool by hand (../pool.oro), eight workers. FORM: mailbox, async functions given a piece each; calls, a loop, since a page has one thread and none of the work waits.
import { Mailbox, run } from "./mailbox.mjs";

function work(k) {
	let x = k + 1;
	for (let i = 0; i < 50; i++) x = x * 48271 % (2 ** 31 - 1);
	return x;
}

async function worker(boss) {
	const me = new Mailbox();
	boss.send({ x: -1, from: me });
	for (;;) {
		const k = await me.receive();
		if (k < 0) return;
		boss.send({ x: work(k), from: me });
	}
}

async function mailbox(n) {
	const me = new Mailbox();
	for (let i = 0; i < 8; i++) worker(me);
	let given = 0, done = 0, sum = 0;
	while (done < n) {
		const { x, from } = await me.receive();
		if (x >= 0) {
			sum = (sum + x) % 1000003;
			done++;
		}
		from.send(given < n ? given++ : -1);
	}
	return sum;
}

function calls(n) {
	let sum = 0;
	for (let k = 0; k < n; k++) sum = (sum + work(k)) % 1000003;
	return sum;
}

await run({ mailbox, calls });
