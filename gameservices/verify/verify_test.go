package verify_test

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/gameservices/verify"
)

func generateRSAKeyAndCert(t *testing.T, notBefore, notAfter time.Time, issuerCert *x509.Certificate, issuerKey crypto.Signer) (*rsa.PrivateKey, *x509.Certificate, []byte) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "Game Center Test"},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
	}
	parent := tmpl
	var signer crypto.Signer = key
	if issuerCert != nil && issuerKey != nil {
		parent = issuerCert
		signer = issuerKey
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, parent, &key.PublicKey, signer)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return key, cert, der
}

func signRSA(t *testing.T, key *rsa.PrivateKey, proof verify.GameCenterProof) verify.GameCenterProof {
	t.Helper()
	payload := verify.GameCenterPayload(proof.TeamPlayerID, proof.BundleID, proof.Timestamp, proof.Salt)
	digest := sha256.Sum256(payload)
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	proof.Signature = sig
	return proof
}

func TestGameCenterPayloadLayout(t *testing.T) {
	salt := []byte{0xde, 0xad, 0xbe, 0xef}
	ts := uint64(1700000000123)
	got := verify.GameCenterPayload("T:1234", "com.example.game", ts, salt)

	var want []byte
	want = append(want, "T:1234"...)
	want = append(want, "com.example.game"...)
	var tsBuf [8]byte
	binary.BigEndian.PutUint64(tsBuf[:], ts)
	want = append(want, tsBuf[:]...)
	want = append(want, salt...)

	if !bytes.Equal(got, want) {
		t.Fatalf("payload mismatch:\ngot:  %x\nwant: %x", got, want)
	}
}

func TestValidateApplePublicKeyURL(t *testing.T) {
	valid := []string{
		"https://static.gc.apple.com/public-key/gc-prod-11.cer",
		"https://STATIC.GC.APPLE.COM/public-key/gc-prod-11.cer",
		"https://apple.com/public-key/gc.cer",
		"https://static.gc.apple.com./public-key/gc.cer",
		"https://static.gc.apple.com:443/public-key/gc.cer",
	}
	for _, raw := range valid {
		if _, err := verify.ValidateApplePublicKeyURL(raw); err != nil {
			t.Errorf("ValidateApplePublicKeyURL(%q) = %v, want nil", raw, err)
		}
	}

	invalid := []string{
		"",
		"/public-key/gc.cer",
		"http://static.gc.apple.com/public-key/gc.cer",
		"https://evil-apple.com/public-key/gc.cer",
		"https://apple.com.evil.example/public-key/gc.cer",
		"https://user@static.gc.apple.com/public-key/gc.cer",
		"https://static.gc.apple.com:8443/public-key/gc.cer",
		"https://static.gc.apple.com/public-key/gc.cer?v=1",
		"https://static.gc.apple.com/public-key/gc.cer#frag",
		"ftp://static.gc.apple.com/public-key/gc.cer",
	}
	for _, raw := range invalid {
		if _, err := verify.ValidateApplePublicKeyURL(raw); !errors.Is(err, verify.ErrInvalidPublicKeyURL) {
			t.Errorf("ValidateApplePublicKeyURL(%q) = %v, want ErrInvalidPublicKeyURL", raw, err)
		}
	}
}

func TestGameCenterVerifierHTTPAndCaching(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	key, _, der := generateRSAKeyAndCert(t, now.Add(-time.Hour), now.Add(24*time.Hour), nil, nil)
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})

	var hits atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch r.URL.Path {
		case "/gc-der.cer":
			w.Header().Set("Cache-Control", "public, max-age=300")
			_, _ = w.Write(der)
		case "/gc-pem.cer":
			w.Header().Set("Cache-Control", "no-store")
			_, _ = w.Write(pemBytes)
		case "/redirect-bad":
			http.Redirect(w, r, "https://evil.example/key.cer", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	srvURL, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	allowTestHost := func(raw string) error {
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "https" || u.Host != srvURL.Host {
			return errors.New("disallowed host")
		}
		return nil
	}

	curTime := now
	v := &verify.GameCenterVerifier{
		BundleIDs:         []string{"com.example.game"},
		HTTPClient:        srv.Client(),
		AllowPublicKeyURL: allowTestHost,
		Now:               func() time.Time { return curTime },
	}

	proof := signRSA(t, key, verify.GameCenterProof{
		PublicKeyURL: srv.URL + "/gc-der.cer",
		Salt:         []byte("random-salt-1"),
		Timestamp:    uint64(now.Add(-30 * time.Second).UnixMilli()),
		TeamPlayerID: "T:player-1",
		BundleID:     "com.example.game",
	})

	// First verify downloads DER cert; second hits cache.
	if err := v.Verify(context.Background(), proof); err != nil {
		t.Fatalf("first Verify: %v", err)
	}
	if err := v.Verify(context.Background(), proof); err != nil {
		t.Fatalf("second Verify (cached): %v", err)
	}
	if got := hits.Load(); got != 1 {
		t.Fatalf("expected 1 HTTP fetch with caching, got %d", got)
	}

	// Advancing past max-age forces a fresh download.
	curTime = now.Add(6 * time.Minute)
	freshProof := signRSA(t, key, verify.GameCenterProof{
		PublicKeyURL: srv.URL + "/gc-der.cer",
		Salt:         []byte("random-salt-2"),
		Timestamp:    uint64(curTime.UnixMilli()),
		TeamPlayerID: "T:player-1",
		BundleID:     "com.example.game",
	})
	if err := v.Verify(context.Background(), freshProof); err != nil {
		t.Fatalf("Verify after cache expiry: %v", err)
	}
	if got := hits.Load(); got != 2 {
		t.Fatalf("expected 2 HTTP fetches after cache expiry, got %d", got)
	}

	// PEM certificate with Cache-Control: no-store is parsed and not cached.
	pemProof := signRSA(t, key, verify.GameCenterProof{
		PublicKeyURL: srv.URL + "/gc-pem.cer",
		Salt:         []byte("random-salt-3"),
		Timestamp:    uint64(curTime.UnixMilli()),
		TeamPlayerID: "T:player-1",
		BundleID:     "com.example.game",
	})
	if err := v.Verify(context.Background(), pemProof); err != nil {
		t.Fatalf("PEM Verify 1: %v", err)
	}
	if err := v.Verify(context.Background(), pemProof); err != nil {
		t.Fatalf("PEM Verify 2: %v", err)
	}
	if got := hits.Load(); got != 4 {
		t.Fatalf("expected no-store PEM cert not to cache (4 total hits), got %d", got)
	}

	// Redirect to a disallowed host is blocked.
	redirectProof := pemProof
	redirectProof.PublicKeyURL = srv.URL + "/redirect-bad"
	if err := v.Verify(context.Background(), redirectProof); !errors.Is(err, verify.ErrInvalidPublicKeyURL) {
		t.Fatalf("redirect to disallowed host: got %v, want ErrInvalidPublicKeyURL", err)
	}
}

func TestGameCenterVerifierValidationAndTampering(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

	// Build a CA and a leaf cert to test Roots verification as well.
	caKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	caTmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(100),
		Subject:               pkix.Name{CommonName: "Test Apple Root"},
		NotBefore:             now.Add(-24 * time.Hour),
		NotAfter:              now.Add(48 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	caCert, err := x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(caCert)

	leafKey, leafCert, _ := generateRSAKeyAndCert(t, now.Add(-time.Hour), now.Add(time.Hour), caCert, caKey)

	v := &verify.GameCenterVerifier{
		BundleIDs: []string{"com.example.game"},
		Roots:     roots,
		Now:       func() time.Time { return now },
	}

	base := signRSA(t, leafKey, verify.GameCenterProof{
		PublicKeyURL: "https://static.gc.apple.com/public-key/gc-prod-11.cer",
		Salt:         []byte{1, 2, 3, 4},
		Timestamp:    uint64(now.Add(-2 * time.Minute).UnixMilli()),
		TeamPlayerID: "T:ada",
		BundleID:     "com.example.game",
	})
	if err := v.VerifyWithCertificate(base, leafCert); err != nil {
		t.Fatalf("valid proof with CA roots failed: %v", err)
	}

	// Tampering with any signed field fails signature verification.
	t.Run("tampered signature", func(t *testing.T) {
		p := base
		p.Signature = append([]byte(nil), base.Signature...)
		p.Signature[0] ^= 0xff
		if err := v.VerifyWithCertificate(p, leafCert); !errors.Is(err, verify.ErrInvalidSignature) {
			t.Fatalf("got %v, want ErrInvalidSignature", err)
		}
	})
	t.Run("tampered player", func(t *testing.T) {
		p := base
		p.TeamPlayerID = "T:mallory"
		if err := v.VerifyWithCertificate(p, leafCert); !errors.Is(err, verify.ErrInvalidSignature) {
			t.Fatalf("got %v, want ErrInvalidSignature", err)
		}
	})
	t.Run("tampered salt", func(t *testing.T) {
		p := base
		p.Salt = []byte{9, 9, 9, 9}
		if err := v.VerifyWithCertificate(p, leafCert); !errors.Is(err, verify.ErrInvalidSignature) {
			t.Fatalf("got %v, want ErrInvalidSignature", err)
		}
	})
	t.Run("bundle mismatch", func(t *testing.T) {
		p := base
		p.BundleID = "com.other.game"
		if err := v.VerifyWithCertificate(p, leafCert); !errors.Is(err, verify.ErrBundleIDMismatch) {
			t.Fatalf("got %v, want ErrBundleIDMismatch", err)
		}
	})
	t.Run("expired timestamp", func(t *testing.T) {
		p := signRSA(t, leafKey, verify.GameCenterProof{
			PublicKeyURL: base.PublicKeyURL,
			Salt:         base.Salt,
			Timestamp:    uint64(now.Add(-20 * time.Minute).UnixMilli()),
			TeamPlayerID: base.TeamPlayerID,
			BundleID:     base.BundleID,
		})
		if err := v.VerifyWithCertificate(p, leafCert); !errors.Is(err, verify.ErrExpiredProof) {
			t.Fatalf("got %v, want ErrExpiredProof", err)
		}
		// Negative MaxAge disables timestamp age checks.
		noAge := &verify.GameCenterVerifier{MaxAge: -1, Now: func() time.Time { return now }}
		if err := noAge.VerifyWithCertificate(p, leafCert); err != nil {
			t.Fatalf("MaxAge=-1 failed: %v", err)
		}
	})
	t.Run("future timestamp beyond skew", func(t *testing.T) {
		p := signRSA(t, leafKey, verify.GameCenterProof{
			PublicKeyURL: base.PublicKeyURL,
			Salt:         base.Salt,
			Timestamp:    uint64(now.Add(5 * time.Minute).UnixMilli()),
			TeamPlayerID: base.TeamPlayerID,
			BundleID:     base.BundleID,
		})
		if err := v.VerifyWithCertificate(p, leafCert); !errors.Is(err, verify.ErrExpiredProof) {
			t.Fatalf("got %v, want ErrExpiredProof", err)
		}
	})
	t.Run("expired certificate", func(t *testing.T) {
		expKey, expCert, _ := generateRSAKeyAndCert(t, now.Add(-2*time.Hour), now.Add(-time.Hour), caCert, caKey)
		p := signRSA(t, expKey, base)
		if err := v.VerifyWithCertificate(p, expCert); !errors.Is(err, verify.ErrInvalidCertificate) {
			t.Fatalf("got %v, want ErrInvalidCertificate", err)
		}
	})
	t.Run("untrusted certificate", func(t *testing.T) {
		otherKey, otherCert, _ := generateRSAKeyAndCert(t, now.Add(-time.Hour), now.Add(time.Hour), nil, nil)
		p := signRSA(t, otherKey, base)
		if err := v.VerifyWithCertificate(p, otherCert); !errors.Is(err, verify.ErrInvalidCertificate) {
			t.Fatalf("got %v, want ErrInvalidCertificate", err)
		}
	})
	t.Run("incomplete proof", func(t *testing.T) {
		if err := v.VerifyWithCertificate(verify.GameCenterProof{}, leafCert); !errors.Is(err, verify.ErrInvalidProof) {
			t.Fatalf("got %v, want ErrInvalidProof", err)
		}
	})
	t.Run("ecdsa certificate", func(t *testing.T) {
		ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		tmpl := &x509.Certificate{
			SerialNumber: big.NewInt(2),
			Subject:      pkix.Name{CommonName: "ECDSA Test"},
			NotBefore:    now.Add(-time.Hour),
			NotAfter:     now.Add(time.Hour),
		}
		der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &ecKey.PublicKey, ecKey)
		if err != nil {
			t.Fatal(err)
		}
		ecCert, err := x509.ParseCertificate(der)
		if err != nil {
			t.Fatal(err)
		}
		p := verify.GameCenterProof{
			PublicKeyURL: base.PublicKeyURL,
			Salt:         []byte("ec-salt"),
			Timestamp:    uint64(now.UnixMilli()),
			TeamPlayerID: "T:ec",
			BundleID:     "com.example.game",
		}
		digest := sha256.Sum256(verify.GameCenterPayload(p.TeamPlayerID, p.BundleID, p.Timestamp, p.Salt))
		p.Signature, err = ecdsa.SignASN1(rand.Reader, ecKey, digest[:])
		if err != nil {
			t.Fatal(err)
		}
		ecVerifier := &verify.GameCenterVerifier{Now: func() time.Time { return now }}
		if err := ecVerifier.VerifyWithCertificate(p, ecCert); err != nil {
			t.Fatalf("ECDSA VerifyWithCertificate: %v", err)
		}
	})
}

func TestPlayGamesVerifier(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/oauth2/v4/token", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("token method = %s, want POST", r.Method)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.FormValue("grant_type") != "authorization_code" ||
			r.FormValue("client_id") != "web-client-123" ||
			r.FormValue("client_secret") != "web-secret-456" {
			http.Error(w, "invalid_client", http.StatusUnauthorized)
			return
		}
		switch r.FormValue("code") {
		case "valid-auth-code":
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok-abc", "token_type": "Bearer"})
		case "no-token-code":
			_ = json.NewEncoder(w).Encode(map[string]any{"token_type": "Bearer"})
		case "bad-player-code":
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok-bad"})
		default:
			http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
		}
	})
	mux.HandleFunc("/games/v1/players/me", func(w http.ResponseWriter, r *http.Request) {
		switch r.Header.Get("Authorization") {
		case "Bearer tok-abc":
			_ = json.NewEncoder(w).Encode(map[string]any{"playerId": "g-player-42", "displayName": "Ada"})
		case "Bearer tok-bad":
			http.Error(w, "forbidden", http.StatusForbidden)
		default:
			http.Error(w, "unauthorized", http.StatusUnauthorized)
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	v := &verify.PlayGamesVerifier{
		ClientID:     "web-client-123",
		ClientSecret: "web-secret-456",
		TokenURL:     srv.URL + "/oauth2/v4/token",
		PlayerURL:    srv.URL + "/games/v1/players/me",
		HTTPClient:   srv.Client(),
	}

	player, err := v.Verify(context.Background(), "valid-auth-code")
	if err != nil {
		t.Fatalf("Verify valid auth code: %v", err)
	}
	if player != (verify.PlayGamesPlayer{ID: "g-player-42", DisplayName: "Ada"}) {
		t.Fatalf("player = %+v, want g-player-42 / Ada", player)
	}

	if _, err := v.Verify(context.Background(), ""); !errors.Is(err, verify.ErrInvalidProof) {
		t.Fatalf("empty code: got %v, want ErrInvalidProof", err)
	}
	if _, err := v.Verify(context.Background(), "expired-code"); err == nil {
		t.Fatal("expected error for invalid_grant")
	}
	if _, err := v.Verify(context.Background(), "no-token-code"); !errors.Is(err, verify.ErrInvalidProof) {
		t.Fatalf("missing access_token: got %v, want ErrInvalidProof", err)
	}
	if _, err := v.Verify(context.Background(), "bad-player-code"); err == nil {
		t.Fatal("expected error when players/me returns 403")
	}
}

func TestGameCenterVerifierNilReceiver(t *testing.T) {
	now := time.Now()
	key, cert, _ := generateRSAKeyAndCert(t, now.Add(-time.Hour), now.Add(time.Hour), nil, nil)
	proof := signRSA(t, key, verify.GameCenterProof{
		PublicKeyURL: "https://static.gc.apple.com/public-key/gc.cer",
		Salt:         []byte("salt"),
		Timestamp:    uint64(now.UnixMilli()),
		TeamPlayerID: "T:nil",
		BundleID:     "com.example.game",
	})
	var v *verify.GameCenterVerifier
	if err := v.VerifyWithCertificate(proof, cert); err != nil {
		t.Fatalf("nil VerifyWithCertificate: %v", err)
	}
	if err := v.Verify(context.Background(), verify.GameCenterProof{}); !errors.Is(err, verify.ErrInvalidProof) {
		t.Fatalf("nil Verify empty proof = %v, want ErrInvalidProof", err)
	}
}
