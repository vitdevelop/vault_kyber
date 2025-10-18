package kyber

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
)

func (k *Kyber) Decrypt(base64EncryptedText string) (string, error) {
	block, err := aes.NewCipher(k.sharedKey)
	if err != nil {
		return "", err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	encryptedText, err := base64.StdEncoding.DecodeString(base64EncryptedText)
	if err != nil {
		return "", err
	}

	decryptedText, err := aesGCM.Open(nil, k.aesNonce, encryptedText, nil)
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(decryptedText), nil
}
