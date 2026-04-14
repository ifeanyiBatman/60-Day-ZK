package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
)

type GasPrice struct {
	PriceInFri string `json:"price_in_fri"`
	PriceInWei string `json:"price_in_wei"`
}

type BlockResult struct {
	BlockHash        string   `json:"block_hash"`
	BlockNumber      int      `json:"block_number"`
	Status           string   `json:"status"`
	Timestamp        int      `json:"timestamp"`
	L1DAMode         string   `json:"l1_da_mode"`
	L1DataGasPrice   GasPrice `json:"l1_data_gas_price"`
	L1GasPrice       GasPrice `json:"l1_gas_price"`
	L2GasPrice       GasPrice `json:"l2_gas_price"`
	NewRoot          string   `json:"new_root"`
	ParentHash       string   `json:"parent_hash"`
	SequencerAddress string   `json:"sequencer_address"`
	StarknetVersion  string   `json:"starknet_version"`
	Transactions     []string `json:"transactions"`
}

type RequestData struct {
	ID      int      `json:"id"`
	JSONRPC string   `json:"jsonrpc"`
	Method  string   `json:"method"`
	Params  []string `json:"params"`
}

type Response struct {
	ID      int         `json:"id"`
	JSONRPC string      `json:"jsonrpc"`
	Result  BlockResult `json:"result"`
	Error   interface{} `json:"error,omitempty"`
}

// HexToDecimal converts a hex string (with or without 0x prefix) to a big.Int string
func HexToDecimal(hexStr string) string {
	hexStr = strings.TrimPrefix(hexStr, "0x")
	i := new(big.Int)
	_, ok := i.SetString(hexStr, 16)
	if !ok {
		return "invalid hex"
	}
	return i.String()
}

func main() {
	quiknodeURL := "https://docs-demo.strk-mainnet.quiknode.pro/rpc/v0_8"

	reqData := RequestData{
		ID:      1,
		JSONRPC: "2.0",
		Method:  "starknet_getBlockWithTxHashes",
		Params:  []string{"latest"},
	}

	jsonData, err := json.Marshal(reqData)
	if err != nil {
		fmt.Printf("Error marshaling request: %v\n", err)
		return
	}

	req, err := http.NewRequest("POST", quiknodeURL, bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("accept", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error sending request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response body: %v\n", err)
		return
	}

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Request failed with status %d: %s\n", resp.StatusCode, string(body))
		return
	}

	var rpcResponse Response
	if err := json.Unmarshal(body, &rpcResponse); err != nil {
		fmt.Printf("Error unmarshaling response: %v\n", err)
		// Try to show a snippet of the body if unmarshal fails
		if len(body) > 200 {
			fmt.Printf("Raw body (first 200 chars): %s\n", string(body[:200]))
		} else {
			fmt.Printf("Raw body: %s\n", string(body))
		}
		return
	}

	if rpcResponse.Error != nil {
		fmt.Printf("RPC Error: %v\n", rpcResponse.Error)
		return
	}

	res := rpcResponse.Result
	fmt.Printf("--- Block Information ---\n")
	fmt.Printf("Block Number:      %d\n", res.BlockNumber)
	fmt.Printf("Block Hash:        %s\n", res.BlockHash)
	fmt.Printf("Status:            %s\n", res.Status)
	fmt.Printf("Timestamp:         %d\n", res.Timestamp)
	fmt.Printf("Starknet Version:  %s\n", res.StarknetVersion)
	fmt.Printf("DA Mode:           %s\n", res.L1DAMode)
	fmt.Printf("Sequencer Address: %s\n", res.SequencerAddress)
	fmt.Printf("Transaction Count: %d\n", len(res.Transactions))

	fmt.Printf("\n--- Gas Prices (Hex -> Decimal) ---\n")
	fmt.Printf("L1 Gas Price:\n")
	fmt.Printf("  In FRI: %s (%s)\n", res.L1GasPrice.PriceInFri, HexToDecimal(res.L1GasPrice.PriceInFri))
	fmt.Printf("  In WEI: %s (%s)\n", res.L1GasPrice.PriceInWei, HexToDecimal(res.L1GasPrice.PriceInWei))

	fmt.Printf("L1 Data Gas Price:\n")
	fmt.Printf("  In FRI: %s (%s)\n", res.L1DataGasPrice.PriceInFri, HexToDecimal(res.L1DataGasPrice.PriceInFri))
	fmt.Printf("  In WEI: %s (%s)\n", res.L1DataGasPrice.PriceInWei, HexToDecimal(res.L1DataGasPrice.PriceInWei))

	fmt.Printf("L2 Gas Price:\n")
	fmt.Printf("  In FRI: %s (%s)\n", res.L2GasPrice.PriceInFri, HexToDecimal(res.L2GasPrice.PriceInFri))
	fmt.Printf("  In WEI: %s (%s)\n", res.L2GasPrice.PriceInWei, HexToDecimal(res.L2GasPrice.PriceInWei))
}
