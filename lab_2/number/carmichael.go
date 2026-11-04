package number

import "math/big"

func (s *Service) Carmichael(n *big.Int) (*big.Int, error) {
	if !eulerValidateData(n) {
		return nil, ErrInvalidInput
	}
	if n.Cmp(big.NewInt(1)) == 0 {
		return big.NewInt(1), nil
	}
	if n.IsUint64() {
		return new(big.Int).SetUint64(carmichaelUint(n.Uint64())), nil
	}
	return s.carmichaelBig(n), nil
}

func carmichaelUint(n uint64) uint64 {
	lambda := uint64(1)
	if n%2 == 0 {
		k := 0
		for n%2 == 0 {
			n /= 2
			k++
		}
		lambda = lcmUint(lambda, carmichaelPower2(k))
	}
	for p := uint64(3); p <= n/p; p += 2 {
		if n%p != 0 {
			continue
		}
		pk := uint64(1)
		for n%p == 0 {
			n /= p
			pk *= p
		}
		lambda = lcmUint(lambda, pk/p*(p-1))
	}
	if n > 1 {
		lambda = lcmUint(lambda, n-1)
	}
	return lambda
}

func carmichaelPower2(k int) uint64 {
	switch {
	case k <= 1:
		return 1
	case k == 2:
		return 2
	default:
		return uint64(1) << uint(k-2)
	}
}

func lcmUint(a, b uint64) uint64 {
	if a == 0 || b == 0 {
		return 0
	}
	return a / gcdUint(a, b) * b
}

func gcdUint(a, b uint64) uint64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

type primePower struct {
	p *big.Int
	k int
}

func (s *Service) carmichaelBig(n *big.Int) *big.Int {
	lambda := big.NewInt(1)
	for _, f := range s.factorize(n) {
		lambda = s.lcm(lambda, carmichaelPrimePower(f.p, f.k))
	}
	return lambda
}

func carmichaelPrimePower(p *big.Int, k int) *big.Int {
	if p.Cmp(big.NewInt(2)) == 0 && k >= 3 {
		return new(big.Int).Lsh(big.NewInt(1), uint(k-2))
	}
	pow := big.NewInt(1)
	for i := 1; i < k; i++ {
		pow.Mul(pow, p)
	}
	return pow.Mul(pow, new(big.Int).Sub(p, big.NewInt(1)))
}

func (s *Service) lcm(a, b *big.Int) *big.Int {
	g := s.GCD(a, b)
	quot := new(big.Int).Quo(a, g)
	return quot.Mul(quot, b)
}

func (s *Service) factorize(n *big.Int) []primePower {
	rest := new(big.Int).Set(n)
	var factors []primePower

	if rest.Bit(0) == 0 {
		k := 0
		for rest.Bit(0) == 0 {
			rest.Rsh(rest, 1)
			k++
		}
		factors = append(factors, primePower{p: big.NewInt(2), k: k})
	}

	p := big.NewInt(3)
	rem := new(big.Int)
	for {
		square := new(big.Int).Mul(p, p)
		if square.Cmp(rest) > 0 {
			break
		}
		if rem.Mod(rest, p).Sign() == 0 {
			k := 0
			for rem.Sign() == 0 {
				rest.Quo(rest, p)
				k++
				rem.Mod(rest, p)
			}
			factors = append(factors, primePower{p: new(big.Int).Set(p), k: k})
		}
		s.fastAddUint(p, 2)
	}

	if rest.Cmp(big.NewInt(1)) > 0 {
		factors = append(factors, primePower{p: new(big.Int).Set(rest), k: 1})
	}
	return factors
}
