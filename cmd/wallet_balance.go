package cmd

import (
	"context"
	"fmt"
	"log"
	"math"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/rsksmart/rsk-go-cli/pkg/walletmeta"
	"github.com/spf13/cobra"
)

var valanceAddr string
var balanceName string

var walletBalanceCmd = &cobra.Command{
	Use:   "balance",
	Short: "Check the RBTC balance of a wallet",
	Run: func(cmd *cobra.Command, args []string) {
		if valanceAddr == "" && balanceName == "" {
			log.Fatal("You must provide either --address or --name flag to check wallet balance.")
		}

		address := ""

		if valanceAddr != "" {
			if !strings.HasPrefix(valanceAddr, "0x") {
				log.Fatal("Invalid address format. Address must start with '0x'.")
			}
			if len(valanceAddr) != 42 {
				log.Fatal("Invalid address length. Address must be 42 characters long (including '0x').")
			}

			address = strings.ToLower(valanceAddr)
		} else if balanceName != "" {
			names, _ := walletmeta.GetAllNames()

			for addr, name := range names {
				if name == balanceName {
					address = strings.ToLower(addr)
					break
				}
			}

			if address == "" {
				log.Fatalf("No wallet found with name: %s", balanceName)
			}
		}

		fmt.Printf("Checking balance for address: %s\n", address)

		rpcURL := os.Getenv("RPC_URL")
		if rpcURL == "" {
			log.Fatal("RPC_URL environment variable is not set.")
		}

		client, err := ethclient.Dial(rpcURL)
		if err != nil {
			log.Fatalf("Failed to connect to RSK node: %v", err)
		}
		defer client.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		balance, err := client.BalanceAt(ctx, common.HexToAddress(address), nil)
		if err != nil {
			log.Fatalf("Failed to get balance for address %s: %v", address, err)
		}

		balanceInRBTC := new(big.Float).Quo(new(big.Float).SetInt(balance), big.NewFloat(math.Pow10(18))) // Convert wei to RBTC
		fmt.Printf("Balance for address %s: %s RBTC\n", address, balanceInRBTC.Text('f', 18))
	},
}

func init() {
	walletBalanceCmd.Flags().StringVarP(&valanceAddr, "address", "a", "", "Wallet address to check balance")
	walletBalanceCmd.Flags().StringVarP(&balanceName, "name", "n", "", "Wallet name to check balance")
	rootCmd.AddCommand(walletBalanceCmd)
}
