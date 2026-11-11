package rsa

import (
	"bytes"
	"math"
	"math/big"
	"testing"
)

func TestNewServiceRejectsBadArguments(t *testing.T) {
	if _, err := NewKeygen(MillerRabin, 1, 32); err != ErrProbability {
		t.Fatalf("probability: %v", err)
	}
	if _, err := NewKeygen(MillerRabin, math.NaN(), 32); err != ErrProbability {
		t.Fatalf("nan: %v", err)
	}
	if _, err := NewKeygen(MillerRabin, 0.9, 8); err != ErrBitLength {
		t.Fatalf("bits: %v", err)
	}
	if _, err := NewKeygen(PrimalityTest(9), 0.9, 32); err != ErrTest {
		t.Fatalf("test: %v", err)
	}
}

func TestEncryptDecrypt(t *testing.T) {
	kinds := []PrimalityTest{Fermat, SolovayStrassen, MillerRabin}
	messages := [][]byte{
		nil,
		{},
		{0},
		{0, 0, 0, 0},
		{1, 2, 3, 4, 5},
		bytes.Repeat([]byte{0xff}, 80),
		[]byte("Основы криптографии"),
	}

	for _, kind := range kinds {
		t.Run(kind.String(), func(t *testing.T) {
			svc, err := NewService(kind, 0.99, 32)
			if err != nil {
				t.Fatal(err)
			}
			key := svc.Key()
			if !FermatSafe(key.P, key.Q, svc.BitLength()) || !WienerSafe(key.D, key.N) {
				t.Fatal("generated key is not protected from Fermat and Wiener attacks")
			}
			product := new(big.Int).Mul(key.E, key.D)
			product.Mod(product, key.Phi)
			if product.Cmp(big.NewInt(1)) != 0 {
				t.Fatalf("ed mod phi = %s", product)
			}

			for _, msg := range messages {
				enc, err := svc.Encrypt(msg)
				if err != nil {
					t.Fatalf("encrypt %q: %v", msg, err)
				}
				dec, err := svc.Decrypt(enc)
				if err != nil {
					t.Fatalf("decrypt: %v", err)
				}
				if !bytes.Equal(msg, dec) {
					t.Fatalf("roundtrip %q -> %q", msg, dec)
				}
				tampered := append([]byte(nil), enc...)
				tampered[len(tampered)-1] ^= 0x01
				dec, err = svc.Decrypt(tampered)
				if err == nil && bytes.Equal(dec, msg) {
					t.Fatal("tampered ciphertext decrypted to the plaintext")
				}
			}

			previous := key.N.String()
			if err := svc.GenerateKey(); err != nil {
				t.Fatal(err)
			}
			if svc.Key().N.String() == previous {
				t.Fatal("regenerated modulus did not change")
			}
		})
	}
}
