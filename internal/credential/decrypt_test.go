package credential

import (
	"testing"

	"github.com/domye/campus/pkg/crypto"
)

func TestMain(m *testing.M) {
	crypto.InitKeyPair("")
	m.Run()
}

func TestParseSystemCredsHeader_JSON(t *testing.T) {
	kp := crypto.GetKeyPair()

	cred1 := `{"account":"user1","password":"pass1"}`
	cred2 := `{"account":"user2","password":"pass2"}`

	enc1, err := kp.Encrypt(cred1)
	if err != nil {
		t.Fatalf("encrypt cred1 failed: %v", err)
	}
	enc2, err := kp.Encrypt(cred2)
	if err != nil {
		t.Fatalf("encrypt cred2 failed: %v", err)
	}

	header := `{"jwxt":"` + enc1 + `","dorm":"` + enc2 + `"}`

	result := ParseSystemCredsHeader(header)
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if len(result) != 2 {
		t.Fatalf("expected 2 creds, got %d", len(result))
	}
	if result["jwxt"].Account != "user1" {
		t.Errorf("jwxt account: got %q, want %q", result["jwxt"].Account, "user1")
	}
	if result["dorm"].Password != "pass2" {
		t.Errorf("dorm password: got %q, want %q", result["dorm"].Password, "pass2")
	}
}

func TestParseSystemCredsHeader_InvalidJSON(t *testing.T) {
	result := ParseSystemCredsHeader("not-valid-json")
	if result != nil {
		t.Errorf("expected nil for invalid input, got %v", result)
	}
}

func TestParseSystemCredsHeader_Empty(t *testing.T) {
	result := ParseSystemCredsHeader("")
	if result != nil {
		t.Errorf("expected nil for empty input, got %v", result)
	}
}

func TestParseSystemCredsHeader_EmptyCreds(t *testing.T) {
	kp := crypto.GetKeyPair()

	cred := `{"account":"","password":"pass"}`
	enc, err := kp.Encrypt(cred)
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}

	header := `{"jwxt":"` + enc + `"}`

	result := ParseSystemCredsHeader(header)
	if result != nil {
		t.Errorf("expected nil for empty account, got %v", result)
	}
}

func TestDecryptPayload_Success(t *testing.T) {
	kp := crypto.GetKeyPair()

	payload := `{"account":"user1","password":"pass1"}`
	enc, err := kp.Encrypt(payload)
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}

	account, password, err := DecryptPayload(enc)
	if err != nil {
		t.Fatalf("DecryptPayload failed: %v", err)
	}
	if account != "user1" {
		t.Errorf("account: got %q, want %q", account, "user1")
	}
	if password != "pass1" {
		t.Errorf("password: got %q, want %q", password, "pass1")
	}
}

func TestDecryptPayload_InvalidCiphertext(t *testing.T) {
	_, _, err := DecryptPayload("not-valid-ciphertext")
	if err == nil {
		t.Error("expected error for invalid ciphertext")
	}
}

func TestDecryptPayload_Empty(t *testing.T) {
	_, _, err := DecryptPayload("")
	if err == nil {
		t.Error("expected error for empty payload")
	}
}
