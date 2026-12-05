package secret

import "testing"

func testVault(key string) *Vault {
	return &Vault{key: []byte(key)}
}

func TestEncryptDecrypt(t *testing.T) {
	v := testVault("0123456789abcdef0123456789abcdef")
	enc, err := v.Encrypt("TestPass!2026")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if enc == "" || enc == "TestPass!2026" {
		t.Fatal("secret was not encrypted")
	}
	got, err := v.Decrypt(enc)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if got != "TestPass!2026" {
		t.Fatalf("got %q", got)
	}
	other := testVault("abcdef0123456789abcdef0123456789")
	if _, err := other.Decrypt(enc); err == nil {
		t.Fatal("expected decryption failure with a different key")
	}
}
