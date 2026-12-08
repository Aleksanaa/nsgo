// Package appattest verifies Apple App Attest attestation objects and
// per-request assertions in pure Go using only the standard library.
//
// Servers import this package directly without pulling in NSGo's UI engine or
// platform bindings. On initial key registration, call VerifyAttestation and
// persist the returned PublicKey alongside Counter (0) for that key ID. On
// each subsequent request, call VerifyAssertion with the persisted PublicKey
// and last accepted Counter, and persist the new Counter on success to prevent
// replay attacks.
//
// Android Play Integrity tokens are decoded on Google's Play Integrity server
// API rather than locally.
package appattest

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"encoding/asn1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"time"
)

// Sentinel errors returned by VerifyAttestation and VerifyAssertion.
var (
	// ErrInvalidAttestation reports a structurally invalid attestation object or arguments.
	ErrInvalidAttestation = errors.New("appattest: invalid attestation")
	// ErrInvalidAssertion reports a structurally invalid assertion object or arguments.
	ErrInvalidAssertion = errors.New("appattest: invalid assertion")
	// ErrInvalidFormat reports an attestation whose CBOR "fmt" field is not "apple-appattest".
	ErrInvalidFormat = errors.New("appattest: unsupported attestation format")
	// ErrInvalidCertificateChain reports an attestation whose x5c chain fails to verify to the trusted root CA.
	ErrInvalidCertificateChain = errors.New("appattest: certificate chain verification failed")
	// ErrNonceMismatch reports that the credential certificate's 1.2.840.113635.100.8.2 extension does not match SHA-256(authData || clientDataHash).
	ErrNonceMismatch = errors.New("appattest: certificate nonce does not match expected hash")
	// ErrKeyIDMismatch reports that the credential certificate public key or authenticator data credential ID does not match keyID.
	ErrKeyIDMismatch = errors.New("appattest: key ID does not match credential public key")
	// ErrAppIDMismatch reports that the authenticator data's RP ID hash does not match SHA-256(appID).
	ErrAppIDMismatch = errors.New("appattest: app ID hash mismatch")
	// ErrEnvironmentMismatch reports that the attestation AAGUID does not match the expected App Attest environment.
	ErrEnvironmentMismatch = errors.New("appattest: attestation environment mismatch")
	// ErrInvalidCounter reports an attestation with a non-zero initial sign counter.
	ErrInvalidCounter = errors.New("appattest: attestation counter must be zero")
	// ErrCounterReused reports an assertion whose sign counter did not strictly increase past previousCounter.
	ErrCounterReused = errors.New("appattest: assertion counter was reused or did not increase")
	// ErrInvalidSignature reports an assertion whose ECDSA-SHA256 signature failed to verify.
	ErrInvalidSignature = errors.New("appattest: assertion signature verification failed")
)

// Environment names the Apple App Attest environment recorded in an
// attestation's 16-byte AAGUID.
type Environment uint8

const (
	// Production matches Apple's production App Attest AAGUID
	// ("appattest\x00\x00\x00\x00\x00\x00\x00").
	Production Environment = iota
	// Development matches Apple's development App Attest AAGUID
	// ("appattestdevelop").
	Development
	// AnyEnvironment accepts either Production or Development AAGUIDs.
	AnyEnvironment
)

// String returns "production", "development" or "any".
func (e Environment) String() string {
	switch e {
	case Development:
		return "development"
	case AnyEnvironment:
		return "any"
	default:
		return "production"
	}
}

var (
	aaguidProduction  = []byte{'a', 'p', 'p', 'a', 't', 't', 'e', 's', 't', 0, 0, 0, 0, 0, 0, 0}
	aaguidDevelopment = []byte("appattestdevelop")
	oidAppleNonce     = asn1.ObjectIdentifier{1, 2, 840, 113635, 100, 8, 2}
)

const (
	authDataMinLen          = 37 // 32 rpIdHash + 1 flags + 4 signCount
	authDataAttestedMinLen  = 55 // 37 + 16 aaguid + 2 credIdLen
	authFlagAttestedCred    = 1 << 6
	authFlagExtensionData   = 1 << 7
	attestationFormatString = "apple-appattest"
)

// Options configures VerifyAttestation. A nil or zero Options verifies against
// Apple's embedded App Attestation Root CA, requires the Production
// environment, and validates certificate lifetimes at time.Now().
type Options struct {
	// Environment selects which App Attest AAGUID to accept. The zero value is Production.
	Environment Environment
	// Roots overrides Apple's embedded App Attestation Root CA when non-nil (for tests).
	Roots *x509.CertPool
	// Now overrides time.Now() when non-zero for certificate chain validation.
	Now time.Time
}

// Attestation holds the verified output of VerifyAttestation. Store PublicKey
// and Counter (initially 0) keyed by keyID for subsequent VerifyAssertion calls.
type Attestation struct {
	PublicKey   *ecdsa.PublicKey
	Receipt     []byte
	Environment Environment
	Counter     uint32
}

// Assertion holds the verified output of VerifyAssertion. Persist Counter on
// the server and pass it as previousCounter to the next VerifyAssertion call.
type Assertion struct {
	Counter uint32
}

// VerifyAttestation validates an Apple App Attest attestation object returned
// by attest.AttestKey (DCAppAttestService.attestKey:clientDataHash:completionHandler:).
//
// Parameters:
//   - attestation: raw CBOR attestation bytes from the client.
//   - keyID: standard base64-encoded key identifier from attest.GenerateKey.
//   - clientDataHash: 32-byte SHA-256 hash of the server-issued one-time challenge.
//   - appID: Apple App ID in "<TeamID>.<BundleID>" form.
//   - opts: optional verification settings; nil uses production defaults and Apple's Root CA.
func VerifyAttestation(attestation []byte, keyID string, clientDataHash []byte, appID string, opts *Options) (*Attestation, error) {
	if len(attestation) == 0 {
		return nil, fmt.Errorf("%w: empty attestation object", ErrInvalidAttestation)
	}
	if len(clientDataHash) != sha256.Size {
		return nil, fmt.Errorf("%w: clientDataHash must be %d bytes, got %d", ErrInvalidAttestation, sha256.Size, len(clientDataHash))
	}
	if appID == "" {
		return nil, fmt.Errorf("%w: appID must not be empty", ErrInvalidAttestation)
	}
	keyIDBytes, err := base64.StdEncoding.DecodeString(keyID)
	if err != nil || len(keyIDBytes) != sha256.Size {
		return nil, fmt.Errorf("%w: keyID must be base64 encoding of a 32-byte hash", ErrInvalidAttestation)
	}

	var cfg Options
	if opts != nil {
		cfg = *opts
	}
	roots := cfg.Roots
	if roots == nil {
		roots = AppleRootCertPool()
	}
	now := cfg.Now
	if now.IsZero() {
		now = time.Now()
	}

	// 1. Decode top-level CBOR map: {"fmt", "attStmt", "authData"}.
	topVal, err := decodeCBOR(attestation)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidAttestation, err)
	}
	top, ok := topVal.(cborMap)
	if !ok {
		return nil, fmt.Errorf("%w: top-level CBOR value is not a map", ErrInvalidAttestation)
	}

	fmtVal, ok := top.getString("fmt")
	if !ok {
		return nil, fmt.Errorf("%w: missing fmt", ErrInvalidFormat)
	}
	fmtStr, ok := fmtVal.(string)
	if !ok || fmtStr != attestationFormatString {
		return nil, fmt.Errorf("%w: got %v, want %q", ErrInvalidFormat, fmtVal, attestationFormatString)
	}

	authDataVal, ok := top.getString("authData")
	if !ok {
		return nil, fmt.Errorf("%w: missing authData", ErrInvalidAttestation)
	}
	authData, ok := authDataVal.([]byte)
	if !ok {
		return nil, fmt.Errorf("%w: authData is not a byte string", ErrInvalidAttestation)
	}

	attStmtVal, ok := top.getString("attStmt")
	if !ok {
		return nil, fmt.Errorf("%w: missing attStmt", ErrInvalidAttestation)
	}
	attStmt, ok := attStmtVal.(cborMap)
	if !ok {
		return nil, fmt.Errorf("%w: attStmt is not a map", ErrInvalidAttestation)
	}

	x5cVal, ok := attStmt.getString("x5c")
	if !ok {
		return nil, fmt.Errorf("%w: missing attStmt.x5c", ErrInvalidAttestation)
	}
	x5cSlice, ok := x5cVal.([]any)
	if !ok || len(x5cSlice) == 0 {
		return nil, fmt.Errorf("%w: attStmt.x5c must be a non-empty array", ErrInvalidAttestation)
	}

	var receipt []byte
	if receiptVal, exists := attStmt.getString("receipt"); exists {
		r, ok := receiptVal.([]byte)
		if !ok {
			return nil, fmt.Errorf("%w: attStmt.receipt is not a byte string", ErrInvalidAttestation)
		}
		receipt = bytes.Clone(r)
	}

	// 2. Verify X.509 certificate chain to Apple's App Attestation Root CA.
	certs := make([]*x509.Certificate, 0, len(x5cSlice))
	for i, item := range x5cSlice {
		der, ok := item.([]byte)
		if !ok || len(der) == 0 {
			return nil, fmt.Errorf("%w: x5c[%d] is not a DER byte string", ErrInvalidCertificateChain, i)
		}
		cert, err := x509.ParseCertificate(der)
		if err != nil {
			return nil, fmt.Errorf("%w: parse x5c[%d]: %v", ErrInvalidCertificateChain, i, err)
		}
		certs = append(certs, cert)
	}
	leaf := certs[0]
	intermediates := x509.NewCertPool()
	for _, ic := range certs[1:] {
		intermediates.AddCert(ic)
	}
	if _, err := leaf.Verify(x509.VerifyOptions{
		Roots:         roots,
		Intermediates: intermediates,
		CurrentTime:   now,
		KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageAny},
	}); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidCertificateChain, err)
	}

	pub, ok := leaf.PublicKey.(*ecdsa.PublicKey)
	if !ok || pub.Curve != elliptic.P256() {
		return nil, fmt.Errorf("%w: credential certificate public key must be ECDSA P-256", ErrInvalidCertificateChain)
	}
	ecdhPub, err := pub.ECDH()
	if err != nil {
		return nil, fmt.Errorf("%w: invalid P-256 public key: %v", ErrInvalidCertificateChain, err)
	}
	uncompressedPub := ecdhPub.Bytes() // 65 bytes: 0x04 || X(32) || Y(32)

	// 3. Verify credential certificate nonce extension (OID 1.2.840.113635.100.8.2).
	expectedNonce := computeNonce(authData, clientDataHash)
	certNonce, err := extractAppleNonceExtension(leaf)
	if err != nil {
		return nil, err
	}
	if subtle.ConstantTimeCompare(certNonce, expectedNonce[:]) != 1 {
		return nil, ErrNonceMismatch
	}

	// 4. Verify SHA-256 of uncompressed public key equals decoded keyID.
	pubHash := sha256.Sum256(uncompressedPub)
	if subtle.ConstantTimeCompare(pubHash[:], keyIDBytes) != 1 {
		return nil, ErrKeyIDMismatch
	}

	// 5. Verify authenticator data: RP ID hash, flags, counter == 0, AAGUID, credential ID, COSE key.
	if len(authData) < authDataAttestedMinLen {
		return nil, fmt.Errorf("%w: authData too short (%d bytes)", ErrInvalidAttestation, len(authData))
	}
	expectedRPID := sha256.Sum256([]byte(appID))
	if subtle.ConstantTimeCompare(authData[0:32], expectedRPID[:]) != 1 {
		return nil, ErrAppIDMismatch
	}
	flags := authData[32]
	if flags&authFlagAttestedCred == 0 {
		return nil, fmt.Errorf("%w: authData missing attested credential data flag", ErrInvalidAttestation)
	}
	counter := binary.BigEndian.Uint32(authData[33:37])
	if counter != 0 {
		return nil, fmt.Errorf("%w: got %d", ErrInvalidCounter, counter)
	}

	aaguid := authData[37:53]
	var env Environment
	switch {
	case bytes.Equal(aaguid, aaguidProduction):
		env = Production
	case bytes.Equal(aaguid, aaguidDevelopment):
		env = Development
	default:
		return nil, fmt.Errorf("%w: unknown AAGUID %x", ErrEnvironmentMismatch, aaguid)
	}
	if cfg.Environment != AnyEnvironment && env != cfg.Environment {
		return nil, fmt.Errorf("%w: got %s, want %s", ErrEnvironmentMismatch, env, cfg.Environment)
	}

	credIDLen := int(binary.BigEndian.Uint16(authData[53:55]))
	if credIDLen != sha256.Size || len(authData) < authDataAttestedMinLen+credIDLen {
		return nil, fmt.Errorf("%w: invalid credential ID length %d", ErrInvalidAttestation, credIDLen)
	}
	credID := authData[55 : 55+credIDLen]
	if subtle.ConstantTimeCompare(credID, keyIDBytes) != 1 {
		return nil, ErrKeyIDMismatch
	}

	// If authData includes the CBOR COSE_Key (standard in Apple App Attest),
	// verify it decodes cleanly and matches the leaf certificate's P-256 key.
	coseTail := authData[55+credIDLen:]
	if len(coseTail) > 0 {
		coseVal, rest, err := decodeOneCBOR(coseTail)
		if err != nil {
			return nil, fmt.Errorf("%w: malformed COSE key in authData: %v", ErrInvalidAttestation, err)
		}
		if err := verifyCOSEP256Key(coseVal, uncompressedPub); err != nil {
			return nil, err
		}
		if flags&authFlagExtensionData == 0 && len(rest) != 0 {
			return nil, fmt.Errorf("%w: unexpected trailing bytes in authData", ErrInvalidAttestation)
		}
	}

	return &Attestation{
		PublicKey:   pub,
		Receipt:     receipt,
		Environment: env,
		Counter:     0,
	}, nil
}

// VerifyAssertion validates an Apple App Attest assertion object returned by
// attest.Assert (DCAppAttestService.generateAssertion:clientDataHash:completionHandler:).
//
// Parameters:
//   - assertion: raw CBOR assertion bytes from the client.
//   - clientDataHash: 32-byte SHA-256 hash of the client request payload.
//   - publicKey: the attested P-256 public key saved from VerifyAttestation.
//   - appID: Apple App ID in "<TeamID>.<BundleID>" form.
//   - previousCounter: the last accepted counter for this key (0 immediately after attestation).
//
// On success, persist the returned Assertion.Counter on the server and pass it
// as previousCounter on the next request so replayed assertions are refused
// with ErrCounterReused.
func VerifyAssertion(assertion []byte, clientDataHash []byte, publicKey *ecdsa.PublicKey, appID string, previousCounter uint32) (*Assertion, error) {
	if len(assertion) == 0 {
		return nil, fmt.Errorf("%w: empty assertion object", ErrInvalidAssertion)
	}
	if len(clientDataHash) != sha256.Size {
		return nil, fmt.Errorf("%w: clientDataHash must be %d bytes, got %d", ErrInvalidAssertion, sha256.Size, len(clientDataHash))
	}
	if publicKey == nil || publicKey.Curve != elliptic.P256() {
		return nil, fmt.Errorf("%w: publicKey must be a non-nil ECDSA P-256 key", ErrInvalidAssertion)
	}
	if appID == "" {
		return nil, fmt.Errorf("%w: appID must not be empty", ErrInvalidAssertion)
	}

	topVal, err := decodeCBOR(assertion)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidAssertion, err)
	}
	top, ok := topVal.(cborMap)
	if !ok {
		return nil, fmt.Errorf("%w: top-level CBOR value is not a map", ErrInvalidAssertion)
	}

	sigVal, ok := top.getString("signature")
	if !ok {
		return nil, fmt.Errorf("%w: missing signature", ErrInvalidAssertion)
	}
	signature, ok := sigVal.([]byte)
	if !ok || len(signature) == 0 {
		return nil, fmt.Errorf("%w: signature is not a non-empty byte string", ErrInvalidAssertion)
	}

	authVal, ok := top.getString("authenticatorData")
	if !ok {
		return nil, fmt.Errorf("%w: missing authenticatorData", ErrInvalidAssertion)
	}
	authData, ok := authVal.([]byte)
	if !ok || len(authData) < authDataMinLen {
		return nil, fmt.Errorf("%w: authenticatorData too short", ErrInvalidAssertion)
	}

	expectedRPID := sha256.Sum256([]byte(appID))
	if subtle.ConstantTimeCompare(authData[0:32], expectedRPID[:]) != 1 {
		return nil, ErrAppIDMismatch
	}

	// Apple's Secure Enclave computes nonce = SHA-256(authenticatorData || clientDataHash)
	// and signs nonce as a message with ECDSA-SHA256 (ecdsaSignatureMessageX962SHA256),
	// so the ECDSA digest verified by ecdsa.VerifyASN1 is SHA-256(nonce).
	nonce := computeNonce(authData, clientDataHash)
	digest := sha256.Sum256(nonce[:])
	if !ecdsa.VerifyASN1(publicKey, digest[:], signature) {
		return nil, ErrInvalidSignature
	}

	counter := binary.BigEndian.Uint32(authData[33:37])
	if counter <= previousCounter {
		return nil, fmt.Errorf("%w: counter %d did not exceed previous counter %d", ErrCounterReused, counter, previousCounter)
	}

	return &Assertion{Counter: counter}, nil
}

func computeNonce(authData, clientDataHash []byte) [sha256.Size]byte {
	h := sha256.New()
	h.Write(authData)
	h.Write(clientDataHash)
	var out [sha256.Size]byte
	h.Sum(out[:0])
	return out
}

// extractAppleNonceExtension extracts the 32-byte nonce from the Apple App
// Attest credential certificate extension OID 1.2.840.113635.100.8.2:
//
//	SEQUENCE {
//	    [1] EXPLICIT OCTET STRING
//	}
func extractAppleNonceExtension(cert *x509.Certificate) ([]byte, error) {
	for _, ext := range cert.Extensions {
		if !ext.Id.Equal(oidAppleNonce) {
			continue
		}
		var seq asn1.RawValue
		rest, err := asn1.Unmarshal(ext.Value, &seq)
		if err != nil || len(rest) != 0 || seq.Class != asn1.ClassUniversal || seq.Tag != asn1.TagSequence || !seq.IsCompound {
			return nil, fmt.Errorf("%w: malformed Apple nonce extension", ErrNonceMismatch)
		}
		inner := seq.Bytes
		for len(inner) > 0 {
			var elem asn1.RawValue
			inner, err = asn1.Unmarshal(inner, &elem)
			if err != nil {
				return nil, fmt.Errorf("%w: malformed Apple nonce extension element", ErrNonceMismatch)
			}
			if elem.Class == asn1.ClassContextSpecific && elem.Tag == 1 && elem.IsCompound {
				var nonce []byte
				rem, err := asn1.Unmarshal(elem.Bytes, &nonce)
				if err != nil || len(rem) != 0 {
					return nil, fmt.Errorf("%w: malformed nonce octet string", ErrNonceMismatch)
				}
				return nonce, nil
			}
		}
		return nil, fmt.Errorf("%w: Apple nonce extension missing tag [1]", ErrNonceMismatch)
	}
	return nil, fmt.Errorf("%w: credential certificate missing extension 1.2.840.113635.100.8.2", ErrNonceMismatch)
}

// verifyCOSEP256Key verifies that val is a CBOR COSE_Key for EC2 / P-256 / ES256
// whose X and Y coordinates match the 65-byte uncompressed public key.
func verifyCOSEP256Key(val any, uncompressedPub []byte) error {
	m, ok := val.(cborMap)
	if !ok {
		return fmt.Errorf("%w: COSE key is not a CBOR map", ErrInvalidAttestation)
	}
	if !cborIntEqual(m, 1, 2) { // kty = EC2 (2)
		return fmt.Errorf("%w: COSE key type must be EC2", ErrInvalidAttestation)
	}
	if !cborIntEqual(m, 3, -7) { // alg = ES256 (-7)
		return fmt.Errorf("%w: COSE key algorithm must be ES256", ErrInvalidAttestation)
	}
	if !cborIntEqual(m, -1, 1) { // crv = P-256 (1)
		return fmt.Errorf("%w: COSE key curve must be P-256", ErrInvalidAttestation)
	}
	xVal, okX := m.getInt(-2)
	yVal, okY := m.getInt(-3)
	xBytes, okXB := xVal.([]byte)
	yBytes, okYB := yVal.([]byte)
	if !okX || !okY || !okXB || !okYB || len(xBytes) != 32 || len(yBytes) != 32 {
		return fmt.Errorf("%w: COSE key missing valid P-256 coordinates", ErrInvalidAttestation)
	}
	if len(uncompressedPub) != 65 ||
		subtle.ConstantTimeCompare(xBytes, uncompressedPub[1:33]) != 1 ||
		subtle.ConstantTimeCompare(yBytes, uncompressedPub[33:65]) != 1 {
		return ErrKeyIDMismatch
	}
	return nil
}

func cborIntEqual(m cborMap, key, want int64) bool {
	v, ok := m.getInt(key)
	if !ok {
		return false
	}
	switch n := v.(type) {
	case int64:
		return n == want
	case uint64:
		return want >= 0 && n == uint64(want)
	default:
		return false
	}
}
