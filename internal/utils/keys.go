package utils

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"fmt"

	"github.com/go-jose/go-jose/v4"
)

// GenerateRSAKeyPair generates a new RSA key pair.
func GenerateRSAKeyPair() (*rsa.PrivateKey, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, fmt.Errorf("failed to generate RSA key pair: %w", err)
	}
	return privateKey, nil
}

// PrivateKeyToJWK converts an RSA private key to a JWK.
func PrivateKeyToJWK(privateKey *rsa.PrivateKey, keyID string) (string, error) {
	jwk := jose.JSONWebKey{
		Key:       privateKey,
		KeyID:     keyID,
		Algorithm: string(jose.RS256),
		Use:       "sig",
	}

	jwkJSON, err := jwk.MarshalJSON()
	if err != nil {
		return "", fmt.Errorf("failed to marshal private key to JWK: %w", err)
	}
	return base64.StdEncoding.EncodeToString(jwkJSON), nil
}

// PublicKeyToJWK converts an RSA public key to a JWK.
func PublicKeyToJWK(publicKey *rsa.PublicKey, keyID string) (string, error) {
	jwk := jose.JSONWebKey{
		Key:       publicKey,
		KeyID:     keyID,
		Algorithm: string(jose.RS256),
		Use:       "sig",
	}

	jwkJSON, err := jwk.MarshalJSON()
	if err != nil {
		return "", fmt.Errorf("failed to marshal public key to JWK: %w", err)
	}
	return base64.StdEncoding.EncodeToString(jwkJSON), nil
}
