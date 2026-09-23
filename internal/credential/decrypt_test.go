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

	// 模拟前端加密两个子系统凭证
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

	// 构造 JSON 格式 header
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

func TestParseSystemCredsHeader_Legacy(t *testing.T) {
	kp := crypto.GetKeyPair()

	// 模拟旧格式：整个 header 是 RSA 密文（包含明文 JSON）
	legacyJSON := `{"vpncas":{"account":"vpn_user","password":"vpn_pass"}}`
	enc, err := kp.Encrypt(legacyJSON)
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}

	result := ParseSystemCredsHeader(enc)
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if result["vpncas"].Account != "vpn_user" {
		t.Errorf("vpncas account: got %q, want %q", result["vpncas"].Account, "vpn_user")
	}
}

func TestParseSystemCredsHeader_InvalidBase64(t *testing.T) {
	result := ParseSystemCredsHeader("not-valid-base64!!")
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

	// 凭证中 account 为空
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

func TestFilterCreds(t *testing.T) {
	creds := SystemCredsMap{
		"valid":   {Account: "user", Password: "pass"},
		"noAcct":  {Account: "", Password: "pass"},
		"noPass":  {Account: "user", Password: ""},
		"neither": {Account: "", Password: ""},
	}

	result := filterCreds(creds)
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 cred, got %d", len(result))
	}
	if _, ok := result["valid"]; !ok {
		t.Error("expected 'valid' key to be present")
	}
}
