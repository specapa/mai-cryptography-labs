package rijndael

import (
	"math/bits"
	"sync"

	"lab3/gf256"
)

type substitutions struct {
	field       gf256.Field
	forwardOnce sync.Once
	inverseOnce sync.Once
	forward     [256]byte
	inverse     [256]byte
}

func (s *substitutions) forwardBox() *[256]byte {
	s.forwardOnce.Do(func() {
		for index := range s.forward {
			x := s.reciprocal(byte(index))
			s.forward[index] = x ^ bits.RotateLeft8(x, 1) ^ bits.RotateLeft8(x, 2) ^
				bits.RotateLeft8(x, 3) ^ bits.RotateLeft8(x, 4) ^ 0x63
		}
	})
	return &s.forward
}

func (s *substitutions) inverseBox() *[256]byte {
	s.inverseOnce.Do(func() {
		for index := range s.inverse {
			x := byte(index)
			y := bits.RotateLeft8(x, 1) ^ bits.RotateLeft8(x, 3) ^ bits.RotateLeft8(x, 6) ^ 0x05
			s.inverse[index] = s.reciprocal(y)
		}
	})
	return &s.inverse
}

func (s *substitutions) reciprocal(value byte) byte {
	if value == 0 {
		return 0
	}
	inverse, err := s.field.Inverse(value)
	if err != nil {
		panic(err)
	}
	return inverse
}
