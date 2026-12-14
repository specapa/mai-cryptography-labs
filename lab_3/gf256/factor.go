package gf256

import (
	"errors"
	"math/big"
	"sort"
)

func (Service) Factor(polynomial *big.Int) ([]*big.Int, error) {
	if polynomial == nil || polynomial.Sign() <= 0 {
		return nil, errors.New("factorization requires a positive binary polynomial")
	}
	factors := factor(polynomial)
	sort.Slice(factors, func(i, j int) bool {
		return factors[i].Cmp(factors[j]) < 0
	})
	return factors, nil
}

func factor(polynomial *big.Int) []*big.Int {
	degree := polynomial.BitLen() - 1
	if degree == 0 {
		return nil
	}
	if degree == 1 {
		return []*big.Int{new(big.Int).Set(polynomial)}
	}

	derivative := new(big.Int)
	for power := 1; power <= degree; power += 2 {
		derivative.SetBit(derivative, power-1, polynomial.Bit(power))
	}
	if derivative.Sign() == 0 {
		root := new(big.Int)
		for power := 0; power <= degree; power += 2 {
			root.SetBit(root, power/2, polynomial.Bit(power))
		}
		var repeated []*big.Int
		for _, divisor := range factor(root) {
			repeated = append(repeated, divisor, new(big.Int).Set(divisor))
		}
		return repeated
	}
	common := polynomialGCD(polynomial, derivative)
	if common.BitLen() > 1 {
		return split(polynomial, common)
	}

	for _, solution := range berlekampKernel(polynomial) {
		if solution.BitLen() <= 1 {
			continue
		}
		divisor := polynomialGCD(polynomial, solution)
		if divisor.BitLen() > 1 && divisor.Cmp(polynomial) != 0 {
			return split(polynomial, divisor)
		}
	}
	return []*big.Int{new(big.Int).Set(polynomial)}
}

func split(polynomial, divisor *big.Int) []*big.Int {
	quotient, _ := divide(polynomial, divisor)
	return append(factor(divisor), factor(quotient)...)
}
