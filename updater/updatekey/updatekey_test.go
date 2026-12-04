package updatekey

import (
	"crypto/ed25519"
	"strings"
	"testing"
)

// Keys nsgo keygen printed before update keys had a package of their own read the same: this pair's secret key is the seed 0, 1, …, 31.
func TestReadsKeysKeygenPrinted(t *testing.T) {
	const secret, public = "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=", "A6EHv/POEL4dcN0Y50vAmWfk1jCbpQ1fHdyGZBJVMbg="
	key, err := DecodeSecret(" " + secret + "\n")
	if err != nil {
		t.Fatal(err)
	}
	pub, err := DecodePublic(public)
	if err != nil {
		t.Fatal(err)
	}
	if !key.Public().(ed25519.PublicKey).Equal(pub) {
		t.Fatal("the secret key is not the public key's")
	}
	if EncodeSecret(key) != secret || EncodePublic(pub) != public || ID(pub) != "56475aa75463474c" {
		t.Fatalf("wrote %s, %s, %s", EncodeSecret(key), EncodePublic(pub), ID(pub))
	}
}

func TestRoundTrips(t *testing.T) {
	key, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	back, err := DecodeSecret(EncodeSecret(key))
	if err != nil || !back.Equal(key) {
		t.Fatalf("the secret key came back as %x, %v", back, err)
	}
	pub := key.Public().(ed25519.PublicKey)
	if back, err := DecodePublic(EncodePublic(pub)); err != nil || !back.Equal(pub) {
		t.Fatalf("the public key came back as %x, %v", back, err)
	}
}

func TestRefusesWhatIsNoKey(t *testing.T) {
	for _, text := range []string{"", "not base64!", "AAEC"} {
		if _, err := DecodePublic(text); err == nil || !strings.Contains(err.Error(), "public key") {
			t.Errorf("DecodePublic(%q): %v", text, err)
		}
		if _, err := DecodeSecret(text); err == nil || !strings.Contains(err.Error(), "secret key") {
			t.Errorf("DecodeSecret(%q): %v", text, err)
		}
	}
}
