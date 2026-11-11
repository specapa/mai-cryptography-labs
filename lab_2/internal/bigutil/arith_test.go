package bigutil

import (
	"math/big"
	"testing"
)

func TestFloorSqrt(t *testing.T) {
	for i := int64(0); i <= 10000; i++ {
		n := big.NewInt(i)
		root := FloorSqrt(n)
		sq := new(big.Int).Mul(root, root)
		next := new(big.Int).Add(root, big.NewInt(1))
		next.Mul(next, next)
		if sq.Cmp(n) > 0 || next.Cmp(n) <= 0 {
			t.Fatalf("sqrt(%d) = %s", i, root)
		}
	}
}

func TestFloorKthRoot(t *testing.T) {
	n := big.NewInt(1022116)
	if got := FloorKthRoot(n, 4); got.Cmp(big.NewInt(31)) != 0 {
		t.Fatalf("fourth root = %s, want 31", got)
	}
	if got := FloorKthRoot(big.NewInt(81), 4); got.Cmp(big.NewInt(3)) != 0 {
		t.Fatalf("fourth root(81) = %s", got)
	}
}

func TestWienerBound(t *testing.T) {
	n := big.NewInt(1022117)
	if !WienerVulnerable(big.NewInt(5), n) {
		t.Fatal("d=5 must be below the Wiener bound")
	}
	if WienerVulnerable(big.NewInt(65537), n) {
		t.Fatal("d=65537 is above the Wiener bound")
	}
}
