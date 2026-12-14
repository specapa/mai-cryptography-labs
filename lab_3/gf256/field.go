package gf256

import (
	"errors"
	"fmt"
)

var (
	ErrReducibleModulus = errors.New("reducible GF(2^8) modulus")
	ErrZeroInverse      = errors.New("zero has no multiplicative inverse")
)

type Service struct{}

func (Service) Add(a, b byte) byte {
	return a ^ b
}

func (Service) IsIrreducible(modulus byte) bool {
	polynomial := uint16(modulus) | 0x100
	for degree := 1; degree <= 4; degree++ {
		for divisor := uint16(1 << degree); divisor < uint16(2<<degree); divisor++ {
			remainder := polynomial
			for shift := 8 - degree; shift >= 0; shift-- {
				if remainder&(uint16(1)<<(degree+shift)) != 0 {
					remainder ^= divisor << shift
				}
			}
			if remainder == 0 {
				return false
			}
		}
	}
	return true
}

func (s Service) IrreducibleModuli() []byte {
	var moduli []byte
	for candidate := 1; candidate <= 255; candidate += 2 {
		if s.IsIrreducible(byte(candidate)) {
			moduli = append(moduli, byte(candidate))
		}
	}
	return moduli
}

func (s Service) Multiply(a, b, modulus byte) (byte, error) {
	field, err := s.NewField(modulus)
	if err != nil {
		return 0, err
	}
	return field.Multiply(a, b), nil
}

func (s Service) Inverse(a, modulus byte) (byte, error) {
	field, err := s.NewField(modulus)
	if err != nil {
		return 0, err
	}
	return field.Inverse(a)
}

type Field interface {
	Add(a, b byte) byte
	Multiply(a, b byte) byte
	Inverse(a byte) (byte, error)
}

type binaryField struct {
	modulus byte
}

func (s Service) NewField(modulus byte) (Field, error) {
	if !s.IsIrreducible(modulus) {
		return nil, fmt.Errorf("%w: 0x%03x", ErrReducibleModulus, 0x100|uint16(modulus))
	}
	return binaryField{modulus: modulus}, nil
}

func (binaryField) Add(a, b byte) byte {
	return Service{}.Add(a, b)
}

func (f binaryField) Multiply(a, b byte) byte {
	var product byte
	for b != 0 {
		if b&1 != 0 {
			product ^= a
		}
		carry := a & 0x80
		a <<= 1
		if carry != 0 {
			a ^= f.modulus
		}
		b >>= 1
	}
	return product
}

func (f binaryField) Inverse(a byte) (byte, error) {
	if a == 0 {
		return 0, ErrZeroInverse
	}
	var inverse byte = 1
	for exponent := 254; exponent != 0; exponent >>= 1 {
		if exponent&1 != 0 {
			inverse = f.Multiply(inverse, a)
		}
		a = f.Multiply(a, a)
	}
	return inverse, nil
}
