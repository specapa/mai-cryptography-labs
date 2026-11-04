package number

import (
	"errors"
	"math/big"
)

var ErrInvalidSymbolArg = errors.New("symbol arguments are out of domain")

func (s *Service) Legendre(a, p *big.Int) (*big.Int, error) {
	if a == nil || p == nil || p.Cmp(big.NewInt(2)) <= 0 || p.Bit(0) == 0 {
		return nil, ErrInvalidSymbolArg
	}

	base := new(big.Int).Mod(a, p)
	if base.Sign() == 0 {
		return big.NewInt(0), nil
	}

	exp := new(big.Int).Sub(p, big.NewInt(1))
	exp.Rsh(exp, 1)
	pow, err := s.ModPow(base, exp, p)
	if err != nil {
		return nil, err
	}

	switch {
	case pow.Cmp(big.NewInt(1)) == 0:
		return big.NewInt(1), nil
	case pow.Cmp(new(big.Int).Sub(p, big.NewInt(1))) == 0:
		return big.NewInt(-1), nil
	default:
		return nil, ErrInvalidSymbolArg
	}
}

func (s *Service) Jacobi(a, n *big.Int) (*big.Int, error) {
	if a == nil || n == nil || n.Sign() <= 0 || n.Bit(0) == 0 {
		return nil, ErrInvalidSymbolArg
	}

	aa := new(big.Int).Mod(a, n)
	nn := new(big.Int).Set(n)
	sign := 1

	for aa.Sign() != 0 {
		for aa.Bit(0) == 0 {
			aa.Rsh(aa, 1)
			switch lowBits(nn, 7) {
			case 3, 5:
				sign = -sign
			}
		}

		aa, nn = nn, aa
		if lowBits(aa, 3) == 3 && lowBits(nn, 3) == 3 {
			sign = -sign
		}
		aa.Mod(aa, nn)
	}

	if nn.Cmp(big.NewInt(1)) != 0 {
		return big.NewInt(0), nil
	}
	return big.NewInt(int64(sign)), nil
}

func lowBits(z *big.Int, mask uint) uint {
	if z.Sign() == 0 {
		return 0
	}
	return uint(z.Bits()[0]) & mask
}
