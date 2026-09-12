package consensus

import (
	"testing"

	"github.com/zap-agi/zap-blockchain-go/internal/types"
)

func TestStepString(t *testing.T) {
	if StepPropose.String() != "propose" {
		t.Error("StepPropose string wrong")
	}
	if StepPrevote.String() != "prevote" {
		t.Error("StepPrevote string wrong")
	}
	if StepPrecommit.String() != "precommit" {
		t.Error("StepPrecommit string wrong")
	}
}

func TestVoteSetNew(t *testing.T) {
	vs := NewVoteSet(1, 0, StepPrevote)
	if vs.VoteCount() != 0 {
		t.Errorf("expected 0 votes, got %d", vs.VoteCount())
	}
}

func TestVoteSetAddVote(t *testing.T) {
	vs := NewVoteSet(1, 0, StepPrevote)
	vote := &types.VoteMessage{
		Step:      types.VoteStep{Height: 1, Round: 0, Step: "prevote"},
		BlockHash: types.ComputeHash([]byte("block")),
		Validator: "val1",
	}
	vs.AddVote(vote)
	if vs.VoteCount() != 1 {
		t.Errorf("expected 1 vote, got %d", vs.VoteCount())
	}
}

func TestVoteSetHasVote(t *testing.T) {
	vs := NewVoteSet(1, 0, StepPrevote)
	vote := &types.VoteMessage{
		Validator: "val1",
	}
	vs.AddVote(vote)
	if !vs.HasVote("val1") {
		t.Error("should have vote from val1")
	}
	if vs.HasVote("val2") {
		t.Error("should not have vote from val2")
	}
}

func TestVoteSetVotesForBlock(t *testing.T) {
	vs := NewVoteSet(1, 0, StepPrevote)
	hash := types.ComputeHash([]byte("block"))
	vs.AddVote(&types.VoteMessage{BlockHash: hash, Validator: "v1"})
	vs.AddVote(&types.VoteMessage{BlockHash: hash, Validator: "v2"})
	vs.AddVote(&types.VoteMessage{BlockHash: types.Hash{}, Validator: "v3"})
	if vs.VotesForBlock(hash) != 2 {
		t.Errorf("expected 2 votes for block, got %d", vs.VotesForBlock(hash))
	}
}

func TestVoteSetNilVotes(t *testing.T) {
	vs := NewVoteSet(1, 0, StepPrevote)
	vs.AddVote(&types.VoteMessage{BlockHash: types.Hash{}, Validator: "v1"})
	vs.AddVote(&types.VoteMessage{BlockHash: types.ComputeHash([]byte("b")), Validator: "v2"})
	if vs.NilVotes() != 1 {
		t.Errorf("expected 1 nil vote, got %d", vs.NilVotes())
	}
}

func TestValidatorSetNew(t *testing.T) {
	vs := NewValidatorSet([]types.Validator{
		{ID: "v1", VotingPower: 100, Active: true},
		{ID: "v2", VotingPower: 100, Active: true},
		{ID: "v3", VotingPower: 100, Active: true},
	})
	if vs.TotalPower() != 300 {
		t.Errorf("expected total power 300, got %d", vs.TotalPower())
	}
}

func TestValidatorSetHasTwoThirds(t *testing.T) {
	vs := NewValidatorSet([]types.Validator{
		{ID: "v1", VotingPower: 100, Active: true},
		{ID: "v2", VotingPower: 100, Active: true},
		{ID: "v3", VotingPower: 100, Active: true},
	})
	// 3 validators, need > 2/3 = 2
	if !vs.HasTwoThirds(3) {
		t.Error("3 votes should be 2/3+")
	}
	if !vs.HasTwoThirds(2) {
		t.Error("2 votes should be 2/3+ of 3")
	}
	if vs.HasTwoThirds(1) {
		t.Error("1 vote should not be 2/3+ of 3")
	}
}

func TestValidatorSetHasOneThird(t *testing.T) {
	vs := NewValidatorSet([]types.Validator{
		{ID: "v1", VotingPower: 100, Active: true},
		{ID: "v2", VotingPower: 100, Active: true},
		{ID: "v3", VotingPower: 100, Active: true},
	})
	// 3 validators, need > 1/3 = 1
	if !vs.HasOneThird(2) {
		t.Error("2 votes should be 1/3+")
	}
	if vs.HasOneThird(0) {
		t.Error("0 votes should not be 1/3+")
	}
}

func TestValidatorSetGetProposer(t *testing.T) {
	vs := NewValidatorSet([]types.Validator{
		{ID: "v1", VotingPower: 100, Active: true},
		{ID: "v2", VotingPower: 100, Active: true},
		{ID: "v3", VotingPower: 100, Active: true},
	})
	p0 := vs.GetProposer(0, 0)
	if p0 == nil {
		t.Fatal("proposer should not be nil")
	}
	p1 := vs.GetProposer(0, 1)
	if p0.ID == p1.ID {
		t.Error("different rounds should have different proposers")
	}
}

func TestValidatorSetInactiveValidators(t *testing.T) {
	vs := NewValidatorSet([]types.Validator{
		{ID: "v1", VotingPower: 100, Active: true},
		{ID: "v2", VotingPower: 100, Active: false},
	})
	if vs.TotalPower() != 100 {
		t.Errorf("expected total power 100, got %d", vs.TotalPower())
	}
}

func TestDriverNew(t *testing.T) {
	vs := NewValidatorSet([]types.Validator{
		{ID: "v1", VotingPower: 100, Active: true},
	})
	d := NewDriver("v1", vs)
	if d.Height() != 0 {
		t.Error("initial height should be 0")
	}
	if d.Round() != 0 {
		t.Error("initial round should be 0")
	}
}

func TestDriverBeginHeight(t *testing.T) {
	vs := NewValidatorSet([]types.Validator{
		{ID: "v1", VotingPower: 100, Active: true},
	})
	d := NewDriver("v1", vs)
	effects := d.BeginHeight(1)
	if len(effects) == 0 {
		t.Error("should produce effects")
	}
	if d.Height() != 1 {
		t.Error("height should be 1")
	}
}

func TestDriverIsProposer(t *testing.T) {
	vs := NewValidatorSet([]types.Validator{
		{ID: "v1", VotingPower: 100, Active: true},
	})
	d := NewDriver("v1", vs)
	d.BeginHeight(1)
	// With 1 validator, v1 should be proposer
	if !d.IsProposer() {
		t.Error("v1 should be proposer")
	}
}

func TestDriverString(t *testing.T) {
	vs := NewValidatorSet([]types.Validator{
		{ID: "v1", VotingPower: 100, Active: true},
	})
	d := NewDriver("v1", vs)
	s := d.String()
	if s == "" {
		t.Error("string should not be empty")
	}
}
