package rijndael

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"testing"

	"lab3/gf256"
)

func TestAESKnownAnswers(t *testing.T) {
	plaintext := decodeHex(t, "00112233445566778899aabbccddeeff")
	vectors := []struct {
		key        string
		ciphertext string
	}{
		{"000102030405060708090a0b0c0d0e0f", "69c4e0d86a7b0430d8cdb78070b4c55a"},
		{"000102030405060708090a0b0c0d0e0f1011121314151617", "dda97ca4864cdfe06eaf70a0ec0d7191"},
		{"000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f", "8ea2b7ca516745bfeafc49904b496089"},
	}
	for _, vector := range vectors {
		key := decodeHex(t, vector.key)
		ciphertext := decodeHex(t, vector.ciphertext)
		t.Run(fmt.Sprint(len(key)*8), func(t *testing.T) {
			cipher, err := New(16, DefaultModulus)
			if err != nil {
				t.Fatal(err)
			}
			if err := cipher.SetKey(key); err != nil {
				t.Fatal(err)
			}
			encrypted, err := cipher.EncryptBlock(plaintext)
			if !bytes.Equal(encrypted, ciphertext) || err != nil {
				t.Fatalf("encrypt: got %x, %v, want %x", encrypted, err, ciphertext)
			}
			decrypted, err := cipher.DecryptBlock(ciphertext)
			if !bytes.Equal(decrypted, plaintext) || err != nil {
				t.Fatalf("decrypt: got %x, %v, want %x", decrypted, err, plaintext)
			}
		})
	}
}

func TestRijndaelRoundTrips(t *testing.T) {
	sizes := []int{16, 24, 32}
	for _, modulus := range (gf256.Service{}).IrreducibleModuli() {
		for _, blockSize := range sizes {
			for _, keySize := range sizes {
				name := fmt.Sprintf("1%02x/%d/%d", modulus, blockSize*8, keySize*8)
				t.Run(name, func(t *testing.T) {
					cipher, err := New(blockSize, modulus)
					if err != nil {
						t.Fatal(err)
					}
					key := make([]byte, keySize)
					for i := range key {
						key[i] = byte(i * 19)
					}
					if err := cipher.SetKey(key); err != nil {
						t.Fatal(err)
					}
					for n := 0; n < 3; n++ {
						block := make([]byte, blockSize)
						for i := range block {
							block[i] = byte(i*7 + n)
						}
						encrypted, err := cipher.EncryptBlock(block)
						if err != nil {
							t.Fatal(err)
						}
						if bytes.Equal(encrypted, block) {
							t.Fatal("ciphertext equals plaintext")
						}
						decrypted, err := cipher.DecryptBlock(encrypted)
						if err != nil || !bytes.Equal(decrypted, block) {
							t.Fatalf("got %x, %v, want %x", decrypted, err, block)
						}
					}
				})
			}
		}
	}
}

func TestCipherRejectsInvalidInput(t *testing.T) {
	if _, err := New(20, DefaultModulus); err == nil {
		t.Fatal("accepted incorrect block size")
	}
	if _, err := New(16, 1); err == nil {
		t.Fatal("accepted reducible modulus")
	}
	cipher, err := New(16, DefaultModulus)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cipher.EncryptBlock(make([]byte, 16)); err == nil {
		t.Fatal("encrypted without a key")
	}
	if _, err := cipher.DecryptBlock(make([]byte, 16)); err == nil {
		t.Fatal("decrypted without a key")
	}
	if err := cipher.SetKey(make([]byte, 17)); err == nil {
		t.Fatal("accepted incorrect key size")
	}
	if err := cipher.SetKey(make([]byte, 16)); err != nil {
		t.Fatal(err)
	}
	if _, err := cipher.EncryptBlock(make([]byte, 15)); err == nil {
		t.Fatal("encrypted incorrect block size")
	}
	if _, err := cipher.DecryptBlock(make([]byte, 15)); err == nil {
		t.Fatal("decrypted incorrect block size")
	}
}

func TestInverseBoxIsIndependent(t *testing.T) {
	cipher, err := New(16, DefaultModulus)
	if err != nil {
		t.Fatal(err)
	}
	inverse := cipher.boxes.inverseBox()
	if cipher.boxes.forward != [256]byte{} {
		t.Fatal("inverse box initialized the forward box")
	}
	forward := cipher.boxes.forwardBox()
	if forward[0x53] != 0xed || inverse[0xed] != 0x53 {
		t.Fatalf("got S[53] = %02x, inverse S[ed] = %02x", forward[0x53], inverse[0xed])
	}
	for i, value := range forward {
		if inverse[value] != byte(i) {
			t.Fatalf("substitution boxes disagree at %02x", i)
		}
	}
}

func decodeHex(t *testing.T, value string) []byte {
	t.Helper()
	decoded, err := hex.DecodeString(value)
	if err != nil {
		t.Fatal(err)
	}
	return decoded
}
