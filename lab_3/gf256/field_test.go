package gf256

import (
	"errors"
	"math/big"
	"slices"
	"testing"
)

func TestDegreeEightModuli(t *testing.T) {
	service := Service{}
	moduli := service.IrreducibleModuli()
	if len(moduli) != 30 || !slices.Contains(moduli, byte(0x1b)) {
		t.Fatalf("unexpected degree-eight moduli: % x", moduli)
	}
	for i := 0; i < 256; i++ {
		polynomial := big.NewInt(int64(i) | 0x100)
		factors, err := service.Factor(polynomial)
		if err != nil {
			t.Fatal(err)
		}
		if irreducible := len(factors) == 1; irreducible != service.IsIrreducible(byte(i)) {
			t.Fatalf("disagreement on polynomial %#x: factors %#x", polynomial, factors)
		}
	}
}

func TestArithmetic(t *testing.T) {
	service := Service{}
	if sum := service.Add(0x57, 0x83); sum != 0xd4 {
		t.Fatalf("got sum %02x", sum)
	}
	if product, err := service.Multiply(0x57, 0x83, 0x1b); product != 0xc1 || err != nil {
		t.Fatalf("got product %02x, %v", product, err)
	}
	if inverse, err := service.Inverse(0x53, 0x1b); inverse != 0xca || err != nil {
		t.Fatalf("got inverse %02x, %v", inverse, err)
	}
	for _, modulus := range service.IrreducibleModuli() {
		field, err := service.NewField(modulus)
		if err != nil {
			t.Fatal(err)
		}
		for i := 1; i < 256; i++ {
			value := byte(i)
			inverse, err := field.Inverse(value)
			if err != nil || field.Multiply(value, inverse) != 1 {
				t.Fatalf("incorrect inverse for %02x modulo 1%02x: %02x, %v", value, modulus, inverse, err)
			}
		}
	}

	if _, err := service.Multiply(0x57, 0x83, 0x01); !errors.Is(err, ErrReducibleModulus) {
		t.Fatalf("invalid multiplication modulus: %v", err)
	}
	if _, err := service.Inverse(0x53, 0x01); !errors.Is(err, ErrReducibleModulus) {
		t.Fatalf("invalid inversion modulus: %v", err)
	}
	if _, err := service.Inverse(0, 0x1b); !errors.Is(err, ErrZeroInverse) {
		t.Fatalf("zero inverse: %v", err)
	}
}

func TestFactorLargePolynomialWithMultiplicity(t *testing.T) {
	service := Service{}
	expected := []int64{2, 2, 2, 3, 3, 7, 7, 7}
	for _, modulus := range service.IrreducibleModuli()[:10] {
		expected = append(expected, int64(modulus)|0x100)
	}
	polynomial := big.NewInt(1)
	for _, encoded := range expected {
		factor := big.NewInt(encoded)
		product := new(big.Int)
		for position := 0; position < factor.BitLen(); position++ {
			if factor.Bit(position) != 0 {
				product.Xor(product, new(big.Int).Lsh(polynomial, uint(position)))
			}
		}
		polynomial = product
	}
	if polynomial.BitLen() <= 65 {
		t.Fatalf("test polynomial degree is only %d", polynomial.BitLen()-1)
	}
	original := new(big.Int).Set(polynomial)
	actual, err := service.Factor(polynomial)
	if err != nil {
		t.Fatal(err)
	}
	if polynomial.Cmp(original) != 0 {
		t.Fatal("factorization mutated the input")
	}
	if len(actual) != len(expected) {
		t.Fatalf("got factors %#x, expected %#x", actual, expected)
	}
	for i, want := range expected {
		if actual[i].Cmp(big.NewInt(want)) != 0 {
			t.Fatalf("factor %d: got %#x, want %#x", i, actual[i], want)
		}
	}
	for _, input := range []*big.Int{nil, big.NewInt(0), big.NewInt(-1)} {
		if _, err := service.Factor(input); err == nil {
			t.Fatalf("expected error for %v", input)
		}
	}
	if factors, err := service.Factor(big.NewInt(1)); len(factors) != 0 || err != nil {
		t.Fatalf("expected empty factorization for one, got %v, %v", factors, err)
	}
}
