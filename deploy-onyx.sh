#!/usr/bin/env bash
# Deploy "The Rusty Flagon" to the Gno.land Onyx testnet and run the demo
# calls (Sign + Tip), then verify via qrender.
#
# Prerequisites:
#   1. Testnet wallet funded via https://faucet.gno.land/ (Onyx Faucet).
#      Address: g1h76jxcxezswu7ecfn09hudmgqzqe6qqrnarn2g
#   2. Binaries built: ~/build/bin/gnokey and ~/build/bin/gnorpc
#      (gnorpc source: tools/gnorpc/main.go — build inside a gnolang/gno
#      checkout: go build -o ~/build/bin/gnorpc ./contribs/gnorpc after
#      copying main.go there, or see README "Toolchain".)
#
# Why not plain `gnokey maketx -broadcast`? gnokey's RPC client uses a
# custom TCP dialer that ignores HTTP(S) proxy env vars, so it cannot
# reach public RPCs from proxied networks. This script signs offline
# with gnokey and broadcasts through gnorpc (proxy-aware HTTP JSON-RPC).
set -euo pipefail

ADDR="g1h76jxcxezswu7ecfn09hudmgqzqe6qqrnarn2g"
PKG="gno.land/r/$ADDR/rustyflagon"
CHAINID="onyx-1"
RPC="${GNORPC_URL:-https://rpc.onyx.testnets.gno.land}"
GNOKEY="$HOME/build/bin/gnokey"
GNORPC="$HOME/build/bin/gnorpc"
KEYHOME="$HOME/workspace/user/gnoland-testnet"
KEYNAME="tavern"
PWFILE="$KEYHOME/key-password.txt"
HERE="$(cd "$(dirname "$0")" && pwd)"
TXDIR="$HERE/txs"

[ -x "$GNOKEY" ] || { echo "missing $GNOKEY"; exit 1; }
[ -x "$GNORPC" ] || { echo "missing $GNORPC"; exit 1; }

echo "== balance =="
"$GNORPC" -rpc "$RPC" balance "$ADDR" | tee /tmp/rustyflagon-balance.txt
if grep -q 'data=""' /tmp/rustyflagon-balance.txt; then
  echo "Wallet has no funds yet. Fund it at https://faucet.gno.land/ (Onyx Faucet, address $ADDR), then re-run."
  exit 1
fi

sign_and_send() {
  local unsigned="$1" label="$2"
  local work="/tmp/rustyflagon-$label.signed.json"
  cp "$unsigned" "$work"
  local acct num seq
  acct="$("$GNORPC" -rpc "$RPC" account "$ADDR")"
  num="$(echo "$acct" | sed -n 's/^account_number=//p')"
  seq="$(echo "$acct" | sed -n 's/^sequence=//p')"
  echo "== $label: signing (account_number=$num sequence=$seq) =="
  printf '%s\n' "$(cat "$PWFILE")" | "$GNOKEY" sign \
    -tx-path "$work" -chainid "$CHAINID" \
    -account-number "$num" -account-sequence "$seq" \
    -insecure-password-stdin -home "$KEYHOME" "$KEYNAME"
  echo "== $label: simulate =="
  "$GNORPC" -rpc "$RPC" simulate "$work"
  echo "== $label: broadcast =="
  "$GNORPC" -rpc "$RPC" broadcast "$work" | tee "/tmp/rustyflagon-$label.broadcast.json"
  if grep -q '"Error": {' "/tmp/rustyflagon-$label.broadcast.json"; then
    echo "$label broadcast reported an error — see output above."
    exit 1
  fi
}

sign_and_send "$TXDIR/addpkg.unsigned.json" "addpkg"
echo "== waiting 15s for package enablement =="
sleep 15

sign_and_send "$TXDIR/sign.unsigned.json" "sign"
sign_and_send "$TXDIR/tip.unsigned.json" "tip"

echo "== verify render =="
"$GNORPC" -rpc "$RPC" qrender "$PKG"
echo
echo "Live at: https://onyx.testnets.gno.land/r/$ADDR/rustyflagon"
