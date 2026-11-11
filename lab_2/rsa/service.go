package rsa

import (
	"encoding/binary"
	"errors"
	"math"
	"math/big"
)

var (
	ErrNoKey   = errors.New("rsa: key is not generated")
	ErrCipher  = errors.New("rsa: ciphertext is invalid")
	ErrMessage = errors.New("rsa: message is too long")
)

type Service struct {
	keygen *Keygen
	key    Key
}

func NewService(kind PrimalityTest, minProbability float64, bitLength int) (*Service, error) {
	keygen, err := NewKeygen(kind, minProbability, bitLength)
	if err != nil {
		return nil, err
	}
	svc := &Service{keygen: keygen}
	if err := svc.GenerateKey(); err != nil {
		return nil, err
	}
	return svc, nil
}

func (s *Service) GenerateKey() error {
	if s == nil || s.keygen == nil {
		return ErrNoKey
	}
	key, err := s.keygen.Generate()
	if err != nil {
		return err
	}
	s.key = key
	return nil
}

func (s *Service) Key() Key {
	if s == nil {
		return Key{}
	}
	return s.key.Clone()
}

func (s *Service) PrimalityTest() PrimalityTest {
	return s.keygen.kind
}

func (s *Service) BitLength() int {
	return s.keygen.bitLength
}

func (s *Service) Encrypt(plain []byte) ([]byte, error) {
	if s == nil || s.key.N == nil || s.key.E == nil || s.keygen == nil {
		return nil, ErrNoKey
	}
	block := (s.key.N.BitLen() - 1) / 8
	if block < 1 {
		return nil, ErrNoKey
	}
	if len(plain) > math.MaxUint32 {
		return nil, ErrMessage
	}

	payload := make([]byte, 4+len(plain))
	binary.BigEndian.PutUint32(payload[:4], uint32(len(plain)))
	copy(payload[4:], plain)
	if rem := len(payload) % block; rem != 0 {
		payload = append(payload, make([]byte, block-rem)...)
	}

	width := (s.key.N.BitLen() + 7) / 8
	out := make([]byte, 0, len(payload)/block*width)
	for i := 0; i < len(payload); i += block {
		m := new(big.Int).SetBytes(payload[i : i+block])
		c, err := s.keygen.numbers.ModPow(m, s.key.E, s.key.N)
		if err != nil {
			return nil, err
		}
		encoded, err := padBe(c, width)
		if err != nil {
			return nil, err
		}
		out = append(out, encoded...)
	}
	return out, nil
}

func (s *Service) Decrypt(cipher []byte) ([]byte, error) {
	if s == nil || s.key.N == nil || s.key.D == nil || s.keygen == nil {
		return nil, ErrNoKey
	}
	block := (s.key.N.BitLen() - 1) / 8
	width := (s.key.N.BitLen() + 7) / 8
	if block < 1 || width < 1 || len(cipher) == 0 || len(cipher)%width != 0 {
		return nil, ErrCipher
	}

	raw := make([]byte, 0, len(cipher)/width*block)
	for i := 0; i < len(cipher); i += width {
		c := new(big.Int).SetBytes(cipher[i : i+width])
		if c.Cmp(s.key.N) >= 0 {
			return nil, ErrCipher
		}
		m, err := s.keygen.numbers.ModPow(c, s.key.D, s.key.N)
		if err != nil {
			return nil, err
		}
		encoded, err := padBe(m, block)
		if err != nil {
			return nil, ErrCipher
		}
		raw = append(raw, encoded...)
	}
	if len(raw) < 4 {
		return nil, ErrCipher
	}
	length := binary.BigEndian.Uint32(raw[:4])
	if uint64(length) > uint64(len(raw)-4) {
		return nil, ErrCipher
	}
	for _, b := range raw[4+int(length):] {
		if b != 0 {
			return nil, ErrCipher
		}
	}
	plain := make([]byte, length)
	copy(plain, raw[4:4+int(length)])
	return plain, nil
}

func padBe(z *big.Int, size int) ([]byte, error) {
	raw := z.Bytes()
	if len(raw) > size {
		return nil, ErrCipher
	}
	if len(raw) == size {
		return raw, nil
	}
	buf := make([]byte, size)
	copy(buf[size-len(raw):], raw)
	return buf, nil
}
