package diffiehellman

import (
	"math/big"
	"testing"
)

func TestSharedKeysAgree(t *testing.T) {
	alice, err := NewExchange()
	if err != nil {
		t.Fatal(err)
	}
	bob, err := NewExchange()
	if err != nil {
		t.Fatal(err)
	}

	aliceKeys, err := alice.SharedKeys(bob.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	bobKeys, err := bob.SharedKeys(alice.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	if aliceKeys != bobKeys {
		t.Fatal("the participants derived different cipher keys")
	}
}

func TestSharedKeysRejectsInvalidPeer(t *testing.T) {
	exchange, err := NewExchange()
	if err != nil {
		t.Fatal(err)
	}
	size := len(exchange.PublicKey())
	last := new(big.Int).Sub(exchange.modulus, big.NewInt(1))
	outsideSubgroup := new(big.Int).Sub(exchange.modulus, big.NewInt(2))
	for _, test := range []struct {
		name string
		key  []byte
	}{
		{name: "incorrect length", key: make([]byte, size-1)},
		{name: "zero", key: make([]byte, size)},
		{name: "identity", key: big.NewInt(1).FillBytes(make([]byte, size))},
		{name: "upper bound", key: last.FillBytes(make([]byte, size))},
		{name: "outside subgroup", key: outsideSubgroup.FillBytes(make([]byte, size))},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := exchange.SharedKeys(test.key); err == nil {
				t.Fatal("accepted an invalid public key")
			}
		})
	}
}
