package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/spf13/cobra"
)

var walletListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all wallets",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Listing wallets...")

		walletDir := filepath.Join(os.Getenv("HOME"), ".rsk-go-cli", "wallets")

		if _, err := os.Stat(walletDir); os.IsNotExist(err) {
			fmt.Println("No wallets found")
			return
		}

		ks := keystore.NewKeyStore(walletDir, keystore.StandardScryptN, keystore.StandardScryptP)
		accounts := ks.Accounts()

		if len(accounts) == 0 {
			fmt.Println("No wallets found")
			return
		}

		fmt.Printf("Found %d wallet(s):\n", len(accounts))
		for i, account := range accounts {
			fmt.Printf("%d. %s\n", i+1, account.Address.Hex())
		}
	},
}

func init() {
	walletCmd.AddCommand(walletListCmd)
}
