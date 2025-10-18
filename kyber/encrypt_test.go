package kyber

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
)

var encryptedTestText = [...]byte{231, 186, 0, 225, 36, 166, 131, 210, 138, 60, 169, 85, 77, 90, 51, 249, 185, 131, 89, 233, 98, 42, 229}
var base64EncryptedTestText = base64.StdEncoding.EncodeToString(encryptedTestText[:])

func TestKyber_Encrypt(t *testing.T) {
	k := Kyber{
		sharedKey: shared_key[:],
		aesNonce:  aes_nonce[:],
	}

	base64EncryptedText, err := k.Encrypt(base64TestText)
	assert.Nil(t, err)
	assert.Equal(t, base64EncryptedTestText, base64EncryptedText)

	decodedEncryptedTestText, err := base64.StdEncoding.DecodeString(base64EncryptedText)
	assert.Nil(t, err)
	assert.Equal(t, encryptedTestText[:], decodedEncryptedTestText)
}

func TestKyber_Encrypt_Error(t *testing.T) {
	k := Kyber{
		sharedKey: shared_key[:1],
		aesNonce:  aes_nonce[:],
	}

	// invalid block
	data, err := k.Encrypt("test")
	assert.Error(t, err)
	assert.Empty(t, data)

	// malformed base64
	k.sharedKey = shared_key[:]
	data, err = k.Encrypt("Q===")
	assert.Error(t, err)
	assert.Empty(t, data)
}
