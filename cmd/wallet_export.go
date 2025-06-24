package cmd

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"

	"github.com/rsksmart/rsk-go-cli/pkg/constants"
	"github.com/rsksmart/rsk-go-cli/pkg/keystoreutil"
	"github.com/rsksmart/rsk-go-cli/pkg/utils"
	"github.com/spf13/cobra"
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

		address := utils.ResolveAddressOrName(exportAddr, exportName)

		keystorePath, err := keystoreutil.FindKeystoreFile(constants.KeystoreDir, address)
		if err != nil {
			log.Fatalf("No keystore file found for address %s: ", address)
		}

		password, _ := utils.ReadPassword("Enter the password to unlock the wallet: ")

		key, err := keystoreutil.DecryptKeyFromFile(keystorePath, password)
		if err != nil {
			log.Fatal("Failed to decrypt wallet: ", err)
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
