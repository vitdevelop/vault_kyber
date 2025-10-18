package kyber

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
)

var testText = []byte("test123")
var base64TestText = base64.StdEncoding.EncodeToString(testText)

func TestKyber_Decrypt(t *testing.T) {
	k := Kyber{
		sharedKey: shared_key[:],
		aesNonce:  aes_nonce[:],
	}

	base64DecryptedText, err := k.Decrypt(base64EncryptedTestText)
	assert.Nil(t, err)
	assert.Equal(t, base64TestText, base64DecryptedText)

	decryptedText, err := base64.StdEncoding.DecodeString(base64DecryptedText)
	assert.Nil(t, err)
	assert.Equal(t, testText, decryptedText)
}

func TestKyber_Decrypt_Error(t *testing.T) {
	k := Kyber{
		sharedKey: shared_key[:1],
		aesNonce:  aes_nonce[:],
	}

	// invalid block
	data, err := k.Decrypt("test")
	assert.Error(t, err)
	assert.Empty(t, data)

	// malformed base64
	k.sharedKey = shared_key[:]
	data, err = k.Decrypt("Q===")
	assert.Error(t, err)
	assert.Empty(t, data)
}
