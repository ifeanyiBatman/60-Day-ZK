# getStarknetBlock

A simple Go application that retrieves the latest block information from the Starknet mainnet using the QuickNode RPC endpoint.

## Overview

This tool demonstrates how to interact with Starknet's JSON-RPC API to fetch the most recent block details, including:
- Block Number and Hash
- Transaction Count
- Status and Timestamp
- L1/L2 Gas Prices (converted from Hex to Decimal)

## How it Works

The application sends a `POST` request to a QuickNode Starknet RPC node (`starknet_getBlockWithTxHashes`) with the parameter `"latest"`. It then parses the JSON response and displays the formatted block data.

## Prerequisites

- [Go](https://go.dev/doc/install) (version 1.26 or higher)

## Setup & Usage

1. **Clone the repository** (if applicable):
   ```bash
   git clone https://github.com/ifeanyiBatman/60-Day-ZK.git
   cd 60-Day-ZK/getStarknetBlock
   ```

2. **Run the application**:
   ```bash
   go run main.go
   ```

## Configuration

The application currently uses a public QuickNode demo RPC URL:
`https://docs-demo.strk-mainnet.quiknode.pro/rpc/v0_8`

To use your own QuickNode endpoint, update the `quiknodeURL` variable in `main.go`.

## License

MIT
