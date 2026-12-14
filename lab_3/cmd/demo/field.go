package main

import (
	"errors"
	"fmt"
	"math/big"

	"lab3/gf256"
	"lab3/rijndael"
)

func runFieldDemo() error {
	service := gf256.Service{}
	moduli := service.IrreducibleModuli()
	fmt.Printf("%d irreducible degree-8 moduli (low byte): % x\n", len(moduli), moduli)
	product, err := service.Multiply(0x57, 0x83, rijndael.DefaultModulus)
	if err != nil {
		return err
	}
	inverse, err := service.Inverse(0x53, rijndael.DefaultModulus)
	if err != nil {
		return err
	}
	factors, err := service.Factor(big.NewInt(0x47))
	if err != nil {
		return err
	}
	fmt.Printf("57 + 83 = %02x; 57 * 83 = %02x; inverse(53) = %02x; factors(0x47) = %#x\n",
		service.Add(0x57, 0x83), product, inverse, factors)
	_, multiplyErr := service.Multiply(0x57, 0x83, 0x01)
	_, inverseErr := service.Inverse(0x53, 0x01)
	if !errors.Is(multiplyErr, gf256.ErrReducibleModulus) || !errors.Is(inverseErr, gf256.ErrReducibleModulus) {
		return fmt.Errorf("expected reducible-modulus errors, got %v and %v", multiplyErr, inverseErr)
	}
	fmt.Printf("Handled invalid modulus in multiplication and inversion (%v)\n", multiplyErr)
	return nil
}
