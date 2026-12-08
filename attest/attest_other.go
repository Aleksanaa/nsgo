//go:build (!darwin || nsgowatch) && !android

package attest

func platformAppleSupported() bool {
	return false
}

func platformSupported() bool {
	return false
}

func platformGenerateKey(done func(string, error)) {
	done("", ErrUnsupported)
}

func platformAttestKey(_ string, _ []byte, done func([]byte, error)) {
	done(nil, ErrUnsupported)
}

func platformAssert(_ string, _ []byte, done func([]byte, error)) {
	done(nil, ErrUnsupported)
}

func platformDeviceToken(done func([]byte, error)) {
	done(nil, ErrUnsupported)
}

func platformIntegrityToken(_ string, done func(string, error)) {
	done("", ErrUnsupported)
}
