package cmd

import (
	"crypto/ecdsa"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/rsksmart/rsk-go-cli/pkg/walletmeta"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var unlockAddr string
var unlockName string

var walletUnlockCmd = &cobra.Command{
	Use:   "unlock",
	Short: "Unlock a wallet for signing transactions",
	Run: func(cmd *cobra.Command, args []string) {

		if unlockAddr == "" && unlockName == "" {
			log.Fatal("You must provide either --address or --name flag to unlock a wallet.")
		}

		address := ""

		if unlockAddr != "" {
			if !strings.HasPrefix(unlockAddr, "0x") {
				log.Fatal("Invalid address format. Address must start with '0x'.")
			}
			if len(unlockAddr) != 42 {
				log.Fatal("Invalid address length. Address must be 42 characters long (including '0x').")
			}

			address = strings.ToLower(unlockAddr)
		} else if unlockName != "" {
			names, _ := walletmeta.GetAllNames()

			for addr, name := range names {
				if name == unlockName {
					address = strings.ToLower(addr)
					break
				}
			}

			if address == "" {
				log.Fatalf("No wallet found with name: %s", unlockName)
			}
		}

		keystoreDir := filepath.Join(os.Getenv("HOME"), ".rsk-go-cli", "wallets")
		files, err := os.ReadDir(keystoreDir)
		if err != nil {
			log.Fatal("Failed to read keystore directory: ", err)
		}

		var keysotrePath string
		for _, file := range files {
			if strings.HasPrefix(file.Name(), "UTC--") {
				data, _ := os.ReadFile(filepath.Join(keystoreDir, file.Name()))
				if strings.Contains(strings.ToLower(string(data)), address[2:]) {
					keysotrePath = filepath.Join(keystoreDir, file.Name())
					break
				}
			}
		}

		if keysotrePath == "" {
			log.Fatalf("No keystore file found for address %s: ", address)
		}

		// prompt for password
		// reader := bufio.NewReader(os.Stdin)
		// fmt.Print("Enter the password to unlock the wallet: ")
		// password, err := reader.ReadString('\n')
		// if err != nil {
		// 	log.Fatal("Failed to read password: ", err)
		// }
		// password = strings.TrimSpace(password)

		fmt.Print("Enter the password to unlock the wallet: ")
		bytePassword, err := term.ReadPassword(int(syscall.Stdin))
		fmt.Println() // Print a newline after password input
		if err != nil {
			log.Fatal("Failed to read password: ", err)
		}
		password := strings.TrimSpace(string(bytePassword))

		// Decrypt the keystore file
		keyJson, err := os.ReadFile(keysotrePath)
		if err != nil {
			log.Fatal("Failed to read keystore file: ", err)
		}

		key, err := keystore.DecryptKey(keyJson, password)
		if err != nil {
			log.Fatal("Failed to decrypt wallet: ", err)
		}

		privateKey := key.PrivateKey
		fmt.Printf("Wallet %s unlocked successfully!\n", key.Address.Hex())

		pubKey := privateKey.Public().(*ecdsa.PublicKey)
		derivedAddress := crypto.PubkeyToAddress(*pubKey)
		fmt.Printf("Derived address: %s\n", derivedAddress.Hex())

	},
}

func init() {
	walletUnlockCmd.Flags().StringVar(&unlockAddr, "address", "", "Wallet address to unlock")
	walletUnlockCmd.Flags().StringVar(&unlockName, "name", "", "Wallet name to unlock")
	walletCmd.AddCommand(walletUnlockCmd)
}
