package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	solana "github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

const (
	ultraOrderEndpoint   = "https://lite-api.jup.ag/ultra/v1/order"
	ultraExecuteEndpoint = "https://lite-api.jup.ag/ultra/v1/execute"
	rpcEndpoint          = "https://api.mainnet-beta.solana.com" // 主网 RPC
)

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic("Missing env " + key)
	}
	return v
}

func main() {
	ctx := context.Background()

	// 私钥 &钱包地址
	privBase58 := mustEnv("SOL_PRIVATE_KEY")
	account, err := solana.PrivateKeyFromBase58(privBase58)
	if err != nil {
		panic("Invalid private key: " + err.Error())
	}
	wallet := account.PublicKey()
	fmt.Println(wallet.String())

	// Token Mint & 目标 Token Mint
	sellMint := "6AJcP7wuLwmRYLBNbi825wgguaPsWzPBEHcHndpRpump"
	buyMint := "So11111111111111111111111111111111111111112"

	// —— 构造 GET 参数 ——
	params := url.Values{}
	params.Add("inputMint", sellMint)
	params.Add("outputMint", buyMint)
	params.Add("amount", "100000000")
	params.Add("taker", wallet.String())
	params.Add("slippageBps", "50") // 0.5%
	// 可选参数：referralAccount、excludeRouters、payer 等

	reqURL := ultraOrderEndpoint + "?" + params.Encode()
	fmt.Println("Requesting:", reqURL)

	// —— 1️⃣ 调用 Get Order ——
	resp, err := http.Get(reqURL)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		panic(fmt.Sprintf("GetOrder failed %d → %s", resp.StatusCode, string(body)))
	}

	var order OrderResp
	if err := json.Unmarshal(body, &order); err != nil {
		panic("Unmarshal GetOrder resp failed: " + err.Error())
	}
	if order.Transaction == "" {
		panic("Empty transaction → likely funds / gas issue")
	}
	fmt.Println("✅ Got requestId:", order.RequestID)

	// 2) 解码交易 base64
	txBytes, err := base64.StdEncoding.DecodeString(order.Transaction)
	if err != nil {
		panic("Base64 decode failed: " + err.Error())
	}

	// 3) 解析并签名交易
	tx, err := solana.TransactionFromBytes(txBytes)
	if err != nil {
		panic("Tx deserialize failed: " + err.Error())
	}
	getter := func(key solana.PublicKey) *solana.PrivateKey {
		if key.Equals(wallet) {
			return &account
		}
		return nil
	}
	if _, err := tx.PartialSign(getter); err != nil {
		panic("Tx sign failed: " + err.Error())
	}

	signedBytes, err := tx.MarshalBinary()
	if err != nil {
		panic("Tx marshal failed: " + err.Error())
	}
	signedB64 := base64.StdEncoding.EncodeToString(signedBytes)

	// 4) Execute Order
	execReq := map[string]interface{}{
		"requestId":         order.RequestID,
		"signedTransaction": signedB64,
	}
	execBytes, err := json.Marshal(execReq)
	if err != nil {
		panic("Marshal execute request failed: " + err.Error())
	}
	resp2, err := http.Post(ultraExecuteEndpoint, "application/json", strings.NewReader(string(execBytes)))
	if err != nil {
		panic("Execute request failed: " + err.Error())
	}
	defer resp2.Body.Close()
	resp2Bytes, err := io.ReadAll(resp2.Body)
	if err != nil {
		panic("Read execute response failed: " + err.Error())
	}
	if resp2.StatusCode != 200 {
		panic("Execute non-200: " + string(resp2Bytes))
	}

	var execResp ExecuteResp
	if err := json.Unmarshal(resp2Bytes, &execResp); err != nil {
		panic("Invalid exec response: " + err.Error())
	}

	fmt.Println("Execute Status:", execResp.Status)
	if execResp.Signature != "" {
		fmt.Println("Tx Signature:", execResp.Signature)
	}
	if execResp.Status != "Success" {
		fmt.Println("Reason:", execResp.Reason)
	}

	// 5) 可选：轮询 RPC 检查确认状态
	rpcClient := rpc.New(rpcEndpoint)
	sigStr := execResp.Signature
	if sigStr == "" {
		fmt.Println("No signature returned, skipping confirmation polling.")
		return
	}
	sig, err := solana.SignatureFromBase58(sigStr)
	if err != nil {
		panic("Invalid signature: " + err.Error())
	}
	for {
		time.Sleep(2 * time.Second)
		res, err := rpcClient.GetSignatureStatuses(ctx, true, sig)
		if err != nil {
			fmt.Println("RPC status error:", err)
			continue
		}
		if len(res.Value) > 0 && res.Value[0] != nil && res.Value[0].ConfirmationStatus == "finalized" {
			fmt.Println("Transaction finalized!")
			break
		}
		fmt.Println("Waiting for confirmation…")
	}

	fmt.Println("Sell order completed.")
}

// 响应结构体
type OrderResp struct {
	Transaction string `json:"transaction"`
	RequestID   string `json:"requestId"`
}

type ExecuteResp struct {
	Status    string `json:"status"`
	Signature string `json:"signature"`
	Reason    string `json:"reason,omitempty"`
}
