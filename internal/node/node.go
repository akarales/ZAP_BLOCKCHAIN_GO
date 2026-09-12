// Package node implements a full ZAP Blockchain node in Go.
package node

import (
	"fmt"
	"sync"

	"github.com/zap-agi/zap-blockchain-go/internal/block"
	"github.com/zap-agi/zap-blockchain-go/internal/consensus"
	"github.com/zap-agi/zap-blockchain-go/internal/crypto"
	"github.com/zap-agi/zap-blockchain-go/internal/p2p"
	"github.com/zap-agi/zap-blockchain-go/internal/state"
	"github.com/zap-agi/zap-blockchain-go/internal/types"
)

// Node is a full ZAP Blockchain node.
type Node struct {
	mu sync.Mutex

	// Identity
	nodeID   string
	keyPair  *crypto.KeyPair
	clientID crypto.ClientID

	// Components
	state      *state.State
	network    *p2p.Network
	consensus  *consensus.Driver
	blockVal   *block.Validator

	// Chain
	blocks []*types.Block

	// Validators
	validators *consensus.ValidatorSet
}

// Config is the node configuration.
type Config struct {
	NodeID     string
	ClientID   crypto.ClientID
	Validators []types.Validator
}

// New creates a new node.
func New(cfg Config) (*Node, error) {
	kp, err := crypto.GenerateKeyPair()
	if err != nil {
		return nil, fmt.Errorf("failed to generate key pair: %w", err)
	}

	validators := consensus.NewValidatorSet(cfg.Validators)
	network := p2p.NewNetwork(cfg.NodeID)
	state := state.GenesisState()

	driver := consensus.NewDriver(cfg.NodeID, validators)

	return &Node{
		nodeID:     cfg.NodeID,
		keyPair:    kp,
		clientID:   cfg.ClientID,
		state:      state,
		network:    network,
		consensus:  driver,
		blockVal:   block.NewValidator(),
		validators: validators,
		blocks:     []*types.Block{genesisBlock()},
	}, nil
}

// Start starts the node.
func (n *Node) Start() {
	n.network.Start()
	n.network.RegisterHandler(p2p.MsgTypeConsensus, n.handleConsensusMessage)
	n.network.RegisterHandler(p2p.MsgTypeBlock, n.handleBlockMessage)
}

// Stop stops the node.
func (n *Node) Stop() {
	n.network.Stop()
}

// NodeID returns the node's ID.
func (n *Node) NodeID() string {
	return n.nodeID
}

// ClientID returns the client implementation ID.
func (n *Node) ClientID() crypto.ClientID {
	return n.clientID
}

// Height returns the current chain height.
func (n *Node) Height() uint64 {
	return n.state.GetHeight()
}

// StateRoot returns the current state root.
func (n *Node) StateRoot() types.Hash {
	return n.state.GetStateRoot()
}

// LatestBlock returns the latest block.
func (n *Node) LatestBlock() *types.Block {
	n.mu.Lock()
	defer n.mu.Unlock()
	if len(n.blocks) == 0 {
		return nil
	}
	return n.blocks[len(n.blocks)-1]
}

// Network returns the P2P network interface.
func (n *Node) Network() *p2p.Network {
	return n.network
}

// State returns the chain state.
func (n *Node) State() *state.State {
	return n.state
}

// Consensus returns the consensus driver.
func (n *Node) Consensus() *consensus.Driver {
	return n.consensus
}

// ProposeBlock builds and proposes a new block.
func (n *Node) ProposeBlock(txs []types.ShieldedTransaction) (*types.Block, error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	prevBlock := n.blocks[len(n.blocks)-1]
	prevHash := prevBlock.ComputeHash()
	height := prevBlock.Header.Height + 1

	builder := block.NewBuilder(height, prevHash, n.state.GetStateRoot(), n.nodeID)
	for _, tx := range txs {
		builder.AddTransaction(tx)
	}

	block := builder.Build()

	// Sign the block
	sig := n.keyPair.Sign(block.SigningPreimage())
	block.ProposerPubkey = n.keyPair.Public
	block.ProposerSignature = sig

	return &block, nil
}

// CommitBlock commits a block to the chain.
func (n *Node) CommitBlock(block *types.Block) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	// Validate the block
	prevBlock := n.blocks[len(n.blocks)-1]
	if err := n.blockVal.Validate(block, prevBlock); err != nil {
		return fmt.Errorf("block validation failed: %w", err)
	}

	// Apply to state
	if err := n.state.ApplyBlock(block); err != nil {
		return fmt.Errorf("state transition failed: %w", err)
	}

	// Append to chain
	n.blocks = append(n.blocks, block)

	return nil
}

// handleConsensusMessage handles incoming consensus messages.
func (n *Node) handleConsensusMessage(msg *p2p.Message) error {
	cm, err := p2p.ParseConsensus(msg)
	if err != nil {
		return err
	}

	if cm.Proposal != nil {
		n.consensus.OnProposal(cm.Proposal)
	}
	if cm.Vote != nil {
		n.consensus.OnVote(cm.Vote)
	}

	return nil
}

// handleBlockMessage handles incoming block messages.
func (n *Node) handleBlockMessage(msg *p2p.Message) error {
	block, err := p2p.ParseBlock(msg)
	if err != nil {
		return err
	}
	return n.CommitBlock(block)
}

// Status returns the node status.
type Status struct {
	NodeID    string          `json:"node_id"`
	ClientID  crypto.ClientID `json:"client_id"`
	Height    uint64          `json:"height"`
	StateRoot types.Hash      `json:"state_root"`
	PeerCount int             `json:"peer_count"`
}

// Status returns the current node status.
func (n *Node) Status() Status {
	return Status{
		NodeID:    n.nodeID,
		ClientID:  n.clientID,
		Height:    n.Height(),
		StateRoot: n.StateRoot(),
		PeerCount: n.network.PeerCount(),
	}
}

// genesisBlock returns the genesis block.
func genesisBlock() *types.Block {
	b := types.GenesisBlock()
	return &b
}

// BlockCount returns the total number of blocks.
func (n *Node) BlockCount() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return len(n.blocks)
}

// GetBlock returns a block by height.
func (n *Node) GetBlock(height uint64) (*types.Block, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if int(height) >= len(n.blocks) {
		return nil, fmt.Errorf("block not found at height %d", height)
	}
	return n.blocks[height], nil
}
