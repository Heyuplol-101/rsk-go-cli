package cmd

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/rsksmart/rsk-go-cli/pkg/walletmeta"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var exportAddr string
var exportName string
var exportAsJSON bool

var walletExportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export a wallet's private key or JSON file",
	Run: func(cmd *cobra.Command, args []string) {

		if exportAddr == "" && exportName == "" {
			log.Fatal("You must provide either --address or --name flag to export a wallet.")
		}

		address := ""

		if exportAddr != "" {
			if !strings.HasPrefix(exportAddr, "0x") {
				log.Fatal("Invalid address format. Address must start with '0x'.")
			}
			if len(exportAddr) != 42 {
				log.Fatal("Invalid address length. Address must be 42 characters long (including '0x').")
			}

			address = strings.ToLower(exportAddr)
		} else if exportName != "" {
			names, _ := walletmeta.GetAllNames()

			for addr, name := range names {
				if name == exportName {
					address = strings.ToLower(addr)
					break
				}
			}

			if address == "" {
				log.Fatalf("No wallet found with name: %s", exportName)
			}
		}

		keystoreDir := filepath.Join(os.Getenv("HOME"), ".rsk-go-cli", "wallets")
		files, err := os.ReadDir(keystoreDir)
		if err != nil {
			log.Fatal("Failed to read keystore directory: ", err)
		}

		var keystorePath string
		for _, file := range files {
			if strings.HasPrefix(file.Name(), "UTC--") {
				data, _ := os.ReadFile(filepath.Join(keystoreDir, file.Name()))
				if strings.Contains(strings.ToLower(string(data)), address[2:]) {
					keystorePath = filepath.Join(keystoreDir, file.Name())
					break
				}
			}
		}

		if keystorePath == "" {
			log.Fatalf("No wallet found with address: %s", address)
		}

		fmt.Print("Enter the password for the wallet: ")
		bytePassword, err := term.ReadPassword(int(syscall.Stdin))
		fmt.Println()
		if err != nil {
			log.Fatal("Failed to read password: ", err)
		}

		password := strings.TrimSpace(string(bytePassword))

		keyJSON, err := os.ReadFile(keystorePath)
		if err != nil {
			log.Fatalf("Failed to read keystore file: %v", err)
		}

		key, err := keystore.DecryptKey(keyJSON, password)
		if err != nil {
			log.Fatalf("Failed to decrypt key: %v", err)
		}

		privateKeyHex := hex.EncodeToString(key.PrivateKey.D.Bytes())

		if exportAsJSON {
			output := map[string]string{
				"address":    key.Address.Hex(),
				"privateKey": privateKeyHex,
			}
			jsonBytes, _ := json.MarshalIndent(output, "", "  ")
			fmt.Println(string(jsonBytes))
		} else {
			fmt.Printf("Private key for address %s: %s\n", address, privateKeyHex)
		}
	},
}

func init() {
	walletCmd.AddCommand(walletExportCmd)

	walletExportCmd.Flags().StringVarP(&exportAddr, "address", "a", "", "The address of the wallet to export")
	walletExportCmd.Flags().StringVarP(&exportName, "name", "n", "", "The name of the wallet to export")
	walletExportCmd.Flags().BoolVarP(&exportAsJSON, "json", "j", false, "Export the wallet as a JSON file instead of private key")
}
