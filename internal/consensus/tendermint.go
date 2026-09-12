// Package consensus implements the Tendermint BFT consensus algorithm.
//
// This is a Go implementation of the Tendermint consensus state machine,
// compatible with the Rust client's implementation in
// src/consensus/tendermint.rs.
//
// The consensus follows the Buchman-Kwon-Milosevic algorithm (arXiv:1807.04938):
//
//	propose → prevote → precommit → commit
//
// The state machine is pure and deterministic: it receives events
// (proposals, votes, timeouts) and returns effects (broadcast, schedule
// timeout, decide).
package consensus

import (
	"fmt"
	"sort"
	"sync"

	"github.com/zap-agi/zap-blockchain-go/internal/types"
)

// Round is a consensus round number.
type Round = uint64

// Step is the current step within a consensus round.
type Step int

const (
	StepPropose Step = iota
	StepPrevote
	StepPrecommit
)

func (s Step) String() string {
	switch s {
	case StepPropose:
		return "propose"
	case StepPrevote:
		return "prevote"
	case StepPrecommit:
		return "precommit"
	default:
		return "unknown"
	}
}

// TimeoutKind identifies which timeout fired.
type TimeoutKind int

const (
	TimeoutPropose TimeoutKind = iota
	TimeoutPrevote
	TimeoutPrecommit
	TimeoutCommit
)

// Effect is an instruction for the embedding service to execute.
type Effect struct {
	Type        string // "broadcast", "schedule", "need_value", "decide"
	Message     *types.ConsensusMessage
	TimeoutKind TimeoutKind
	Height      uint64
	Round       Round
	DelayMs     uint64
	Block       *types.Block
}

// VoteSet collects votes for a given step.
type VoteSet struct {
	mu     sync.Mutex
	votes  map[string]*types.VoteMessage // validator_id → vote
	height uint64
	round  Round
	step   Step
}

// NewVoteSet creates a new vote set.
func NewVoteSet(height uint64, round Round, step Step) *VoteSet {
	return &VoteSet{
		votes:  make(map[string]*types.VoteMessage),
		height: height,
		round:  round,
		step:   step,
	}
}

// AddVote adds a vote to the set.
func (vs *VoteSet) AddVote(vote *types.VoteMessage) {
	vs.mu.Lock()
	defer vs.mu.Unlock()
	vs.votes[vote.Validator] = vote
}

// HasVote checks if a validator has voted.
func (vs *VoteSet) HasVote(validator string) bool {
	vs.mu.Lock()
	defer vs.mu.Unlock()
	_, ok := vs.votes[validator]
	return ok
}

// VoteCount returns the total number of votes.
func (vs *VoteSet) VoteCount() int {
	vs.mu.Lock()
	defer vs.mu.Unlock()
	return len(vs.votes)
}

// VotesForBlock returns votes for a specific block hash.
func (vs *VoteSet) VotesForBlock(hash types.Hash) int {
	vs.mu.Lock()
	defer vs.mu.Unlock()
	count := 0
	for _, v := range vs.votes {
		if v.BlockHash == hash {
			count++
		}
	}
	return count
}

// NilVotes returns the number of nil votes (zero hash).
func (vs *VoteSet) NilVotes() int {
	vs.mu.Lock()
	defer vs.mu.Unlock()
	count := 0
	for _, v := range vs.votes {
		if v.BlockHash.IsZero() {
			count++
		}
	}
	return count
}

// AllVotes returns all votes.
func (vs *VoteSet) AllVotes() []*types.VoteMessage {
	vs.mu.Lock()
	defer vs.mu.Unlock()
	result := make([]*types.VoteMessage, 0, len(vs.votes))
	for _, v := range vs.votes {
		result = append(result, v)
	}
	return result
}

// ValidatorSet represents the set of validators with voting power.
type ValidatorSet struct {
	Validators []types.Validator
	totalPower uint64
}

// NewValidatorSet creates a new validator set.
func NewValidatorSet(validators []types.Validator) *ValidatorSet {
	vs := &ValidatorSet{Validators: validators}
	for _, v := range validators {
		if v.Active {
			vs.totalPower += v.VotingPower
		}
	}
	return vs
}

// TotalPower returns the total voting power of active validators.
func (vs *ValidatorSet) TotalPower() uint64 {
	return vs.totalPower
}

// HasTwoThirds checks if the vote count reaches or exceeds 2/3 of total voting power.
// Simplified: uses vote count instead of voting power.
func (vs *ValidatorSet) HasTwoThirds(voteCount int) bool {
	activeCount := 0
	for _, v := range vs.Validators {
		if v.Active {
			activeCount++
		}
	}
	if activeCount == 0 {
		return false
	}
	return voteCount*3 >= activeCount*2
}

// HasOneThird checks if the vote count reaches 1/3 of total voting power.
func (vs *ValidatorSet) HasOneThird(voteCount int) bool {
	activeCount := 0
	for _, v := range vs.Validators {
		if v.Active {
			activeCount++
		}
	}
	if activeCount == 0 {
		return false
	}
	return voteCount*3 >= activeCount
}

// GetProposer returns the proposer for a given height and round.
// Uses round-robin selection based on (height + round) % validatorCount.
func (vs *ValidatorSet) GetProposer(height uint64, round Round) *types.Validator {
	activeValidators := make([]types.Validator, 0)
	for _, v := range vs.Validators {
		if v.Active {
			activeValidators = append(activeValidators, v)
		}
	}
	if len(activeValidators) == 0 {
		return nil
	}
	// Sort by ID for deterministic ordering
	sort.Slice(activeValidators, func(i, j int) bool {
		return activeValidators[i].ID < activeValidators[j].ID
	})
	idx := int((height + round) % uint64(len(activeValidators)))
	return &activeValidators[idx]
}

// Driver is the Tendermint consensus state machine driver.
type Driver struct {
	mu sync.Mutex

	// Current state
	height    uint64
	round     Round
	step      Step
	validator string

	// Locked value (PoL)
	lockedValue *types.Block
	lockedRound Round

	// Valid value (highest seen)
	validValue *types.Block
	validRound Round

	// Vote sets for current round
	prevotes   *VoteSet
	precommits *VoteSet

	// Track if we've scheduled timeouts for this round
	timeoutProposeScheduled   bool
	timeoutPrevoteScheduled   bool
	timeoutPrecommitScheduled bool

	// Validator set
	validators *ValidatorSet

	// Decided block
	decidedBlock *types.Block
}

// NewDriver creates a new Tendermint consensus driver.
func NewDriver(validatorID string, validators *ValidatorSet) *Driver {
	return &Driver{
		height:      0,
		round:       0,
		step:        StepPropose,
		validator:   validatorID,
		lockedRound: 0,
		validRound:  0,
		validators:  validators,
	}
}

// Height returns the current height.
func (d *Driver) Height() uint64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.height
}

// Round returns the current round.
func (d *Driver) Round() Round {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.round
}

// Step returns the current step.
func (d *Driver) Step() Step {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.step
}

// IsProposer checks if this driver is the proposer for the current round.
func (d *Driver) IsProposer() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	proposer := d.validators.GetProposer(d.height, d.round)
	return proposer != nil && proposer.ID == d.validator
}

// BeginHeight starts a new height.
func (d *Driver) BeginHeight(height uint64) []Effect {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.height = height
	d.round = 0
	d.step = StepPropose
	d.lockedValue = nil
	d.lockedRound = 0
	d.validValue = nil
	d.validRound = 0
	d.decidedBlock = nil
	d.timeoutProposeScheduled = false
	d.timeoutPrevoteScheduled = false
	d.timeoutPrecommitScheduled = false

	d.prevotes = NewVoteSet(height, 0, StepPrevote)
	d.precommits = NewVoteSet(height, 0, StepPrecommit)

	// If we are the proposer, we need to build a value
	if d.validators.GetProposer(height, 0).ID == d.validator {
		return []Effect{{
			Type:   "need_value",
			Height: height,
			Round:  0,
		}}
	}

	// Otherwise, schedule timeoutPropose
	d.timeoutProposeScheduled = true
	return []Effect{{
		Type:        "schedule",
		TimeoutKind: TimeoutPropose,
		Height:      height,
		Round:       0,
		DelayMs:     3000,
	}}
}

// StartRound starts a new round at the current height.
func (d *Driver) startRound(round Round) []Effect {
	d.round = round
	d.step = StepPropose
	d.timeoutProposeScheduled = false
	d.timeoutPrevoteScheduled = false
	d.timeoutPrecommitScheduled = false

	d.prevotes = NewVoteSet(d.height, round, StepPrevote)
	d.precommits = NewVoteSet(d.height, round, StepPrecommit)

	if d.validators.GetProposer(d.height, round).ID == d.validator {
		if d.validValue != nil {
			// Re-propose valid value
			proposal := &types.ProposalMessage{
				Height: d.height,
				Round:  round,
				Block:  *d.validValue,
			}
			return []Effect{{
				Type: "broadcast",
				Message: &types.ConsensusMessage{
					Type:     "proposal",
					Proposal: proposal,
				},
			}}
		}
		// Need to build a fresh value
		return []Effect{{
			Type:   "need_value",
			Height: d.height,
			Round:  round,
		}}
	}

	// Not proposer — schedule timeoutPropose
	d.timeoutProposeScheduled = true
	return []Effect{{
		Type:        "schedule",
		TimeoutKind: TimeoutPropose,
		Height:      d.height,
		Round:       round,
		DelayMs:     3000,
	}}
}

// ValueReady is called when the proposer has built a block.
func (d *Driver) ValueReady(block *types.Block) []Effect {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.step != StepPropose || !d.IsProposer() {
		return nil
	}

	proposal := &types.ProposalMessage{
		Height: d.height,
		Round:  d.round,
		Block:  *block,
	}

	return []Effect{{
		Type: "broadcast",
		Message: &types.ConsensusMessage{
			Type:     "proposal",
			Proposal: proposal,
		},
	}}
}

// OnProposal handles an incoming proposal.
func (d *Driver) OnProposal(proposal *types.ProposalMessage) []Effect {
	d.mu.Lock()
	defer d.mu.Unlock()

	if proposal.Height != d.height || proposal.Round != d.round {
		return nil
	}

	if d.step != StepPropose {
		return nil
	}

	// Move to prevote step
	d.step = StepPrevote

	// Simplified: prevote for the proposed block if valid
	blockHash := proposal.Block.ComputeHash()
	vote := &types.VoteMessage{
		Step: types.VoteStep{
			Height: d.height,
			Round:  d.round,
			Step:   "prevote",
		},
		BlockHash: blockHash,
		Validator: d.validator,
	}

	// Update valid value
	d.validValue = &proposal.Block
	d.validRound = d.round

	return []Effect{{
		Type: "broadcast",
		Message: &types.ConsensusMessage{
			Type: "vote",
			Vote: vote,
		},
	}}
}

// OnVote handles an incoming vote.
func (d *Driver) OnVote(vote *types.VoteMessage) []Effect {
	d.mu.Lock()
	defer d.mu.Unlock()

	if vote.Step.Height != d.height {
		return nil
	}

	// Add vote to appropriate set
	if vote.Step.Step == "prevote" && vote.Step.Round == d.round {
		d.prevotes.AddVote(vote)

		// Check for 2/3 prevotes
		if d.step == StepPrevote {
			if !vote.BlockHash.IsZero() {
				count := d.prevotes.VotesForBlock(vote.BlockHash)
				if d.validators.HasTwoThirds(count) {
					// Lock and precommit
					d.lockedValue = d.validValue
					d.lockedRound = d.round
					d.step = StepPrecommit

					precommit := &types.VoteMessage{
						Step: types.VoteStep{
							Height: d.height,
							Round:  d.round,
							Step:   "precommit",
						},
						BlockHash: vote.BlockHash,
						Validator: d.validator,
					}

					return []Effect{{
						Type: "broadcast",
						Message: &types.ConsensusMessage{
							Type: "vote",
							Vote: precommit,
						},
					}}
				}
			}

			// Check for 2/3 nil prevotes
			if d.validators.HasTwoThirds(d.prevotes.NilVotes()) {
				d.step = StepPrecommit
				precommit := &types.VoteMessage{
					Step: types.VoteStep{
						Height: d.height,
						Round:  d.round,
						Step:   "precommit",
					},
					BlockHash: types.Hash{}, // nil
					Validator: d.validator,
				}
				return []Effect{{
					Type: "broadcast",
					Message: &types.ConsensusMessage{
						Type: "vote",
						Vote: precommit,
					},
				}}
			}
		}
	} else if vote.Step.Step == "precommit" && vote.Step.Round == d.round {
		d.precommits.AddVote(vote)

		// Check for 2/3 precommits → decide
		if d.step == StepPrecommit && !vote.BlockHash.IsZero() {
			count := d.precommits.VotesForBlock(vote.BlockHash)
			if d.validators.HasTwoThirds(count) {
				d.decidedBlock = d.validValue
				d.step = StepPropose // Reset for next height
				return []Effect{{
					Type:  "decide",
					Block: d.decidedBlock,
				}}
			}
		}
	}

	return nil
}

// OnTimeout handles a timeout event.
func (d *Driver) OnTimeout(kind TimeoutKind) []Effect {
	d.mu.Lock()
	defer d.mu.Unlock()

	switch kind {
	case TimeoutPropose:
		if d.step == StepPropose {
			d.step = StepPrevote
			// Prevote nil
			vote := &types.VoteMessage{
				Step: types.VoteStep{
					Height: d.height,
					Round:  d.round,
					Step:   "prevote",
				},
				BlockHash: types.Hash{},
				Validator: d.validator,
			}
			return []Effect{{
				Type: "broadcast",
				Message: &types.ConsensusMessage{
					Type: "vote",
					Vote: vote,
				},
			}}
		}

	case TimeoutPrevote:
		if d.step == StepPrevote {
			d.step = StepPrecommit
			// Precommit nil
			vote := &types.VoteMessage{
				Step: types.VoteStep{
					Height: d.height,
					Round:  d.round,
					Step:   "precommit",
				},
				BlockHash: types.Hash{},
				Validator: d.validator,
			}
			return []Effect{{
				Type: "broadcast",
				Message: &types.ConsensusMessage{
					Type: "vote",
					Vote: vote,
				},
			}}
		}

	case TimeoutPrecommit:
		// Start new round
		return d.startRound(d.round + 1)
	}

	return nil
}

// DecidedBlock returns the decided block if consensus was reached.
func (d *Driver) DecidedBlock() *types.Block {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.decidedBlock
}

// String returns a string representation of the driver state.
func (d *Driver) String() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return fmt.Sprintf("TendermintDriver{height=%d, round=%d, step=%s, validator=%s}",
		d.height, d.round, d.step, d.validator)
}
