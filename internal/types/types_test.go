package types

import (
	"encoding/hex"
	"encoding/json"
	"testing"
)

func TestHashString(t *testing.T) {
	h := ComputeHash([]byte("test"))
	s := h.String()
	if len(s) != 64 { // 32 bytes * 2 hex chars
		t.Errorf("expected 64 char string, got %d", len(s))
	}
}

func TestHashIsZero(t *testing.T) {
	var h Hash
	if !h.IsZero() {
		t.Error("zero hash should be zero")
	}
	h = ComputeHash([]byte("test"))
	if h.IsZero() {
		t.Error("non-zero hash should not be zero")
	}
}

func TestHashMarshalJSON(t *testing.T) {
	h := ComputeHash([]byte("test"))
	data, err := json.Marshal(h)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	// Should be a JSON string
	if string(data)[0] != '"' {
		t.Errorf("expected JSON string, got %s", string(data))
	}
}

func TestHashUnmarshalJSON(t *testing.T) {
	h := ComputeHash([]byte("test"))
	data, _ := json.Marshal(h)
	var decoded Hash
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded != h {
		t.Error("decoded hash doesn't match")
	}
}

func TestHashFromHex(t *testing.T) {
	h := ComputeHash([]byte("test"))
	s := h.String()
	decoded, err := HashFromHex(s)
	if err != nil {
		t.Fatalf("HashFromHex failed: %v", err)
	}
	if decoded != h {
		t.Error("decoded hash doesn't match")
	}
}

func TestHashFromHexInvalid(t *testing.T) {
	_, err := HashFromHex("not-hex")
	if err == nil {
		t.Error("expected error for invalid hex")
	}
}

func TestHashFromHexWrongLength(t *testing.T) {
	_, err := HashFromHex("abcd")
	if err == nil {
		t.Error("expected error for wrong length")
	}
}

func TestBlockStatusConstants(t *testing.T) {
	if BlockStatusProposed != "Proposed" {
		t.Error("BlockStatusProposed wrong")
	}
	if BlockStatusValidated != "Validated" {
		t.Error("BlockStatusValidated wrong")
	}
	if BlockStatusFinalized != "Finalized" {
		t.Error("BlockStatusFinalized wrong")
	}
}

func TestGenesisBlock(t *testing.T) {
	b := GenesisBlock()
	if b.Header.Height != 0 {
		t.Errorf("genesis height should be 0, got %d", b.Header.Height)
	}
	if b.Header.Proposer != "genesis" {
		t.Errorf("genesis proposer should be 'genesis', got %s", b.Header.Proposer)
	}
	if b.Status != BlockStatusFinalized {
		t.Error("genesis should be finalized")
	}
}

func TestBlockComputeHash(t *testing.T) {
	b := GenesisBlock()
	h := b.ComputeHash()
	if h.IsZero() {
		t.Error("block hash should not be zero")
	}
}

func TestBlockSigningPreimage(t *testing.T) {
	b := GenesisBlock()
	preimage := b.SigningPreimage()
	if len(preimage) == 0 {
		t.Error("signing preimage should not be empty")
	}
}

func TestBlockSerialization(t *testing.T) {
	b := GenesisBlock()
	data, err := json.Marshal(b)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded Block
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.Header.Height != b.Header.Height {
		t.Error("decoded block height mismatch")
	}
}

func TestShieldedTransactionSerialization(t *testing.T) {
	tx := ShieldedTransaction{
		MerkleRoot:        ComputeHash([]byte("root")),
		Nullifiers:        []Hash{ComputeHash([]byte("nf1"))},
		OutputCommitments: []Hash{ComputeHash([]byte("cm1"))},
		ValueCommitment:   ComputeHash([]byte("vc")),
		Fee:               100,
		EncryptedOutputs:  []EncryptedNote{},
		RangeProofs:       []json.RawMessage{},
	}
	data, err := json.Marshal(tx)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded ShieldedTransaction
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.Fee != tx.Fee {
		t.Error("fee mismatch")
	}
	if len(decoded.Nullifiers) != 1 {
		t.Error("nullifier count mismatch")
	}
}

func TestEncryptedNoteSerialization(t *testing.T) {
	var nonce [24]byte
	copy(nonce[:], []byte("nonce123456789012345678"))
	note := EncryptedNote{
		Ciphertext:      []byte("ciphertext"),
		EphemeralPublic: ComputeHash([]byte("eph")),
		Nonce:           nonce,
	}
	data, err := json.Marshal(note)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded EncryptedNote
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.Nonce != nonce {
		t.Error("nonce mismatch")
	}
}

func TestValidatorSerialization(t *testing.T) {
	v := Validator{
		ID:          "val1",
		VotingPower: 100,
		Active:      true,
	}
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded Validator
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.ID != v.ID {
		t.Error("ID mismatch")
	}
}

func TestHexEncodeDecode(t *testing.T) {
	original := []byte("test data")
	hexStr := hex.EncodeToString(original)
	decoded, err := hex.DecodeString(hexStr)
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if string(decoded) != string(original) {
		t.Error("roundtrip failed")
	}
}
