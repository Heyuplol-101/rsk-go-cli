package cmd

import (
	"crypto/ecdsa"
	"fmt"
	"log"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/rsksmart/rsk-go-cli/pkg/constants"
	"github.com/rsksmart/rsk-go-cli/pkg/keystoreutil"
	"github.com/rsksmart/rsk-go-cli/pkg/utils"
	"github.com/spf13/cobra"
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

		address := utils.ResolveAddressOrName(unlockAddr, unlockName)

		keysotrePath, err := keystoreutil.FindKeystoreFile(constants.KeystoreDir, address)

		if err != nil {
			log.Fatalf("No keystore file found for address %s: ", address)
		}

		password, _ := utils.ReadPassword("Enter the password to unlock the wallet: ")

		key, err := keystoreutil.DecryptKeyFromFile(keysotrePath, password)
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
