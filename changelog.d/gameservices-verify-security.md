### Breaking

- Require non-empty `BundleIDs` and enforce X.509 certificate chain verification by default in `verify.GameCenterVerifier` (#3865): set `BundleIDs` to your app's bundle identifiers and, in tests using self-signed or private-CA certificates, pass the test CA in `Roots`:

  ```go
  v := &verify.GameCenterVerifier{
  	BundleIDs: []string{"com.example.mygame"},
  	Roots:     testRoots, // omit in production to verify against the embedded Game Center roots
  }
  ```

### Security

- Fail closed on empty or blank `BundleIDs`, verify signing certificates against embedded Game Center trust roots (`GameCenterRootCertPool` / `GameCenterIntermediateCertPool`) and Apple Inc. subject organization by default in both `Verify` and `VerifyWithCertificate`, and narrow `ValidateApplePublicKeyURL` to `*.gc.apple.com` (#3865).
