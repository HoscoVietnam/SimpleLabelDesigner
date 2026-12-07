package secret

import "testing"

func testVault(key string) *Vault {
	return &Vault{key: []byte(key)}
}

func TestEncryptDecrypt(t *testing.T) {
	v := testVault("0123456789abcdef0123456789abcdef")
	enc, err := v.Encrypt("correct horse battery staple")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if enc == "" || enc == "correct horse battery staple" {
		t.Fatal("secret was not encrypted")
	}
	got, err := v.Decrypt(enc)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if got != "correct horse battery staple" {
		t.Fatalf("got %q", got)
	}
	other := testVault("abcdef0123456789abcdef0123456789")
	if _, err := other.Decrypt(enc); err == nil {
		t.Fatal("expected decryption failure with a different key")
	}
}
