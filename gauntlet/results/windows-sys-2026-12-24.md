# Win32's files, processes, registry and services, 2026-12-24

The second round on the drafts of `targets/win32`, by programs first: what a person would write with fileapi, winbase, processthreadsapi, jobapi2, namedpipeapi, tlhelp32, psapi, winreg, winver and their
neighbours, what they needed said that the headers do not say, and what they could not say.

## Programs

Each is in `examples/win`, has a test `cmd/build/win_NAME_test.go`, and is built and run for `windows` and `windows32`. All their integer operations are proven.

| program | what it does | compared with |
|---|---|---|
| `mirror` | a directory copied with its bytes, attributes and times | Go's reading of both |
| `changes` | what changes in a directory, as it changes | what the test did there |
| `timed` | runs a command in a job: its status, processor time, processes and most memory | Go's account of a like run, and what the command took |
| `family` | a process and those it started, with their memory | processes the test started |
| `numbered` | a command's output through a pipe, its lines numbered | the same command's output |
| `version` | the version written in a file | version.dll's VerQueryValueW, by syscall |
| `edition` | Windows' version values, read out of the registry | Go's syscall |
| `rights` | whether this process's token is elevated, its type and session | Go's syscall |
| `drives` | the drives, their kinds, file systems, sizes and free space | kernel32 by syscall, in UTF-16 |
| `volumes` | the volumes by their own names | the same |
| `explain` | what Windows says of an error's number | Go's `syscall.Errno` |

None changes anything outside the test's folder; none writes the registry, a service or a setting. `mirror`, run by hand, writes where it is told.

## Said

- `prose_sys.tsv`, 40 claims: 36 `back`, 2 `notnull` (GetCurrentProcess, GetCurrentThread), 2 `sal` (RegQueryValueExA's count, K32GetModuleFileNameExA's buffer). fileapi 11, winbase 12, winreg 6, processthreadsapi 2, the rest 1 or 2 each.
- **What `back` rests on.** 33 of the 36 pages say what the text or the bytes are for and that the answer tells whether it was done; they say nothing of the memory afterwards. Three say more: FilterSendMessage is synchronous,
  CallNamedPipeA closes the pipe before it answers, WritePrivateProfileStructA copies the bytes. Without `back` a C string made for the call is never freed. Where a page gives a reason to doubt it is not claimed: UpdateProcThreadAttribute, whose
  value must last; TransactNamedPipe and DeviceIoControl, whose work may go on where the handle was opened overlapped; and SetEnvironmentVariableA, CreateProcessA, OutputDebugStringA, PdhAddEnglishCounterA and UpdateResourceA, unsure.
- By hand: a count is at most the table it was written in (ReadDirectoryChangesW, PeekNamedPipe, GetModuleFileNameA, FormatMessageA_system); GetFullPathNameA; SetFileTime with one time or three; SetFilePointerEx with the new position;
  GetFileAttributesExA, K32GetProcessMemoryInfo and a job's accounting and limits with their records; the registry's six roots, which are casts and no constants.
- Kinds of their own: a search of files (FindFirstFileExA and FindFirstFileTransactedA answer FindClose's, and are the target's own; `fileapi.searchBasic` is the fold by the first), a search of volumes, an event-log object, and a
  performance query, counter and log. CreateToolhelp32Snapshot's is a HANDLE: its page closes it with CloseHandle.
- What each header is and is not, above its drafts: winreg, jobapi2, psapi, namedpipeapi, processthreadsapi, tlhelp32, winver, winsvc, winevt, pdh, restartmanager, debugapi, timezoneapi, ktmw32, virtdisk.

## Found in the compiler

1. **A wrong answer, on every target**: a loop over a buffer a host call has written was run while compiling, on the buffer's zeros (`ir/closed.go`). It is mended on the coordinator's branch. Until that is here,
   `TestTheDrivesAreTheKernels` and `TestTheVolumesAreTheKernels` fail; with `ORO_CLOSED_LOOPS=0` all eleven pass.
2. **A gift is not seen where the call also writes a table it is lent.** With `ensure r ↦ _` on FindFirstVolumeA and `where h ↦ _` on FindVolumeClose, a right program is refused, "which does not say it gives it". The same call without the
   table is accepted. So FindVolumeClose does not say yet that it takes its handle.
3. A guard on `b[i]` is not known of a second reading of `b[i]` in the arithmetic; naming the byte is accepted.
4. `if n <= len(b) && utf8_valid(b[0:n]) { str.text(b[0:n]) }` is refused; the same as a `case` with `n > len(b)` first is accepted.
5. `array { 0 : _ ∈ 0..2*len(b)+3 }`, b a segment, is refused, "below 0": a segment's length is not known to be natural.
6. The manifest names no Windows (`supportedOS`), so Windows tells our programs 6.2 where 10.0 is written.

## Found in the checks and the drafts

- **No test asks clang of a record a person declares.** With two fields of `JOBOBJECT_BASIC_ACCOUNTING_INFORMATION` exchanged, `TestWin32sDraftsAreClangs` passes. This step's five records were checked against clang by a script, on both triples; it is not kept.
- WaitOnAddress is drafted from `vertdll`, which is no ordinary process's; its page names `API-MS-Win-Core-Synch-l1-2-0.dll`.
- InitializeCriticalSection and its two like it answer a copy of an object that may not be moved or copied. InitOnceComplete takes any block, where `synchapi` by hand takes only Windows' own.
- K32GetModuleInformation and K32GetPerformanceInfo ask the program for the record's size.
- By hand, GetStdHandle always answers a handle, where Windows may have none.
- `cmd/build/winhandle_test.go` line 24 must read `p = processthreadsapi.GetCurrentProcess()`, now that it always answers.

## Could not be said

Walls known before, by what they stop here: UTF-16 text (the event logs, the restart manager's sessions, the time zones); a table of handles (EvtNext); an address inside the program's own block (VerQueryValueA); an address answered
(MapViewOfFile, VirtualAllocEx, CreateEnvironmentBlock, PowerGetActiveScheme); a callback the host keeps (RegisterWaitForSingleObject, CreateTimerQueueTimer, a service's own functions).

## Not done

- Functions whose header has no SAL: clfsw32, clfsmgmtw32, ktmw32, winternl, evcoll and imagehlp whole; Heap32ListFirst and its three, whose pages do not say what is read back; LogonUserA, OpenEncryptedFileRawA.
- `ensure` on the counts of psapi (K32EnumProcesses, K32GetModuleBaseNameA, K32GetProcessImageFileNameA), though their pages say it.
- The mount points' search, still a HANDLE. `back` for the headers a program meets last.
- Headers with no comment: evntrace, evntprov, tdh, powrprof, userenv, fltuser, projectedfslib, clfsw32, werapi, the thread pool's, and the small ones.

## Paid and bought

Eleven programs, 622 lines, 7 to 24 KB each. No compiler line. The language's meaning is unchanged. What other programs emit was not compared: the check was not run. A first build of `numbered` in a test takes about 40 s on the busy machine,
11 to 16 s before, most of it, it seems, the integers of any size its `decimal` may need; the others are 2 to 10 s for the two targets. What `back` saves in memory was seen in the emitted text, one HeapFree a call, and not measured in a run.
