package credential_test

import (
	"testing"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/credential"
)

func TestMain(m *testing.M) {
	config.SetForTesting(config.Config{
		Database: config.DatabaseConfig{SysPasswordEncryptKey: "test-cred-key"},
	})
	m.Run()
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	plain := "my-secret-password"
	encrypted, err := credential.EncryptSysPassword(plain)
	if err != nil {
		t.Fatalf("EncryptSysPassword: %v", err)
	}
	if encrypted == plain {
		t.Fatal("encrypted should differ from plaintext")
	}

	decrypted, err := credential.DecryptSysPassword(encrypted)
	if err != nil {
		t.Fatalf("DecryptSysPassword: %v", err)
	}
	if decrypted != plain {
		t.Fatalf("round-trip failed: got %q, want %q", decrypted, plain)
	}
}

func TestDecryptSysCredPassword_Success(t *testing.T) {
	plain := "cred-password"
	encrypted, err := credential.EncryptSysPassword(plain)
	if err != nil {
		t.Fatalf("EncryptSysPassword: %v", err)
	}

	decrypted, appErr := credential.DecryptSysCredPassword(encrypted)
	if appErr != nil {
		t.Fatalf("DecryptSysCredPassword: %v", appErr)
	}
	if decrypted != plain {
		t.Fatalf("got %q, want %q", decrypted, plain)
	}
}

func TestEncryptSysPassword_EmptyKey(t *testing.T) {
	_, err := credential.EncryptSysPassword("test")
	if err != nil {
		t.Fatalf("EncryptSysPassword should not panic: %v", err)
	}
}
