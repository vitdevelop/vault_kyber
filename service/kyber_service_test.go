package service

import (
	"testing"
	"vault_kyber/kyber"

	"github.com/stretchr/testify/assert"
)

const testBase64Text = "dGVzdA=="

func TestKyberService_CreateKey(t *testing.T) {
	ks := &KyberService{}

	err := ks.CreateKey("test", "test")
	assert.Error(t, err)

	err = ks.CreateKey("test", kyber.Kyber512)
	assert.NoError(t, err)

	err = ks.CreateKey("test", kyber.Kyber768)
	assert.Error(t, err)
}

func TestKyberService_Encrypt(t *testing.T) {
	ks := &KyberService{}

	// missing key
	encryptedData, err := ks.Encrypt("test", "test")
	assert.Error(t, err)
	assert.Empty(t, encryptedData)

	key, err := kyber.New(kyber.Kyber512)
	assert.NoError(t, err)

	// malformed base64
	ks.keys.Store("test", key)
	encryptedData, err = ks.Encrypt("test", "Q===")
	assert.Error(t, err)
	assert.Empty(t, encryptedData)

	// successful case
	encryptedData, err = ks.Encrypt("test", testBase64Text)
	assert.NoError(t, err)
	assert.NotEmpty(t, encryptedData)
}

func TestKyberService_Decrypt(t *testing.T) {
	ks := &KyberService{}

	// not found key
	encryptedData, err := ks.Decrypt("test", "test")
	assert.Error(t, err)
	assert.Empty(t, encryptedData)

	key, err := kyber.New(kyber.Kyber512)
	assert.NoError(t, err)

	// malformed input
	ks.keys.Store("test", key)
	encryptedData, err = ks.Decrypt("test", "test")
	assert.Error(t, err)
	assert.Empty(t, encryptedData)

	encryptedData, err = ks.Encrypt("test", testBase64Text)
	assert.NoError(t, err)
	assert.NotEmpty(t, encryptedData)

	// successful case
	decryptedData, err := ks.Decrypt("test", encryptedData)
	assert.NoError(t, err)
	assert.NotEmpty(t, decryptedData)
	assert.Equal(t, testBase64Text, decryptedData)
}

func TestKyberService_Exists(t *testing.T) {
	ks := &KyberService{}

	assert.False(t, ks.ExistsKey("test"))

	key, err := kyber.New(kyber.Kyber512)
	assert.NoError(t, err)

	ks.keys.Store("test", key)
	assert.True(t, ks.ExistsKey("test"))
}
