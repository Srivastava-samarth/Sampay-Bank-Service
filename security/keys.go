package security

import (
	"crypto/ed25519"
	"crypto/rand"
)

func GenerateKeyPair() (
	ed25519.PublicKey,
	ed25519.PrivateKey,
	error,
) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, err
	}

	return publicKey, privateKey, nil
}