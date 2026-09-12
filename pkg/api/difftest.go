// Package difftest provides cross-client differential testing.
//
// This package runs the same inputs through multiple client implementations
// and verifies they produce the same outputs. It is designed to work with
// the Rust client's multi_client_v2 module.
package difftest

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/zap-agi/zap-blockchain-go/internal/block"
	"github.com/zap-agi/zap-blockchain-go/internal/state"
	"github.com/zap-agi/zap-blockchain-go/internal/tx"
	"github.com/zap-agi/zap-blockchain-go/internal/types"
)

// TestCase is a differential test case.
type TestCase struct {
	ID          string            `json:"test_id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Input       json.RawMessage   `json:"input"`
	Expected    map[string][]byte `json:"expected"` // client → output hash
	Results     map[string][]byte `json:"results"`
	Passed      *bool             `json:"passed"`
}

// TestRunner runs differential tests.
type TestRunner struct {
	mu     sync.Mutex
	tests  map[string]*TestCase
	client string
}

// NewTestRunner creates a new test runner.
func NewTestRunner(client string) *TestRunner {
	return &TestRunner{
		tests:  make(map[string]*TestCase),
		client: client,
	}
}

// SubmitTest submits a new test case.
func (r *TestRunner) SubmitTest(test *TestCase) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.tests[test.ID]; exists {
		return fmt.Errorf("test already exists: %s", test.ID)
	}
	r.tests[test.ID] = test
	return nil
}

// RunBlockValidation runs a block validation test.
func (r *TestRunner) RunBlockValidation(testID string, blockData []byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	test, ok := r.tests[testID]
	if !ok {
		return fmt.Errorf("test not found: %s", testID)
	}

	// Deserialize the block
	blk, err := block.Deserialize(blockData)
	if err != nil {
		return fmt.Errorf("failed to deserialize block: %w", err)
	}

	// Validate the block
	validator := block.NewValidator()
	genesis := types.GenesisBlock()
	err = validator.Validate(blk, &genesis)

	// Compute result hash
	result := map[string]interface{}{
		"valid":    err == nil,
		"error":    fmt.Sprintf("%v", err),
		"height":   blk.Header.Height,
		"tx_count": blk.Header.TxCount,
		"hash":     blk.ComputeHash().String(),
	}
	resultBytes, _ := json.Marshal(result)
	resultHash := types.ComputeHash(resultBytes)

	if test.Results == nil {
		test.Results = make(map[string][]byte)
	}
	test.Results[r.client] = resultHash[:]

	return nil
}

// RunStateTransition runs a state transition test.
func (r *TestRunner) RunStateTransition(testID string, blockData []byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	test, ok := r.tests[testID]
	if !ok {
		return fmt.Errorf("test not found: %s", testID)
	}

	// Deserialize the block
	blk, err := block.Deserialize(blockData)
	if err != nil {
		return fmt.Errorf("failed to deserialize block: %w", err)
	}

	// Apply state transition
	st := state.GenesisState()
	err = st.ApplyBlock(blk)

	// Compute result
	snapshot := st.Snapshot()
	result := map[string]interface{}{
		"valid":           err == nil,
		"error":           fmt.Sprintf("%v", err),
		"height":          snapshot.Height,
		"state_root":      snapshot.StateRoot.String(),
		"nullifier_count": snapshot.NullifierCount,
		"note_count":      snapshot.NoteCount,
	}
	resultBytes, _ := json.Marshal(result)
	resultHash := types.ComputeHash(resultBytes)

	if test.Results == nil {
		test.Results = make(map[string][]byte)
	}
	test.Results[r.client] = resultHash[:]

	return nil
}

// RunTxValidation runs a transaction validation test.
func (r *TestRunner) RunTxValidation(testID string, txData []byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	test, ok := r.tests[testID]
	if !ok {
		return fmt.Errorf("test not found: %s", testID)
	}

	// Deserialize the transaction
	t, err := tx.Deserialize(txData)
	if err != nil {
		return fmt.Errorf("failed to deserialize tx: %w", err)
	}

	// Validate the transaction
	validator := tx.NewValidator()
	err = validator.Validate(t)

	// Compute result
	result := map[string]interface{}{
		"valid":       err == nil,
		"error":       fmt.Sprintf("%v", err),
		"fee":         t.Fee,
		"nullifiers":  len(t.Nullifiers),
		"commitments": len(t.OutputCommitments),
		"tx_hash":     tx.ComputeHash(t).String(),
	}
	resultBytes, _ := json.Marshal(result)
	resultHash := types.ComputeHash(resultBytes)

	if test.Results == nil {
		test.Results = make(map[string][]byte)
	}
	test.Results[r.client] = resultHash[:]

	return nil
}

// CheckResults checks if all clients agree.
func (r *TestRunner) CheckResults(testID string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	test, ok := r.tests[testID]
	if !ok {
		return false, fmt.Errorf("test not found: %s", testID)
	}

	if len(test.Results) < 2 {
		passed := false
		test.Passed = &passed
		return false, nil
	}

	// Check all results match
	var firstHash []byte
	for _, hash := range test.Results {
		if firstHash == nil {
			firstHash = hash
		} else {
			if !bytesEqual(firstHash, hash) {
				passed := false
				test.Passed = &passed
				return false, nil
			}
		}
	}

	passed := true
	test.Passed = &passed
	return true, nil
}

// GetTest returns a test by ID.
func (r *TestRunner) GetTest(testID string) (*TestCase, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	test, ok := r.tests[testID]
	return test, ok
}

// AllTests returns all tests.
func (r *TestRunner) AllTests() []*TestCase {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := make([]*TestCase, 0, len(r.tests))
	for _, t := range r.tests {
		result = append(result, t)
	}
	return result
}

// Stats returns test statistics.
type Stats struct {
	TotalTests   int `json:"total_tests"`
	PassedTests  int `json:"passed_tests"`
	FailedTests  int `json:"failed_tests"`
	PendingTests int `json:"pending_tests"`
}

// Stats returns test statistics.
func (r *TestRunner) Stats() Stats {
	r.mu.Lock()
	defer r.mu.Unlock()

	stats := Stats{TotalTests: len(r.tests)}
	for _, t := range r.tests {
		if t.Passed == nil {
			stats.PendingTests++
		} else if *t.Passed {
			stats.PassedTests++
		} else {
			stats.FailedTests++
		}
	}
	return stats
}

func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
