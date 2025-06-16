package cmd

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/spf13/cobra"
)

var importPrivateKeyHex string

var walletImportCmd = &cobra.Command{
	Use:   "import",
	Short: "Import a wallet from an existing private key",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Importing wallet...")
		if importPrivateKeyHex == "" {
			log.Fatal("Missing --private-key flag")
		}

		privateKeyBytes, err := hex.DecodeString(strings.TrimPrefix(importPrivateKeyHex, "0x"))
		if err != nil {
			log.Fatal("Invalid private key: ", err)
		}

		privateKey, err := crypto.ToECDSA(privateKeyBytes)
		if err != nil {
			log.Fatal("Invalid private key: ", err)
		}

		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Enter a password to encrypt your wallet: ")
		password, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal("Failed to read password: ", err)
		}
		password = password[:len(password)-1]

		walletDir := filepath.Join(os.Getenv("HOME"), ".rsk-go-cli", "wallets")

		ks := keystore.NewKeyStore(walletDir, keystore.StandardScryptN, keystore.StandardScryptP)

		account, err := ks.ImportECDSA(privateKey, password)
		if err != nil {
			log.Fatal("Failed to import private key: ", err)
		}

		fmt.Println("Wallet imported successfully: ", account.Address.Hex())
	},
}

func init() {
	walletImportCmd.Flags().StringVarP(&importPrivateKeyHex, "private-key", "k", "", "Private key in hex format to import (requided)")
	walletCmd.AddCommand(walletImportCmd)
}
