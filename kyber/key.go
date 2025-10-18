package kyber

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"

	"github.com/cloudflare/circl/kem"
	"github.com/cloudflare/circl/kem/kyber/kyber1024"
	"github.com/cloudflare/circl/kem/kyber/kyber512"
	"github.com/cloudflare/circl/kem/kyber/kyber768"
)

func New(scheme Type) (*Kyber, error) {
	var kyberScheme kem.Scheme

	switch scheme {
	case Kyber512:
		kyberScheme = kyber512.Scheme()
	case Kyber768:
		kyberScheme = kyber768.Scheme()
	case Kyber1024:
		kyberScheme = kyber1024.Scheme()
	default:
		return nil, errors.New("unsupported kyber scheme")
	}

	pub, key, err := kyberScheme.GenerateKeyPair()
	if err != nil {
		return nil, err
	}

	cipherText, sharedKey, err := kyberScheme.Encapsulate(pub)
	if err != nil {
		return nil, err
	}

	aesBlock, err := aes.NewCipher(sharedKey)
	if err != nil {
		return nil, err
	}

	aesGCM, err := cipher.NewGCM(aesBlock)
	if err != nil {
		return nil, err
	}

	aesNonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(rand.Reader, aesNonce); err != nil {
		return nil, err
	}

	return &Kyber{
		scheme:             scheme,
		pubkey:             pub,
		privateKey:         key,
		sharedKey:          sharedKey,
		encryptedSharedKey: cipherText,
		aesNonce:           aesNonce,
	}, nil
}
