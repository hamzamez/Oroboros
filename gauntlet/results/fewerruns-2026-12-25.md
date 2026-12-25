# Fewer runs for a pass

2026-12-25, on `states`. The book's session read the logs of fifty full checks (`exchange/check-time-2026-12-25.md`), and hamza answered "Fewer runs first": its items A1 and A2.

**A2, the quick rules before anything.** `cmd/check/rulesfirst.go` asked twelve tests that read the sources alone. It asks now too the inventory, five ledgers of `gauntlet/stdlib` (the published counts, the listed modules, the Win32 drafts, the surveys' model, the callbacks' markers), and then the three steps that take seconds: `vet` with `gofmt`, `endings`, `gauntlet`. The first that fails ends the run. The ledgers are not asked again by the tooling step. The shared types' ledger takes minutes, and stays there.

| | what a file `gofmt` would change cost |
|---|---:|
| run 20 | said beside 86 minutes of tests |
| now | 88 s, and nothing else ran |

**A1, a browser that gives no answer.** Read again, the logs say something else than the analysis did. "Chrome ended at 1512, …" is the ordinary line of `TestWhatThrowsSaysSoOfAll`, which starts a Chrome for each thousand declarations. Its four failures were four true findings: `Animation.new`, `GPUQueue.writeTexture`, `XMLHttpRequest.responseXML`, `InputEvent.new`, each throwing what it did not say.
The test is the night's, and ran by day because those branches had edited its harness; its cases are drawn from the code it reads. So nothing is retried there. The one failure in fifty runs that was no finding, `TestPlayerInABrowser` in run 54, waited a fixed 50 ms and was mended in `0c15bd1b`. A Chrome that hangs was asked again already (`chromeOf`); a page that loads and comes to no end is now too, once, and says so.

**Paid and bought.** The check: 25 lines. A run pays the ledgers' minute before the rest starts, and the tooling step no longer does. Bought: a slip of this kind costs a minute and a half in place of a run. How many runs that is a month is not known; between 2 and 14 of the 26 that failed had one.
