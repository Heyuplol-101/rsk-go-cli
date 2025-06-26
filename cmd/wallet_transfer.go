package cmd

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"os"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/rsksmart/rsk-go-cli/pkg/constants"
	"github.com/rsksmart/rsk-go-cli/pkg/keystoreutil"
	"github.com/rsksmart/rsk-go-cli/pkg/utils"
	"github.com/spf13/cobra"
)

var fromAddr string
var fromName string
var toAddr string
var transferAmount float64
var gasLimit uint64
var gasPriceGwei float64

var walletTransferCmd = &cobra.Command{
	Use:   "transfer",
	Short: "Transfer RBTC from one wallet to another",
	Run: func(cmd *cobra.Command, args []string) {

		if fromAddr == "" && fromName == "" {
			log.Fatal("You must provide either --from-address or --from-name flag to transfer funds.")
		}

		address := utils.ResolveAddressOrName(fromAddr, fromName)

		keystorePath, err := keystoreutil.FindKeystoreFile(constants.KeystoreDir, address)

		if err != nil {
			log.Fatalf("No keystore file found for address %s: %v", address, err)
		}

		password, _ := utils.ReadPassword(("Enter the password to unlock the wallet: "))

		key, err := keystoreutil.DecryptKeyFromFile(keystorePath, password)
		if err != nil {
			log.Fatalf("Failed to decrypt wallet: %v", err)
		}

		fmt.Printf("Transferring %.18f RBTC from %s to %s with gas limit %d and gas price %g Gwei\n",
			transferAmount, key.Address.Hex(), toAddr, gasLimit, gasPriceGwei)

		// fmt.Printf("Balance for address %s: %s RBTC\n", address, balanceInRBTC.Text('f', 18))

		rpcURL := os.Getenv("RPC_URL")
		if rpcURL == "" {
			log.Fatal("RPC_URL environment variable is not set.")
		}

		client, err := ethclient.Dial(rpcURL)
		if err != nil {
			log.Fatalf("Failed to connect to RSK node: %v", err)
		}
		defer client.Close()

		amountWei := utils.RBTCToWei(transferAmount)

		ctx := context.Background()
		nonce, err := client.PendingNonceAt(ctx, key.Address)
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
	walletTransferCmd.Flags().StringVarP(&fromName, "from-name", "n", "", "Wallet address name to transfer from")
	walletTransferCmd.Flags().StringVarP(&toAddr, "to-address", "t", "", "Wallet address to transfer to")
	walletTransferCmd.Flags().Float64Var(&transferAmount, "amount", 0, "Amount to send in RBTC (required)")
	walletTransferCmd.Flags().Uint64VarP(&gasLimit, "gas-limit", "g", 21000, "Optional gas limit (default 21000")
	walletTransferCmd.Flags().Float64Var(&gasPriceGwei, "gas-price", 0, "Gas price in Gwei (optional)")
	walletTransferCmd.MarkFlagRequired("to-address")
	walletTransferCmd.MarkFlagRequired("amount")

	rootCmd.AddCommand(walletTransferCmd)
}
