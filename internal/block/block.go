// Package block provides block construction, validation, and storage.
package block

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/zap-agi/zap-blockchain-go/internal/types"
)

// Builder constructs new blocks.
type Builder struct {
	Height       uint64
	PrevHash     types.Hash
	StateRoot    types.Hash
	Proposer     string
	Transactions []types.ShieldedTransaction
}

// NewBuilder creates a new block builder.
func NewBuilder(height uint64, prevHash, stateRoot types.Hash, proposer string) *Builder {
	return &Builder{
		Height:       height,
		PrevHash:     prevHash,
		StateRoot:    stateRoot,
		Proposer:     proposer,
		Transactions: make([]types.ShieldedTransaction, 0),
	}
}

// AddTransaction adds a transaction to the block.
func (b *Builder) AddTransaction(tx types.ShieldedTransaction) {
	b.Transactions = append(b.Transactions, tx)
}

// Build constructs the final block.
func (b *Builder) Build() types.Block {
	// Compute nullifier root from all transactions
	var nullifierData []byte
	for _, tx := range b.Transactions {
		for _, nf := range tx.Nullifiers {
			nullifierData = append(nullifierData, nf[:]...)
		}
		for _, cm := range tx.OutputCommitments {
			nullifierData = append(nullifierData, cm[:]...)
		}
	}
	nullifierRoot := types.ComputeHash(nullifierData)

	return types.Block{
		Header: types.BlockHeader{
			Height:        b.Height,
			PrevHash:      b.PrevHash,
			StateRoot:     b.StateRoot,
			NullifierRoot: nullifierRoot,
			Timestamp:     uint64(time.Now().Unix()),
			Proposer:      b.Proposer,
			TxCount:       uint32(len(b.Transactions)),
		},
		Transactions:      b.Transactions,
		Status:            types.BlockStatusProposed,
		ProposerPubkey:    nil,
		ProposerSignature: nil,
	}
}

// Validator validates block structure and contents.
type Validator struct{}

// NewValidator creates a new block validator.
func NewValidator() *Validator {
	return &Validator{}
}

// Validate validates a block and returns an error if invalid.
func (v *Validator) Validate(block *types.Block, prevBlock *types.Block) error {
	// Check height
	if block.Header.Height != prevBlock.Header.Height+1 {
		return fmt.Errorf("invalid height: expected %d, got %d",
			prevBlock.Header.Height+1, block.Header.Height)
	}

	// Check prev_hash
	if block.Header.PrevHash != prevBlock.ComputeHash() {
		return fmt.Errorf("invalid prev_hash: expected %s, got %s",
			prevBlock.ComputeHash(), block.Header.PrevHash)
	}

	// Check tx_count matches
	if block.Header.TxCount != uint32(len(block.Transactions)) {
		return fmt.Errorf("tx_count mismatch: header says %d, actual %d",
			block.Header.TxCount, len(block.Transactions))
	}

	// Check that all transactions have valid structure
	for i, tx := range block.Transactions {
		if err := validateTransaction(&tx); err != nil {
			return fmt.Errorf("invalid tx %d: %w", i, err)
		}
	}

	return nil
}

// validateTransaction validates a single shielded transaction.
func validateTransaction(tx *types.ShieldedTransaction) error {
	if tx.Fee == 0 && len(tx.Nullifiers) == 0 {
		// Allow zero-fee txs with no nullifiers (e.g., genesis-like)
	}
	if len(tx.OutputCommitments) == 0 && len(tx.Nullifiers) > 0 {
		return fmt.Errorf("transaction with nullifiers must have output commitments")
	}
	return nil
}

// Serialize serializes a block to JSON.
func Serialize(block *types.Block) ([]byte, error) {
	return json.Marshal(block)
}

// Deserialize deserializes a block from JSON.
func Deserialize(data []byte) (*types.Block, error) {
	var block types.Block
	if err := json.Unmarshal(data, &block); err != nil {
		return nil, fmt.Errorf("failed to deserialize block: %w", err)
	}
	return &block, nil
}
