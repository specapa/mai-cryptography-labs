package wiener

import (
	"errors"
	"math/big"
	"testing"

	"lab2/internal/bigutil"
	"lab2/number"
	"lab2/rsa"
)

func TestAttackKnownKey(t *testing.T) {
	numbers := number.NewService()
	p := big.NewInt(1009)
	q := big.NewInt(1013)
	n := new(big.Int).Mul(p, q)
	phi := new(big.Int).Mul(big.NewInt(1008), big.NewInt(1012))
	d := big.NewInt(5)
	e, err := numbers.ModInverse(d, phi)
	if err != nil {
		t.Fatal(err)
	}

	res, err := NewService().Attack(e, n)
	if err != nil {
		t.Fatal(err)
	}
	if res.D.Cmp(d) != 0 {
		t.Fatalf("d = %s, want %s", res.D, d)
	}
	if res.Phi.Cmp(phi) != 0 {
		t.Fatalf("phi = %s, want %s", res.Phi, phi)
	}
	if len(res.Convergents) == 0 || res.Convergents[len(res.Convergents)-1].Den.Cmp(d) != 0 {
		t.Fatal("successful convergent is missing")
	}
	assertConvergents(t, e, n, res.Convergents)
}

func TestGeneratedVulnerableKey(t *testing.T) {
	svc := NewService()
	for range 3 {
		key, err := svc.GenerateVulnerable(32)
		if err != nil {
			t.Fatal(err)
		}
		if !bigutil.WienerVulnerable(key.D, key.N) {
			t.Fatalf("generated d=%s is not vulnerable", key.D)
		}
		if new(big.Int).Mul(key.P, key.Q).Cmp(key.N) != 0 {
			t.Fatal("n != p*q")
		}
		got := new(big.Int).Mod(new(big.Int).Mul(key.E, key.D), key.Phi)
		if got.Cmp(big.NewInt(1)) != 0 {
			t.Fatalf("ed mod phi = %s", got)
		}
		res, err := svc.Attack(key.E, key.N)
		if err != nil {
			t.Fatal(err)
		}
		if res.D.Cmp(key.D) != 0 || res.Phi.Cmp(key.Phi) != 0 {
			t.Fatalf("attack found d=%s phi=%s, key d=%s phi=%s", res.D, res.Phi, key.D, key.Phi)
		}
		assertConvergents(t, key.E, key.N, res.Convergents)
	}
}

func TestSafeKeyResistsWiener(t *testing.T) {
	rsaSvc, err := rsa.NewService(rsa.MillerRabin, 0.99, 32)
	if err != nil {
		t.Fatal(err)
	}
	key := rsaSvc.Key()
	_, err = NewService().Attack(key.E, key.N)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("safe key was broken: %v", err)
	}
}

func TestAttackRejectsBadKey(t *testing.T) {
	if _, err := NewService().Attack(nil, big.NewInt(15)); err != ErrPublicKey {
		t.Fatal(err)
	}
	if _, err := NewService().GenerateVulnerable(8); err != ErrBitLength {
		t.Fatal(err)
	}
}

func assertConvergents(t *testing.T, e, n *big.Int, conv []Convergent) {
	t.Helper()
	numbers := number.NewService()
	prevH, prevK := big.NewInt(1), big.NewInt(0)
	for i, c := range conv {
		if c.Num.Sign() < 0 || c.Den.Sign() <= 0 {
			t.Fatalf("convergent %d is not positive", i)
		}
		if numbers.GCD(c.Num, c.Den).Cmp(big.NewInt(1)) != 0 {
			t.Fatalf("convergent %s/%s is not reduced", c.Num, c.Den)
		}
		det := new(big.Int).Mul(c.Num, prevK)
		det.Sub(det, new(big.Int).Mul(prevH, c.Den))
		want := int64(-1)
		if i%2 == 1 {
			want = 1
		}
		if det.Cmp(big.NewInt(want)) != 0 {
			t.Fatalf("convergent %d determinant %s, want %d", i, det, want)
		}
		prevH, prevK = c.Num, c.Den
	}
	_ = e
	_ = n
}
