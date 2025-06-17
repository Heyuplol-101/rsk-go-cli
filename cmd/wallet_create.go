package cmd

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/rsksmart/rsk-go-cli/pkg/walletmeta"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/spf13/cobra"
)

var showPrivateKey bool

var walletCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new wallet",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Creating new wallet...")
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Enter a password to encrypt your wallet: ")

		password, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}
		password = password[:len(password)-1]

		walletDir := filepath.Join(os.Getenv("HOME"), ".rsk-go-cli", "wallets")
		if err := os.MkdirAll(walletDir, 0700); err != nil {
			log.Fatal(err)
		}

		ks := keystore.NewKeyStore(walletDir, keystore.StandardScryptN, keystore.StandardScryptP)

		account, err := ks.NewAccount(password)
		if err != nil {
			log.Fatal("Failed to create wallet: ", err)
		}

		fmt.Println("New wallet created: ", account.Address.Hex())
		fmt.Println("Keystore file: ", account.URL.Path)

		fmt.Print("Enter a name for this wallet (optional): ")
		name, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}
		name = name[:len(name)-1] // Remove newline character
		if name != "" {
			err := walletmeta.SetName(account.Address.Hex(), name)
			if err != nil {
				log.Fatal("Failed to set wallet name: ", err)
			}
			fmt.Println("Wallet name set to: ", name)
		} else {
			fmt.Println("No name provided for the wallet.")
		}
		fmt.Println("Wallet created successfully!")

		if showPrivateKey {
			keyJSON, err := os.ReadFile(account.URL.Path)
			if err != nil {
				log.Fatal("Failed to read keystore file: ", err)
			}

			key, err := keystore.DecryptKey(keyJSON, password)
			if err != nil {
				log.Fatal("Failed to decrypt keystore file: ", err)
			}

			fmt.Println("Private Key in hex: ", "0x"+hex.EncodeToString(key.PrivateKey.D.Bytes()))
		}

	},
}

func init() {
	walletCreateCmd.Flags().BoolVarP(&showPrivateKey, "show-private-key", "p", false, "Show the private key")
	walletCmd.AddCommand(walletCreateCmd)
}
