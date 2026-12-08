package attest_test

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"math/big"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/attest"
	"github.com/nsgo-dev/nsgo/attest/appattest"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestAttestUnsupportedByDefault(t *testing.T) {
	t.Parallel()
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	})

	if attest.Supported(nil) {
		t.Fatal("Supported(nil) = true, want false")
	}
	if attest.Supported(scope) {
		t.Fatal("Supported(scope) = true by default in nsgotest, want false")
	}

	var genErr, attErr, asErr, devErr, intErr error
	hash := sha256.Sum256([]byte("challenge"))
	attest.GenerateKey(scope, func(_ string, err error) { genErr = err })
	attest.AttestKey(scope, "k", hash[:], func(_ []byte, err error) { attErr = err })
	attest.Assert(scope, "k", hash[:], func(_ []byte, err error) { asErr = err })
	attest.DeviceToken(scope, func(_ []byte, err error) { devErr = err })
	attest.IntegrityToken(scope, "req-hash", func(_ string, err error) { intErr = err })
	app.Settle()

	for name, err := range map[string]error{
		"GenerateKey":    genErr,
		"AttestKey":      attErr,
		"Assert":         asErr,
		"DeviceToken":    devErr,
		"IntegrityToken": intErr,
	} {
		if !errors.Is(err, attest.ErrUnsupported) {
			t.Errorf("%s err = %v, want ErrUnsupported", name, err)
		}
	}
}

func TestAttestFakeAndInputValidation(t *testing.T) {
	t.Parallel()
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	})
	app.SetAttestSupported(true)
	app.SetAttestResponses([]byte("att-bytes"), []byte("as-bytes"), []byte("dev-tok"), "play-integrity-jwt")

	if !attest.Supported(scope) {
		t.Fatal("Supported(scope) = false after SetAttestSupported(true)")
	}

	// Input validation for AttestKey and Assert.
	var badKeyErr, badHashErr, badAssertErr error
	hash := sha256.Sum256([]byte("challenge"))
	attest.AttestKey(scope, "", hash[:], func(_ []byte, err error) { badKeyErr = err })
	attest.AttestKey(scope, "k", []byte("too-short"), func(_ []byte, err error) { badHashErr = err })
	attest.Assert(scope, "k", []byte("too-short"), func(_ []byte, err error) { badAssertErr = err })
	app.Settle()

	if !errors.Is(badKeyErr, attest.ErrInvalidInput) {
		t.Fatalf("empty keyID err = %v, want ErrInvalidInput", badKeyErr)
	}
	if !errors.Is(badHashErr, attest.ErrInvalidInput) {
		t.Fatalf("short AttestKey hash err = %v, want ErrInvalidInput", badHashErr)
	}
	if !errors.Is(badAssertErr, attest.ErrInvalidInput) {
		t.Fatalf("short Assert hash err = %v, want ErrInvalidInput", badAssertErr)
	}

	// Unknown key returns ErrInvalidKey.
	var unknownErr error
	attest.AttestKey(scope, "unknown-key", hash[:], func(_ []byte, err error) { unknownErr = err })
	app.Settle()
	if !errors.Is(unknownErr, attest.ErrInvalidKey) {
		t.Fatalf("unknown key err = %v, want ErrInvalidKey", unknownErr)
	}

	// Full Apple + Android fake flow.
	var (
		keyID      string
		attObj     []byte
		asObj      []byte
		devTok     []byte
		integTok   string
		flowErrors []error
	)
	attest.GenerateKey(scope, func(id string, err error) {
		keyID = id
		flowErrors = append(flowErrors, err)
	})
	app.Settle()
	if keyID == "" {
		t.Fatal("GenerateKey returned empty keyID")
	}

	attest.AttestKey(scope, keyID, hash[:], func(b []byte, err error) {
		attObj = b
		flowErrors = append(flowErrors, err)
	})
	reqHash := sha256.Sum256([]byte("request"))
	attest.Assert(scope, keyID, reqHash[:], func(b []byte, err error) {
		asObj = b
		flowErrors = append(flowErrors, err)
	})
	attest.DeviceToken(scope, func(b []byte, err error) {
		devTok = b
		flowErrors = append(flowErrors, err)
	})
	attest.IntegrityToken(scope, "sha256-base64url", func(tok string, err error) {
		integTok = tok
		flowErrors = append(flowErrors, err)
	})
	app.Settle()

	for i, err := range flowErrors {
		if err != nil {
			t.Fatalf("flow call %d failed: %v", i, err)
		}
	}
	if !bytes.Equal(attObj, []byte("att-bytes")) {
		t.Fatalf("AttestKey = %q, want att-bytes", attObj)
	}
	if !bytes.Equal(asObj, []byte("as-bytes")) {
		t.Fatalf("Assert = %q, want as-bytes", asObj)
	}
	if !bytes.Equal(devTok, []byte("dev-tok")) {
		t.Fatalf("DeviceToken = %q, want dev-tok", devTok)
	}
	if integTok != "play-integrity-jwt" {
		t.Fatalf("IntegrityToken = %q, want play-integrity-jwt", integTok)
	}
	if reqs := app.AttestIntegrityRequests(); len(reqs) != 1 || reqs[0] != "sha256-base64url" {
		t.Fatalf("AttestIntegrityRequests = %v, want [sha256-base64url]", reqs)
	}

	// Configured error propagates.
	app.SetAttestError(attest.ErrUnavailable)
	var unavailErr error
	attest.IntegrityToken(scope, "retry", func(_ string, err error) { unavailErr = err })
	app.Settle()
	if !errors.Is(unavailErr, attest.ErrUnavailable) {
		t.Fatalf("configured error = %v, want ErrUnavailable", unavailErr)
	}
}

// cryptoTestAttester implements core.Attester with real ECDSA P-256 signing so
// client attest calls verify end-to-end against package attest/appattest.
type cryptoTestAttester struct {
	mu       sync.Mutex
	appID    string
	rootCert *x509.Certificate
	rootKey  *ecdsa.PrivateKey
	rootPool *x509.CertPool
	now      time.Time
	keys     map[string]*ecdsa.PrivateKey
	counters map[string]uint32
}

func newCryptoTestAttester(t *testing.T, appID string) *cryptoTestAttester {
	t.Helper()
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	rootKey, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "End-to-End Test Root CA"},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &rootKey.PublicKey, rootKey)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	return &cryptoTestAttester{
		appID:    appID,
		rootCert: cert,
		rootKey:  rootKey,
		rootPool: pool,
		now:      now,
		keys:     map[string]*ecdsa.PrivateKey{},
		counters: map[string]uint32{},
	}
}

func (c *cryptoTestAttester) Supported() bool { return true }

func (c *cryptoTestAttester) GenerateKey(done func(string, error)) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		done("", err)
		return
	}
	pub, err := key.PublicKey.ECDH()
	if err != nil {
		done("", err)
		return
	}
	h := sha256.Sum256(pub.Bytes())
	keyID := base64.StdEncoding.EncodeToString(h[:])
	c.mu.Lock()
	c.keys[keyID] = key
	c.counters[keyID] = 0
	c.mu.Unlock()
	done(keyID, nil)
}

func (c *cryptoTestAttester) AttestKey(keyID string, clientDataHash []byte, done func([]byte, error)) {
	c.mu.Lock()
	key := c.keys[keyID]
	c.mu.Unlock()
	if key == nil {
		done(nil, attest.ErrInvalidKey)
		return
	}
	keyIDBytes, _ := base64.StdEncoding.DecodeString(keyID)
	rpHash := sha256.Sum256([]byte(c.appID))
	var authData []byte
	authData = append(authData, rpHash[:]...)
	authData = append(authData, 0x40)
	authData = binary.BigEndian.AppendUint32(authData, 0)
	authData = append(authData, 'a', 'p', 'p', 'a', 't', 't', 'e', 's', 't', 0, 0, 0, 0, 0, 0, 0)
	authData = binary.BigEndian.AppendUint16(authData, uint16(len(keyIDBytes)))
	authData = append(authData, keyIDBytes...)

	nh := sha256.New()
	nh.Write(authData)
	nh.Write(clientDataHash)
	nonce := nh.Sum(nil)

	octet, _ := asn1.Marshal(nonce)
	tagged, _ := asn1.Marshal(asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 1, IsCompound: true, Bytes: octet})
	seq, _ := asn1.Marshal(asn1.RawValue{Class: asn1.ClassUniversal, Tag: asn1.TagSequence, IsCompound: true, Bytes: tagged})
	leafTmpl := &x509.Certificate{
		SerialNumber:    big.NewInt(2),
		Subject:         pkix.Name{CommonName: "Credential"},
		NotBefore:       c.now.Add(-time.Hour),
		NotAfter:        c.now.Add(24 * time.Hour),
		KeyUsage:        x509.KeyUsageDigitalSignature,
		ExtraExtensions: []pkix.Extension{{Id: asn1.ObjectIdentifier{1, 2, 840, 113635, 100, 8, 2}, Value: seq}},
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, leafTmpl, c.rootCert, &key.PublicKey, c.rootKey)
	if err != nil {
		done(nil, err)
		return
	}

	attObj := cborMapEncode(
		cborKV("fmt", cborStr("apple-appattest")),
		cborKV("attStmt", cborMapEncode(
			cborKV("x5c", cborArr(cborBytes(leafDER))),
			cborKV("receipt", cborBytes([]byte("r"))),
		)),
		cborKV("authData", cborBytes(authData)),
	)
	done(attObj, nil)
}

func (c *cryptoTestAttester) Assert(keyID string, clientDataHash []byte, done func([]byte, error)) {
	c.mu.Lock()
	key := c.keys[keyID]
	if key == nil {
		c.mu.Unlock()
		done(nil, attest.ErrInvalidKey)
		return
	}
	c.counters[keyID]++
	counter := c.counters[keyID]
	c.mu.Unlock()

	rpHash := sha256.Sum256([]byte(c.appID))
	var authData []byte
	authData = append(authData, rpHash[:]...)
	authData = append(authData, 0x00)
	authData = binary.BigEndian.AppendUint32(authData, counter)

	nh := sha256.New()
	nh.Write(authData)
	nh.Write(clientDataHash)
	nonce := nh.Sum(nil)
	digest := sha256.Sum256(nonce)
	sig, err := ecdsa.SignASN1(rand.Reader, key, digest[:])
	if err != nil {
		done(nil, err)
		return
	}

	asObj := cborMapEncode(
		cborKV("signature", cborBytes(sig)),
		cborKV("authenticatorData", cborBytes(authData)),
	)
	done(asObj, nil)
}

func (c *cryptoTestAttester) DeviceToken(done func([]byte, error)) {
	done([]byte("ephemeral-device-token"), nil)
}

func (c *cryptoTestAttester) IntegrityToken(_ string, done func(string, error)) {
	done("", attest.ErrUnsupported)
}

func cborHead(major byte, n int) []byte {
	prefix := major << 5
	switch {
	case n < 24:
		return []byte{prefix | byte(n)}
	case n <= 0xff:
		return []byte{prefix | 24, byte(n)}
	default:
		var b [3]byte
		b[0] = prefix | 25
		binary.BigEndian.PutUint16(b[1:], uint16(n))
		return b[:]
	}
}
func cborStr(s string) []byte   { return append(cborHead(3, len(s)), s...) }
func cborBytes(b []byte) []byte { return append(cborHead(2, len(b)), b...) }
func cborArr(items ...[]byte) []byte {
	return append(cborHead(4, len(items)), bytes.Join(items, nil)...)
}
func cborKV(k string, v []byte) []byte { return append(cborStr(k), v...) }
func cborMapEncode(kvs ...[]byte) []byte {
	return append(cborHead(5, len(kvs)), bytes.Join(kvs, nil)...)
}

func TestEndToEndAttestAndVerify(t *testing.T) {
	t.Parallel()
	const appID = "TEAM123456.dev.nsgo.game"
	fake := newCryptoTestAttester(t, appID)

	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	})
	app.SetAttester(fake)

	var keyID string
	attest.GenerateKey(scope, func(id string, err error) {
		if err != nil {
			t.Errorf("GenerateKey: %v", err)
		}
		keyID = id
	})
	app.Settle()

	challengeHash := sha256.Sum256([]byte("server-challenge-42"))
	var attObj []byte
	attest.AttestKey(scope, keyID, challengeHash[:], func(b []byte, err error) {
		if err != nil {
			t.Errorf("AttestKey: %v", err)
		}
		attObj = b
	})
	app.Settle()

	verifiedAtt, err := appattest.VerifyAttestation(attObj, keyID, challengeHash[:], appID, &appattest.Options{
		Environment: appattest.Production,
		Roots:       fake.rootPool,
		Now:         fake.now,
	})
	if err != nil {
		t.Fatalf("VerifyAttestation: %v", err)
	}

	scoreHash := sha256.Sum256([]byte(`{"leaderboard":"arcade","score":9999}`))
	var assertion []byte
	attest.Assert(scope, keyID, scoreHash[:], func(b []byte, err error) {
		if err != nil {
			t.Errorf("Assert: %v", err)
		}
		assertion = b
	})
	app.Settle()

	verifiedAs, err := appattest.VerifyAssertion(assertion, scoreHash[:], verifiedAtt.PublicKey, appID, verifiedAtt.Counter)
	if err != nil {
		t.Fatalf("VerifyAssertion: %v", err)
	}
	if verifiedAs.Counter != 1 {
		t.Fatalf("Counter = %d, want 1", verifiedAs.Counter)
	}

	// Reusing the same assertion / counter must be refused.
	if _, err := appattest.VerifyAssertion(assertion, scoreHash[:], verifiedAtt.PublicKey, appID, verifiedAs.Counter); !errors.Is(err, appattest.ErrCounterReused) {
		t.Fatalf("replayed assertion err = %v, want appattest.ErrCounterReused", err)
	}
}
