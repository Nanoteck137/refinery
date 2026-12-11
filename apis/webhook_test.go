package apis

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestVerifyForgejoSignature(t *testing.T) {
	secret := "test-secret"
	body := []byte(`{"ref":"refs/tags/0.20.0"}`)

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	signature := hex.EncodeToString(mac.Sum(nil))

	if !verifyForgejoSignature(secret, body, signature) {
		t.Fatal("expected valid signature")
	}
	if !verifyForgejoSignature(secret, body, "sha256="+signature) {
		t.Fatal("expected prefixed signature to be accepted")
	}
	if verifyForgejoSignature(secret, body, "wrong") {
		t.Fatal("expected invalid signature to be rejected")
	}
	if verifyForgejoSignature(secret, body, "") {
		t.Fatal("expected missing signature to be rejected")
	}
	if verifyForgejoSignature("other-secret", body, signature) {
		t.Fatal("expected signature with wrong secret to be rejected")
	}
}
