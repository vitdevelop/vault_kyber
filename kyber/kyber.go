package kyber

import "github.com/cloudflare/circl/kem"

type Type string

const (
	Kyber512  Type = "kyber512"
	Kyber768  Type = "kyber768"
	Kyber1024 Type = "kyber1024"
)

type Kyber struct {
	scheme             Type
	pubkey             kem.PublicKey
	privateKey         kem.PrivateKey
	sharedKey          []byte
	encryptedSharedKey []byte // unused, good for sessions

	aesNonce []byte
}

func SupportsScheme(scheme Type) bool {
	switch scheme {
	case Kyber512, Kyber768, Kyber1024:
		return true
	}
	return false
}
