package appattest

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
	"encoding/hex"
	"errors"
	"math/big"
	"testing"
	"time"
)

// Minimal deterministic CBOR encoder for constructing test fixtures.
func encodeCBORUint(major byte, n uint64) []byte {
	prefix := major << 5
	switch {
	case n < 24:
		return []byte{prefix | byte(n)}
	case n <= 0xff:
		return []byte{prefix | 24, byte(n)}
	case n <= 0xffff:
		var b [3]byte
		b[0] = prefix | 25
		binary.BigEndian.PutUint16(b[1:], uint16(n))
		return b[:]
	case n <= 0xffffffff:
		var b [5]byte
		b[0] = prefix | 26
		binary.BigEndian.PutUint32(b[1:], uint32(n))
		return b[:]
	default:
		var b [9]byte
		b[0] = prefix | 27
		binary.BigEndian.PutUint64(b[1:], n)
		return b[:]
	}
}

func encodeCBOR(v any) []byte {
	switch x := v.(type) {
	case uint64:
		return encodeCBORUint(0, x)
	case int:
		if x >= 0 {
			return encodeCBORUint(0, uint64(x))
		}
		return encodeCBORUint(1, uint64(-1-x))
	case int64:
		if x >= 0 {
			return encodeCBORUint(0, uint64(x))
		}
		return encodeCBORUint(1, uint64(-1-x))
	case []byte:
		return append(encodeCBORUint(2, uint64(len(x))), x...)
	case string:
		return append(encodeCBORUint(3, uint64(len(x))), []byte(x)...)
	case []any:
		out := encodeCBORUint(4, uint64(len(x)))
		for _, item := range x {
			out = append(out, encodeCBOR(item)...)
		}
		return out
	case cborMap:
		out := encodeCBORUint(5, uint64(len(x)))
		for _, p := range x {
			out = append(out, encodeCBOR(p.key)...)
			out = append(out, encodeCBOR(p.value)...)
		}
		return out
	default:
		panic("unsupported test CBOR type")
	}
}

type testPKI struct {
	rootCert         *x509.Certificate
	rootPool         *x509.CertPool
	intermediateCert *x509.Certificate
	intermediateKey  *ecdsa.PrivateKey
	now              time.Time
}

func newTestPKI(t *testing.T) *testPKI {
	t.Helper()
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	rootKey, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	rootTmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "Test App Attestation Root CA"},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	rootDER, err := x509.CreateCertificate(rand.Reader, rootTmpl, rootTmpl, &rootKey.PublicKey, rootKey)
	if err != nil {
		t.Fatal(err)
	}
	rootCert, err := x509.ParseCertificate(rootDER)
	if err != nil {
		t.Fatal(err)
	}

	interKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	interTmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(2),
		Subject:               pkix.Name{CommonName: "Test App Attestation Intermediate CA"},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	interDER, err := x509.CreateCertificate(rand.Reader, interTmpl, rootCert, &interKey.PublicKey, rootKey)
	if err != nil {
		t.Fatal(err)
	}
	interCert, err := x509.ParseCertificate(interDER)
	if err != nil {
		t.Fatal(err)
	}

	pool := x509.NewCertPool()
	pool.AddCert(rootCert)
	return &testPKI{
		rootCert:         rootCert,
		rootPool:         pool,
		intermediateCert: interCert,
		intermediateKey:  interKey,
		now:              now,
	}
}

type attestationFixture struct {
	key         *ecdsa.PrivateKey
	keyID       string
	appID       string
	challenge   [32]byte
	attestation []byte
	receipt     []byte
}

func (p *testPKI) makeAttestation(t *testing.T, appID string, aaguid []byte, counter uint32, mutate func(cfg *fixtureConfig)) *attestationFixture {
	t.Helper()
	credKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ecdhPub, err := credKey.PublicKey.ECDH()
	if err != nil {
		t.Fatal(err)
	}
	uncompressed := ecdhPub.Bytes()
	keyIDBytes := sha256.Sum256(uncompressed)
	keyID := base64.StdEncoding.EncodeToString(keyIDBytes[:])
	challenge := sha256.Sum256([]byte("server-one-time-challenge"))

	cfg := fixtureConfig{
		fmtStr:        "apple-appattest",
		rpID:          appID,
		flags:         authFlagAttestedCred,
		counter:       counter,
		aaguid:        aaguid,
		credID:        keyIDBytes[:],
		coseX:         uncompressed[1:33],
		coseY:         uncompressed[33:65],
		includeCOSE:   true,
		includeNonce:  true,
		receipt:       []byte("cms-receipt-bytes"),
		notBefore:     p.now.Add(-time.Hour),
		notAfter:      p.now.Add(24 * time.Hour),
		includeInterm: true,
	}
	if mutate != nil {
		mutate(&cfg)
	}

	rpHash := sha256.Sum256([]byte(cfg.rpID))
	var authData []byte
	authData = append(authData, rpHash[:]...)
	authData = append(authData, cfg.flags)
	authData = binary.BigEndian.AppendUint32(authData, cfg.counter)
	authData = append(authData, cfg.aaguid...)
	authData = binary.BigEndian.AppendUint16(authData, uint16(len(cfg.credID)))
	authData = append(authData, cfg.credID...)
	if cfg.includeCOSE {
		coseKey := encodeCBOR(cborMap{
			{key: int64(1), value: int64(2)},  // kty: EC2
			{key: int64(3), value: int64(-7)}, // alg: ES256
			{key: int64(-1), value: int64(1)}, // crv: P-256
			{key: int64(-2), value: cfg.coseX},
			{key: int64(-3), value: cfg.coseY},
		})
		authData = append(authData, coseKey...)
	}

	nonce := computeNonce(authData, challenge[:])
	if cfg.overrideNonce != nil {
		copy(nonce[:], cfg.overrideNonce)
	}

	var exts []pkix.Extension
	if cfg.includeNonce {
		octet, err := asn1.Marshal(nonce[:])
		if err != nil {
			t.Fatal(err)
		}
		tagged, err := asn1.Marshal(asn1.RawValue{
			Class:      asn1.ClassContextSpecific,
			Tag:        1,
			IsCompound: true,
			Bytes:      octet,
		})
		if err != nil {
			t.Fatal(err)
		}
		seq, err := asn1.Marshal(asn1.RawValue{
			Class:      asn1.ClassUniversal,
			Tag:        asn1.TagSequence,
			IsCompound: true,
			Bytes:      tagged,
		})
		if err != nil {
			t.Fatal(err)
		}
		exts = append(exts, pkix.Extension{Id: oidAppleNonce, Value: seq})
	}

	leafTmpl := &x509.Certificate{
		SerialNumber:    big.NewInt(3),
		Subject:         pkix.Name{CommonName: "App Attest Credential"},
		NotBefore:       cfg.notBefore,
		NotAfter:        cfg.notAfter,
		KeyUsage:        x509.KeyUsageDigitalSignature,
		ExtraExtensions: exts,
	}
	signerCert := p.intermediateCert
	signerKey := p.intermediateKey
	if cfg.selfSignedLeaf {
		signerCert = leafTmpl
		signerKey = credKey
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, leafTmpl, signerCert, &credKey.PublicKey, signerKey)
	if err != nil {
		t.Fatal(err)
	}

	x5c := []any{leafDER}
	if cfg.includeInterm {
		x5c = append(x5c, p.intermediateCert.Raw)
	}

	obj := encodeCBOR(cborMap{
		{key: "fmt", value: cfg.fmtStr},
		{key: "attStmt", value: cborMap{
			{key: "x5c", value: x5c},
			{key: "receipt", value: cfg.receipt},
		}},
		{key: "authData", value: authData},
	})

	return &attestationFixture{
		key:         credKey,
		keyID:       keyID,
		appID:       appID,
		challenge:   challenge,
		attestation: obj,
		receipt:     cfg.receipt,
	}
}

type fixtureConfig struct {
	fmtStr         string
	rpID           string
	flags          byte
	counter        uint32
	aaguid         []byte
	credID         []byte
	coseX          []byte
	coseY          []byte
	includeCOSE    bool
	includeNonce   bool
	overrideNonce  []byte
	receipt        []byte
	notBefore      time.Time
	notAfter       time.Time
	includeInterm  bool
	selfSignedLeaf bool
}

func makeAssertion(t *testing.T, key *ecdsa.PrivateKey, appID string, counter uint32, clientDataHash []byte) []byte {
	t.Helper()
	rpHash := sha256.Sum256([]byte(appID))
	var authData []byte
	authData = append(authData, rpHash[:]...)
	authData = append(authData, 0x00)
	authData = binary.BigEndian.AppendUint32(authData, counter)

	nonce := computeNonce(authData, clientDataHash)
	digest := sha256.Sum256(nonce[:])
	sig, err := ecdsa.SignASN1(rand.Reader, key, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	return encodeCBOR(cborMap{
		{key: "signature", value: sig},
		{key: "authenticatorData", value: authData},
	})
}

func TestAppleRootCertificate(t *testing.T) {
	cert := AppleRootCertificate()
	if cert == nil {
		t.Fatal("AppleRootCertificate returned nil")
	}
	if cert.Subject.CommonName != "Apple App Attestation Root CA" {
		t.Fatalf("CN = %q, want Apple App Attestation Root CA", cert.Subject.CommonName)
	}
	sum := sha256.Sum256(cert.Raw)
	got := hex.EncodeToString(sum[:])
	const want = "1cb9823ba28ba6ad2d33a006941de2ae4f513ef1d4e831b9f7e0fa7b6242c932"
	if got != want {
		t.Fatalf("Apple root SHA-256 = %s, want %s", got, want)
	}
	if AppleRootCertPool() == nil {
		t.Fatal("AppleRootCertPool returned nil")
	}
}

func TestVerifyAttestationAndAssertionLifecycle(t *testing.T) {
	pki := newTestPKI(t)
	const appID = "ABCDE12345.dev.nsgo.example"
	fix := pki.makeAttestation(t, appID, aaguidProduction, 0, nil)

	att, err := VerifyAttestation(fix.attestation, fix.keyID, fix.challenge[:], appID, &Options{
		Environment: Production,
		Roots:       pki.rootPool,
		Now:         pki.now,
	})
	if err != nil {
		t.Fatalf("VerifyAttestation failed: %v", err)
	}
	if att.Environment != Production {
		t.Fatalf("Environment = %v, want Production", att.Environment)
	}
	if att.Counter != 0 {
		t.Fatalf("Counter = %d, want 0", att.Counter)
	}
	if !bytes.Equal(att.Receipt, fix.receipt) {
		t.Fatalf("Receipt = %q, want %q", att.Receipt, fix.receipt)
	}
	if !att.PublicKey.Equal(&fix.key.PublicKey) {
		t.Fatal("returned PublicKey does not match credential key")
	}

	// Verify sequential assertions with strictly increasing counters.
	counter := att.Counter
	req1 := sha256.Sum256([]byte(`{"score":1000,"nonce":"n1"}`))
	as1 := makeAssertion(t, fix.key, appID, 1, req1[:])
	res1, err := VerifyAssertion(as1, req1[:], att.PublicKey, appID, counter)
	if err != nil {
		t.Fatalf("VerifyAssertion #1 failed: %v", err)
	}
	if res1.Counter != 1 {
		t.Fatalf("Counter = %d, want 1", res1.Counter)
	}
	counter = res1.Counter

	// Replaying the exact assertion (same counter == 1) must be refused.
	if _, err := VerifyAssertion(as1, req1[:], att.PublicKey, appID, counter); !errors.Is(err, ErrCounterReused) {
		t.Fatalf("replayed assertion err = %v, want ErrCounterReused", err)
	}

	// Advancing counter to 5 succeeds, then a lower counter (4) is refused.
	req2 := sha256.Sum256([]byte(`{"score":2000,"nonce":"n2"}`))
	as5 := makeAssertion(t, fix.key, appID, 5, req2[:])
	res5, err := VerifyAssertion(as5, req2[:], att.PublicKey, appID, counter)
	if err != nil {
		t.Fatalf("VerifyAssertion #5 failed: %v", err)
	}
	if res5.Counter != 5 {
		t.Fatalf("Counter = %d, want 5", res5.Counter)
	}
	counter = res5.Counter

	as4 := makeAssertion(t, fix.key, appID, 4, req2[:])
	if _, err := VerifyAssertion(as4, req2[:], att.PublicKey, appID, counter); !errors.Is(err, ErrCounterReused) {
		t.Fatalf("decreasing counter err = %v, want ErrCounterReused", err)
	}
}

func TestVerifyAttestationEnvironments(t *testing.T) {
	pki := newTestPKI(t)
	const appID = "ABCDE12345.dev.nsgo.example"
	devFix := pki.makeAttestation(t, appID, aaguidDevelopment, 0, nil)

	// Default Production rejects development AAGUID.
	if _, err := VerifyAttestation(devFix.attestation, devFix.keyID, devFix.challenge[:], appID, &Options{
		Roots: pki.rootPool,
		Now:   pki.now,
	}); !errors.Is(err, ErrEnvironmentMismatch) {
		t.Fatalf("dev attestation with Production opts err = %v, want ErrEnvironmentMismatch", err)
	}

	// Explicit Development accepts it.
	att, err := VerifyAttestation(devFix.attestation, devFix.keyID, devFix.challenge[:], appID, &Options{
		Environment: Development,
		Roots:       pki.rootPool,
		Now:         pki.now,
	})
	if err != nil {
		t.Fatalf("Development opts failed: %v", err)
	}
	if att.Environment != Development {
		t.Fatalf("Environment = %v, want Development", att.Environment)
	}

	// AnyEnvironment accepts both Development and Production.
	if _, err := VerifyAttestation(devFix.attestation, devFix.keyID, devFix.challenge[:], appID, &Options{
		Environment: AnyEnvironment,
		Roots:       pki.rootPool,
		Now:         pki.now,
	}); err != nil {
		t.Fatalf("AnyEnvironment failed on dev attestation: %v", err)
	}

	// Unknown AAGUID is rejected even under AnyEnvironment.
	badAAGUID := pki.makeAttestation(t, appID, []byte("unknown-aaguid!!"), 0, nil)
	if _, err := VerifyAttestation(badAAGUID.attestation, badAAGUID.keyID, badAAGUID.challenge[:], appID, &Options{
		Environment: AnyEnvironment,
		Roots:       pki.rootPool,
		Now:         pki.now,
	}); !errors.Is(err, ErrEnvironmentMismatch) {
		t.Fatalf("unknown AAGUID err = %v, want ErrEnvironmentMismatch", err)
	}
}

func TestVerifyAttestationRejections(t *testing.T) {
	pki := newTestPKI(t)
	const appID = "ABCDE12345.dev.nsgo.example"
	opts := &Options{Environment: Production, Roots: pki.rootPool, Now: pki.now}

	t.Run("wrong format", func(t *testing.T) {
		fix := pki.makeAttestation(t, appID, aaguidProduction, 0, func(c *fixtureConfig) { c.fmtStr = "packed" })
		if _, err := VerifyAttestation(fix.attestation, fix.keyID, fix.challenge[:], appID, opts); !errors.Is(err, ErrInvalidFormat) {
			t.Fatalf("err = %v, want ErrInvalidFormat", err)
		}
	})

	t.Run("untrusted root", func(t *testing.T) {
		fix := pki.makeAttestation(t, appID, aaguidProduction, 0, nil)
		// Default Apple root rejects test PKI chain.
		if _, err := VerifyAttestation(fix.attestation, fix.keyID, fix.challenge[:], appID, &Options{Now: pki.now}); !errors.Is(err, ErrInvalidCertificateChain) {
			t.Fatalf("err = %v, want ErrInvalidCertificateChain", err)
		}
	})

	t.Run("self signed leaf", func(t *testing.T) {
		fix := pki.makeAttestation(t, appID, aaguidProduction, 0, func(c *fixtureConfig) {
			c.selfSignedLeaf = true
			c.includeInterm = false
		})
		if _, err := VerifyAttestation(fix.attestation, fix.keyID, fix.challenge[:], appID, opts); !errors.Is(err, ErrInvalidCertificateChain) {
			t.Fatalf("err = %v, want ErrInvalidCertificateChain", err)
		}
	})

	t.Run("expired leaf cert", func(t *testing.T) {
		fix := pki.makeAttestation(t, appID, aaguidProduction, 0, func(c *fixtureConfig) {
			c.notBefore = pki.now.Add(-48 * time.Hour)
			c.notAfter = pki.now.Add(-24 * time.Hour)
		})
		if _, err := VerifyAttestation(fix.attestation, fix.keyID, fix.challenge[:], appID, opts); !errors.Is(err, ErrInvalidCertificateChain) {
			t.Fatalf("err = %v, want ErrInvalidCertificateChain", err)
		}
	})

	t.Run("missing nonce extension", func(t *testing.T) {
		fix := pki.makeAttestation(t, appID, aaguidProduction, 0, func(c *fixtureConfig) { c.includeNonce = false })
		if _, err := VerifyAttestation(fix.attestation, fix.keyID, fix.challenge[:], appID, opts); !errors.Is(err, ErrNonceMismatch) {
			t.Fatalf("err = %v, want ErrNonceMismatch", err)
		}
	})

	t.Run("wrong nonce extension", func(t *testing.T) {
		bad := make([]byte, 32)
		fix := pki.makeAttestation(t, appID, aaguidProduction, 0, func(c *fixtureConfig) { c.overrideNonce = bad })
		if _, err := VerifyAttestation(fix.attestation, fix.keyID, fix.challenge[:], appID, opts); !errors.Is(err, ErrNonceMismatch) {
			t.Fatalf("err = %v, want ErrNonceMismatch", err)
		}
	})

	t.Run("wrong clientDataHash", func(t *testing.T) {
		fix := pki.makeAttestation(t, appID, aaguidProduction, 0, nil)
		other := sha256.Sum256([]byte("different-challenge"))
		if _, err := VerifyAttestation(fix.attestation, fix.keyID, other[:], appID, opts); !errors.Is(err, ErrNonceMismatch) {
			t.Fatalf("err = %v, want ErrNonceMismatch", err)
		}
	})

	t.Run("wrong keyID", func(t *testing.T) {
		fix := pki.makeAttestation(t, appID, aaguidProduction, 0, nil)
		otherKey := base64.StdEncoding.EncodeToString(make([]byte, 32))
		if _, err := VerifyAttestation(fix.attestation, otherKey, fix.challenge[:], appID, opts); !errors.Is(err, ErrKeyIDMismatch) {
			t.Fatalf("err = %v, want ErrKeyIDMismatch", err)
		}
	})

	t.Run("wrong appID", func(t *testing.T) {
		fix := pki.makeAttestation(t, appID, aaguidProduction, 0, nil)
		if _, err := VerifyAttestation(fix.attestation, fix.keyID, fix.challenge[:], "TEAM.other.app", opts); !errors.Is(err, ErrAppIDMismatch) {
			t.Fatalf("err = %v, want ErrAppIDMismatch", err)
		}
	})

	t.Run("non-zero counter", func(t *testing.T) {
		fix := pki.makeAttestation(t, appID, aaguidProduction, 1, nil)
		if _, err := VerifyAttestation(fix.attestation, fix.keyID, fix.challenge[:], appID, opts); !errors.Is(err, ErrInvalidCounter) {
			t.Fatalf("err = %v, want ErrInvalidCounter", err)
		}
	})

	t.Run("COSE public key mismatch", func(t *testing.T) {
		fix := pki.makeAttestation(t, appID, aaguidProduction, 0, func(c *fixtureConfig) {
			c.coseX = bytes.Repeat([]byte{0xaa}, 32)
		})
		if _, err := VerifyAttestation(fix.attestation, fix.keyID, fix.challenge[:], appID, opts); !errors.Is(err, ErrKeyIDMismatch) {
			t.Fatalf("err = %v, want ErrKeyIDMismatch", err)
		}
	})
}

func TestVerifyAssertionRejections(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	otherKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	const appID = "ABCDE12345.dev.nsgo.example"
	reqHash := sha256.Sum256([]byte("payload"))
	otherHash := sha256.Sum256([]byte("tampered"))

	as := makeAssertion(t, key, appID, 1, reqHash[:])

	if _, err := VerifyAssertion(as, otherHash[:], &key.PublicKey, appID, 0); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("wrong clientDataHash err = %v, want ErrInvalidSignature", err)
	}
	if _, err := VerifyAssertion(as, reqHash[:], &otherKey.PublicKey, appID, 0); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("wrong publicKey err = %v, want ErrInvalidSignature", err)
	}
	if _, err := VerifyAssertion(as, reqHash[:], &key.PublicKey, "TEAM.other.app", 0); !errors.Is(err, ErrAppIDMismatch) {
		t.Fatalf("wrong appID err = %v, want ErrAppIDMismatch", err)
	}
	if _, err := VerifyAssertion(as, reqHash[:16], &key.PublicKey, appID, 0); !errors.Is(err, ErrInvalidAssertion) {
		t.Fatalf("short hash err = %v, want ErrInvalidAssertion", err)
	}
	if _, err := VerifyAssertion(as, reqHash[:], nil, appID, 0); !errors.Is(err, ErrInvalidAssertion) {
		t.Fatalf("nil pubkey err = %v, want ErrInvalidAssertion", err)
	}
}

func TestCBORDecoderEdgeCases(t *testing.T) {
	// Duplicate map keys must be rejected.
	dupMap := encodeCBOR(cborMap{
		{key: "a", value: int64(1)},
		{key: "a", value: int64(2)},
	})
	if _, err := decodeCBOR(dupMap); err == nil {
		t.Fatal("duplicate map keys should fail")
	}

	// Trailing bytes must be rejected by decodeCBOR.
	withTrailing := append(encodeCBOR("ok"), 0x00)
	if _, err := decodeCBOR(withTrailing); err == nil {
		t.Fatal("trailing bytes should fail")
	}

	// Length exceeding remaining input must not allocate or panic.
	hugeLen := []byte{0x5b, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
	if _, err := decodeCBOR(hugeLen); err == nil {
		t.Fatal("overflow byte string length should fail")
	}

	// Excessive nesting depth must be rejected.
	deep := bytes.Repeat([]byte{0x81}, maxCBORDepth+4)
	deep = append(deep, 0x00)
	if _, err := decodeCBOR(deep); err == nil {
		t.Fatal("excessive nesting depth should fail")
	}

	// Invalid UTF-8 text string must be rejected.
	badUTF8 := []byte{0x62, 0xff, 0xfe}
	if _, err := decodeCBOR(badUTF8); err == nil {
		t.Fatal("invalid UTF-8 text string should fail")
	}

	// Indefinite-length byte string decodes cleanly.
	indef := []byte{0x5f, 0x42, 'h', 'i', 0x41, '!', 0xff}
	val, err := decodeCBOR(indef)
	if err != nil {
		t.Fatalf("indefinite byte string failed: %v", err)
	}
	if got, ok := val.([]byte); !ok || string(got) != "hi!" {
		t.Fatalf("indefinite byte string = %#v, want []byte(\"hi!\")", val)
	}
}
