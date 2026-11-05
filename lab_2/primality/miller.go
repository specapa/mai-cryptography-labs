package primality

import (
	"math/big"

	"lab2/number"
)

const millerFailure = 0.25

type MillerRabin struct {
	Base
}

func NewMillerRabin(numbers *number.Service) *MillerRabin {
	t := &MillerRabin{Base: newBase(numbers, millerFailure)}
	t.oneIteration = t.iteration
	return t
}

func (t *MillerRabin) iteration(n, witness *big.Int) (bool, error) {
	nm1 := new(big.Int).Sub(n, big.NewInt(1))
	d := new(big.Int).Set(nm1)
	s := 0
	for d.Bit(0) == 0 {
		d.Rsh(d, 1)
		s++
	}

	x, err := t.numbers.ModPow(witness, d, n)
	if err != nil {
		return false, err
	}
	if x.Cmp(big.NewInt(1)) == 0 || x.Cmp(nm1) == 0 {
		return true, nil
	}
	for r := 1; r < s; r++ {
		x.Mul(x, x)
		x.Mod(x, n)
		if x.Cmp(nm1) == 0 {
			return true, nil
		}
		if x.Cmp(big.NewInt(1)) == 0 {
			return false, nil
		}
	}
	return false, nil
}
