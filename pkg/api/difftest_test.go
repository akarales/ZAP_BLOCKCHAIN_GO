package difftest

import (
	"encoding/json"
	"testing"

	"github.com/zap-agi/zap-blockchain-go/internal/types"
)

func TestNewTestRunner(t *testing.T) {
	r := NewTestRunner("zap-go")
	if r == nil {
		t.Fatal("runner should not be nil")
	}
}

func TestSubmitTest(t *testing.T) {
	r := NewTestRunner("zap-go")
	test := &TestCase{
		ID:   "t1",
		Name: "Test 1",
	}
	err := r.SubmitTest(test)
	if err != nil {
		t.Fatalf("submit failed: %v", err)
	}
}

func TestSubmitTestDuplicate(t *testing.T) {
	r := NewTestRunner("zap-go")
	test := &TestCase{ID: "t1"}
	r.SubmitTest(test)
	err := r.SubmitTest(&TestCase{ID: "t1"})
	if err == nil {
		t.Error("should fail for duplicate")
	}
}

func TestRunBlockValidation(t *testing.T) {
	r := NewTestRunner("zap-go")
	r.SubmitTest(&TestCase{ID: "t1"})

	genesis := types.GenesisBlock()
	blockData, _ := json.Marshal(genesis)

	err := r.RunBlockValidation("t1", blockData)
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}

	test, _ := r.GetTest("t1")
	if len(test.Results) != 1 {
		t.Errorf("expected 1 result, got %d", len(test.Results))
	}
}

func TestRunBlockValidationNotFound(t *testing.T) {
	r := NewTestRunner("zap-go")
	err := r.RunBlockValidation("unknown", []byte("{}"))
	if err == nil {
		t.Error("should fail for unknown test")
	}
}

func TestRunStateTransition(t *testing.T) {
	r := NewTestRunner("zap-go")
	r.SubmitTest(&TestCase{ID: "t1"})

	genesis := types.GenesisBlock()
	blockData, _ := json.Marshal(genesis)

	err := r.RunStateTransition("t1", blockData)
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}

	test, _ := r.GetTest("t1")
	if len(test.Results) != 1 {
		t.Errorf("expected 1 result, got %d", len(test.Results))
	}
}

func TestRunTxValidation(t *testing.T) {
	r := NewTestRunner("zap-go")
	r.SubmitTest(&TestCase{ID: "t1"})

	tx := types.ShieldedTransaction{Fee: 100}
	txData, _ := json.Marshal(tx)

	err := r.RunTxValidation("t1", txData)
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}

	test, _ := r.GetTest("t1")
	if len(test.Results) != 1 {
		t.Errorf("expected 1 result, got %d", len(test.Results))
	}
}

func TestCheckResultsSingleClient(t *testing.T) {
	r := NewTestRunner("zap-go")
	r.SubmitTest(&TestCase{ID: "t1"})

	genesis := types.GenesisBlock()
	blockData, _ := json.Marshal(genesis)
	r.RunBlockValidation("t1", blockData)

	// Only 1 client — should not pass
	passed, _ := r.CheckResults("t1")
	if passed {
		t.Error("single client should not pass")
	}
}

func TestCheckResultsTwoClientsAgree(t *testing.T) {
	r1 := NewTestRunner("zap-go")
	r2 := NewTestRunner("zap-rust")

	test := &TestCase{ID: "t1"}
	r1.SubmitTest(test)
	r2.SubmitTest(test)

	genesis := types.GenesisBlock()
	blockData, _ := json.Marshal(genesis)

	r1.RunBlockValidation("t1", blockData)
	r2.RunBlockValidation("t1", blockData)

	// Merge results
	t1, _ := r1.GetTest("t1")
	t2, _ := r2.GetTest("t1")
	for client, hash := range t2.Results {
		t1.Results[client] = hash
	}

	passed, _ := r1.CheckResults("t1")
	if !passed {
		t.Error("two agreeing clients should pass")
	}
}

func TestAllTests(t *testing.T) {
	r := NewTestRunner("zap-go")
	r.SubmitTest(&TestCase{ID: "t1"})
	r.SubmitTest(&TestCase{ID: "t2"})
	r.SubmitTest(&TestCase{ID: "t3"})
	tests := r.AllTests()
	if len(tests) != 3 {
		t.Errorf("expected 3 tests, got %d", len(tests))
	}
}

func TestStats(t *testing.T) {
	r := NewTestRunner("zap-go")
	r.SubmitTest(&TestCase{ID: "t1"})
	r.SubmitTest(&TestCase{ID: "t2"})

	genesis := types.GenesisBlock()
	blockData, _ := json.Marshal(genesis)
	r.RunBlockValidation("t1", blockData)

	stats := r.Stats()
	if stats.TotalTests != 2 {
		t.Errorf("expected 2 total, got %d", stats.TotalTests)
	}
	if stats.PendingTests != 2 {
		t.Errorf("expected 2 pending, got %d", stats.PendingTests)
	}
}
