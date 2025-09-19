package main

import (
	"fmt"
	"math/big"
)

func factorial(number *big.Int) *big.Int {
	factorialResult := big.NewInt(1)
	for multiplier := big.NewInt(1); multiplier.Cmp(number) <= 0; multiplier.Add(multiplier, big.NewInt(1)) {
		factorialResult.Mul(factorialResult, multiplier)
	}
	return factorialResult
}

func ceilDiv(dividend, divisor *big.Int) *big.Int {
	quotient := new(big.Int)
	remainder := new(big.Int)
	quotient.DivMod(dividend, divisor, remainder)
	if remainder.Cmp(big.NewInt(0)) != 0 {
		quotient.Add(quotient, big.NewInt(1))
	}
	return quotient
}

func factorialDiv2PowN(n int64) *big.Int {
	if n < 0 {
		return big.NewInt(0)
	}
	nBig := big.NewInt(n)
	factorialOfN := factorial(nBig)
	twoPowerN := new(big.Int).Exp(big.NewInt(2), nBig, nil)
	return ceilDiv(factorialOfN, twoPowerN)
}

func main() {
	testValues := []int64{5, 10}
	for _, inputValue := range testValues {
		result := factorialDiv2PowN(inputValue)
		fmt.Printf("Hasil dari f(%d) = ( %d! / 2^%d ) adalah %s\n", inputValue, inputValue, inputValue, result.String())
	}
}
