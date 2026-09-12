package crypto

import (
	"testing"
)

func TestGenerateKeyPair(t *testing.T) {
	kp, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("generate failed: %v", err)
	}
	if len(kp.Public) == 0 {
		t.Error("public key should not be empty")
	}
	if len(kp.Private) == 0 {
		t.Error("private key should not be empty")
	}
}

func TestSignAndVerify(t *testing.T) {
	kp, _ := GenerateKeyPair()
	msg := []byte("hello world")
	sig := kp.Sign(msg)
	if !Verify(kp.Public, msg, sig) {
		t.Error("signature should verify")
	}
}

func TestVerifyWrongMessage(t *testing.T) {
	kp, _ := GenerateKeyPair()
	sig := kp.Sign([]byte("hello"))
	if Verify(kp.Public, []byte("world"), sig) {
		t.Error("signature should not verify for wrong message")
	}
}

func TestVerifyWrongKey(t *testing.T) {
	kp1, _ := GenerateKeyPair()
	kp2, _ := GenerateKeyPair()
	sig := kp1.Sign([]byte("hello"))
	if Verify(kp2.Public, []byte("hello"), sig) {
		t.Error("signature should not verify for wrong key")
	}
}

func TestVerifyInvalidKey(t *testing.T) {
	sig := Signature([]byte("invalid"))
	if Verify(PublicKey([]byte("invalid")), []byte("msg"), sig) {
		t.Error("should not verify with invalid key")
	}
}

func TestHash(t *testing.T) {
	h := Hash([]byte("test"))
	if h == [32]byte{} {
		t.Error("hash should not be zero")
	}
}

func TestHashHex(t *testing.T) {
	s := HashHex([]byte("test"))
	if len(s) != 64 {
		t.Errorf("expected 64 chars, got %d", len(s))
	}
}

func TestHashDeterministic(t *testing.T) {
	h1 := Hash([]byte("test"))
	h2 := Hash([]byte("test"))
	if h1 != h2 {
		t.Error("hash should be deterministic")
	}
}

func TestAddressFromPubKey(t *testing.T) {
	kp, _ := GenerateKeyPair()
	addr := AddressFromPubKey(kp.Public)
	if len(addr) != 40 { // 20 bytes * 2 hex chars
		t.Errorf("expected 40 char address, got %d", len(addr))
	}
}

func TestClientIDString(t *testing.T) {
	if ClientZapGo.String() != "zap-go" {
		t.Error("ClientZapGo string wrong")
	}
	if ClientZapRust.String() != "zap-rust" {
		t.Error("ClientZapRust string wrong")
	}
}

func TestPublicKeyMarshalJSON(t *testing.T) {
	kp, _ := GenerateKeyPair()
	data, err := kp.Public.MarshalJSON()
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if string(data)[0] != '"' {
		t.Error("should be JSON string")
	}
}

func TestPublicKeyUnmarshalJSON(t *testing.T) {
	kp, _ := GenerateKeyPair()
	data, _ := kp.Public.MarshalJSON()
	var decoded PublicKey
	if err := decoded.UnmarshalJSON(data); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if string(decoded) != string(kp.Public) {
		t.Error("decoded key mismatch")
	}
}

func TestSignatureMarshalJSON(t *testing.T) {
	kp, _ := GenerateKeyPair()
	sig := kp.Sign([]byte("test"))
	data, err := sig.MarshalJSON()
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if string(data)[0] != '"' {
		t.Error("should be JSON string")
	}
}

func TestSignatureUnmarshalJSON(t *testing.T) {
	kp, _ := GenerateKeyPair()
	sig := kp.Sign([]byte("test"))
	data, _ := sig.MarshalJSON()
	var decoded Signature
	if err := decoded.UnmarshalJSON(data); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if string(decoded) != string(sig) {
		t.Error("decoded sig mismatch")
	}
}
