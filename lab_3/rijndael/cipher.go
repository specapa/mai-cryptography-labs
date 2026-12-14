package rijndael

import (
	"fmt"
	"sync"

	"lab1/symmetric"
	"lab3/gf256"
)

const DefaultModulus byte = 0x1b

var _ symmetric.SymmetricAlgorithm = (*Cipher)(nil)

type Cipher struct {
	blockSize int
	field     gf256.Field
	boxes     substitutions

	keyExpander  symmetric.KeyExpander
	encryptRound symmetric.RoundTransform
	encryptFinal symmetric.RoundTransform
	decryptRound symmetric.RoundTransform
	decryptFinal symmetric.RoundTransform

	keyMu     sync.RWMutex
	roundKeys [][]byte
}

func New(blockSizeBytes int, modulus byte) (*Cipher, error) {
	if !validSize(blockSizeBytes) {
		return nil, fmt.Errorf("Rijndael block size must be 16, 24 or 32 bytes, got %d", blockSizeBytes)
	}
	field, err := (gf256.Service{}).NewField(modulus)
	if err != nil {
		return nil, err
	}
	cipher := &Cipher{blockSize: blockSizeBytes, field: field, boxes: substitutions{field: field}}
	cipher.keyExpander = keySchedule{cipher: cipher}
	cipher.encryptRound = roundTransform{cipher: cipher}
	cipher.encryptFinal = roundTransform{cipher: cipher, final: true}
	cipher.decryptRound = roundTransform{cipher: cipher, inverse: true}
	cipher.decryptFinal = roundTransform{cipher: cipher, inverse: true, final: true}
	return cipher, nil
}

func validSize(size int) bool {
	return size == 16 || size == 24 || size == 32
}

func (c *Cipher) BlockSize() int {
	return c.blockSize
}

func (c *Cipher) SetKey(key []byte) error {
	keys, err := c.keyExpander.ExpandKey(key)
	if err != nil {
		return err
	}
	c.keyMu.Lock()
	c.roundKeys = keys
	c.keyMu.Unlock()
	return nil
}

func (c *Cipher) EncryptBlock(block []byte) ([]byte, error) {
	state, keys, err := c.prepare(block)
	if err != nil {
		return nil, err
	}
	c.addRoundKey(state, keys[0])
	for i := 1; i < len(keys)-1; i++ {
		state, err = c.encryptRound.Transform(state, keys[i])
		if err != nil {
			return nil, err
		}
	}
	return c.encryptFinal.Transform(state, keys[len(keys)-1])
}

func (c *Cipher) DecryptBlock(block []byte) ([]byte, error) {
	state, keys, err := c.prepare(block)
	if err != nil {
		return nil, err
	}
	c.addRoundKey(state, keys[len(keys)-1])
	for i := len(keys) - 2; i > 0; i-- {
		state, err = c.decryptRound.Transform(state, keys[i])
		if err != nil {
			return nil, err
		}
	}
	return c.decryptFinal.Transform(state, keys[0])
}

func (c *Cipher) prepare(block []byte) ([]byte, [][]byte, error) {
	if len(block) != c.blockSize {
		return nil, nil, fmt.Errorf("Rijndael block must be %d bytes, got %d", c.blockSize, len(block))
	}
	c.keyMu.RLock()
	keys := c.roundKeys
	c.keyMu.RUnlock()
	if len(keys) == 0 {
		return nil, nil, fmt.Errorf("Rijndael key is not set")
	}
	return append([]byte(nil), block...), keys, nil
}
