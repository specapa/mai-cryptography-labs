package rijndael

import (
	"fmt"

	"lab1/symmetric"
)

var _ symmetric.RoundTransform = roundTransform{}

type roundTransform struct {
	cipher  *Cipher
	inverse bool
	final   bool
}

func (r roundTransform) Transform(block, roundKey []byte) ([]byte, error) {
	size := r.cipher.BlockSize()
	if len(block) != size || len(roundKey) != size {
		return nil, fmt.Errorf("Rijndael round requires a %d-byte block and round key", size)
	}
	state := append([]byte(nil), block...)
	r.apply(state, roundKey)
	return state, nil
}

func (r roundTransform) apply(state, key []byte) {
	if r.inverse {
		r.cipher.shiftRows(state, true)
		substitute(state, r.cipher.boxes.inverseBox())
		r.cipher.addRoundKey(state, key)
		if !r.final {
			r.cipher.mixColumns(state, [4]byte{14, 11, 13, 9})
		}
		return
	}
	substitute(state, r.cipher.boxes.forwardBox())
	r.cipher.shiftRows(state, false)
	if !r.final {
		r.cipher.mixColumns(state, [4]byte{2, 3, 1, 1})
	}
	r.cipher.addRoundKey(state, key)
}

func substitute(state []byte, box *[256]byte) {
	for i, value := range state {
		state[i] = box[value]
	}
}

func (c *Cipher) shiftRows(state []byte, inverse bool) {
	columns := len(state) / 4
	offsets := [4]int{0, 1, 2, 3}
	if columns == 8 {
		offsets = [4]int{0, 1, 3, 4}
	}
	var row [8]byte
	for index := 1; index < 4; index++ {
		for column := 0; column < columns; column++ {
			row[column] = state[4*column+index]
		}
		offset := offsets[index]
		if inverse {
			offset = columns - offset
		}
		for column := 0; column < columns; column++ {
			state[4*column+index] = row[(column+offset)%columns]
		}
	}
}

func (c *Cipher) mixColumns(state []byte, coefficients [4]byte) {
	for offset := 0; offset < len(state); offset += 4 {
		column := [4]byte(state[offset : offset+4])
		for row := range column {
			var value byte
			for i, coefficient := range coefficients {
				product := c.field.Multiply(coefficient, column[(row+i)%4])
				value = c.field.Add(value, product)
			}
			state[offset+row] = value
		}
	}
}

func (c *Cipher) addRoundKey(state, key []byte) {
	for i := range state {
		state[i] = c.field.Add(state[i], key[i])
	}
}
