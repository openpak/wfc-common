package common

import (
	"fmt"
	"testing"
)

func TestEncryption(t *testing.T) {
	encrypted := EncryptTypeX([]byte("key"), []byte("challenge"), []byte("data"))
	for i := 0; i < len(encrypted); i++ {
		fmt.Printf("%02x ", encrypted[i])
	}
	fmt.Printf("\n")
}

func TestQR2ChallengeResponse(t *testing.T) {
	trunc, padded := QR2ChallengeResponse("ABCDEF00C63364016CFD", "HA6zkS")
	if len(trunc) != 24 {
		t.Fatalf("expected 24-char truncated response, got %d (%q)", len(trunc), trunc)
	}
	if len(padded) != 28 {
		t.Fatalf("expected 28-char padded response, got %d (%q)", len(padded), padded)
	}
	if padded[:24] != trunc {
		t.Fatalf("padded prefix %q != truncated %q", padded[:24], trunc)
	}
	prefix6, _ := QR2ChallengeResponse("ABCDEF", "HA6zkS")
	if len(prefix6) != 8 || trunc[:8] != prefix6 {
		t.Fatalf("6-char prefix %q does not match full challenge prefix %q", prefix6, trunc[:8])
	}
	otherKey, _ := QR2ChallengeResponse("ABCDEF00C63364016CFD", "XXXXXX")
	if otherKey == trunc {
		t.Fatal("different secret keys produced identical response")
	}
}
