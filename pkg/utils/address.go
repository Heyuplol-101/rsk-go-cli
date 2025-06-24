package utils

import (
	"log"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/rsksmart/rsk-go-cli/pkg/walletmeta"
)

func ResolveAddressOrName(address, name string) string {

	if address != "" {
		if !common.IsHexAddress(address) {
			log.Fatalf("Invalid address format: %s", address)
		}
		return strings.ToLower(address)
	}

	address, err := walletmeta.FindAddressByName(name)
	if err != nil {
		log.Fatal(err)
	}
	return address
}
