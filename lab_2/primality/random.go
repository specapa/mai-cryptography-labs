package primality

import (
	"crypto/rand"
	"errors"
	"math/big"
)

const (
	trialComposite = iota
	trialPrime
	trialUnknown
)

var (
	trialPrimes  []*big.Int
	trialSquares []*big.Int
)

func init() {
	const limit = 256
	composite := make([]bool, limit+1)
	for p := 2; p*p <= limit; p++ {
		if composite[p] {
			continue
		}
		for m := p * p; m <= limit; m += p {
			composite[m] = true
		}
	}
	for p := 2; p <= limit; p++ {
		if composite[p] {
			continue
		}
		prime := big.NewInt(int64(p))
		trialPrimes = append(trialPrimes, prime)
		trialSquares = append(trialSquares, new(big.Int).Mul(prime, prime))
	}
}

func trialDivide(n *big.Int) int {
	if n == nil || n.Cmp(big.NewInt(2)) < 0 {
		return trialComposite
	}
	rem := new(big.Int)
	for i, prime := range trialPrimes {
		if n.Cmp(trialSquares[i]) < 0 {
			return trialPrime
		}
		if rem.Mod(n, prime).Sign() == 0 {
			return trialComposite
		}
	}
	return trialUnknown
}

func RandomPrime(test Test, bits int, minProbability float64) (*big.Int, error) {
	if test == nil {
		return nil, errors.New("primality: test is nil")
	}
	if bits < 2 {
		return nil, errors.New("primality: bit length must be at least 2")
	}
	const maxAttempts = 100000
	for range maxAttempts {
		candidate, err := randomOdd(bits)
		if err != nil {
			return nil, err
		}
		switch trialDivide(candidate) {
		case trialComposite:
			continue
		case trialPrime:
			return candidate, nil
		}
		prime, err := test.IsPrime(candidate, minProbability)
		if err != nil {
			return nil, err
		}
		if prime {
			return candidate, nil
		}
	}
	return nil, errors.New("primality: failed to draw a prime")
}

func randomOdd(bits int) (*big.Int, error) {
	buf := make([]byte, (bits+7)/8)
	if _, err := rand.Read(buf); err != nil {
		return nil, err
	}
	spare := (8 - bits%8) % 8
	if spare != 0 {
		buf[0] &= byte(0xFF >> spare)
	}
	n := new(big.Int).SetBytes(buf)
	n.SetBit(n, bits-1, 1)
	n.SetBit(n, 0, 1)
	return n, nil
}
