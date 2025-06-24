package utils

import (
	"math"
	"math/big"
)

// WeiToRBTC converts wei to RBTC (float64).
func WeiToRBTC(wei *big.Int) float64 {
	f, _ := new(big.Float).SetInt(wei).Float64()
	return f / math.Pow10(18)
}

// RBTCToWei converts RBTC (float64) to wei.
func RBTCToWei(rbtc float64) *big.Int {
	return big.NewInt(int64(rbtc * math.Pow10(18)))
}
