package primality

import (
	"math/big"

	"lab2/number"
)

const solovayFailure = 0.5

type SolovayStrassen struct {
	Base
}

func NewSolovayStrassen(numbers *number.Service) *SolovayStrassen {
	t := &SolovayStrassen{Base: newBase(numbers, solovayFailure)}
	t.oneIteration = t.iteration
	return t
}

func (t *SolovayStrassen) iteration(n, witness *big.Int) (bool, error) {
	if t.numbers.GCD(witness, n).Cmp(big.NewInt(1)) != 0 {
		return false, nil
	}
	jacobi, err := t.numbers.Jacobi(witness, n)
	if err != nil {
		return false, err
	}
	exp := new(big.Int).Sub(n, big.NewInt(1))
	exp.Rsh(exp, 1)
	pow, err := t.numbers.ModPow(witness, exp, n)
	if err != nil {
		return false, err
	}

	var want *big.Int
	switch jacobi.Sign() {
	case 1:
		want = big.NewInt(1)
	case -1:
		want = new(big.Int).Sub(n, big.NewInt(1))
	default:
		return false, nil
	}
	return pow.Cmp(want) == 0, nil
}
