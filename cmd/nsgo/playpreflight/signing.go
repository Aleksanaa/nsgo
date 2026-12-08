package playpreflight

import (
	"bytes"
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"errors"
	"fmt"
	"math/big"
	"strings"
)

var oidSignedData = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 2}

// ParsePKCS7Certificate extracts the signer X.509 certificate from a DER-encoded
// PKCS #7 SignedData block (such as META-INF/*.RSA, *.DSA, or *.EC in a JAR/AAB).
func ParsePKCS7Certificate(der []byte) (*x509.Certificate, error) {
	var ci struct {
		Type    asn1.ObjectIdentifier
		Content asn1.RawValue `asn1:"explicit,tag:0"`
	}
	if _, err := asn1.Unmarshal(der, &ci); err != nil {
		return nil, fmt.Errorf("parse PKCS #7 content info: %w", err)
	}
	if !ci.Type.Equal(oidSignedData) {
		return nil, fmt.Errorf("PKCS #7 content type %s is not SignedData", ci.Type)
	}
	var seq asn1.RawValue
	if _, err := asn1.Unmarshal(ci.Content.Bytes, &seq); err != nil {
		return nil, fmt.Errorf("parse PKCS #7 SignedData: %w", err)
	}
	if seq.Class != asn1.ClassUniversal || seq.Tag != asn1.TagSequence {
		return nil, errors.New("PKCS #7 SignedData is not a SEQUENCE")
	}

	// SignedData ::= SEQUENCE {
	//   version CMSVersion,
	//   digestAlgorithms DigestAlgorithmIdentifiers,
	//   encapContentInfo EncapsulatedContentInfo,
	//   certificates [0] IMPLICIT CertificateSet OPTIONAL,
	//   crls [1] IMPLICIT RevocationInfoChoices OPTIONAL,
	//   signerInfos SignerInfos
	// }
	rest := seq.Bytes
	var certs []*x509.Certificate
	var signerIssuer []byte
	var signerSerial *big.Int

	for fieldIdx := 0; len(rest) > 0; fieldIdx++ {
		var raw asn1.RawValue
		var err error
		rest, err = asn1.Unmarshal(rest, &raw)
		if err != nil {
			return nil, fmt.Errorf("parse PKCS #7 SignedData field: %w", err)
		}
		if fieldIdx < 3 {
			continue
		}
		switch {
		case raw.Class == asn1.ClassContextSpecific && raw.Tag == 0:
			certBytes := raw.Bytes
			for len(certBytes) > 0 {
				var certRaw asn1.RawValue
				certBytes, err = asn1.Unmarshal(certBytes, &certRaw)
				if err != nil {
					return nil, fmt.Errorf("parse PKCS #7 certificate entry: %w", err)
				}
				cert, err := x509.ParseCertificate(certRaw.FullBytes)
				if err != nil {
					return nil, fmt.Errorf("parse X.509 certificate: %w", err)
				}
				certs = append(certs, cert)
			}
		case raw.Class == asn1.ClassUniversal && raw.Tag == asn1.TagSet:
			// SignerInfos SET OF SignerInfo; read first SignerInfo's IssuerAndSerialNumber if present.
			if len(raw.Bytes) > 0 {
				var si struct {
					Version int
					SID     struct {
						Issuer asn1.RawValue
						Serial *big.Int
					}
				}
				if _, err := asn1.Unmarshal(raw.Bytes, &si); err == nil {
					signerIssuer = si.SID.Issuer.FullBytes
					signerSerial = si.SID.Serial
				}
			}
		}
	}

	if len(certs) == 0 {
		return nil, errors.New("PKCS #7 SignedData contains no certificates")
	}
	if len(signerIssuer) > 0 && signerSerial != nil {
		for _, c := range certs {
			if bytes.Equal(c.RawIssuer, signerIssuer) && c.SerialNumber.Cmp(signerSerial) == 0 {
				return c, nil
			}
		}
	}
	return certs[0], nil
}

// CertFingerprintSHA256 returns the uppercase colon-separated SHA-256 fingerprint of cert.
func CertFingerprintSHA256(cert *x509.Certificate) string {
	sum := sha256.Sum256(cert.Raw)
	var b strings.Builder
	b.Grow(sha256.Size*3 - 1)
	const hexDigits = "0123456789ABCDEF"
	for i, v := range sum {
		if i > 0 {
			b.WriteByte(':')
		}
		b.WriteByte(hexDigits[v>>4])
		b.WriteByte(hexDigits[v&0x0f])
	}
	return b.String()
}

// NormalizeFingerprint strips colons and whitespace and uppercases a certificate fingerprint.
func NormalizeFingerprint(fp string) string {
	var b strings.Builder
	for i := range len(fp) {
		c := fp[i]
		if c == ':' || c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			continue
		}
		if c >= 'a' && c <= 'f' {
			c -= 'a' - 'A'
		}
		b.WriteByte(c)
	}
	return b.String()
}
