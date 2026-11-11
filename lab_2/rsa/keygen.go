package rsa

import (
	"errors"
	"math"
	"math/big"

	"lab2/internal/bigutil"
	"lab2/number"
	"lab2/primality"
)

const minBitLength = 16

var (
	ErrProbability = errors.New("rsa: minimum probability must be in [0.5, 1)")
	ErrBitLength   = errors.New("rsa: prime bit length must be at least 16")
	ErrTest        = errors.New("rsa: unknown primality test")
	ErrKeyGen      = errors.New("rsa: failed to generate a key pair")
)

type PrimalityTest int

const (
	Fermat PrimalityTest = iota
	SolovayStrassen
	MillerRabin
)

func (k PrimalityTest) String() string {
	switch k {
	case Fermat:
		return "Fermat"
	case SolovayStrassen:
		return "Solovay-Strassen"
	case MillerRabin:
		return "Miller-Rabin"
	default:
		return "unknown"
	}
}

type Key struct {
	P, Q, N, E, D, Phi *big.Int
}

func (k Key) Clone() Key {
	return Key{
		P:   cloneInt(k.P),
		Q:   cloneInt(k.Q),
		N:   cloneInt(k.N),
		E:   cloneInt(k.E),
		D:   cloneInt(k.D),
		Phi: cloneInt(k.Phi),
	}
}

func cloneInt(z *big.Int) *big.Int {
	if z == nil {
		return nil
	}
	return new(big.Int).Set(z)
}

type Keygen struct {
	numbers        *number.Service
	test           primality.Test
	kind           PrimalityTest
	minProbability float64
	bitLength      int
}

func NewKeygen(kind PrimalityTest, minProbability float64, bitLength int) (*Keygen, error) {
	if math.IsNaN(minProbability) || minProbability < 0.5 || minProbability >= 1 {
		return nil, ErrProbability
	}
	if bitLength < minBitLength {
		return nil, ErrBitLength
	}
	numbers := number.NewService()
	test, err := newPrimeTest(kind, numbers)
	if err != nil {
		return nil, err
	}
	return &Keygen{
		numbers:        numbers,
		test:           test,
		kind:           kind,
		minProbability: minProbability,
		bitLength:      bitLength,
	}, nil
}

func newPrimeTest(kind PrimalityTest, numbers *number.Service) (primality.Test, error) {
	switch kind {
	case Fermat:
		return primality.NewFermat(numbers), nil
	case SolovayStrassen:
		return primality.NewSolovayStrassen(numbers), nil
	case MillerRabin:
		return primality.NewMillerRabin(numbers), nil
	default:
		return nil, ErrTest
	}
}

const maxKeyAttempts = 10000

func (g *Keygen) Generate() (Key, error) {
	if g == nil || g.test == nil {
		return Key{}, ErrKeyGen
	}
	need := minPrimeGap(g.bitLength)
	for range maxKeyAttempts {
		p, err := primality.RandomPrime(g.test, g.bitLength, g.minProbability)
		if err != nil {
			return Key{}, err
		}
		q, err := primality.RandomPrime(g.test, g.bitLength, g.minProbability)
		if err != nil {
			return Key{}, err
		}
		if p.Cmp(q) == 0 {
			continue
		}
		if p.Cmp(q) < 0 {
			p, q = q, p
		}
		gap := new(big.Int).Sub(p, q)
		if gap.Cmp(need) <= 0 {
			continue
		}

		n := new(big.Int).Mul(p, q)
		phi := new(big.Int).Mul(
			new(big.Int).Sub(p, big.NewInt(1)),
			new(big.Int).Sub(q, big.NewInt(1)),
		)
		e, d, ok := chooseExponent(g.numbers, phi)
		if !ok || !WienerSafe(d, n) {
			continue
		}
		return Key{P: p, Q: q, N: n, E: e, D: d, Phi: phi}, nil
	}
	return Key{}, ErrKeyGen
}

func minPrimeGap(bitLength int) *big.Int {
	extra := bitLength / 2
	if extra > 64 {
		extra = 64
	}
	if extra < 8 {
		extra = 8
	}
	shift := (bitLength + extra) / 2
	if shift >= bitLength-2 {
		shift = bitLength / 2
		if shift < 1 {
			shift = 1
		}
	}
	return new(big.Int).Lsh(big.NewInt(1), uint(shift))
}

func FermatSafe(p, q *big.Int, bitLength int) bool {
	if p == nil || q == nil || bitLength < 2 {
		return false
	}
	gap := new(big.Int).Abs(new(big.Int).Sub(p, q))
	return gap.Cmp(minPrimeGap(bitLength)) > 0
}

func WienerSafe(d, n *big.Int) bool {
	return !bigutil.WienerVulnerable(d, n)
}

func chooseExponent(numbers *number.Service, phi *big.Int) (*big.Int, *big.Int, bool) {
	for _, candidate := range []int64{65537, 257, 17, 5, 3} {
		e := big.NewInt(candidate)
		if e.Cmp(phi) >= 0 {
			continue
		}
		d, err := numbers.ModInverse(e, phi)
		if err != nil || d.Cmp(big.NewInt(1)) <= 0 {
			continue
		}
		return e, d, true
	}
	return nil, nil, false
}
