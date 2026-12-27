// begin by hand (../begin.oro). FORM: mailbox, an async function each that waits its turn and sends its answer; all, an async function each and Promise.all.
import { Mailbox, run } from "./mailbox.mjs";

const answer = (k) => (k * 48271 + 11) % (2 ** 31 - 1);

// begun, and run when who began it waits, as a process is
async function one(k, to) {
	await null;
	to.send(answer(k));
}

async function mailbox(n) {
	const me = new Mailbox();
	let sum = 0;
	for (let i = 0; i < n; i += 1000) {
		const to = Math.min(i + 1000, n);
		for (let k = i; k < to; k++) one(k, me);
		for (let k = i; k < to; k++) sum = (sum + await me.receive()) % 1000003;
	}
	return sum;
}

async function all(n) {
	let sum = 0;
	for (let i = 0; i < n; i += 1000) {
		const begun = [];
		for (let k = i; k < Math.min(i + 1000, n); k++) begun.push((async () => answer(k))());
		for (const y of await Promise.all(begun)) sum = (sum + y) % 1000003;
	}
	return sum;
}

await run({ mailbox, all });
