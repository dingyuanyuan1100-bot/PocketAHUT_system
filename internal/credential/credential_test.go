package credential_test

import (
	"strings"
	"testing"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/pkg/crypto"
)

const testCredentialKey = "test-cred-key"

func TestMain(m *testing.M) {
	setCredentialKey(testCredentialKey)
	m.Run()
}

func setCredentialKey(key string) {
	config.SetForTesting(config.Config{
		Database: config.DatabaseConfig{SysPasswordEncryptKey: key},
	})
}

func TestEncryptDecryptRoundTripUsesVersionedCiphertext(t *testing.T) {
	plain := "my-secret-password"
	encrypted, err := credential.EncryptSysPassword(plain)
	if err != nil {
		t.Fatalf("EncryptSysPassword: %v", err)
	}
	if encrypted == plain {
		t.Fatal("encrypted should differ from plaintext")
	}
	if !strings.HasPrefix(encrypted, "enc:v1:") {
		t.Fatalf("current ciphertext missing version prefix: %q", encrypted[:min(len(encrypted), 12)])
	}

	decrypted, err := credential.DecryptSysPassword(encrypted)
	if err != nil {
		t.Fatalf("DecryptSysPassword: %v", err)
	}
	if decrypted != plain {
		t.Fatalf("round-trip failed: got %q, want %q", decrypted, plain)
	}
}

func TestDecryptSysCredPasswordSuccess(t *testing.T) {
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

func TestEncryptSysPasswordEmptyKeyFailsClosed(t *testing.T) {
	setCredentialKey("")
	t.Cleanup(func() { setCredentialKey(testCredentialKey) })

	if _, err := credential.EncryptSysPassword("test"); err == nil {
		t.Fatal("EncryptSysPassword must fail when encryption key is missing")
	}
	if _, err := credential.DecryptSysPassword("legacy"); err == nil {
		t.Fatal("DecryptSysPassword must fail when encryption key is missing")
	}
}

func TestLegacyCiphertextIsClassifiedAndUpgradeable(t *testing.T) {
	plain := "legacy-secret"
	legacyCiphertext, err := crypto.EncryptSecret(plain, crypto.DeriveKey(testCredentialKey))
	if err != nil {
		t.Fatal(err)
	}
	format, err := credential.InspectStoredSysPassword(legacyCiphertext)
	if err != nil {
		t.Fatal(err)
	}
	if format != credential.PasswordFormatLegacyCiphertext {
		t.Fatalf("format=%q", format)
	}

	upgraded, sourceFormat, changed, err := credential.UpgradeStoredSysPassword(legacyCiphertext)
	if err != nil {
		t.Fatal(err)
	}
	if !changed || sourceFormat != credential.PasswordFormatLegacyCiphertext || !strings.HasPrefix(upgraded, "enc:v1:") {
		t.Fatalf("unexpected upgrade: changed=%v format=%q", changed, sourceFormat)
	}
	decrypted, err := credential.DecryptSysPassword(upgraded)
	if err != nil || decrypted != plain {
		t.Fatalf("upgraded decrypt got=%q err=%v", decrypted, err)
	}
}

func TestLegacyPlaintextIsClassifiedAndUpgradeable(t *testing.T) {
	const plain = "legacy-plaintext-secret"
	format, err := credential.InspectStoredSysPassword(plain)
	if err != nil {
		t.Fatal(err)
	}
	if format != credential.PasswordFormatLegacyPlaintext {
		t.Fatalf("format=%q", format)
	}
	upgraded, sourceFormat, changed, err := credential.UpgradeStoredSysPassword(plain)
	if err != nil {
		t.Fatal(err)
	}
	if !changed || sourceFormat != credential.PasswordFormatLegacyPlaintext || !strings.HasPrefix(upgraded, "enc:v1:") {
		t.Fatalf("unexpected upgrade: changed=%v format=%q", changed, sourceFormat)
	}
}

func TestTamperedV1CiphertextFailsClosed(t *testing.T) {
	encrypted, err := credential.EncryptSysPassword("secret")
	if err != nil {
		t.Fatal(err)
	}
	last := encrypted[len(encrypted)-1]
	replacement := byte('A')
	if last == replacement {
		replacement = 'B'
	}
	tampered := encrypted[:len(encrypted)-1] + string(replacement)

	if plain, err := credential.DecryptSysPassword(tampered); err == nil {
		t.Fatalf("tampered authenticated ciphertext must not fall back to plaintext: %q", plain)
	}
}
