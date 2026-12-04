// Package updatekey is the text form of the Ed25519 keys that sign an app's updates on the direct channel: nsgo keygen prints a pair, nsgo.yaml's updates.key holds the public key and NSGO_UPDATES_KEY the secret one, with which nsgo build signs each installer its appcasts offer. A public key is the base64 of its 32 bytes, as Sparkle's SUPublicEDKey is; a secret key is the base64 of its 32-byte seed. The tool links it, so it uses the standard library alone.
package updatekey

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
)

// Generate makes a key pair.
func Generate() (ed25519.PrivateKey, error) {
	_, key, err := ed25519.GenerateKey(rand.Reader)
	return key, err
}

// ID names a public key: the first 8 bytes of its SHA-256, in hex.
func ID(key ed25519.PublicKey) string {
	sum := sha256.Sum256(key)
	return hex.EncodeToString(sum[:8])
}

// EncodePublic writes a public key as the base64 of its bytes.
func EncodePublic(key ed25519.PublicKey) string {
	return base64.StdEncoding.EncodeToString(key)
}

// DecodePublic reads a public key EncodePublic wrote, ignoring spaces around it.
func DecodePublic(text string) (ed25519.PublicKey, error) {
	b, err := decode32(text, "a public key")
	if err != nil {
		return nil, err
	}
	return ed25519.PublicKey(b), nil
}

// EncodeSecret writes a secret key as the base64 of its seed.
func EncodeSecret(key ed25519.PrivateKey) string {
	return base64.StdEncoding.EncodeToString(key.Seed())
}

// DecodeSecret reads a secret key EncodeSecret wrote, ignoring spaces around it.
func DecodeSecret(text string) (ed25519.PrivateKey, error) {
	seed, err := decode32(text, "a secret key")
	if err != nil {
		return nil, err
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

func decode32(text, what string) ([]byte, error) {
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(text))
	if err != nil {
		return nil, fmt.Errorf("%s is not base64: %v", what, err)
	}
	if len(b) != ed25519.SeedSize {
		return nil, fmt.Errorf("%s is %d bytes, not %d", what, ed25519.SeedSize, len(b))
	}
	return b, nil
}
