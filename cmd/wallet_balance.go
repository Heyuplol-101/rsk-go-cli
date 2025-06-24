package cmd

import (
	"fmt"
	"log"

	"github.com/rsksmart/rsk-go-cli/pkg/rsk"
	"github.com/rsksmart/rsk-go-cli/pkg/utils"
	"github.com/spf13/cobra"
)

var balanceAddr string
var balanceName string

var walletBalanceCmd = &cobra.Command{
	Use:   "balance",
	Short: "Check the RBTC balance of a wallet",
	Run: func(cmd *cobra.Command, args []string) {
		if balanceAddr == "" && balanceName == "" {
			log.Fatal("You must provide either --address or --name flag to check wallet balance.")
		}

		address := utils.ResolveAddressOrName(balanceAddr, balanceName)

		fmt.Printf("Checking balance for address: %s\n", address)

		balance, err := rsk.GetBalance(address)
		if err != nil {
			log.Fatalf("Failed to get balance for address %s: %v", address, err)
		}

		balanceInRBTC := utils.WeiToRBTC(balance)

		fmt.Printf("Balance for address %s: %s RBTC\n", address, balanceInRBTC.Text('f', 18))
	},
}

func init() {
	walletBalanceCmd.Flags().StringVarP(&balanceAddr, "address", "a", "", "Wallet address to check balance")
	walletBalanceCmd.Flags().StringVarP(&balanceName, "name", "n", "", "Wallet name to check balance")
	rootCmd.AddCommand(walletBalanceCmd)
}
