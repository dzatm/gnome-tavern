# DoraHacks BUIDL Draft — Gnome Tavern Hackathon

> Draft only. Submission is done by the project owner on DoraHacks.

## Project name

The Rusty Flagon

## One-liner

An on-chain tavern guestbook and tip jar on Gno.land: sign the book, tip
the keeper, and it all stays on a public ledger rendered by gnoweb.

## Description

The Rusty Flagon is a single Gno realm (package path
`gno.land/r/g1h76jxcxezswu7ecfn09hudmgqzqe6qqrnarn2g/rustyflagon`) deployed
on the Onyx testnet. It does two things well:

1. **Guestbook** — anyone can call `Sign(name, message)` to leave an
   append-only entry with their address and the block height. Input is
   length-capped and escaped at render time.
2. **Tip jar** — anyone can call `Tip(note)` with ugnot attached
   (`-send`). The tip is forwarded to the keeper in the same transaction;
   the realm never custodies funds. Every tip is recorded in a public
   ledger with per-address totals and a top-5 leaderboard.

The realm's `Render` draws the tavern board — latest guests, top tippers,
recent tips — directly on gnoweb, so the whole product is usable from a
browser with no frontend to host.

Payment safety follows current Gno guidance: `Tip` requires a direct user
call (`IsUserCall`) paired with the OriginSend amount check, and moves
coins with a `BankerTypeOriginSend` banker whose authority is exactly the
message envelope. A keeper-only `Sweep` recovers coins sent to the realm
outside `Tip`. The realm has zero external dependencies.

## Why

Gno.land's pitch is readable, verifiable source as the contract itself. The
Rusty Flagon is a deliberately small, complete example of that: payments,
events, state, rendering, and tests in one file a newcomer can read in one
sitting — plus the tooling story below.

## Tooling note

`gnokey`'s RPC client ignores HTTP(S) proxy environment variables, so it
cannot reach public RPCs from proxied networks. The repo includes
`gnorpc`, a minimal proxy-aware JSON-RPC helper (account, balance,
qrender, simulate, broadcast) built on the official tm2 amino/std
libraries, plus a one-command deploy script that signs offline with
gnokey and broadcasts through gnorpc.

## Links

- Testnet board (Onyx): https://onyx.testnets.gno.land/r/g1h76jxcxezswu7ecfn09hudmgqzqe6qqrnarn2g/rustyflagon
- Code: <GitHub repo URL — filled at submission>
- Demo video: <filled at submission>

## Team

Solo builder.

## Category / notes

Realm dApp on Onyx testnet. Built during the hackathon window; 7 unit
tests (`gno test`) cover signing, tip forwarding, leaderboard, and render
escaping.
