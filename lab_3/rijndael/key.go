package rijndael

import (
	"fmt"

	"lab1/symmetric"
)

var _ symmetric.KeyExpander = keySchedule{}

type keySchedule struct {
	cipher *Cipher
}

func (s keySchedule) ExpandKey(key []byte) ([][]byte, error) {
	if !validSize(len(key)) {
		return nil, fmt.Errorf("Rijndael key size must be 16, 24 or 32 bytes, got %d", len(key))
	}
	blockSize := s.cipher.blockSize
	wordsInKey := len(key) / 4
	rounds := max(blockSize, len(key))/4 + 6
	expanded := make([]byte, blockSize*(rounds+1))
	copy(expanded, key)
	forward := s.cipher.boxes.forwardBox()
	var roundConstant byte = 1

	for offset := len(key); offset < len(expanded); offset += 4 {
		word := [4]byte(expanded[offset-4 : offset])
		wordInKey := (offset / 4) % wordsInKey
		switch {
		case wordInKey == 0:
			word = [4]byte{forward[word[1]], forward[word[2]], forward[word[3]], forward[word[0]]}
			word[0] = s.cipher.field.Add(word[0], roundConstant)
			roundConstant = s.cipher.field.Multiply(roundConstant, 2)
		case wordsInKey == 8 && wordInKey == 4:
			for i, value := range word {
				word[i] = forward[value]
			}
		}
		for i, value := range word {
			expanded[offset+i] = s.cipher.field.Add(expanded[offset+i-len(key)], value)
		}
	}

	keys := make([][]byte, rounds+1)
	for i := range keys {
		offset := blockSize * i
		keys[i] = expanded[offset : offset+blockSize]
	}
	return keys, nil
}
