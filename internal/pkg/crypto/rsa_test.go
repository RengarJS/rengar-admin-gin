package crypto

import (
	"strings"
	"testing"
)

func TestRSAOAEPRoundTrip(t *testing.T) {
	pair, err := GenerateKeyPairPEM()
	if err != nil {
		t.Fatalf("GenerateKeyPairPEM failed: %v", err)
	}
	if !strings.HasPrefix(pair.PublicKey, "-----BEGIN PUBLIC KEY-----") {
		t.Fatalf("unexpected public key header: %s", pair.PublicKey)
	}
	if !strings.HasPrefix(pair.PrivateKey, "-----BEGIN PRIVATE KEY-----") {
		t.Fatalf("unexpected private key header: %s", pair.PrivateKey)
	}

	priv, err := ParsePrivateKeyPEM(pair.PrivateKey)
	if err != nil {
		t.Fatalf("ParsePrivateKeyPEM failed: %v", err)
	}

	secret := "Admin@2027!密码"
	ct1, err := EncryptOAEP(secret, pair.PublicKey)
	if err != nil {
		t.Fatalf("EncryptOAEP failed: %v", err)
	}
	ct2, err := EncryptOAEP(secret, pair.PublicKey)
	if err != nil {
		t.Fatalf("EncryptOAEP failed: %v", err)
	}
	if ct1 == ct2 {
		t.Fatalf("expected randomized OAEP ciphertexts to differ")
	}

	plain1, err := DecryptOAEP(ct1, priv)
	if err != nil || plain1 != secret {
		t.Fatalf("DecryptOAEP ct1 failed: plain=%q err=%v", plain1, err)
	}
	plain2, err := DecryptOAEP(ct2, priv)
	if err != nil || plain2 != secret {
		t.Fatalf("DecryptOAEP ct2 failed: plain=%q err=%v", plain2, err)
	}

	if _, err := DecryptOAEP("invalid-ciphertext", priv); err == nil {
		t.Fatalf("expected error for invalid ciphertext")
	}
}
