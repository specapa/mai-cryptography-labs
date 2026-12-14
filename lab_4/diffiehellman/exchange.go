package diffiehellman

import (
	"crypto/rand"
	"fmt"
	"math/big"

	"lab2/number"
	"lab2/primality"
)

const modp2048 = "FFFFFFFFFFFFFFFFC90FDAA22168C234C4C6628B80DC1CD1" +
	"29024E088A67CC74020BBEA63B139B22514A08798E3404DD" +
	"EF9519B3CD3A431B302B0A6DF25F14374FE1356D6D51C245" +
	"E485B576625E7EC6F44C42E9A637ED6B0BFF5CB6F406B7ED" +
	"EE386BFB5A899FA5AE9F24117C4B1FE649286651ECE45B3D" +
	"C2007CB8A163BF0598DA48361C55D39A69163FA8FD24CF5F" +
	"83655D23DCA3AD961C62F356208552BB9ED529077096966D" +
	"670C354E4ABC9804F1746C08CA18217C32905E462E36CE3B" +
	"E39E772C180E86039B2783A2EC07A28FB5C55DF06F4C52C9" +
	"DE2BCBF6955817183995497CEA956AE515D2261898FA0510" +
	"15728E5A8AACAA68FFFFFFFFFFFFFFFF"

type Keys struct {
	DES      [8]byte
	Rijndael [16]byte
}

type Exchange struct {
	numbers *number.Service
	modulus *big.Int
	order   *big.Int
	private *big.Int
	public  *big.Int
}

func NewExchange() (*Exchange, error) {
	modulus, ok := new(big.Int).SetString(modp2048, 16)
	if !ok {
		return nil, fmt.Errorf("invalid MODP modulus")
	}

	one, two := big.NewInt(1), big.NewInt(2)
	last := new(big.Int).Sub(modulus, one)
	order := new(big.Int).Rsh(last, 1)
	numbers := number.NewService()
	millerRabin := primality.NewMillerRabin(numbers)
	for _, primeCandidate := range []*big.Int{modulus, order} {
		prime, err := millerRabin.IsPrime(primeCandidate, 1-0x1p-40)
		if err != nil {
			return nil, fmt.Errorf("validate MODP group: %w", err)
		}
		if !prime {
			return nil, fmt.Errorf("invalid MODP modulus or subgroup order")
		}
	}

	check, err := numbers.ModPow(two, order, modulus)
	if err != nil {
		return nil, err
	}
	if check.Cmp(one) != 0 {
		return nil, fmt.Errorf("invalid MODP generator")
	}

	span := new(big.Int).Sub(order, two)
	private, err := rand.Int(rand.Reader, span)
	if err != nil {
		return nil, fmt.Errorf("sample DH private exponent: %w", err)
	}
	private.Add(private, two)
	public, err := numbers.ModPow(two, private, modulus)
	if err != nil {
		return nil, err
	}
	return &Exchange{numbers: numbers, modulus: modulus, order: order, private: private, public: public}, nil
}

func (e *Exchange) PublicKey() []byte {
	return e.public.FillBytes(make([]byte, len(modp2048)/2))
}

func (e *Exchange) SharedKeys(peerKey []byte) (Keys, error) {
	var keys Keys
	if len(peerKey) != len(modp2048)/2 {
		return keys, fmt.Errorf("invalid DH public key length %d", len(peerKey))
	}

	peer := new(big.Int).SetBytes(peerKey)
	one := big.NewInt(1)
	last := new(big.Int).Sub(e.modulus, one)
	if peer.Cmp(one) <= 0 || peer.Cmp(last) >= 0 {
		return keys, fmt.Errorf("DH public key out of range")
	}
	member, err := e.numbers.ModPow(peer, e.order, e.modulus)
	if err != nil {
		return keys, err
	}
	if member.Cmp(one) != 0 {
		return keys, fmt.Errorf("DH public key is outside the prime-order subgroup")
	}

	shared, err := e.numbers.ModPow(peer, e.private, e.modulus)
	if err != nil {
		return keys, err
	}
	secret := shared.Bytes()
	keyLength := len(keys.DES) + len(keys.Rijndael)
	if len(secret) < keyLength {
		return keys, fmt.Errorf("DH secret is too short for both cipher keys")
	}

	keyMaterial := secret[len(secret)-keyLength:]
	copy(keys.DES[:], keyMaterial[:len(keys.DES)])
	copy(keys.Rijndael[:], keyMaterial[len(keys.DES):])
	return keys, nil
}
