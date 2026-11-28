# Demo Video Script — The Rusty Flagon (≈2 minutes)

Goal: prove the realm is live on the Onyx testnet, works end-to-end, and is
readable source. Record the screen; terminal font large; no cuts inside a
single action.

## Shot list

1. **Hook (0:00–0:15)** — Browser on the gnoweb board:
   `https://onyx.testnets.gno.land/r/g1h76jxcxezswu7ecfn09hudmgqzqe6qqrnarn2g/rustyflagon`
   Narration: "This is The Rusty Flagon — an on-chain tavern guestbook and
   tip jar on Gno.land. The board you're looking at is rendered by the
   realm itself."

2. **Source is the contract (0:15–0:35)** — Click through to the package
   source on gnoweb. Scroll `rustyflagon.gno` briefly.
   Narration: "On Gno.land the source is the contract. Sign writes to the
   guestbook; Tip forwards ugnot to the keeper in the same transaction —
   the realm never custodies tips."

3. **Tests (0:35–0:55)** — Terminal: `cd rustyflagon && gno test -v`.
   Show 7/7 PASS.
   Narration: "Seven unit tests cover signing, tip forwarding, leaderboard,
   and render escaping."

4. **Sign live (0:55–1:20)** — Terminal: run the `Sign` call (see README),
   wait for OK + tx hash, refresh the board. New guest appears with block
   height.
   Narration: "Signing the book is one call. It lands on-chain and the
   board updates."

5. **Tip live (1:20–1:45)** — Terminal: run the `Tip` call with
   `-send 2500000ugnot`. Show OK, refresh board: tip ledger + top-tippers
   updated, total shows 2.5 GNOT. Optionally show keeper balance query
   increased and realm balance is 0.
   Narration: "A 2.5 GNOT tip goes straight to the keeper. The realm's own
   balance stays zero — it only keeps the ledger."

6. **Close (1:45–2:00)** — Back to the board.
   Narration: "The Rusty Flagon: guestbook, tip jar, leaderboard — one
   readable realm on the Onyx testnet. Code and deploy scripts are in the
   repo."

## Notes

- If recording before Onyx funding lands, the same flow works against
  `gnodev local` (board at http://127.0.0.1:8888) — but the submitted
  video should use the live Onyx board.
- Keep the tx hashes visible on screen; they are the receipts.
