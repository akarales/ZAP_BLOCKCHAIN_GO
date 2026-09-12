// Package types defines core types shared across the ZAP Blockchain Go client.
//
// These types are wire-compatible with the Rust reference implementation
// (ZAP_BLOCKCHAIN). Serialization uses JSON (matching the Rust serde JSON
// format) for cross-client differential testing.
package types

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// Hash is a 32-byte hash (BLAKE3 in the Rust client; we use SHA-256 here
// for the Go standard library, but the hash function is swappable).
type Hash [32]byte

// String returns the hex-encoded hash.
func (h Hash) String() string {
	return hex.EncodeToString(h[:])
}

// MarshalJSON implements json.Marshaler.
func (h Hash) MarshalJSON() ([]byte, error) {
	return json.Marshal(hex.EncodeToString(h[:]))
}

// UnmarshalJSON implements json.Unmarshaler.
func (h *Hash) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		return err
	}
	if len(b) != 32 {
		return fmt.Errorf("hash must be 32 bytes, got %d", len(b))
	}
	copy(h[:], b)
	return nil
}

// IsZero returns true if the hash is all zeros.
func (h Hash) IsZero() bool {
	for _, b := range h {
		if b != 0 {
			return false
		}
	}
	return true
}

// ComputeHash computes a SHA-256 hash of the given data.
// In production, this would use BLAKE3 to match the Rust client.
func ComputeHash(data []byte) Hash {
	return sha256.Sum256(data)
}

// HashFromHex creates a Hash from a hex string.
func HashFromHex(s string) (Hash, error) {
	b, err := hex.DecodeString(s)
	if err != nil {
		return Hash{}, err
	}
	if len(b) != 32 {
		return Hash{}, fmt.Errorf("hash must be 32 bytes, got %d", len(b))
	}
	var h Hash
	copy(h[:], b)
	return h, nil
}

// BlockStatus represents the status of a block.
type BlockStatus string

const (
	BlockStatusProposed  BlockStatus = "Proposed"
	BlockStatusValidated BlockStatus = "Validated"
	BlockStatusFinalized BlockStatus = "Finalized"
)

// BlockHeader contains block metadata.
//
// Wire-compatible with Rust `BlockHeader` in `src/state/block.rs`.
type BlockHeader struct {
	Height        uint64 `json:"height"`
	PrevHash      Hash   `json:"prev_hash"`
	StateRoot     Hash   `json:"state_root"`
	NullifierRoot Hash   `json:"nullifier_root"`
	Timestamp     uint64 `json:"timestamp"`
	Proposer      string `json:"proposer"`
	TxCount       uint32 `json:"tx_count"`
}

// ShieldedTransaction is a ZK shielded transaction.
//
// Wire-compatible with Rust `ShieldedTransaction` in `src/zk/verifier.rs`.
type ShieldedTransaction struct {
	MerkleRoot        Hash           `json:"merkle_root"`
	Nullifiers        []Hash         `json:"nullifiers"`
	OutputCommitments []Hash         `json:"output_commitments"`
	ValueCommitment   Hash           `json:"value_commitment"`
	Fee               uint64         `json:"fee"`
	EncryptedOutputs  []EncryptedNote `json:"encrypted_outputs"`
	RangeProofs       []json.RawMessage `json:"range_proofs"`
}

// EncryptedNote is an encrypted note output.
//
// Wire-compatible with Rust `EncryptedNote` in `src/zk/verifier.rs`.
type EncryptedNote struct {
	Ciphertext       []byte `json:"ciphertext"`
	EphemeralPublic  Hash   `json:"ephemeral_public"`
	Nonce            [24]byte `json:"nonce"`
}

// Block is a full block with header and transactions.
//
// Wire-compatible with Rust `Block` in `src/state/block.rs`.
type Block struct {
	Header            BlockHeader           `json:"header"`
	Transactions      []ShieldedTransaction `json:"transactions"`
	Status            BlockStatus           `json:"status"`
	ProposerPubkey    []byte                `json:"proposer_pubkey,omitempty"`
	ProposerSignature []byte                `json:"proposer_signature,omitempty"`
}

// SigningPreimage returns the bytes that the proposer signs.
func (b *Block) SigningPreimage() []byte {
	data, _ := json.Marshal(b.Header)
	return data
}

// ComputeHash computes the hash of the block.
func (b *Block) ComputeHash() Hash {
	data, _ := json.Marshal(b.Header)
	return ComputeHash(data)
}

// GenesisBlock creates the genesis block.
func GenesisBlock() Block {
	return Block{
		Header: BlockHeader{
			Height:        0,
			PrevHash:      Hash{},
			StateRoot:     ComputeHash([]byte("genesis")),
			NullifierRoot: ComputeHash([]byte("genesis_nullifiers")),
			Timestamp:     0,
			Proposer:      "genesis",
			TxCount:       0,
		},
		Transactions: []ShieldedTransaction{},
		Status:       BlockStatusFinalized,
	}
}

// Validator represents a consensus validator.
type Validator struct {
	ID          string `json:"id"`
	PubKey      []byte `json:"pub_key"`
	VotingPower uint64 `json:"voting_power"`
	Active      bool   `json:"active"`
}

// VoteStep identifies a consensus vote step.
type VoteStep struct {
	Height uint64 `json:"height"`
	Round  uint64 `json:"round"`
	Step   string `json:"step"` // "prevote" or "precommit"
}

// VoteMessage is a consensus vote.
type VoteMessage struct {
	Step      VoteStep `json:"step"`
	BlockHash Hash     `json:"block_hash"`
	Validator string   `json:"validator"`
	Signature []byte   `json:"signature"`
}

// ProposalMessage is a consensus block proposal.
type ProposalMessage struct {
	Height uint64 `json:"height"`
	Round  uint64 `json:"round"`
	Block  Block  `json:"block"`
}

// ConsensusMessage is a union of all consensus network messages.
type ConsensusMessage struct {
	Type      string           `json:"type"` // "proposal", "vote", "commit"
	Proposal *ProposalMessage `json:"proposal,omitempty"`
	Vote      *VoteMessage     `json:"vote,omitempty"`
}
