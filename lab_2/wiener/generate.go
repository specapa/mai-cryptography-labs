package wiener

import (
	"crypto/rand"
	"math/big"

	"lab2/internal/bigutil"
	"lab2/primality"
)

const (
	vulnerableMinBits = 16
	vulnerableProb    = 0.999999
	maxGenerateTries  = 1000
	maxCoprimeSteps   = 256
)

func (s *Service) GenerateVulnerable(bitLength int) (*Key, error) {
	if s == nil || s.primes == nil {
		return nil, ErrGenerate
	}
	if bitLength < vulnerableMinBits {
		return nil, ErrBitLength
	}

	for range maxGenerateTries {
		p, err := primality.RandomPrime(s.primes, bitLength, vulnerableProb)
		if err != nil {
			return nil, err
		}
		q, err := primality.RandomPrime(s.primes, bitLength, vulnerableProb)
		if err != nil {
			return nil, err
		}
		if p.Cmp(q) == 0 {
			continue
		}
		if p.Cmp(q) < 0 {
			p, q = q, p
		}

		n := new(big.Int).Mul(p, q)
		phi := new(big.Int).Mul(
			new(big.Int).Sub(p, big.NewInt(1)),
			new(big.Int).Sub(q, big.NewInt(1)),
		)
		dMax := maxWienerD(n)
		if dMax.Cmp(big.NewInt(3)) < 0 {
			continue
		}
		d, err := randomOdd(big.NewInt(3), dMax)
		if err != nil {
			return nil, err
		}
		if !coprimePrivate(s, d, phi, n, dMax) {
			continue
		}
		exponent, err := s.numbers.ModInverse(d, phi)
		if err != nil || exponent.Cmp(big.NewInt(1)) <= 0 || !bigutil.WienerVulnerable(d, n) {
			continue
		}
		return &Key{
			P:   p,
			Q:   q,
			N:   n,
			E:   exponent,
			D:   new(big.Int).Set(d),
			Phi: phi,
		}, nil
	}
	return nil, ErrGenerate
}

func maxWienerD(n *big.Int) *big.Int {
	limit := new(big.Int).Sub(n, big.NewInt(1))
	root := bigutil.FloorKthRoot(limit, 4)
	return root.Quo(root, big.NewInt(3))
}

func coprimePrivate(s *Service, d, phi, n, dMax *big.Int) bool {
	start := new(big.Int).Set(d)
	for range maxCoprimeSteps {
		if d.Cmp(big.NewInt(1)) > 0 && d.Cmp(dMax) <= 0 &&
			bigutil.WienerVulnerable(d, n) &&
			s.numbers.GCD(d, phi).Cmp(big.NewInt(1)) == 0 {
			return true
		}
		next := new(big.Int).Add(d, big.NewInt(2))
		if next.Cmp(dMax) > 0 {
			next.SetInt64(3)
		}
		if next.Cmp(start) == 0 {
			return false
		}
		d.Set(next)
	}
	return false
}

func randomOdd(lo, hi *big.Int) (*big.Int, error) {
	span := new(big.Int).Sub(hi, lo)
	span.Add(span, big.NewInt(1))
	offset, err := rand.Int(rand.Reader, span)
	if err != nil {
		return nil, err
	}
	d := offset.Add(offset, lo)
	if d.Bit(0) == 0 {
		if d.Cmp(hi) < 0 {
			d.Add(d, big.NewInt(1))
		} else {
			d.Sub(d, big.NewInt(1))
		}
	}
	return d, nil
}
