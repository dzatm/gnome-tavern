# The Rusty Flagon

An on-chain tavern guestbook and tip jar for [Gno.land](https://gno.land) — a
small, complete realm you can read end-to-end in one sitting.

Anyone can **sign the guestbook** with a name and a short message, and anyone
can **tip the tavern keeper** in ugnot. Tips are forwarded to the keeper in
the same transaction (the realm never custodies them), and every signature
and tip is recorded in a public, append-only ledger that gnoweb renders as
the tavern board: latest guests, top tippers, recent tips.

- **Package path:** `gno.land/r/g1h76jxcxezswu7ecfn09hudmgqzqe6qqrnarn2g/rustyflagon`
- **Chain:** Onyx testnet (`onyx-1`)
- **Board (gnoweb):** https://onyx.testnets.gno.land/r/g1h76jxcxezswu7ecfn09hudmgqzqe6qqrnarn2g/rustyflagon
- **Keeper (deployer):** `g1h76jxcxezswu7ecfn09hudmgqzqe6qqrnarn2g`

## Functions

| Function | What it does |
| --- | --- |
| `Sign(name, message)` | Append-only guestbook entry (name ≤ 40 chars, message ≤ 140). Records signer + block height, emits `GuestSigned`. |
| `Tip(note)` *(payable, `-send <amount>ugnot`)* | Forwards the attached ugnot to the keeper immediately, records the tip, updates per-address totals and the top-5 leaderboard, emits `TipReceived`. |
| `Sweep()` | Keeper-only: sends ugnot that reached the realm outside `Tip` (e.g. a plain bank send) to the keeper. |
| `GuestCount` / `TipCount` / `TotalTips` / `TippedBy` / `RealmBalance` / `RealmAddress` | Read API for `vm/qeval`. |
| `Render(path)` | The tavern board as markdown. User input is escaped locally (zero external dependencies). |

## Payment safety

`Tip` follows the current Gno guidance for payable realms:

- It requires a **direct user call** (`cur.Previous().IsUserCall()`) paired
  with the **OriginSend amount check**. OriginSend describes the coins
  attached to the original transaction; only with a pure EOA caller are
  those coins guaranteed to have landed at this realm.
- The forward uses a **`BankerTypeOriginSend`** banker, whose authority is
  exactly this message's envelope — the realm cannot spend pre-existing
  balances through `Tip`, and if the send fails the whole call rolls back
  and nothing is recorded.
- Caller identity always comes from `cur.Previous()`; validation lives in
  pure helpers (`cleanSignInput`, `cleanNote`, `tipAmount`) so it is
  unit-testable (panics in crossing calls are not recoverable in the GnoVM).

## Tests

```sh
cd rustyflagon
gno test -v
```

7 tests cover signing, input validation, tip forwarding (keeper receives,
realm balance stays 0, totals + leaderboard), render escaping, and amount
formatting.

## Run it locally (gnodev)

```sh
gnodev local rustyflagon
# board: http://127.0.0.1:8888
```

Then, in another terminal:

```sh
gnokey maketx call \
  -pkgpath "gno.land/r/g1h76jxcxezswu7ecfn09hudmgqzqe6qqrnarn2g/rustyflagon" \
  -func Sign -args "YourName" -args "Great ale!" \
  -gas-fee 1000000ugnot -gas-wanted 3000000 \
  -chainid dev -remote 127.0.0.1:26657 <key>

gnokey maketx call \
  -pkgpath "gno.land/r/g1h76jxcxezswu7ecfn09hudmgqzqe6qqrnarn2g/rustyflagon" \
  -func Tip -args "for the house" -send 2500000ugnot \
  -gas-fee 1000000ugnot -gas-wanted 6000000 \
  -chainid dev -remote 127.0.0.1:26657 <key>
```

## Deploy to Onyx testnet

1. Fund the deployer address at https://faucet.gno.land/ (Onyx Faucet).
2. Run `./deploy-onyx.sh`.

The script signs transactions offline with `gnokey` and broadcasts them
through `gnorpc` (`tools/gnorpc/main.go`), a minimal proxy-aware JSON-RPC
client. This exists because gnokey's RPC client uses a custom TCP dialer
that ignores HTTP(S) proxy environment variables, so it cannot reach
public RPCs from proxied networks. `gnorpc` provides `account`,
`balance`, `query`, `qrender`, `simulate`, and `broadcast` subcommands.

## Toolchain

Built and tested with Go 1.25.9 against `gnolang/gno` **v1.8.0**:

```sh
git clone --depth 1 --branch v1.8.0 https://github.com/gnolang/gno
cd gno
go build -o ~/build/bin/gno    ./gno.land/cmd/gno
go build -o ~/build/bin/gnokey ./gno.land/cmd/gnokey
go build -o ~/build/bin/gnodev ./contribs/gnodev
# gnorpc: copy tools/gnorpc/main.go to contribs/gnorpc/main.go, then:
go build -o ~/build/bin/gnorpc ./contribs/gnorpc
```

## License

MIT
