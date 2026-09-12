// Package p2p implements the peer-to-peer networking layer.
//
// This is a simplified P2P layer compatible with the Rust client's
// network protocol. In production, this would use libp2p or a custom
// protocol matching the Rust implementation.
package p2p

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/zap-agi/zap-blockchain-go/internal/types"
)

// Message types
const (
	MsgTypeBlock      = "block"
	MsgTypeTx         = "tx"
	MsgTypeConsensus  = "consensus"
	MsgTypeStatus     = "status"
	MsgTypeHandshake  = "handshake"
)

// Message is a P2P network message.
type Message struct {
	Type      string          `json:"type"`
	Data      json.RawMessage `json:"data"`
	Sender    string          `json:"sender"`
	Timestamp uint64          `json:"timestamp"`
}

// Peer represents a connected peer.
type Peer struct {
	ID        string `json:"id"`
	Address   string `json:"address"`
	Height    uint64 `json:"height"`
	Latency   uint64 `json:"latency_ms"`
	Connected bool   `json:"connected"`
}

// PeerInfo is information about a peer.
type PeerInfo struct {
	ID        string `json:"id"`
	Address   string `json:"address"`
	Height    uint64 `json:"height"`
	Connected bool   `json:"connected"`
}

// Handler is a callback for received messages.
type Handler func(msg *Message) error

// Network is the P2P network interface.
type Network struct {
	mu       sync.RWMutex
	nodeID   string
	peers    map[string]*Peer
	handlers map[string][]Handler
	// In-memory message bus for testing
	messageBus chan *Message
}

// NewNetwork creates a new P2P network.
func NewNetwork(nodeID string) *Network {
	return &Network{
		nodeID:      nodeID,
		peers:       make(map[string]*Peer),
		handlers:    make(map[string][]Handler),
		messageBus:  make(chan *Message, 1000),
	}
}

// NodeID returns this node's ID.
func (n *Network) NodeID() string {
	return n.nodeID
}

// AddPeer adds a peer to the network.
func (n *Network) AddPeer(peer *Peer) {
	n.mu.Lock()
	defer n.mu.Unlock()
	peer.Connected = true
	n.peers[peer.ID] = peer
}

// RemovePeer removes a peer from the network.
func (n *Network) RemovePeer(peerID string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	delete(n.peers, peerID)
}

// GetPeer returns a peer by ID.
func (n *Network) GetPeer(peerID string) (*Peer, bool) {
	n.mu.RLock()
	defer n.mu.RUnlock()
	peer, ok := n.peers[peerID]
	return peer, ok
}

// Peers returns all connected peers.
func (n *Network) Peers() []*Peer {
	n.mu.RLock()
	defer n.mu.RUnlock()
	result := make([]*Peer, 0, len(n.peers))
	for _, p := range n.peers {
		if p.Connected {
			result = append(result, p)
		}
	}
	return result
}

// PeerCount returns the number of connected peers.
func (n *Network) PeerCount() int {
	n.mu.RLock()
	defer n.mu.RUnlock()
	count := 0
	for _, p := range n.peers {
		if p.Connected {
			count++
		}
	}
	return count
}

// RegisterHandler registers a handler for a message type.
func (n *Network) RegisterHandler(msgType string, handler Handler) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.handlers[msgType] = append(n.handlers[msgType], handler)
}

// Broadcast sends a message to all peers.
func (n *Network) Broadcast(msgType string, data interface{}) error {
	dataBytes, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	msg := &Message{
		Type:      msgType,
		Data:      dataBytes,
		Sender:    n.nodeID,
		Timestamp: uint64(time.Now().UnixMilli()),
	}

	// In a real implementation, this would send over the network.
	// For testing, we put it on the message bus.
	select {
	case n.messageBus <- msg:
	default:
		return fmt.Errorf("message bus full")
	}

	return nil
}

// SendTo sends a message to a specific peer.
func (n *Network) SendTo(peerID string, msgType string, data interface{}) error {
	_, ok := n.GetPeer(peerID)
	if !ok {
		return fmt.Errorf("peer not found: %s", peerID)
	}
	// In a real implementation, this would send to the specific peer.
	return n.Broadcast(msgType, data)
}

// ProcessMessages processes incoming messages from the message bus.
// This should be called in a goroutine.
func (n *Network) ProcessMessages() {
	for msg := range n.messageBus {
		n.mu.RLock()
		handlers, ok := n.handlers[msg.Type]
		n.mu.RUnlock()

		if ok {
			for _, handler := range handlers {
				_ = handler(msg)
			}
		}
	}
}

// Start starts the message processing loop.
func (n *Network) Start() {
	go n.ProcessMessages()
}

// Stop stops the network.
func (n *Network) Stop() {
	close(n.messageBus)
}

// CreateBlockMessage creates a block broadcast message.
func CreateBlockMessage(block *types.Block) (*Message, error) {
	data, err := json.Marshal(block)
	if err != nil {
		return nil, err
	}
	return &Message{
		Type:      MsgTypeBlock,
		Data:      data,
		Timestamp: uint64(time.Now().UnixMilli()),
	}, nil
}

// CreateTxMessage creates a transaction broadcast message.
func CreateTxMessage(tx *types.ShieldedTransaction) (*Message, error) {
	data, err := json.Marshal(tx)
	if err != nil {
		return nil, err
	}
	return &Message{
		Type:      MsgTypeTx,
		Data:      data,
		Timestamp: uint64(time.Now().UnixMilli()),
	}, nil
}

// CreateConsensusMessage creates a consensus message.
func CreateConsensusMessage(cm *types.ConsensusMessage) (*Message, error) {
	data, err := json.Marshal(cm)
	if err != nil {
		return nil, err
	}
	return &Message{
		Type:      MsgTypeConsensus,
		Data:      data,
		Timestamp: uint64(time.Now().UnixMilli()),
	}, nil
}

// ParseBlock parses a block from a message.
func ParseBlock(msg *Message) (*types.Block, error) {
	if msg.Type != MsgTypeBlock {
		return nil, fmt.Errorf("expected block message, got %s", msg.Type)
	}
	var block types.Block
	if err := json.Unmarshal(msg.Data, &block); err != nil {
		return nil, err
	}
	return &block, nil
}

// ParseTx parses a transaction from a message.
func ParseTx(msg *Message) (*types.ShieldedTransaction, error) {
	if msg.Type != MsgTypeTx {
		return nil, fmt.Errorf("expected tx message, got %s", msg.Type)
	}
	var tx types.ShieldedTransaction
	if err := json.Unmarshal(msg.Data, &tx); err != nil {
		return nil, err
	}
	return &tx, nil
}

// ParseConsensus parses a consensus message.
func ParseConsensus(msg *Message) (*types.ConsensusMessage, error) {
	if msg.Type != MsgTypeConsensus {
		return nil, fmt.Errorf("expected consensus message, got %s", msg.Type)
	}
	var cm types.ConsensusMessage
	if err := json.Unmarshal(msg.Data, &cm); err != nil {
		return nil, err
	}
	return &cm, nil
}

// StatusMessage is a node status message.
type StatusMessage struct {
	NodeID    string     `json:"node_id"`
	Height    uint64     `json:"height"`
	HeadHash  types.Hash `json:"head_hash"`
	Version   string     `json:"version"`
	Client    string     `json:"client"` // "zap-go" or "zap-rust"
}

// CreateStatusMessage creates a status message.
func CreateStatusMessage(status *StatusMessage) (*Message, error) {
	data, err := json.Marshal(status)
	if err != nil {
		return nil, err
	}
	return &Message{
		Type:      MsgTypeStatus,
		Data:      data,
		Timestamp: uint64(time.Now().UnixMilli()),
	}, nil
}

// ParseStatus parses a status message.
func ParseStatus(msg *Message) (*StatusMessage, error) {
	if msg.Type != MsgTypeStatus {
		return nil, fmt.Errorf("expected status message, got %s", msg.Type)
	}
	var status StatusMessage
	if err := json.Unmarshal(msg.Data, &status); err != nil {
		return nil, err
	}
	return &status, nil
}
