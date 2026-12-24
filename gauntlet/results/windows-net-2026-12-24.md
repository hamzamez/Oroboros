# Win32's network, cryptography and security, 2026-12-24

The second round on the drafts of `targets/win32`, by programs first: what a person would write with winsock2, ws2tcpip, iphlpapi, icmpapi, wininet, bcrypt, wincrypt and securitybaseapi, what they needed said
that the headers do not say, and what they could not say.

## Programs

Each is in `examples/win`, has a test `cmd/build/win_NAME_test.go`, and is built and run for `windows` and `windows32`. All their integer operations are proven, and all their loops but one, the fold of a store, whose end
is the host's.

| program | what it does | compared with |
|---|---|---|
| `vault` | seals a file under a password and opens it: PBKDF2, AES-256-CBC, HMAC-SHA256 (bcrypt) | Go's crypto, both ways, with another password and with a byte changed |
| `roots` | the certificates the machine trusts, their SHA-256 and names (wincrypt) | Go's syscall and crypto/x509, in the store's order |
| `web` | gets a page over a socket, or serves one file once (winsock2, ws2tcpip) | Go's net/http, server and client, at 127.0.0.1 and ::1 |
| `network` | the machine's IPv4 addresses, and what listens and by which process (iphlpapi) | Go's net.Interfaces, and a listener of the test's |
| `ping` | four echoes to an address (icmpapi) | what was sent, to 127.0.0.1 alone |
| `link` | where a page's link goes (wininet, nothing asked for) | Go's net/url |
| `acl` | an access list made in memory (securitybaseapi) | winnt.h's layout, written by Go |

No program goes to an address but this machine's own, and none changes anything outside the test's folder. WinINet takes the empty link for the page's directory; RFC 3986 and Go take it for the page.

## Said

- `prose_net.tsv`, 47 claims, each by its page: 33 of a parameter's SAL, 14 `back`. No `niche` or `notnull` was found wanting: the rest of these headers fail by NULL or by a status.
- By hand: `securitybaseapi`, 15 functions over SIDs and access lists; `wincrypt`, a certificate's context as a kind, and `certificates`, the fold of a store; `bcrypt`, 71 algorithm handles, the header's macros;
  `ws2def`, 28 constants; `iprtrmib`, 12.
- What each header is and is not, above its drafts: bcrypt, wincrypt, winsock2, ws2def, ws2tcpip, iphlpapi, iprtrmib, icmpapi, wininet, winhttp, ncrypt, wtsapi32, wintrust, windns, securitybaseapi.

**A table that says its own length.** A SID and an ACL each say in their first bytes how long they are, and the host reads as far as they say. The header has an opaque address for the one, and for the other a
record of the first eight bytes, and the draft believed it: `AddAce` on that record wrote past it. The domain is a formula over the table, and the language says it and decides it, by a constant table or by a guard:

    pub fn GetLengthSid(pSid ∈ Array(0..255)) (r ∈ minwindef.DWORD)
            where 8 <= len(pSid) && pSid[1] <= 15 && 8 + 4 * pSid[1] <= len(pSid) ensure … && r == 8 + 4 * pSid[1]

**Of `back`.** The pages of bcrypt, of inet_pton and of WinINet do not say in so many words that what a call read is not read again. The claim rests, and its row says so, on what they do say: what the host keeps where it keeps
something, and that the result is whole when the call answers. `connect`, `bind` and `sendto` are left without it, their pages being silent.

## Drafts that were wrong

Each let a program that is accepted write or read memory that is not its own.

1. **A table lent for a call that the host keeps**: `BCryptCreateHash`, `BCryptGenerateSymmetricKey`, `BCryptDuplicateHash`, `BCryptDuplicateKey`, `BCryptCreateMultiHash` keep their object until it is destroyed. The emitted
   code gave the table back right after the call. Mended here by claims: NULL and 0, where the host makes the object.
2. **A table written after the call has answered**: `IcmpSendEcho2` and its Ex with an event, mended by claims. `WSAAsyncGetHostByName`, `GetHostByAddr`, `GetServByName`, `GetProtoByName`, `GetProtoByNumber` write their table
   when a message comes; no claim says that, so they are still drafted, and winsock2's comment warns. The generator should leave them out.
3. **An array drafted as one record**: `WSAPoll(fdArray, fds)`, whose header says one. Left out now by its claim.
4. **A record that is a table's first bytes**: ACL, in securitybaseapi (mended by hand). It is still so in `aclapi`'s Set… functions
   (SetNamedSecurityInfoA_pDacl and the others of its kind), `ntsecapi.AuditSetGlobalSaclA_Acl` and `fwpmu`'s and `fwpsu`'s SetSecurityInfo: the host reads past the record. They change the system, so no program here calls them; the generator should give ACL, and any record that is the head of a longer one, as bytes or leave it out.
5. **A string and its length, two arguments not tied**: `HttpAddRequestHeadersA`, mended by a claim.

## Walls

- **An optional table has no NULL** (`_In_reads_bytes_opt_`, `_Out_writes_bytes_opt_`): an empty table is an address, and bcrypt refuses it: a one-shot plain `BCryptHash` answers 0xC000000D. A form `F_null` for a table, as a
  string's, would do. It stops hashing without a key in one call, and HMAC in pieces.
- **A SOCKET is a number and its failure all ones**, of the target's word: no constant is that on both. As a kind with `niche -1` it would be asked for; the drafts' signature test has it an integer.
- **An enumeration that frees what it is given** cannot be a public declaration: `where pPrev ↦ _` is refused at `'none` ("it is what #null:windows/wincrypt:PCCERT-CONTEXT answers, which does not say it gives it"). A fold in the library is sound and enough here; `CertFindCertificateInStore` is still the program's to misuse.
- The known ones, and what they stop: UTF-16 text, all of WinHTTP and the kept keys of ncrypt; addresses in what is answered, `getaddrinfo`, `DnsQuery_A`, `GetAdaptersAddresses`, sddl.h whole, `lm*` whole, WTS's enumerations.

## Faults of the compiler

All refuse a right program; none was found to answer wrongly.

1. **A segment given to a declaration that has an `Option`.** `BCryptEncrypt(h, b[0:16], 'none, v, o, 0)`: "an integer literal is read as a table or called, and it is Int"; and where the answer is an `Option`, its tag is lost:
   `case h {…}`: "a `case` reads a variant's tag and its payload, and h is `windows/bcrypt`.BCRYPT_KEY_HANDLE, which is no variant". `restricted()` in `emit/segment.go` moves the positions of InStructs, ByValue, Outs and InPlace by the two arguments a segment adds, and
   not those of `OptArgs`. `vault` copies its segments for it.
2. **A cell given to a declaration that has an `Option`.** With `var b := array { 0 : i ∈ 0..67 }` and `var n := 68`, `CreateWellKnownSid(1, 'none, b, n)`: "requires cbSid <= len(pSid), which does not follow here; false at: cbSid = 69".
   `GetIpAddrTable(b, n, 1)`, which has none, is accepted. The definition made for an `Option` (`emit/retract.go`) takes the cell as a parameter, and what is known of it seems to be lost there. It stops every
   function with an optional argument and a length in and out.
3. **A guard by a definition, after `||`.** On `windows`:

       fn whole(a ∈ Array(0..255)) { len(a) >= 8 && a[2] <= len(a) }

       export fn f(n ∈ 0..75, a ∈ Array(0..255)) (r ∈ 0..1) { if n == 0 || !whole(a) { 0 } else { 1 } }

   "f: IR_P does not verify: W6: π %27 states (len %1) ge %23, which its arm's guard %4 = false does not imply (Theorem E)". Written out in place of `whole(a)` it is accepted, and so it is on Go and in the browser.

## Of the generator and the survey

- The evidence of ws2def, iprtrmib, tcpmib and ipmib has no constant and no member of an enum, so AF_INET and SOCK_STREAM were nowhere; ws2def's and iprtrmib's are by hand now. Other headers of `shared/` have theirs; why these do not was not looked for.
- `gauntlet/stdlib/win32.go` gives bcrypt's functions no library (bcrypt.dll and ncrypt.dll both have them) and has no module of winsock2, ws2tcpip, wininet or lmaccess, so a declaration by hand in any of them fails its test. It could read `dlls.txt`.
- `WTSOpenServerA` is drafted to fail by NULL; its page names no value.

## Not done

The headers of the network's management (`lm*`), of the directory (winldap, dsgetdc, ntdsapi), of remote access and routing (ras, mprapi, rtmv2, dhcpsapi, traffic, qos2), wlanapi, winber, fwpmu, authz, sspi, schannel, ntsecapi and wincred have no comment, claim or program.
Their drafts stand as they were. No program uses HTTP's server (http.h), DNS or terminal services.

## Paid and bought

Seven programs and seven tests, about 80 s in all, each run by itself; no line of the compiler. Compile time was not measured but for `vault`, 4.3 s. No emission was compared: `cmd/check` was not run.

Passed on the last commit's tree: the seven programs' tests, `TestWin32sDraftsAreTheirEvidences`, `TestWin32DeclarationsAreTheirPrototypes`, `TestWin32sDraftsAreClangs`.
