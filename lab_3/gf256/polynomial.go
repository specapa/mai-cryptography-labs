package gf256

import "math/big"

func divide(dividend, divisor *big.Int) (quotient, remainder *big.Int) {
	quotient = new(big.Int)
	remainder = new(big.Int).Set(dividend)
	shifted := new(big.Int)
	for remainder.BitLen() >= divisor.BitLen() {
		shift := remainder.BitLen() - divisor.BitLen()
		quotient.SetBit(quotient, shift, 1)
		remainder.Xor(remainder, shifted.Lsh(divisor, uint(shift)))
	}
	return quotient, remainder
}

func polynomialGCD(a, b *big.Int) *big.Int {
	for b.Sign() != 0 {
		_, remainder := divide(a, b)
		a, b = b, remainder
	}
	return a
}

func berlekampKernel(polynomial *big.Int) []*big.Int {
	degree := polynomial.BitLen() - 1
	rows := make([]big.Int, degree)
	reducedPower := big.NewInt(1)
	for column := 0; column < degree; column++ {
		for row := 0; row < degree; row++ {
			rows[row].SetBit(&rows[row], column, reducedPower.Bit(row))
		}
		rows[column].SetBit(&rows[column], column, 1-rows[column].Bit(column))
		_, reducedPower = divide(reducedPower.Lsh(reducedPower, 2), polynomial)
	}

	pivots := make([]int, 0, degree)
	freeColumns := make([]int, 0, degree)
	for column := 0; column < degree; column++ {
		pivotRow := len(pivots)
		candidate := pivotRow
		for candidate < degree && rows[candidate].Bit(column) == 0 {
			candidate++
		}
		if candidate == degree {
			freeColumns = append(freeColumns, column)
			continue
		}
		rows[pivotRow], rows[candidate] = rows[candidate], rows[pivotRow]
		for row := 0; row < degree; row++ {
			if row != pivotRow && rows[row].Bit(column) != 0 {
				rows[row].Xor(&rows[row], &rows[pivotRow])
			}
		}
		pivots = append(pivots, column)
	}

	kernel := make([]*big.Int, 0, len(freeColumns))
	for _, column := range freeColumns {
		solution := new(big.Int)
		solution.SetBit(solution, column, 1)
		for row, pivot := range pivots {
			solution.SetBit(solution, pivot, rows[row].Bit(column))
		}
		kernel = append(kernel, solution)
	}
	return kernel
}
