package main

import (
	"crypto/rand"
	"fmt"

	"lab1/des"
	"lab1/symmetric"
	"lab3/rijndael"
	"lab4/diffiehellman"
)

type encryptedMessage struct {
	IV         []byte
	Ciphertext []byte
}

type cipherSession struct {
	name      string
	algorithm symmetric.SymmetricAlgorithm
	key       []byte
}

func makeSessions(keys diffiehellman.Keys) ([]cipherSession, error) {
	rijndaelCipher, err := rijndael.New(16, rijndael.DefaultModulus)
	if err != nil {
		return nil, err
	}
	return []cipherSession{
		{name: "DES", algorithm: des.New(), key: keys.DES[:]},
		{name: "Rijndael", algorithm: rijndaelCipher, key: keys.Rijndael[:]},
	}, nil
}

func (s cipherSession) encrypt(plain []byte) (encryptedMessage, error) {
	message := encryptedMessage{IV: make([]byte, s.algorithm.BlockSize())}
	if _, err := rand.Read(message.IV); err != nil {
		return encryptedMessage{}, fmt.Errorf("sample %s IV: %w", s.name, err)
	}
	cipher, err := symmetric.NewSymmetricContext(s.algorithm, s.key, symmetric.CBC, symmetric.PKCS7, message.IV)
	if err != nil {
		return encryptedMessage{}, fmt.Errorf("initialize %s: %w", s.name, err)
	}
	if err := cipher.Encrypt(plain, &message.Ciphertext); err != nil {
		return encryptedMessage{}, fmt.Errorf("encrypt with %s: %w", s.name, err)
	}
	return message, nil
}

func (s cipherSession) decrypt(message encryptedMessage) ([]byte, error) {
	cipher, err := symmetric.NewSymmetricContext(s.algorithm, s.key, symmetric.CBC, symmetric.PKCS7, message.IV)
	if err != nil {
		return nil, fmt.Errorf("initialize %s: %w", s.name, err)
	}
	var plain []byte
	if err := cipher.Decrypt(message.Ciphertext, &plain); err != nil {
		return nil, fmt.Errorf("decrypt with %s: %w", s.name, err)
	}
	return plain, nil
}
