package kyber

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
)

func (k *Kyber) Encrypt(base64Text string) (string, error) {
	block, err := aes.NewCipher(k.sharedKey)
	if err != nil {
		return "", err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	text, err := base64.StdEncoding.DecodeString(base64Text)
	if err != nil {
		return "", err
	}

	encryptedText := aesGCM.Seal(nil, k.aesNonce, text, nil)
	return base64.StdEncoding.EncodeToString(encryptedText), nil
}
