// gnorpc is a minimal proxy-aware JSON-RPC client for Gno.land nodes.
//
// gnokey's tm2 RPC client uses a custom TCP dialer that ignores HTTP(S)
// proxy environment variables, so it cannot reach public RPCs from
// networks where all egress must go through an HTTP proxy. This helper
// fills the gap for the two operations that need the network:
//
//	gnorpc account <g1addr>        account number + sequence (for signing)
//	gnorpc balance <g1addr>        bank balances
//	gnorpc query <path> [data]     raw abci_query (data as plain string)
//	gnorpc qrender <pkgpath>       vm/qrender of a realm
//	gnorpc simulate <tx.json>      simulate a signed tx (amino JSON file)
//	gnorpc broadcast <tx.json>     broadcast_tx_commit a signed tx
//
// Tx files are the Amino JSON documents produced by `gnokey maketx
// -broadcast=false` + `gnokey sign`. RPC URL: -rpc flag or GNORPC_URL env
// (default https://rpc.onyx.testnets.gno.land).
package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/gnolang/gno/tm2/pkg/amino"
	abci "github.com/gnolang/gno/tm2/pkg/bft/abci/types"
	"github.com/gnolang/gno/tm2/pkg/std"

	// Register gno.land VM message types (vm.m_call, vm.m_addpkg, ...)
	// with the global amino codec.
	_ "github.com/gnolang/gno/gno.land/pkg/sdk/vm"
)

var rpcURL = flag.String("rpc", envOr("GNORPC_URL", "https://rpc.onyx.testnets.gno.land"), "RPC base URL")

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func main() {
	flag.Parse()
	args := flag.Args()
	if len(args) < 1 {
		usage()
		os.Exit(2)
	}
	var err error
	switch args[0] {
	case "account":
		err = cmdAccount(args[1:])
	case "balance":
		err = cmdQuery("bank/balances/" + arg(args, 1))
	case "query":
		err = cmdQueryPath(args[1:])
	case "qrender":
		err = cmdQRender(args[1:])
	case "simulate":
		err = cmdSimulate(args[1:])
	case "broadcast":
		err = cmdBroadcast(args[1:])
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gnorpc:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: gnorpc [-rpc URL] <account|balance|query|qrender|simulate|broadcast> ...")
}

func arg(args []string, i int) string {
	if len(args) <= i {
		fmt.Fprintln(os.Stderr, "missing argument")
		os.Exit(2)
	}
	return args[i]
}

// --- JSON-RPC plumbing ---

type rpcResponse struct {
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    string `json:"data"`
	} `json:"error"`
}

func callRPC(method string, params any) (json.RawMessage, error) {
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      "1",
		"method":  method,
		"params":  params,
	})
	if err != nil {
		return nil, err
	}
	client := &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment}}
	resp, err := client.Post(*rpcURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var rr rpcResponse
	if err := json.Unmarshal(raw, &rr); err != nil {
		return nil, fmt.Errorf("bad RPC response (%s): %w", resp.Status, err)
	}
	if rr.Error != nil {
		return nil, fmt.Errorf("RPC error %d: %s %s", rr.Error.Code, rr.Error.Message, rr.Error.Data)
	}
	return rr.Result, nil
}

type abciQueryResult struct {
	Response struct {
		ResponseBase struct {
			Error json.RawMessage `json:"Error"`
			Data  string          `json:"Data"` // base64
			Log   string          `json:"Log"`
			Info  string          `json:"Info"`
		} `json:"ResponseBase"`
		Value string `json:"Value"` // base64
	} `json:"response"`
}

func (qr *abciQueryResult) failed() bool {
	return len(qr.Response.ResponseBase.Error) > 0 && string(qr.Response.ResponseBase.Error) != "null"
}

func (qr *abciQueryResult) data() []byte  { return decodeB64(qr.Response.ResponseBase.Data) }
func (qr *abciQueryResult) value() []byte { return decodeB64(qr.Response.Value) }

func abciQuery(path string, data []byte) (*abciQueryResult, error) {
	res, err := callRPC("abci_query", map[string]any{
		"path":  path,
		"data":  base64.StdEncoding.EncodeToString(data),
		"prove": false,
	})
	if err != nil {
		return nil, err
	}
	var qr abciQueryResult
	if err := json.Unmarshal(res, &qr); err != nil {
		return nil, err
	}
	return &qr, nil
}

func decodeB64(s string) []byte {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil
	}
	return b
}

// --- commands ---

func cmdAccount(args []string) error {
	addr := arg(args, 0)
	qr, err := abciQuery("auth/accounts/"+addr, nil)
	if err != nil {
		return err
	}
	if qr.failed() {
		return fmt.Errorf("query failed error=%s log=%s", qr.Response.ResponseBase.Error, qr.Response.ResponseBase.Log)
	}
	data := qr.data()
	if len(data) == 0 {
		return fmt.Errorf("account not found (no data): %s", addr)
	}
	var qret struct {
		BaseAccount std.BaseAccount
		Attributes  uint64 `json:"attributes"`
	}
	if err := amino.UnmarshalJSON(data, &qret); err != nil {
		return fmt.Errorf("unmarshal account: %w", err)
	}
	fmt.Printf("account_number=%d\nsequence=%d\n", qret.BaseAccount.AccountNumber, qret.BaseAccount.Sequence)
	return nil
}

func cmdQuery(path string) error {
	qr, err := abciQuery(path, nil)
	if err != nil {
		return err
	}
	return printQuery(qr)
}

func cmdQueryPath(args []string) error {
	path := arg(args, 0)
	var data []byte
	if len(args) > 1 {
		data = []byte(args[1])
	}
	qr, err := abciQuery(path, data)
	if err != nil {
		return err
	}
	return printQuery(qr)
}

func cmdQRender(args []string) error {
	pkgPath := arg(args, 0)
	// vm/qrender expects "<pkgpath>:<path>" query data.
	if !strings.Contains(pkgPath, ":") {
		pkgPath += ":"
	}
	qr, err := abciQuery("vm/qrender", []byte(pkgPath))
	if err != nil {
		return err
	}
	if qr.failed() {
		return fmt.Errorf("qrender failed error=%s log=%s", qr.Response.ResponseBase.Error, qr.Response.ResponseBase.Log)
	}
	fmt.Println(string(qr.data()))
	return nil
}

func printQuery(qr *abciQueryResult) error {
	fmt.Printf("failed=%v\nlog=%s\ninfo=%s\n", qr.failed(), qr.Response.ResponseBase.Log, qr.Response.ResponseBase.Info)
	if v := qr.value(); len(v) > 0 {
		fmt.Printf("value=%s\n", string(v))
	}
	if d := qr.data(); len(d) > 0 {
		fmt.Printf("data=%s\n", string(d))
	}
	return nil
}

func loadTxBytes(path string) ([]byte, error) {
	jsonbz, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var tx std.Tx
	if err := amino.UnmarshalJSON(jsonbz, &tx); err != nil {
		return nil, fmt.Errorf("unmarshal tx json: %w", err)
	}
	return amino.Marshal(&tx)
}

func cmdSimulate(args []string) error {
	bz, err := loadTxBytes(arg(args, 0))
	if err != nil {
		return err
	}
	qr, err := abciQuery(".app/simulate", bz)
	if err != nil {
		return err
	}
	if qr.failed() {
		return fmt.Errorf("simulate refused error=%s log=%s", qr.Response.ResponseBase.Error, qr.Response.ResponseBase.Log)
	}
	var result abci.ResponseDeliverTx
	if err := amino.Unmarshal(qr.value(), &result); err != nil {
		return fmt.Errorf("unmarshal simulate result: %w", err)
	}
	fmt.Printf("gas_wanted=%d\ngas_used=%d\nerror=%v\nlog=%s\ninfo=%s\n",
		result.GasWanted, result.GasUsed, result.Error, result.Log, result.Info)
	if result.Error != nil {
		return fmt.Errorf("simulation failed: %v", result.Error)
	}
	return nil
}

func cmdBroadcast(args []string) error {
	bz, err := loadTxBytes(arg(args, 0))
	if err != nil {
		return err
	}
	res, err := callRPC("broadcast_tx_commit", map[string]any{
		"tx": base64.StdEncoding.EncodeToString(bz),
	})
	if err != nil {
		return err
	}
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, res, "", "  "); err != nil {
		fmt.Println(string(res))
		return nil
	}
	fmt.Println(pretty.String())
	return nil
}
