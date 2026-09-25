package crypto

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	// 测试环境：自动生成密钥（传空）
	InitKeyPair("")
	m.Run()
}

func TestEncryptDecrypt(t *testing.T) {
	kp := GetKeyPair()
	plaintext := `{"account":"testuser","password":"testpass123"}`

	// 加密
	ciphertext, err := kp.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}
	if ciphertext == plaintext {
		t.Fatal("ciphertext should not equal plaintext")
	}
	if !strings.HasSuffix(ciphertext, "=") { // base64 padding
		t.Fatal("ciphertext should be base64 encoded")
	}

	// 解密
	decrypted, err := kp.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}
	if decrypted != plaintext {
		t.Fatalf("decrypted mismatch: got %q, want %q", decrypted, plaintext)
	}
}

func TestDecryptInvalidInput(t *testing.T) {
	kp := GetKeyPair()

	// 无效 base64
	if _, err := kp.Decrypt("not-base64!!"); err == nil {
		t.Fatal("expected error for invalid base64")
	}

	// 有效 base64 但不是有效 RSA 密文
	if _, err := kp.Decrypt("dGVzdA=="); err == nil {
		t.Fatal("expected error for invalid ciphertext")
	}
}

func TestKeyPairSingleton(t *testing.T) {
	kp1 := GetKeyPair()
	kp2 := GetKeyPair()
	if kp1 != kp2 {
		t.Fatal("GetKeyPair should return same instance")
	}
}

func TestGenerateKeyPairPEM(t *testing.T) {
	privPEM, pubPEM, err := GenerateKeyPairPEM()
	if err != nil {
		t.Fatalf("GenerateKeyPairPEM failed: %v", err)
	}
	if !strings.Contains(privPEM, "RSA PRIVATE KEY") {
		t.Fatal("private key PEM should contain RSA PRIVATE KEY")
	}
	if !strings.Contains(pubPEM, "PUBLIC KEY") {
		t.Fatal("public key PEM should contain PUBLIC KEY")
	}
}

// TestFrontendEncryptBackendDecrypt 模拟前端加密、后端解密的完整流程
func TestFrontendEncryptBackendDecrypt(t *testing.T) {
	kp := GetKeyPair()

	// 模拟前端加密流程
	type SubSystemCredentials struct {
		Account  string `json:"account"`
		Password string `json:"password"`
		BoundAt  int64  `json:"boundAt"`
	}

	cred := SubSystemCredentials{
		Account:  "testuser",
		Password: "testpass",
		BoundAt:  1234567890,
	}

	credJSON, _ := json.Marshal(cred)
	ciphertext, err := kp.Encrypt(string(credJSON))
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}

	// 模拟后端解密流程
	decrypted, err := kp.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}

	var decryptedCred SubSystemCredentials
	if err := json.Unmarshal([]byte(decrypted), &decryptedCred); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if decryptedCred.Account != cred.Account {
		t.Fatalf("account mismatch: got %q, want %q", decryptedCred.Account, cred.Account)
	}
	if decryptedCred.Password != cred.Password {
		t.Fatalf("password mismatch: got %q, want %q", decryptedCred.Password, cred.Password)
	}
}
