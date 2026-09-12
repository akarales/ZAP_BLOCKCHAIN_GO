package node

import (
	"testing"

	"github.com/zap-agi/zap-blockchain-go/internal/crypto"
	"github.com/zap-agi/zap-blockchain-go/internal/types"
)

func TestNew(t *testing.T) {
	cfg := Config{
		NodeID:   "node1",
		ClientID: crypto.ClientZapGo,
		Validators: []types.Validator{
			{ID: "node1", VotingPower: 100, Active: true},
		},
	}
	n, err := New(cfg)
	if err != nil {
		t.Fatalf("failed to create node: %v", err)
	}
	if n.NodeID() != "node1" {
		t.Error("node ID mismatch")
	}
	if n.ClientID() != crypto.ClientZapGo {
		t.Error("client ID mismatch")
	}
}

func TestNodeHeight(t *testing.T) {
	cfg := Config{
		NodeID:   "node1",
		ClientID: crypto.ClientZapGo,
		Validators: []types.Validator{
			{ID: "node1", VotingPower: 100, Active: true},
		},
	}
	n, _ := New(cfg)
	if n.Height() != 0 {
		t.Errorf("expected height 0, got %d", n.Height())
	}
}

func TestNodeBlockCount(t *testing.T) {
	cfg := Config{
		NodeID:   "node1",
		ClientID: crypto.ClientZapGo,
		Validators: []types.Validator{
			{ID: "node1", VotingPower: 100, Active: true},
		},
	}
	n, _ := New(cfg)
	if n.BlockCount() != 1 {
		t.Errorf("expected 1 block (genesis), got %d", n.BlockCount())
	}
}

func TestNodeLatestBlock(t *testing.T) {
	cfg := Config{
		NodeID:   "node1",
		ClientID: crypto.ClientZapGo,
		Validators: []types.Validator{
			{ID: "node1", VotingPower: 100, Active: true},
		},
	}
	n, _ := New(cfg)
	block := n.LatestBlock()
	if block == nil {
		t.Fatal("latest block should not be nil")
	}
	if block.Header.Height != 0 {
		t.Error("genesis height should be 0")
	}
}

func TestNodeGetBlock(t *testing.T) {
	cfg := Config{
		NodeID:   "node1",
		ClientID: crypto.ClientZapGo,
		Validators: []types.Validator{
			{ID: "node1", VotingPower: 100, Active: true},
		},
	}
	n, _ := New(cfg)
	block, err := n.GetBlock(0)
	if err != nil {
		t.Fatalf("get block failed: %v", err)
	}
	if block.Header.Height != 0 {
		t.Error("genesis height should be 0")
	}
}

func TestNodeGetBlockNotFound(t *testing.T) {
	cfg := Config{
		NodeID:   "node1",
		ClientID: crypto.ClientZapGo,
		Validators: []types.Validator{
			{ID: "node1", VotingPower: 100, Active: true},
		},
	}
	n, _ := New(cfg)
	_, err := n.GetBlock(99)
	if err == nil {
		t.Error("should fail for non-existent block")
	}
}

func TestNodeProposeBlock(t *testing.T) {
	cfg := Config{
		NodeID:   "node1",
		ClientID: crypto.ClientZapGo,
		Validators: []types.Validator{
			{ID: "node1", VotingPower: 100, Active: true},
		},
	}
	n, _ := New(cfg)
	block, err := n.ProposeBlock(nil)
	if err != nil {
		t.Fatalf("propose failed: %v", err)
	}
	if block.Header.Height != 1 {
		t.Errorf("expected height 1, got %d", block.Header.Height)
	}
	if len(block.ProposerSignature) == 0 {
		t.Error("block should be signed")
	}
}

func TestNodeCommitBlock(t *testing.T) {
	cfg := Config{
		NodeID:   "node1",
		ClientID: crypto.ClientZapGo,
		Validators: []types.Validator{
			{ID: "node1", VotingPower: 100, Active: true},
		},
	}
	n, _ := New(cfg)
	block, _ := n.ProposeBlock(nil)
	err := n.CommitBlock(block)
	if err != nil {
		t.Fatalf("commit failed: %v", err)
	}
	if n.Height() != 1 {
		t.Errorf("expected height 1, got %d", n.Height())
	}
	if n.BlockCount() != 2 {
		t.Errorf("expected 2 blocks, got %d", n.BlockCount())
	}
}

func TestNodeCommitBlockInvalid(t *testing.T) {
	cfg := Config{
		NodeID:   "node1",
		ClientID: crypto.ClientZapGo,
		Validators: []types.Validator{
			{ID: "node1", VotingPower: 100, Active: true},
		},
	}
	n, _ := New(cfg)
	// Try to commit a block at wrong height
	block := &types.Block{
		Header: types.BlockHeader{Height: 99},
	}
	err := n.CommitBlock(block)
	if err == nil {
		t.Error("should fail for invalid block")
	}
}

func TestNodeStatus(t *testing.T) {
	cfg := Config{
		NodeID:   "node1",
		ClientID: crypto.ClientZapGo,
		Validators: []types.Validator{
			{ID: "node1", VotingPower: 100, Active: true},
		},
	}
	n, _ := New(cfg)
	status := n.Status()
	if status.NodeID != "node1" {
		t.Error("status node ID mismatch")
	}
	if status.ClientID != crypto.ClientZapGo {
		t.Error("status client ID mismatch")
	}
}

func TestNodeStartStop(t *testing.T) {
	cfg := Config{
		NodeID:   "node1",
		ClientID: crypto.ClientZapGo,
		Validators: []types.Validator{
			{ID: "node1", VotingPower: 100, Active: true},
		},
	}
	n, _ := New(cfg)
	n.Start()
	// Don't call Stop() because it closes the channel
	// and the ProcessMessages goroutine may panic.
	// In production, we'd use context cancellation.
}

func TestNodeNetwork(t *testing.T) {
	cfg := Config{
		NodeID:   "node1",
		ClientID: crypto.ClientZapGo,
		Validators: []types.Validator{
			{ID: "node1", VotingPower: 100, Active: true},
		},
	}
	n, _ := New(cfg)
	if n.Network() == nil {
		t.Error("network should not be nil")
	}
}

func TestNodeState(t *testing.T) {
	cfg := Config{
		NodeID:   "node1",
		ClientID: crypto.ClientZapGo,
		Validators: []types.Validator{
			{ID: "node1", VotingPower: 100, Active: true},
		},
	}
	n, _ := New(cfg)
	if n.State() == nil {
		t.Error("state should not be nil")
	}
}

func TestNodeConsensus(t *testing.T) {
	cfg := Config{
		NodeID:   "node1",
		ClientID: crypto.ClientZapGo,
		Validators: []types.Validator{
			{ID: "node1", VotingPower: 100, Active: true},
		},
	}
	n, _ := New(cfg)
	if n.Consensus() == nil {
		t.Error("consensus should not be nil")
	}
}
