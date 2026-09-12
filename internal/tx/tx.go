// Package tx provides transaction construction, validation, and handling.
//
// Transaction format is wire-compatible with the Rust client's
// ShieldedTransaction (src/zk/verifier.rs).
package tx

import (
	"encoding/json"
	"fmt"

	"github.com/zap-agi/zap-blockchain-go/internal/types"
)

// Builder constructs shielded transactions.
type Builder struct {
	tx types.ShieldedTransaction
}

// NewBuilder creates a new transaction builder.
func NewBuilder() *Builder {
	return &Builder{
		tx: types.ShieldedTransaction{
			Nullifiers:        make([]types.Hash, 0),
			OutputCommitments: make([]types.Hash, 0),
			EncryptedOutputs:  make([]types.EncryptedNote, 0),
			RangeProofs:       make([]json.RawMessage, 0),
		},
	}
}

// SetMerkleRoot sets the Merkle tree root.
func (b *Builder) SetMerkleRoot(root types.Hash) *Builder {
	b.tx.MerkleRoot = root
	return b
}

// AddNullifier adds a nullifier.
func (b *Builder) AddNullifier(nf types.Hash) *Builder {
	b.tx.Nullifiers = append(b.tx.Nullifiers, nf)
	return b
}

// AddOutputCommitment adds an output commitment.
func (b *Builder) AddOutputCommitment(cm types.Hash) *Builder {
	b.tx.OutputCommitments = append(b.tx.OutputCommitments, cm)
	return b
}

// SetValueCommitment sets the value commitment.
func (b *Builder) SetValueCommitment(vc types.Hash) *Builder {
	b.tx.ValueCommitment = vc
	return b
}

// SetFee sets the transaction fee.
func (b *Builder) SetFee(fee uint64) *Builder {
	b.tx.Fee = fee
	return b
}

// AddEncryptedOutput adds an encrypted note output.
func (b *Builder) AddEncryptedOutput(note types.EncryptedNote) *Builder {
	b.tx.EncryptedOutputs = append(b.tx.EncryptedOutputs, note)
	return b
}

// Build returns the constructed transaction.
func (b *Builder) Build() types.ShieldedTransaction {
	return b.tx
}

// Validator validates transactions.
type Validator struct {
	spentNullifiers map[types.Hash]bool
}

// NewValidator creates a new transaction validator.
func NewValidator() *Validator {
	return &Validator{
		spentNullifiers: make(map[types.Hash]bool),
	}
}

// Validate validates a transaction.
func (v *Validator) Validate(tx *types.ShieldedTransaction) error {
	// Check nullifiers are not double-spent
	for _, nf := range tx.Nullifiers {
		if v.spentNullifiers[nf] {
			return fmt.Errorf("nullifier already spent: %s", nf)
		}
	}

	// Check that output commitments are not zero
	for i, cm := range tx.OutputCommitments {
		if cm.IsZero() {
			return fmt.Errorf("output commitment %d is zero", i)
		}
	}

	// Check Merkle root is not zero (if there are nullifiers)
	if len(tx.Nullifiers) > 0 && tx.MerkleRoot.IsZero() {
		return fmt.Errorf("merkle root is zero but nullifiers present")
	}

	return nil
}

// MarkNullifiersSpent marks nullifiers as spent after successful validation.
func (v *Validator) MarkNullifiersSpent(tx *types.ShieldedTransaction) {
	for _, nf := range tx.Nullifiers {
		v.spentNullifiers[nf] = true
	}
}

// IsNullifierSpent checks if a nullifier has been spent.
func (v *Validator) IsNullifierSpent(nf types.Hash) bool {
	return v.spentNullifiers[nf]
}

// Serialize serializes a transaction to JSON.
func Serialize(tx *types.ShieldedTransaction) ([]byte, error) {
	return json.Marshal(tx)
}

// Deserialize deserializes a transaction from JSON.
func Deserialize(data []byte) (*types.ShieldedTransaction, error) {
	var tx types.ShieldedTransaction
	if err := json.Unmarshal(data, &tx); err != nil {
		return nil, fmt.Errorf("failed to deserialize tx: %w", err)
	}
	return &tx, nil
}

// ComputeHash computes the hash of a transaction.
func ComputeHash(tx *types.ShieldedTransaction) types.Hash {
	data, _ := json.Marshal(tx)
	return types.ComputeHash(data)
}
