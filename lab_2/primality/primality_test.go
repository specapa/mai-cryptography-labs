package primality

import (
	"math"
	"math/big"
	"testing"

	"lab2/number"
)

func tests(svc *number.Service) []Test {
	return []Test{NewFermat(svc), NewSolovayStrassen(svc), NewMillerRabin(svc)}
}

func TestIsPrimeRejectsBadArguments(t *testing.T) {
	svc := number.NewService()
	for _, test := range tests(svc) {
		if _, err := test.IsPrime(nil, 0.9); err != ErrNilValue {
			t.Fatalf("nil: got %v", err)
		}
		for _, p := range []float64{0.49, 1, 2, math.NaN(), math.Inf(1)} {
			if _, err := test.IsPrime(big.NewInt(5), p); err != ErrProbability {
				t.Fatalf("p=%v: got %v", p, err)
			}
		}
	}
}

func TestIsPrimeClassifiesKnownValues(t *testing.T) {
	svc := number.NewService()
	primes := []*big.Int{
		big.NewInt(2),
		big.NewInt(3),
		big.NewInt(97),
		big.NewInt(997),
		big.NewInt(1009),
		big.NewInt(2147483647),
	}
	bigPrime, _ := new(big.Int).SetString("1000000000000037", 10)
	primes = append(primes, bigPrime)

	composites := []*big.Int{
		big.NewInt(1),
		big.NewInt(4),
		big.NewInt(9),
		big.NewInt(15),
		big.NewInt(25),
		big.NewInt(35),
		big.NewInt(91),
	}
	carmichael := []*big.Int{big.NewInt(561), big.NewInt(1105), big.NewInt(1729)}

	const sure = 0.999999
	for _, test := range tests(svc) {
		for _, n := range primes {
			original := new(big.Int).Set(n)
			got, err := test.IsPrime(n, sure)
			if err != nil || !got {
				t.Fatalf("%T(%s) = %v, %v; want prime", test, n, got, err)
			}
			if n.Cmp(original) != 0 {
				t.Fatalf("%T mutated the argument", test)
			}
		}
		for _, n := range composites {
			got, err := test.IsPrime(n, sure)
			if err != nil || got {
				t.Fatalf("%T(%s) = %v, %v; want composite", test, n, got, err)
			}
		}
	}
	for _, test := range []Test{NewSolovayStrassen(svc), NewMillerRabin(svc)} {
		for _, n := range carmichael {
			got, err := test.IsPrime(n, sure)
			if err != nil || got {
				t.Fatalf("%T(%s) = %v, %v; want composite", test, n, got, err)
			}
		}
	}
}

func TestIterationsOnFixedWitnesses(t *testing.T) {
	svc := number.NewService()
	fermat := NewFermat(svc)
	solovay := NewSolovayStrassen(svc)
	miller := NewMillerRabin(svc)

	if ok, err := fermat.iteration(big.NewInt(97), big.NewInt(2)); err != nil || !ok {
		t.Fatalf("fermat prime round: %v %v", ok, err)
	}
	if ok, err := fermat.iteration(big.NewInt(9), big.NewInt(2)); err != nil || ok {
		t.Fatalf("fermat composite round: %v %v", ok, err)
	}
	if ok, err := solovay.iteration(big.NewInt(15), big.NewInt(2)); err != nil || ok {
		t.Fatalf("solovay composite round: %v %v", ok, err)
	}
	if ok, err := solovay.iteration(big.NewInt(13), big.NewInt(2)); err != nil || !ok {
		t.Fatalf("solovay prime round: %v %v", ok, err)
	}
	if ok, err := miller.iteration(big.NewInt(97), big.NewInt(2)); err != nil || !ok {
		t.Fatalf("miller prime round: %v %v", ok, err)
	}
	if ok, err := miller.iteration(big.NewInt(91), big.NewInt(2)); err != nil || ok {
		t.Fatalf("miller composite round: %v %v", ok, err)
	}
}

func TestNoWitnessAcceptsNine(t *testing.T) {
	svc := number.NewService()
	n := big.NewInt(9)
	for _, test := range []interface {
		iteration(n, witness *big.Int) (bool, error)
	}{NewFermat(svc), NewSolovayStrassen(svc), NewMillerRabin(svc)} {
		for a := int64(2); a <= 7; a++ {
			ok, err := test.iteration(n, big.NewInt(a))
			if err != nil || ok {
				t.Fatalf("%T accepts base %d: %v %v", test, a, ok, err)
			}
		}
	}
}

func TestRandomPrime(t *testing.T) {
	svc := number.NewService()
	test := NewMillerRabin(svc)
	for _, bits := range []int{8, 16, 32} {
		p, err := RandomPrime(test, bits, 0.99)
		if err != nil {
			t.Fatal(err)
		}
		if p.BitLen() != bits || p.Bit(0) != 1 {
			t.Fatalf("bits=%d prime=%s", bits, p)
		}
		ok, err := test.IsPrime(p, 0.999999)
		if err != nil || !ok {
			t.Fatalf("generated %s is not prime: %v %v", p, ok, err)
		}
	}
}

func TestTrialDivide(t *testing.T) {
	if trialDivide(big.NewInt(97)) != trialPrime {
		t.Fatal("97")
	}
	if trialDivide(big.NewInt(91)) != trialComposite {
		t.Fatal("91")
	}
	if trialDivide(big.NewInt(1)) != trialComposite {
		t.Fatal("1")
	}
	if trialDivide(big.NewInt(65537)) != trialUnknown {
		t.Fatal("65537")
	}
}
