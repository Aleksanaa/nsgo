package appattest

import (
	"crypto/x509"
	"encoding/pem"
	"sync"
)

// appleAppAttestRootPEM is Apple's published App Attestation Root CA
// certificate (https://www.apple.com/certificateauthority/Apple_App_Attestation_Root_CA.pem).
//
//	Subject: CN=Apple App Attestation Root CA, O=Apple Inc., ST=California
//	Serial:  0BF3BE0EF1CDD2E0FB8C6E721F621798
//	SHA-256: 1C:B9:82:3B:A2:8B:A6:AD:2D:33:A0:06:94:1D:E2:AE:4F:51:3E:F1:D4:E8:31:B9:F7:E0:FA:7B:62:42:C9:32
const appleAppAttestRootPEM = `-----BEGIN CERTIFICATE-----
MIICITCCAaegAwIBAgIQC/O+DvHN0uD7jG5yH2IXmDAKBggqhkjOPQQDAzBSMSYw
JAYDVQQDDB1BcHBsZSBBcHAgQXR0ZXN0YXRpb24gUm9vdCBDQTETMBEGA1UECgwK
QXBwbGUgSW5jLjETMBEGA1UECAwKQ2FsaWZvcm5pYTAeFw0yMDAzMTgxODMyNTNa
Fw00NTAzMTUwMDAwMDBaMFIxJjAkBgNVBAMMHUFwcGxlIEFwcCBBdHRlc3RhdGlv
biBSb290IENBMRMwEQYDVQQKDApBcHBsZSBJbmMuMRMwEQYDVQQIDApDYWxpZm9y
bmlhMHYwEAYHKoZIzj0CAQYFK4EEACIDYgAERTHhmLW07ATaFQIEVwTtT4dyctdh
NbJhFs/Ii2FdCgAHGbpphY3+d8qjuDngIN3WVhQUBHAoMeQ/cLiP1sOUtgjqK9au
Yen1mMEvRq9Sk3Jm5X8U62H+xTD3FE9TgS41o0IwQDAPBgNVHRMBAf8EBTADAQH/
MB0GA1UdDgQWBBSskRBTM72+aEH/pwyp5frq5eWKoTAOBgNVHQ8BAf8EBAMCAQYw
CgYIKoZIzj0EAwMDaAAwZQIwQgFGnByvsiVbpTKwSga0kP0e8EeDS4+sQmTvb7vn
53O5+FRXgeLhpJ06ysC5PrOyAjEAp5U4xDgEgllF7En3VcE3iexZZtKeYnpqtijV
oyFraWVIyd/dganmrduC1bmTBGwD
-----END CERTIFICATE-----`

var parsedAppleRoot = sync.OnceValue(func() *x509.Certificate {
	block, _ := pem.Decode([]byte(appleAppAttestRootPEM))
	if block == nil {
		panic("appattest: failed to decode embedded Apple App Attestation Root CA PEM")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		panic("appattest: failed to parse embedded Apple App Attestation Root CA: " + err.Error())
	}
	return cert
})

// AppleRootCertificate returns Apple's embedded App Attestation Root CA certificate.
func AppleRootCertificate() *x509.Certificate {
	return parsedAppleRoot()
}

// AppleRootCertPool returns a new x509.CertPool containing Apple's embedded
// App Attestation Root CA certificate.
func AppleRootCertPool() *x509.CertPool {
	pool := x509.NewCertPool()
	pool.AddCert(parsedAppleRoot())
	return pool
}
