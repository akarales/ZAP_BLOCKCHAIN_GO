// Package crypto provides cryptographic primitives for the ZAP Blockchain Go client.
//
// This includes signature verification and key management compatible with
// the Rust client. The Rust client uses ML-DSA-87 (post-quantum), but this
// Go implementation uses Ed25519 for simplicity — the signature interface
// is the same, allowing cross-client validation testing.
package crypto

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// PublicKey is a verification key.
type PublicKey []byte

// String returns the hex-encoded public key.
func (p PublicKey) String() string {
	return hex.EncodeToString(p)
}

// MarshalJSON implements json.Marshaler.
func (p PublicKey) MarshalJSON() ([]byte, error) {
	return json.Marshal(hex.EncodeToString(p))
}

// UnmarshalJSON implements json.Unmarshaler.
func (p *PublicKey) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		return err
	}
	*p = b
	return nil
}

// Signature is a cryptographic signature.
type Signature []byte

// String returns the hex-encoded signature.
func (s Signature) String() string {
	return hex.EncodeToString(s)
}

// MarshalJSON implements json.Marshaler.
func (s Signature) MarshalJSON() ([]byte, error) {
	return json.Marshal(hex.EncodeToString(s))
}

// UnmarshalJSON implements json.Unmarshaler.
func (s *Signature) UnmarshalJSON(data []byte) error {
	var s2 string
	if err := json.Unmarshal(data, &s2); err != nil {
		return err
	}
	b, err := hex.DecodeString(s2)
	if err != nil {
		return err
	}
	*s = b
	return nil
}

// KeyPair is a signing key pair.
type KeyPair struct {
	Public  PublicKey `json:"public"`
	Private []byte    `json:"-"`
}

// GenerateKeyPair generates a new Ed25519 key pair.
func GenerateKeyPair() (*KeyPair, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("failed to generate key pair: %w", err)
	}
	return &KeyPair{
		Public:  PublicKey(pub),
		Private: priv,
	}, nil
}

// Sign signs a message with the private key.
func (kp *KeyPair) Sign(message []byte) Signature {
	return Signature(ed25519.Sign(ed25519.PrivateKey(kp.Private), message))
}

// Verify verifies a signature against a public key.
func Verify(pub PublicKey, message []byte, sig Signature) bool {
	if len(pub) != ed25519.PublicKeySize {
		return false
	}
	if len(sig) != ed25519.SignatureSize {
		return false
	}
	return ed25519.Verify(ed25519.PublicKey(pub), message, sig)
}

// Hash computes a SHA-256 hash.
// In production, this would use BLAKE3 to match the Rust client.
func Hash(data []byte) [32]byte {
	return sha256.Sum256(data)
}

// HashHex returns the hex-encoded hash.
func HashHex(data []byte) string {
	h := Hash(data)
	return hex.EncodeToString(h[:])
}

// AddressFromPubKey derives a hex address from a public key.
func AddressFromPubKey(pub PublicKey) string {
	h := Hash(pub)
	return hex.EncodeToString(h[:20]) // first 20 bytes
}

// ClientID identifies the client implementation.
type ClientID string

const (
	ClientZapRust ClientID = "zap-rust"
	ClientZapGo   ClientID = "zap-go"
	ClientZapNim  ClientID = "zap-nim"
)

// String returns the client ID as a string.
func (c ClientID) String() string {
	return string(c)
}
