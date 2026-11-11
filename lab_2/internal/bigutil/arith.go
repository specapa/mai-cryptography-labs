package bigutil

import "math/big"

func FloorKthRoot(n *big.Int, k int) *big.Int {
	if n == nil || n.Sign() <= 0 || k <= 0 {
		return big.NewInt(0)
	}
	if k == 1 || n.Cmp(big.NewInt(1)) == 0 {
		return new(big.Int).Set(n)
	}

	lo := big.NewInt(0)
	hiBits := (n.BitLen()+k-1)/k + 1
	hi := new(big.Int).Lsh(big.NewInt(1), uint(hiBits))
	one := big.NewInt(1)
	mid := new(big.Int)
	for new(big.Int).Sub(hi, lo).Cmp(one) > 0 {
		mid.Add(lo, hi)
		mid.Rsh(mid, 1)
		if intPow(mid, k).Cmp(n) <= 0 {
			lo.Set(mid)
		} else {
			hi.Set(mid)
		}
	}
	return lo
}

func FloorSqrt(n *big.Int) *big.Int {
	return FloorKthRoot(n, 2)
}

func IsSquare(n *big.Int) (*big.Int, bool) {
	if n == nil || n.Sign() < 0 {
		return nil, false
	}
	root := FloorSqrt(n)
	if new(big.Int).Mul(root, root).Cmp(n) != 0 {
		return nil, false
	}
	return root, true
}

func WienerVulnerable(d, n *big.Int) bool {
	if d == nil || n == nil || d.Sign() <= 0 || n.Sign() <= 0 {
		return true
	}
	triple := new(big.Int).Mul(big.NewInt(3), d)
	square := new(big.Int).Mul(triple, triple)
	square.Mul(square, square)
	return square.Cmp(n) < 0
}

func intPow(base *big.Int, k int) *big.Int {
	result := big.NewInt(1)
	for range k {
		result.Mul(result, base)
	}
	return result
}
