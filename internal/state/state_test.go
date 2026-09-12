package state

import (
	"testing"

	"github.com/zap-agi/zap-blockchain-go/internal/types"
)

func TestNewState(t *testing.T) {
	s := NewState()
	if s.GetHeight() != 0 {
		t.Errorf("expected height 0, got %d", s.GetHeight())
	}
}

func TestGenesisState(t *testing.T) {
	s := GenesisState()
	if s.GetHeight() != 0 {
		t.Error("genesis height should be 0")
	}
	if s.GetStateRoot().IsZero() {
		t.Error("genesis state root should not be zero")
	}
}

func TestMerkleTreeNew(t *testing.T) {
	tree := NewMerkleTree()
	if tree.LeafCount() != 0 {
		t.Errorf("expected 0 leaves, got %d", tree.LeafCount())
	}
}

func TestMerkleTreeAddLeaf(t *testing.T) {
	tree := NewMerkleTree()
	leaf := types.ComputeHash([]byte("leaf1"))
	tree.AddLeaf(leaf)
	if tree.LeafCount() != 1 {
		t.Errorf("expected 1 leaf, got %d", tree.LeafCount())
	}
}

func TestMerkleTreeRootChanges(t *testing.T) {
	tree := NewMerkleTree()
	root1 := tree.RootHash()
	tree.AddLeaf(types.ComputeHash([]byte("leaf1")))
	root2 := tree.RootHash()
	if root1 == root2 {
		t.Error("root should change after adding leaf")
	}
}

func TestApplyBlockValid(t *testing.T) {
	s := GenesisState()
	genesis := types.GenesisBlock()

	// Build block at height 1
	b := types.Block{
		Header: types.BlockHeader{
			Height:    1,
			PrevHash:  genesis.ComputeHash(),
			StateRoot: s.GetStateRoot(),
			TxCount:   0,
			Proposer:  "test",
		},
		Transactions: []types.ShieldedTransaction{},
	}

	err := s.ApplyBlock(&b)
	if err != nil {
		t.Errorf("valid block failed: %v", err)
	}
	if s.GetHeight() != 1 {
		t.Errorf("expected height 1, got %d", s.GetHeight())
	}
}

func TestApplyBlockBadHeight(t *testing.T) {
	s := GenesisState()
	genesis := types.GenesisBlock()

	b := types.Block{
		Header: types.BlockHeader{
			Height:    99,
			PrevHash:  genesis.ComputeHash(),
			StateRoot: s.GetStateRoot(),
		},
	}

	err := s.ApplyBlock(&b)
	if err == nil {
		t.Error("should fail for bad height")
	}
}

func TestApplyBlockWithTransactions(t *testing.T) {
	s := GenesisState()
	genesis := types.GenesisBlock()

	tx := types.ShieldedTransaction{
		MerkleRoot:        types.ComputeHash([]byte("root")),
		Nullifiers:        []types.Hash{types.ComputeHash([]byte("nf1"))},
		OutputCommitments: []types.Hash{types.ComputeHash([]byte("cm1"))},
		Fee:               100,
	}

	b := types.Block{
		Header: types.BlockHeader{
			Height:    1,
			PrevHash:  genesis.ComputeHash(),
			StateRoot: s.GetStateRoot(),
			TxCount:   1,
			Proposer:  "test",
		},
		Transactions: []types.ShieldedTransaction{tx},
	}

	err := s.ApplyBlock(&b)
	if err != nil {
		t.Errorf("block with txs failed: %v", err)
	}
	if s.NoteCount() != 1 {
		t.Errorf("expected 1 note, got %d", s.NoteCount())
	}
}

func TestApplyBlockDoubleSpend(t *testing.T) {
	s := GenesisState()
	genesis := types.GenesisBlock()

	nf := types.ComputeHash([]byte("nf1"))
	tx := types.ShieldedTransaction{
		MerkleRoot:        types.ComputeHash([]byte("root")),
		Nullifiers:        []types.Hash{nf},
		OutputCommitments: []types.Hash{types.ComputeHash([]byte("cm1"))},
		Fee:               100,
	}

	b1 := types.Block{
		Header: types.BlockHeader{
			Height:    1,
			PrevHash:  genesis.ComputeHash(),
			StateRoot: s.GetStateRoot(),
			TxCount:   1,
			Proposer:  "test",
		},
		Transactions: []types.ShieldedTransaction{tx},
	}

	// First block — OK
	if err := s.ApplyBlock(&b1); err != nil {
		t.Fatalf("first block failed: %v", err)
	}

	// Second block with same nullifier — should fail
	b2 := types.Block{
		Header: types.BlockHeader{
			Height:    2,
			PrevHash:  b1.ComputeHash(),
			StateRoot: s.GetStateRoot(),
			TxCount:   1,
			Proposer:  "test",
		},
		Transactions: []types.ShieldedTransaction{tx},
	}

	err := s.ApplyBlock(&b2)
	if err == nil {
		t.Error("double spend should fail")
	}
}

func TestIsNullifierSpent(t *testing.T) {
	s := GenesisState()
	nf := types.ComputeHash([]byte("nf1"))
	if s.IsNullifierSpent(nf) {
		t.Error("nullifier should not be spent initially")
	}
}

func TestSnapshot(t *testing.T) {
	s := GenesisState()
	snap := s.Snapshot()
	if snap.Height != 0 {
		t.Errorf("expected height 0, got %d", snap.Height)
	}
}

func TestSerialize(t *testing.T) {
	s := GenesisState()
	data, err := s.Serialize()
	if err != nil {
		t.Fatalf("serialize failed: %v", err)
	}
	if len(data) == 0 {
		t.Error("serialized data should not be empty")
	}
}
