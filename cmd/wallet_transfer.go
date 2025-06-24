package cmd

import (
	"context"
	"fmt"
	"log"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var fromAddr string
var toAddr string
var transferAmount float64
var gasLimit uint64
var gasPriceGwei float64

var walletTransferCmd = &cobra.Command{
	Use:   "transfer",
	Short: "Transfer RBTC from one wallet to another",
	Run: func(cmd *cobra.Command, args []string) {

		if !common.IsHexAddress(fromAddr) {
			log.Fatal("Invalid from address format. Address must start with '0x' and be 42 characters long.")
		}

		if !common.IsHexAddress(toAddr) {
			log.Fatal("Invalid to address format. Address must start with '0x' and be 42 characters long.")
		}

		fmt.Print("Enter your wallet password: ")
		bytePassword, err := term.ReadPassword(int(syscall.Stdin))
		fmt.Println()
		if err != nil {
			log.Fatal("Failed to read password: ", err)
		}

		password := strings.TrimSpace(string(bytePassword))

		keystoreDir := filepath.Join(os.Getenv("HOME"), ".rsk-go-cli", "wallets")
		files, _ := os.ReadDir(keystoreDir)
		if err != nil {
			log.Fatalf("Failed to read keystore directory: %v", err)
		}

		keysotrePath := ""

		for _, file := range files {
			if strings.HasPrefix(file.Name(), "UTC--") {
				data, _ := os.ReadFile(filepath.Join(keystoreDir, file.Name()))
				if strings.Contains(strings.ToLower(string(data)), strings.ToLower(fromAddr[2:])) {
					keysotrePath = filepath.Join(keystoreDir, file.Name())
					break
				}
			}
		}

		if keysotrePath == "" {
			log.Fatalf("No wallet found with address: %s", fromAddr)
		}

		keyJson, err := os.ReadFile(keysotrePath)
		if err != nil {
			log.Fatalf("Failed to read keystore file: %v", err)
		}

		key, err := keystore.DecryptKey(keyJson, password)
		if err != nil {
			log.Fatalf("Failed to decrypt key: %v", err)
		}

		fmt.Printf("Transferring %g RBTC from %s to %s with gas limit %d and gas price %g Gwei\n",
			transferAmount, fromAddr, toAddr, gasLimit, gasPriceGwei)

		rpcURL := os.Getenv("RPC_URL")
		if rpcURL == "" {
			log.Fatal("RPC_URL environment variable is not set.")
		}

		client, err := ethclient.Dial(rpcURL)
		if err != nil {
			log.Fatalf("Failed to connect to RSK node: %v", err)
		}
		defer client.Close()

		amountWei := big.NewInt(int64(transferAmount * math.Pow10(18))) // Convert RBTC to wei

		ctx := context.Background()
		nonce, err := client.PendingNonceAt(ctx, common.HexToAddress(fromAddr))
		if err != nil {
			log.Fatalf("Failed to get nonce: %v", err)
		}

		var gasPrice *big.Int
		if gasPriceGwei > 0 {
			gasPrice = big.NewInt(int64(gasPriceGwei * 1e9)) // Convert Gwei to wei
		} else {
			gasPrice, err = client.SuggestGasPrice(ctx)
			if err != nil {
				log.Fatalf("Failed to suggest gas price: %v", err)
			}
		}

		if gasLimit == 0 {
			gasLimit = 21000 // Default gas limit for a simple transfer
		}

		tx := types.NewTransaction(
			nonce,
			common.HexToAddress(toAddr),
			amountWei,
			gasLimit,
			gasPrice,
			nil)

		chainID, err := client.ChainID(ctx)
		if err != nil {
			log.Fatalf("Failed to get chain ID: %v", err)
		}

		signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), key.PrivateKey)
		if err != nil {
			log.Fatalf("Failed to sign transaction: %v", err)
		}

		err = client.SendTransaction(ctx, signedTx)
		if err != nil {
			log.Fatalf("Failed to send transaction: %v", err)
		}
		fmt.Printf("Transaction sent successfully! Tx Hash: %s\n", signedTx.Hash().Hex())
	},
}

func init() {
	walletTransferCmd.Flags().StringVarP(&fromAddr, "from-address", "f", "", "Wallet address to transfer from")
	walletTransferCmd.Flags().StringVarP(&toAddr, "to-address", "t", "", "Wallet address to transfer to")
	walletTransferCmd.Flags().Float64Var(&transferAmount, "amount", 0, "Amount to send in RBTC (required)")
	walletTransferCmd.Flags().Uint64VarP(&gasLimit, "gas-limit", "g", 21000, "Optional gas limit (default 21000")
	walletTransferCmd.Flags().Float64Var(&gasPriceGwei, "gas-price", 0, "Gas price in Gwei (optional)")
	walletTransferCmd.MarkFlagRequired("from-address")
	walletTransferCmd.MarkFlagRequired("to-address")
	walletTransferCmd.MarkFlagRequired("amount")

	rootCmd.AddCommand(walletTransferCmd)
}
