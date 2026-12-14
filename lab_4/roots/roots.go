package roots

import (
	"fmt"
	"math/big"
	"math/bits"

	"lab2/number"
)

func Visit(modulus uint64, yield func(uint64)) error {
	if yield == nil {
		return fmt.Errorf("primitive root visitor is nil")
	}
	switch modulus {
	case 0, 1:
		return fmt.Errorf("modulus must be at least 2")
	case 2:
		yield(1)
		return nil
	case 4:
		yield(3)
		return nil
	}

	oddPart := modulus
	if oddPart%2 == 0 {
		oddPart /= 2
	}
	if oddPart%2 == 0 {
		return nil
	}

	factors := distinctPrimeFactors(oddPart)
	if len(factors) != 1 {
		return nil
	}
	order := oddPart - oddPart/factors[0]
	orderFactors := distinctPrimeFactors(order)
	generator, err := findGenerator(modulus, order, orderFactors)
	if err != nil {
		return err
	}

	oddOrderFactors := orderFactors[1:]
	step := multiplyMod(generator, generator, modulus)
	value := generator
	for exponent := uint64(1); exponent < order; exponent += 2 {
		if coprimeToFactors(exponent, oddOrderFactors) {
			yield(value)
		}
		value = multiplyMod(value, step, modulus)
	}
	return nil
}

func findGenerator(modulus, order uint64, orderFactors []uint64) (uint64, error) {
	numbers := number.NewService()
	n := new(big.Int).SetUint64(modulus)
	base := new(big.Int)
	one := big.NewInt(1)
	groupOrder := new(big.Int).SetUint64(order)
	testPowers := make([]*big.Int, len(orderFactors))
	for i, prime := range orderFactors {
		testPowers[i] = new(big.Int).SetUint64(order / prime)
	}

candidates:
	for candidate := uint64(2); candidate < modulus; candidate++ {
		base.SetUint64(candidate)
		power, err := numbers.ModPow(base, groupOrder, n)
		if err != nil {
			return 0, err
		}
		if power.Cmp(one) != 0 {
			continue
		}
		for _, exponent := range testPowers {
			power, err := numbers.ModPow(base, exponent, n)
			if err != nil {
				return 0, err
			}
			if power.Cmp(one) == 0 {
				continue candidates
			}
		}
		return candidate, nil
	}
	return 0, fmt.Errorf("no generator found for modulus %d", modulus)
}

func distinctPrimeFactors(value uint64) []uint64 {
	var factors []uint64
	for divisor := uint64(2); divisor <= value/divisor; divisor++ {
		if value%divisor != 0 {
			continue
		}
		factors = append(factors, divisor)
		for value%divisor == 0 {
			value /= divisor
		}
	}
	if value > 1 {
		factors = append(factors, value)
	}
	return factors
}

func coprimeToFactors(value uint64, factors []uint64) bool {
	for _, prime := range factors {
		if value%prime == 0 {
			return false
		}
	}
	return true
}

func multiplyMod(left, right, modulus uint64) uint64 {
	high, low := bits.Mul64(left, right)
	if high == 0 {
		return low % modulus
	}
	_, remainder := bits.Div64(high, low, modulus)
	return remainder
}
