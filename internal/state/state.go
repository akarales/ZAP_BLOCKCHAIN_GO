// Package state implements the chain state and state transition function.
//
// The state transition function is compatible with the Rust client's
// state transition: apply transactions, update nullifier set, update
// Merkle tree, compute new state root.
package state

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/zap-agi/zap-blockchain-go/internal/types"
)

// NullifierSet is a JSON-serializable set of nullifiers.
type NullifierSet struct {
	set map[types.Hash]bool
}

// NewNullifierSet creates a new nullifier set.
func NewNullifierSet() *NullifierSet {
	return &NullifierSet{set: make(map[types.Hash]bool)}
}

// Add marks a nullifier as spent.
func (n *NullifierSet) Add(nf types.Hash) {
	n.set[nf] = true
}

// Has checks if a nullifier is in the set.
func (n *NullifierSet) Has(nf types.Hash) bool {
	return n.set[nf]
}

// Len returns the number of nullifiers.
func (n *NullifierSet) Len() int {
	return len(n.set)
}

// MarshalJSON implements json.Marshaler.
func (n *NullifierSet) MarshalJSON() ([]byte, error) {
	list := make([]string, 0, len(n.set))
	for nf := range n.set {
		list = append(list, nf.String())
	}
	return json.Marshal(list)
}

// UnmarshalJSON implements json.Unmarshaler.
func (n *NullifierSet) UnmarshalJSON(data []byte) error {
	var list []string
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	n.set = make(map[types.Hash]bool)
	for _, s := range list {
		nf, err := types.HashFromHex(s)
		if err != nil {
			return err
		}
		n.set[nf] = true
	}
	return nil
}

// State represents the blockchain state at a given height.
type State struct {
	mu              sync.RWMutex
	Height          uint64        `json:"height"`
	LatestBlockHash types.Hash    `json:"latest_block_hash"`
	StateRoot       types.Hash    `json:"state_root"`
	NullifierSet    *NullifierSet `json:"nullifier_set"`
	NoteTree        *MerkleTree   `json:"note_tree"`
}

// MerkleTree is a simplified Merkle tree for note commitments.
type MerkleTree struct {
	Leaves []types.Hash `json:"leaves"`
	Root   types.Hash   `json:"root"`
}

// NewMerkleTree creates a new empty Merkle tree.
func NewMerkleTree() *MerkleTree {
	return &MerkleTree{
		Leaves: make([]types.Hash, 0),
		Root:   types.ComputeHash(nil),
	}
}

// AddLeaf adds a leaf to the tree and recomputes the root.
func (t *MerkleTree) AddLeaf(leaf types.Hash) {
	t.Leaves = append(t.Leaves, leaf)
	t.recomputeRoot()
}

// recomputeRoot recomputes the Merkle root from all leaves.
func (t *MerkleTree) recomputeRoot() {
	if len(t.Leaves) == 0 {
		t.Root = types.ComputeHash(nil)
		return
	}
	// Simplified: hash all leaves together
	var data []byte
	for _, leaf := range t.Leaves {
		data = append(data, leaf[:]...)
	}
	t.Root = types.ComputeHash(data)
}

// Root returns the current Merkle root.
func (t *MerkleTree) RootHash() types.Hash {
	return t.Root
}

// LeafCount returns the number of leaves.
func (t *MerkleTree) LeafCount() int {
	return len(t.Leaves)
}

// NewState creates a new empty state.
func NewState() *State {
	return &State{
		Height:          0,
		LatestBlockHash: types.Hash{},
		StateRoot:       types.ComputeHash([]byte("initial")),
		NullifierSet:    NewNullifierSet(),
		NoteTree:        NewMerkleTree(),
	}
}

// GenesisState creates the genesis state.
func GenesisState() *State {
	s := NewState()
	s.StateRoot = types.ComputeHash([]byte("genesis"))
	return s
}

// ApplyBlock applies a block to the state, transitioning to a new state.
// This is the core state transition function.
func (s *State) ApplyBlock(block *types.Block) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Verify height
	if block.Header.Height != s.Height+1 {
		return fmt.Errorf("invalid height: expected %d, got %d",
			s.Height+1, block.Header.Height)
	}

	// Verify prev_hash
	if block.Header.PrevHash != s.LatestBlockHash && s.Height > 0 {
		return fmt.Errorf("invalid prev_hash: expected %s, got %s",
			s.LatestBlockHash, block.Header.PrevHash)
	}

	// Apply each transaction
	for i, tx := range block.Transactions {
		if err := s.applyTransaction(&tx); err != nil {
			return fmt.Errorf("failed to apply tx %d: %w", i, err)
		}
	}

	// Update state
	s.Height = block.Header.Height
	s.LatestBlockHash = block.ComputeHash()
	s.StateRoot = s.computeStateRoot()

	return nil
}

// applyTransaction applies a single transaction to the state.
func (s *State) applyTransaction(tx *types.ShieldedTransaction) error {
	// Check and mark nullifiers as spent
	for _, nf := range tx.Nullifiers {
		if s.NullifierSet.Has(nf) {
			return fmt.Errorf("nullifier already spent: %s", nf)
		}
		s.NullifierSet.Add(nf)
	}

	// Add output commitments to the Merkle tree
	for _, cm := range tx.OutputCommitments {
		s.NoteTree.AddLeaf(cm)
	}

	return nil
}

// computeStateRoot computes the current state root.
func (s *State) computeStateRoot() types.Hash {
	data, _ := json.Marshal(struct {
		Height         uint64     `json:"height"`
		NullifierCount int        `json:"nullifier_count"`
		NoteRoot       types.Hash `json:"note_root"`
	}{
		Height:         s.Height,
		NullifierCount: s.NullifierSet.Len(),
		NoteRoot:       s.NoteTree.RootHash(),
	})
	return types.ComputeHash(data)
}

// StateRoot returns the current state root.
func (s *State) GetStateRoot() types.Hash {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.StateRoot
}

// GetHeight returns the current height.
func (s *State) GetHeight() uint64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Height
}

// GetLatestBlockHash returns the latest block hash.
func (s *State) GetLatestBlockHash() types.Hash {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.LatestBlockHash
}

// IsNullifierSpent checks if a nullifier has been spent.
func (s *State) IsNullifierSpent(nf types.Hash) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.NullifierSet.Has(nf)
}

// NoteCount returns the number of notes in the Merkle tree.
func (s *State) NoteCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.NoteTree.LeafCount()
}

// Snapshot returns a snapshot of the state for comparison.
type StateSnapshot struct {
	Height         uint64     `json:"height"`
	StateRoot      types.Hash `json:"state_root"`
	NullifierCount int        `json:"nullifier_count"`
	NoteCount      int        `json:"note_count"`
}

// Snapshot returns a snapshot of the current state.
func (s *State) Snapshot() StateSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return StateSnapshot{
		Height:         s.Height,
		StateRoot:      s.StateRoot,
		NullifierCount: s.NullifierSet.Len(),
		NoteCount:      s.NoteTree.LeafCount(),
	}
}

// Serialize serializes the state to JSON.
func (s *State) Serialize() ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return json.Marshal(s)
}
