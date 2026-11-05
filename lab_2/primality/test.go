package primality

import (
	"crypto/rand"
	"errors"
	"io"
	"math"
	"math/big"

	"lab2/number"
)

var (
	ErrProbability = errors.New("primality: minimum probability must be in [0.5, 1)")
	ErrNilValue    = errors.New("primality: value is nil")
)

type Test interface {
	IsPrime(n *big.Int, minProbability float64) (bool, error)
}

type Base struct {
	numbers      *number.Service
	random       io.Reader
	failureBound float64
	oneIteration func(n, witness *big.Int) (bool, error)
}

func newBase(numbers *number.Service, failureBound float64) Base {
	if numbers == nil {
		numbers = number.NewService()
	}
	return Base{
		numbers:      numbers,
		random:       rand.Reader,
		failureBound: failureBound,
	}
}

const maxRounds = 128

func (b *Base) IsPrime(n *big.Int, minProbability float64) (bool, error) {
	if b == nil || b.oneIteration == nil || b.numbers == nil {
		return false, errors.New("primality: test is not initialized")
	}
	if n == nil {
		return false, ErrNilValue
	}
	if invalidProbability(minProbability) {
		return false, ErrProbability
	}
	if n.Cmp(big.NewInt(2)) < 0 {
		return false, nil
	}
	if n.Cmp(big.NewInt(2)) == 0 || n.Cmp(big.NewInt(3)) == 0 {
		return true, nil
	}
	if n.Bit(0) == 0 {
		return false, nil
	}

	rounds, err := roundCount(minProbability, b.failureBound)
	if err != nil {
		return false, err
	}

	span := new(big.Int).Sub(n, big.NewInt(3))
	if span.Sign() <= 0 {
		return false, errors.New("primality: witness range is empty")
	}
	two := big.NewInt(2)
	for range rounds {
		offset, err := rand.Int(b.random, span)
		if err != nil {
			return false, err
		}
		witness := offset.Add(offset, two)
		passed, err := b.oneIteration(n, witness)
		if err != nil {
			return false, err
		}
		if !passed {
			return false, nil
		}
	}
	return true, nil
}

func invalidProbability(p float64) bool {
	return math.IsNaN(p) || p < 0.5 || p >= 1
}

var (
	_ Test = (*Fermat)(nil)
	_ Test = (*SolovayStrassen)(nil)
	_ Test = (*MillerRabin)(nil)
)

func roundCount(minProbability, failureBound float64) (int, error) {
	if failureBound <= 0 || failureBound >= 1 {
		return 0, errors.New("primality: invalid failure bound")
	}
	target := 1 - minProbability
	k := math.Ceil(math.Log(target) / math.Log(failureBound))
	if math.IsNaN(k) || math.IsInf(k, 0) || k > maxRounds {
		return 0, ErrProbability
	}
	if k < 1 {
		return 1, nil
	}
	return int(k), nil
}
