# Jupiter Ultra Swap Demo

This project demonstrates how to request and execute a swap transaction through Jupiter's **Ultra** API using Go. The application:

1. Fetches an unsigned transaction from the `GET /ultra/v1/order` endpoint.
2. Signs the transaction locally with a supplied private key.
3. Sends the signed transaction to `POST /ultra/v1/execute`.
4. Polls Solana RPC until the transaction is finalized.

## Prerequisites

- Go 1.25 or newer.
- A Solana private key in Base58 format with sufficient funds for the swap and fees.
- Network access to the Jupiter Ultra API and Solana mainnet RPC.

> ⚠️ The program targets `https://api.jup.ag/ultra/v1`. If you intend to use the rate-limited public tier, update the constants in `main.go` to point to `https://lite-api.jup.ag/ultra/v1`.

## Usage

1. Export your Solana private key:

   ```bash
   export SOL_PRIVATE_KEY=<base58_private_key>
   ```

2. Build or run the program:

   ```bash
   # Build
   GOCACHE=$(pwd)/.cache go build .

   # Run
   GOCACHE=$(pwd)/.cache go run .
   ```

3. Watch the logs for:
   - The wallet public key derived from your private key.
   - The Ultra request ID and execution status.
   - The Solana transaction signature and finalization status.

## Customizing the Swap

Edit `main.go` to adjust the swap parameters before running:

- `sellMint` / `buyMint`: SPL token mint addresses.
- `amount`: Amount in the smallest unit of the sell token (respect decimals).
- `slippageBps`: Maximum slippage in basis points.

Review [Jupiter's Ultra docs](https://dev.jup.ag/api-reference/ultra/order) for additional query parameters (e.g. `referralAccount`, `payer`) and handle them accordingly.

## Notes

- This sample uses mainnet RPC (`https://api.mainnet-beta.solana.com`). Replace it with your preferred RPC endpoint if needed.
- Keep your private key secure. Avoid committing environment variables or keys to version control.
