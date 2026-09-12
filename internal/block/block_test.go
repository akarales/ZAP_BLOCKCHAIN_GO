package block

import (
	"testing"

	"github.com/zap-agi/zap-blockchain-go/internal/types"
)

func TestBuilderNew(t *testing.T) {
	b := NewBuilder(1, types.Hash{}, types.ComputeHash([]byte("state")), "proposer1")
	if b.Height != 1 {
		t.Errorf("expected height 1, got %d", b.Height)
	}
	if b.Proposer != "proposer1" {
		t.Errorf("expected proposer1, got %s", b.Proposer)
	}
}

func TestBuilderAddTransaction(t *testing.T) {
	b := NewBuilder(1, types.Hash{}, types.Hash{}, "proposer1")
	tx := types.ShieldedTransaction{
		Fee:               100,
		Nullifiers:        []types.Hash{types.ComputeHash([]byte("nf"))},
		OutputCommitments: []types.Hash{types.ComputeHash([]byte("cm"))},
	}
	b.AddTransaction(tx)
	if len(b.Transactions) != 1 {
		t.Errorf("expected 1 tx, got %d", len(b.Transactions))
	}
}

func TestBuilderBuild(t *testing.T) {
	b := NewBuilder(1, types.Hash{}, types.Hash{}, "proposer1")
	tx := types.ShieldedTransaction{
		Fee:               100,
		Nullifiers:        []types.Hash{types.ComputeHash([]byte("nf"))},
		OutputCommitments: []types.Hash{types.ComputeHash([]byte("cm"))},
	}
	b.AddTransaction(tx)
	block := b.Build()
	if block.Header.Height != 1 {
		t.Errorf("expected height 1, got %d", block.Header.Height)
	}
	if block.Header.TxCount != 1 {
		t.Errorf("expected tx_count 1, got %d", block.Header.TxCount)
	}
	if block.Status != types.BlockStatusProposed {
		t.Error("block should be proposed")
	}
}

func TestValidatorValidateValid(t *testing.T) {
	v := NewValidator()
	genesis := types.GenesisBlock()

	b := NewBuilder(1, genesis.ComputeHash(), types.Hash{}, "proposer1")
	block := b.Build()

	err := v.Validate(&block, &genesis)
	if err != nil {
		t.Errorf("valid block failed: %v", err)
	}
}

func TestValidatorValidateBadHeight(t *testing.T) {
	v := NewValidator()
	genesis := types.GenesisBlock()

	b := NewBuilder(99, genesis.ComputeHash(), types.Hash{}, "proposer1")
	block := b.Build()

	err := v.Validate(&block, &genesis)
	if err == nil {
		t.Error("should fail for bad height")
	}
}

func TestValidatorValidateBadPrevHash(t *testing.T) {
	v := NewValidator()
	genesis := types.GenesisBlock()

	b := NewBuilder(1, types.ComputeHash([]byte("wrong")), types.Hash{}, "proposer1")
	block := b.Build()

	err := v.Validate(&block, &genesis)
	if err == nil {
		t.Error("should fail for bad prev_hash")
	}
}

func TestValidatorValidateTxCountMismatch(t *testing.T) {
	v := NewValidator()
	genesis := types.GenesisBlock()

	b := NewBuilder(1, genesis.ComputeHash(), types.Hash{}, "proposer1")
	block := b.Build()
	block.Header.TxCount = 99 // mismatch

	err := v.Validate(&block, &genesis)
	if err == nil {
		t.Error("should fail for tx_count mismatch")
	}
}

func TestSerializeDeserialize(t *testing.T) {
	b := NewBuilder(1, types.Hash{}, types.Hash{}, "proposer1")
	block := b.Build()

	data, err := Serialize(&block)
	if err != nil {
		t.Fatalf("serialize failed: %v", err)
	}

	decoded, err := Deserialize(data)
	if err != nil {
		t.Fatalf("deserialize failed: %v", err)
	}
	if decoded.Header.Height != block.Header.Height {
		t.Error("height mismatch")
	}
}
