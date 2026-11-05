package primality

import (
	"math/big"

	"lab2/number"
)

const fermatFailure = 0.5

type Fermat struct {
	Base
}

func NewFermat(numbers *number.Service) *Fermat {
	t := &Fermat{Base: newBase(numbers, fermatFailure)}
	t.oneIteration = t.iteration
	return t
}

func (t *Fermat) iteration(n, witness *big.Int) (bool, error) {
	if t.numbers.GCD(witness, n).Cmp(big.NewInt(1)) != 0 {
		return false, nil
	}
	pow, err := t.numbers.ModPow(witness, new(big.Int).Sub(n, big.NewInt(1)), n)
	if err != nil {
		return false, err
	}
	return pow.Cmp(big.NewInt(1)) == 0, nil
}
