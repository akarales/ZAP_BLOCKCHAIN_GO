package p2p

import (
	"testing"

	"github.com/zap-agi/zap-blockchain-go/internal/types"
)

func TestNetworkNew(t *testing.T) {
	n := NewNetwork("node1")
	if n.NodeID() != "node1" {
		t.Error("node ID mismatch")
	}
	if n.PeerCount() != 0 {
		t.Error("new network should have 0 peers")
	}
}

func TestNetworkAddPeer(t *testing.T) {
	n := NewNetwork("node1")
	n.AddPeer(&Peer{ID: "peer1", Address: "localhost:9001"})
	if n.PeerCount() != 1 {
		t.Errorf("expected 1 peer, got %d", n.PeerCount())
	}
}

func TestNetworkRemovePeer(t *testing.T) {
	n := NewNetwork("node1")
	n.AddPeer(&Peer{ID: "peer1", Address: "localhost:9001"})
	n.RemovePeer("peer1")
	if n.PeerCount() != 0 {
		t.Errorf("expected 0 peers, got %d", n.PeerCount())
	}
}

func TestNetworkGetPeer(t *testing.T) {
	n := NewNetwork("node1")
	n.AddPeer(&Peer{ID: "peer1", Address: "localhost:9001"})
	peer, ok := n.GetPeer("peer1")
	if !ok {
		t.Error("peer not found")
	}
	if peer.Address != "localhost:9001" {
		t.Error("address mismatch")
	}
}

func TestNetworkPeers(t *testing.T) {
	n := NewNetwork("node1")
	n.AddPeer(&Peer{ID: "p1", Address: "a1", Connected: true})
	n.AddPeer(&Peer{ID: "p2", Address: "a2", Connected: true})
	peers := n.Peers()
	if len(peers) != 2 {
		t.Errorf("expected 2 peers, got %d", len(peers))
	}
}

func TestNetworkRegisterHandler(t *testing.T) {
	n := NewNetwork("node1")
	called := false
	n.RegisterHandler("test", func(msg *Message) error {
		called = true
		return nil
	})
	// Handler registered — just verify no panic
	_ = called
}

func TestNetworkBroadcast(t *testing.T) {
	n := NewNetwork("node1")
	err := n.Broadcast("test", map[string]string{"hello": "world"})
	if err != nil {
		t.Errorf("broadcast failed: %v", err)
	}
}

func TestNetworkSendToNotFound(t *testing.T) {
	n := NewNetwork("node1")
	err := n.SendTo("unknown", "test", "data")
	if err == nil {
		t.Error("should fail for unknown peer")
	}
}

func TestNetworkSendToFound(t *testing.T) {
	n := NewNetwork("node1")
	n.AddPeer(&Peer{ID: "peer1", Address: "a1"})
	err := n.SendTo("peer1", "test", "data")
	if err != nil {
		t.Errorf("send to existing peer failed: %v", err)
	}
}

func TestCreateBlockMessage(t *testing.T) {
	block := types.GenesisBlock()
	msg, err := CreateBlockMessage(&block)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if msg.Type != MsgTypeBlock {
		t.Error("type should be block")
	}
}

func TestParseBlock(t *testing.T) {
	block := types.GenesisBlock()
	msg, _ := CreateBlockMessage(&block)
	parsed, err := ParseBlock(msg)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if parsed.Header.Height != block.Header.Height {
		t.Error("height mismatch")
	}
}

func TestParseBlockWrongType(t *testing.T) {
	msg := &Message{Type: "wrong", Data: []byte("{}")}
	_, err := ParseBlock(msg)
	if err == nil {
		t.Error("should fail for wrong type")
	}
}

func TestCreateTxMessage(t *testing.T) {
	tx := types.ShieldedTransaction{Fee: 100}
	msg, err := CreateTxMessage(&tx)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if msg.Type != MsgTypeTx {
		t.Error("type should be tx")
	}
}

func TestParseTx(t *testing.T) {
	tx := types.ShieldedTransaction{Fee: 100}
	msg, _ := CreateTxMessage(&tx)
	parsed, err := ParseTx(msg)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if parsed.Fee != 100 {
		t.Error("fee mismatch")
	}
}

func TestCreateConsensusMessage(t *testing.T) {
	cm := types.ConsensusMessage{Type: "vote"}
	msg, err := CreateConsensusMessage(&cm)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if msg.Type != MsgTypeConsensus {
		t.Error("type should be consensus")
	}
}

func TestParseConsensus(t *testing.T) {
	cm := types.ConsensusMessage{Type: "vote"}
	msg, _ := CreateConsensusMessage(&cm)
	parsed, err := ParseConsensus(msg)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if parsed.Type != "vote" {
		t.Error("type mismatch")
	}
}

func TestCreateStatusMessage(t *testing.T) {
	status := &StatusMessage{
		NodeID:  "node1",
		Height:  100,
		Version: "0.1.0",
		Client:  "zap-go",
	}
	msg, err := CreateStatusMessage(status)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if msg.Type != MsgTypeStatus {
		t.Error("type should be status")
	}
}

func TestParseStatus(t *testing.T) {
	status := &StatusMessage{
		NodeID:  "node1",
		Height:  100,
		Client:  "zap-go",
	}
	msg, _ := CreateStatusMessage(status)
	parsed, err := ParseStatus(msg)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if parsed.NodeID != "node1" {
		t.Error("node ID mismatch")
	}
}
