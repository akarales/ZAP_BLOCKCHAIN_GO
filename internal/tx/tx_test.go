package tx

import (
	"testing"

	"github.com/zap-agi/zap-blockchain-go/internal/types"
)

func TestBuilderNew(t *testing.T) {
	b := NewBuilder()
	tx := b.Build()
	if tx.Fee != 0 {
		t.Errorf("expected fee 0, got %d", tx.Fee)
	}
}

func TestBuilderSetFee(t *testing.T) {
	b := NewBuilder()
	b.SetFee(1000)
	tx := b.Build()
	if tx.Fee != 1000 {
		t.Errorf("expected fee 1000, got %d", tx.Fee)
	}
}

func TestBuilderAddNullifier(t *testing.T) {
	b := NewBuilder()
	nf := types.ComputeHash([]byte("nf"))
	b.AddNullifier(nf)
	tx := b.Build()
	if len(tx.Nullifiers) != 1 {
		t.Errorf("expected 1 nullifier, got %d", len(tx.Nullifiers))
	}
}

func TestBuilderAddOutputCommitment(t *testing.T) {
	b := NewBuilder()
	cm := types.ComputeHash([]byte("cm"))
	b.AddOutputCommitment(cm)
	tx := b.Build()
	if len(tx.OutputCommitments) != 1 {
		t.Errorf("expected 1 commitment, got %d", len(tx.OutputCommitments))
	}
}

func TestBuilderChained(t *testing.T) {
	b := NewBuilder()
	tx := b.SetFee(500).
		SetMerkleRoot(types.ComputeHash([]byte("root"))).
		AddNullifier(types.ComputeHash([]byte("nf"))).
		AddOutputCommitment(types.ComputeHash([]byte("cm"))).
		Build()
	if tx.Fee != 500 {
		t.Error("fee mismatch")
	}
	if len(tx.Nullifiers) != 1 {
		t.Error("nullifier count mismatch")
	}
}

func TestValidatorValidateValid(t *testing.T) {
	v := NewValidator()
	tx := types.ShieldedTransaction{
		MerkleRoot:        types.ComputeHash([]byte("root")),
		Nullifiers:        []types.Hash{types.ComputeHash([]byte("nf"))},
		OutputCommitments: []types.Hash{types.ComputeHash([]byte("cm"))},
		Fee:               100,
	}
	err := v.Validate(&tx)
	if err != nil {
		t.Errorf("valid tx failed: %v", err)
	}
}

func TestValidatorValidateDoubleSpend(t *testing.T) {
	v := NewValidator()
	nf := types.ComputeHash([]byte("nf"))
	tx1 := types.ShieldedTransaction{
		MerkleRoot:        types.ComputeHash([]byte("root")),
		Nullifiers:        []types.Hash{nf},
		OutputCommitments: []types.Hash{types.ComputeHash([]byte("cm1"))},
		Fee:               100,
	}
	// First spend — OK
	if err := v.Validate(&tx1); err != nil {
		t.Fatalf("first tx failed: %v", err)
	}
	v.MarkNullifiersSpent(&tx1)

	// Second spend — should fail
	tx2 := types.ShieldedTransaction{
		MerkleRoot:        types.ComputeHash([]byte("root")),
		Nullifiers:        []types.Hash{nf},
		OutputCommitments: []types.Hash{types.ComputeHash([]byte("cm2"))},
		Fee:               100,
	}
	err := v.Validate(&tx2)
	if err == nil {
		t.Error("double spend should fail")
	}
}

func TestValidatorValidateZeroCommitment(t *testing.T) {
	v := NewValidator()
	tx := types.ShieldedTransaction{
		OutputCommitments: []types.Hash{{}}, // zero commitment
		Fee:               100,
	}
	err := v.Validate(&tx)
	if err == nil {
		t.Error("zero commitment should fail")
	}
}

func TestValidatorValidateNullifierNoMerkleRoot(t *testing.T) {
	v := NewValidator()
	tx := types.ShieldedTransaction{
		Nullifiers:        []types.Hash{types.ComputeHash([]byte("nf"))},
		OutputCommitments: []types.Hash{types.ComputeHash([]byte("cm"))},
		// MerkleRoot is zero
		Fee: 100,
	}
	err := v.Validate(&tx)
	if err == nil {
		t.Error("nullifier without merkle root should fail")
	}
}

func TestIsNullifierSpent(t *testing.T) {
	v := NewValidator()
	nf := types.ComputeHash([]byte("nf"))
	if v.IsNullifierSpent(nf) {
		t.Error("nullifier should not be spent initially")
	}
	tx := types.ShieldedTransaction{
		Nullifiers: []types.Hash{nf},
		OutputCommitments: []types.Hash{types.ComputeHash([]byte("cm"))},
		MerkleRoot: types.ComputeHash([]byte("root")),
		Fee: 100,
	}
	v.MarkNullifiersSpent(&tx)
	if !v.IsNullifierSpent(nf) {
		t.Error("nullifier should be spent after marking")
	}
}

func TestSerializeDeserialize(t *testing.T) {
	tx := types.ShieldedTransaction{
		MerkleRoot:        types.ComputeHash([]byte("root")),
		Nullifiers:        []types.Hash{types.ComputeHash([]byte("nf"))},
		OutputCommitments: []types.Hash{types.ComputeHash([]byte("cm"))},
		Fee:               100,
	}
	data, err := Serialize(&tx)
	if err != nil {
		t.Fatalf("serialize failed: %v", err)
	}
	decoded, err := Deserialize(data)
	if err != nil {
		t.Fatalf("deserialize failed: %v", err)
	}
	if decoded.Fee != tx.Fee {
		t.Error("fee mismatch")
	}
}

func TestComputeHash(t *testing.T) {
	tx := types.ShieldedTransaction{Fee: 100}
	h := ComputeHash(&tx)
	if h.IsZero() {
		t.Error("tx hash should not be zero")
	}
}
