package wiener

import (
	"errors"
	"math/big"

	"lab2/internal/bigutil"
	"lab2/number"
	"lab2/primality"
)

var (
	ErrPublicKey = errors.New("wiener: public key is invalid")
	ErrNotFound  = errors.New("wiener: private exponent was not found")
	ErrBitLength = errors.New("wiener: prime bit length must be at least 16")
	ErrGenerate  = errors.New("wiener: failed to generate a vulnerable key")
)

type Convergent struct {
	Num *big.Int
	Den *big.Int
}

type Result struct {
	D           *big.Int
	Phi         *big.Int
	Convergents []Convergent
}

type Key struct {
	P, Q, N, E, D, Phi *big.Int
}

type Service struct {
	numbers *number.Service
	primes  primality.Test
}

func NewService() *Service {
	numbers := number.NewService()
	return &Service{
		numbers: numbers,
		primes:  primality.NewMillerRabin(numbers),
	}
}

func (s *Service) Attack(e, n *big.Int) (*Result, error) {
	if e == nil || n == nil || e.Cmp(big.NewInt(1)) <= 0 || n.Cmp(big.NewInt(2)) <= 0 {
		return nil, ErrPublicKey
	}

	u := new(big.Int).Set(e)
	v := new(big.Int).Set(n)
	hPrev, h := big.NewInt(0), big.NewInt(1)
	kPrev, k := big.NewInt(1), big.NewInt(0)

	var convergents []Convergent
	quot := new(big.Int)
	rem := new(big.Int)
	for v.Sign() != 0 {
		quot.QuoRem(u, v, rem)
		nextH := new(big.Int).Add(new(big.Int).Mul(quot, h), hPrev)
		nextK := new(big.Int).Add(new(big.Int).Mul(quot, k), kPrev)
		convergents = append(convergents, Convergent{
			Num: new(big.Int).Set(nextH),
			Den: new(big.Int).Set(nextK),
		})
		if d, phi, ok := recoverPrivate(e, n, nextH, nextK); ok {
			return &Result{D: d, Phi: phi, Convergents: convergents}, nil
		}
		u.Set(v)
		v.Set(rem)
		hPrev, h = h, nextH
		kPrev, k = k, nextK
	}
	return nil, ErrNotFound
}

func recoverPrivate(e, n, num, den *big.Int) (*big.Int, *big.Int, bool) {
	if num.Sign() <= 0 || den.Sign() <= 0 {
		return nil, nil, false
	}
	ed1 := new(big.Int).Sub(new(big.Int).Mul(e, den), big.NewInt(1))
	rem := new(big.Int)
	phi := new(big.Int)
	phi.QuoRem(ed1, num, rem)
	if rem.Sign() != 0 || phi.Sign() <= 0 || phi.Cmp(n) >= 0 {
		return nil, nil, false
	}

	sum := new(big.Int).Add(new(big.Int).Sub(n, phi), big.NewInt(1))
	disc := new(big.Int).Sub(new(big.Int).Mul(sum, sum), new(big.Int).Lsh(n, 2))
	root, exact := bigutil.IsSquare(disc)
	if !exact || sum.Bit(0) != root.Bit(0) {
		return nil, nil, false
	}

	p := new(big.Int).Rsh(new(big.Int).Add(sum, root), 1)
	q := new(big.Int).Rsh(new(big.Int).Sub(sum, root), 1)
	if p.Cmp(big.NewInt(1)) <= 0 || q.Cmp(big.NewInt(1)) <= 0 {
		return nil, nil, false
	}
	if new(big.Int).Mul(p, q).Cmp(n) != 0 {
		return nil, nil, false
	}
	expect := new(big.Int).Mul(
		new(big.Int).Sub(p, big.NewInt(1)),
		new(big.Int).Sub(q, big.NewInt(1)),
	)
	if expect.Cmp(phi) != 0 {
		return nil, nil, false
	}
	return new(big.Int).Set(den), phi, true
}
