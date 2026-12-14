package main

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"

	"lab1/symmetric"
	"lab3/rijndael"
)

type configuration struct {
	mode    symmetric.CipherMode
	padding symmetric.PaddingMode
	block   int
	key     int
	modulus byte
}

func runCipherDemo() error {
	configs := []configuration{
		{symmetric.ECB, symmetric.Zeros, 16, 24, 0x1b},
		{symmetric.PCBC, symmetric.PKCS7, 24, 32, 0x1d},
		{symmetric.RandomDelta, symmetric.ANSIX923, 32, 16, 0x2b},
		{symmetric.CBC, symmetric.Zeros, 16, 16, 0x1b},
		{symmetric.CFB, symmetric.ISO10126, 24, 24, 0x1d},
		{symmetric.OFB, symmetric.PKCS7, 32, 32, 0x2b},
		{symmetric.CTR, symmetric.ANSIX923, 16, 32, 0x2d},
	}
	for i, config := range configs[:3] {
		original := make([]byte, 137+53*i)
		if _, err := rand.Read(original); err != nil {
			return err
		}
		if config.padding == symmetric.Zeros {
			original[len(original)-1] |= 1
		}
		if err := roundTripBytes(config, original); err != nil {
			return err
		}
	}

	directory, err := os.MkdirTemp("", "rijndael-demo-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(directory)
	samples, err := writeSamples(directory)
	if err != nil {
		return err
	}
	for i, sample := range samples {
		if err := roundTripFile(configs[i+3], sample); err != nil {
			return err
		}
	}
	return nil
}

func (c configuration) newContext() (*symmetric.SymmetricContext, error) {
	cipher, err := rijndael.New(c.block, c.modulus)
	if err != nil {
		return nil, err
	}
	key := make([]byte, c.key)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	var iv []byte
	if c.mode != symmetric.ECB {
		iv = make([]byte, c.block)
		if _, err := rand.Read(iv); err != nil {
			return nil, err
		}
	}
	return symmetric.NewSymmetricContext(cipher, key, c.mode, c.padding, iv)
}

func roundTripBytes(c configuration, original []byte) error {
	context, err := c.newContext()
	if err != nil {
		return err
	}
	var encrypted, restored []byte
	if err := context.Encrypt(original, &encrypted); err != nil {
		return err
	}
	if err := context.Decrypt(encrypted, &restored); err != nil {
		return err
	}
	return report(c, "random bytes", original, restored, len(encrypted))
}

func roundTripFile(c configuration, source string) error {
	context, err := c.newContext()
	if err != nil {
		return err
	}
	encrypted, restored := source+".enc", source+".dec"
	if err := context.EncryptFile(source, encrypted); err != nil {
		return err
	}
	if err := context.DecryptFile(encrypted, restored); err != nil {
		return err
	}
	originalData, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	restoredData, err := os.ReadFile(restored)
	if err != nil {
		return err
	}
	info, err := os.Stat(encrypted)
	if err != nil {
		return err
	}
	return report(c, filepath.Base(source), originalData, restoredData, int(info.Size()))
}

func report(c configuration, name string, original, restored []byte, encryptedSize int) error {
	if !bytes.Equal(original, restored) {
		return fmt.Errorf("%s failed the %s round trip", name, c.mode)
	}
	fmt.Printf("%s: %s, %s, block %d bits, key %d bits, modulus 0x%03x, %d → %d → %d bytes (identical)\n",
		name, c.mode, c.padding, c.block*8, c.key*8, 0x100|uint16(c.modulus),
		len(original), encryptedSize, len(restored))
	return nil
}
