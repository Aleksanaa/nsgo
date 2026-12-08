package apk

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	androidruntime "github.com/nsgo-dev/nsgo/internal/platform/android/runtime"
)

// verifyV2Signature cryptographically checks an APK's v2 Signing Block,
// mirroring AOSP's ApkSignatureSchemeV2Verifier: block structure, content
// digest over the three signed sections, and RSA PKCS#1 v1.5 signature.
func verifyV2Signature(apkData []byte, expectedCert *x509.Certificate) error {
	eocd, err := findEndOfDirectory(apkData)
	if err != nil {
		return err
	}
	cdOffset := int(binary.LittleEndian.Uint32(apkData[eocd+16:]))
	cdSize := int(binary.LittleEndian.Uint32(apkData[eocd+12:]))
	if cdOffset+cdSize != eocd {
		return fmt.Errorf("central directory %d+%d != eocd %d", cdOffset, cdSize, eocd)
	}
	if cdOffset < 32 || string(apkData[cdOffset-16:cdOffset]) != blockMagic {
		return fmt.Errorf("missing APK Signing Block magic")
	}
	footerSize := binary.LittleEndian.Uint64(apkData[cdOffset-24 : cdOffset-16])
	blockStart := cdOffset - int(footerSize) - 8
	if blockStart < 0 {
		return fmt.Errorf("invalid signing block start %d", blockStart)
	}
	headerSize := binary.LittleEndian.Uint64(apkData[blockStart : blockStart+8])
	if headerSize != footerSize {
		return fmt.Errorf("header size %d != footer size %d", headerSize, footerSize)
	}

	rawPairs := apkData[blockStart+8 : cdOffset-24]
	var v2Value []byte
	for off := 0; off < len(rawPairs); {
		pairLen := binary.LittleEndian.Uint64(rawPairs[off : off+8])
		off += 8
		id := binary.LittleEndian.Uint32(rawPairs[off : off+4])
		val := rawPairs[off+4 : off+int(pairLen)]
		off += int(pairLen)
		if id == signingBlockID {
			v2Value = val
		}
	}
	if v2Value == nil {
		return fmt.Errorf("no v2 signature pair")
	}

	readLP := func(b []byte) ([]byte, []byte, error) {
		if len(b) < 4 {
			return nil, nil, fmt.Errorf("truncated length prefix")
		}
		n := int(binary.LittleEndian.Uint32(b[:4]))
		if 4+n > len(b) {
			return nil, nil, fmt.Errorf("length %d out of bounds %d", n, len(b)-4)
		}
		return b[4 : 4+n], b[4+n:], nil
	}

	signers, _, err := readLP(v2Value)
	if err != nil {
		return err
	}
	signer, _, err := readLP(signers)
	if err != nil {
		return err
	}
	signedData, rest, err := readLP(signer)
	if err != nil {
		return err
	}
	sigsSeq, rest, err := readLP(rest)
	if err != nil {
		return err
	}
	pubDER, _, err := readLP(rest)
	if err != nil {
		return err
	}
	pubAny, err := x509.ParsePKIXPublicKey(pubDER)
	if err != nil {
		return err
	}
	rsaPub, ok := pubAny.(*rsa.PublicKey)
	if !ok {
		return fmt.Errorf("public key is not RSA")
	}

	sigEntry, _, err := readLP(sigsSeq)
	if err != nil {
		return err
	}
	sigBytes, _, err := readLP(sigEntry[4:])
	if err != nil {
		return err
	}
	sdHash := sha256.Sum256(signedData)
	if err := rsa.VerifyPKCS1v15(rsaPub, crypto.SHA256, sdHash[:], sigBytes); err != nil {
		return fmt.Errorf("RSA signature verification failed: %w", err)
	}

	digestsSeq, sdRest, err := readLP(signedData)
	if err != nil {
		return err
	}
	digestEntry, _, err := readLP(digestsSeq)
	if err != nil {
		return err
	}
	signedDigest, _, err := readLP(digestEntry[4:])
	if err != nil {
		return err
	}
	certsSeq, _, err := readLP(sdRest)
	if err != nil {
		return err
	}
	certDER, _, err := readLP(certsSeq)
	if err != nil {
		return err
	}
	if expectedCert != nil && !bytes.Equal(certDER, expectedCert.Raw) {
		return fmt.Errorf("certificate mismatch")
	}

	eocdForDigest := append([]byte(nil), apkData[eocd:]...)
	binary.LittleEndian.PutUint32(eocdForDigest[16:], uint32(blockStart))
	gotDigest := contentDigest(apkData[:blockStart], apkData[cdOffset:eocd], eocdForDigest)
	if !bytes.Equal(gotDigest, signedDigest) {
		return fmt.Errorf("content digest mismatch")
	}
	return nil
}

func TestStampChannelPreservesV2SignatureAndIdentity(t *testing.T) {
	key := testAPKKey(t)
	var base bytes.Buffer
	err := Write(&base, androidruntime.Manifest, Manifest{
		Package:     "dev.example.channelgame",
		Label:       "Channel Game",
		VersionName: "2.3.4",
		VersionCode: 20304,
		MinSDK:      29,
		TargetSDK:   36,
	}, []File{
		{Name: "classes.dex", Data: []byte("dex-bytes")},
		{Name: "lib/arm64-v8a/libnsgo.so", Data: []byte("elf-bytes")},
	}, key)
	if err != nil {
		t.Fatal(err)
	}
	baseBytes := base.Bytes()

	if err := verifyV2Signature(baseBytes, key.Cert); err != nil {
		t.Fatalf("base v2 verify: %v", err)
	}
	baseID, err := ReadAPKIdentity(bytes.NewReader(baseBytes), int64(len(baseBytes)))
	if err != nil {
		t.Fatalf("ReadAPKIdentity(base): %v", err)
	}
	if baseID.Package != "dev.example.channelgame" || baseID.VersionCode != 20304 || baseID.VersionName != "2.3.4" || baseID.MinSDK != 29 || baseID.TargetSDK != 36 || baseID.Channel != "" {
		t.Fatalf("base identity = %+v", baseID)
	}

	channels := []string{"appgallery", "xiaomi", "oppo", "vivo", "taptap"}
	stampedAPKs := make(map[string][]byte, len(channels))
	for _, ch := range channels {
		stamped, err := StampChannel(baseBytes, ch)
		if err != nil {
			t.Fatalf("StampChannel(%s): %v", ch, err)
		}
		if err := verifyV2Signature(stamped, key.Cert); err != nil {
			t.Fatalf("verifyV2Signature(%s): %v", ch, err)
		}
		if _, err := zip.NewReader(bytes.NewReader(stamped), int64(len(stamped))); err != nil {
			t.Fatalf("zip.NewReader(%s): %v", ch, err)
		}
		id, err := ReadAPKIdentity(bytes.NewReader(stamped), int64(len(stamped)))
		if err != nil {
			t.Fatalf("ReadAPKIdentity(%s): %v", ch, err)
		}
		if id.Channel != ch {
			t.Fatalf("channel = %q, want %q", id.Channel, ch)
		}
		if id.Package != "dev.example.channelgame" || id.VersionCode != 20304 || id.MinSDK != 29 {
			t.Fatalf("identity(%s) = %+v", ch, id)
		}
		stampedAPKs[ch] = stamped
	}

	// Re-stamping replaces the existing channel entry cleanly without growing duplicate entries.
	restamped, err := StampChannel(stampedAPKs["appgallery"], "taptap")
	if err != nil {
		t.Fatalf("re-stamp: %v", err)
	}
	if !bytes.Equal(restamped, stampedAPKs["taptap"]) {
		t.Fatal("re-stamping appgallery -> taptap did not match direct taptap stamp")
	}

	// Verify with apksigner when the Android SDK is available (e.g. in CI).
	if apksigner, err := tool("apksigner"); err == nil {
		env := os.Environ()
		java, jerr := exec.LookPath("java")
		if jdk := jdkHome(); jdk != "" {
			java, jerr = filepath.Join(jdk, "bin", "java"), nil
			env = append(env, "JAVA_HOME="+jdk, "PATH="+filepath.Join(jdk, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
		}
		if jerr == nil {
			if _, ok := javaRuns(java, env); ok {
				for _, ch := range channels {
					p := filepath.Join(t.TempDir(), ch+".apk")
					if err := os.WriteFile(p, stampedAPKs[ch], 0o600); err != nil {
						t.Fatal(err)
					}
					ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
					cmd := exec.CommandContext(ctx, apksigner, "verify", "--verbose", p)
					cmd.WaitDelay = 5 * time.Second
					cmd.Env = env
					out, err := cmd.CombinedOutput()
					cancel()
					if err != nil {
						t.Fatalf("apksigner verify(%s): %v\n%s", ch, err, out)
					}
					if !strings.Contains(string(out), "Verified using v2 scheme (APK Signature Scheme v2): true") {
						t.Fatalf("apksigner verify(%s) did not report v2 true:\n%s", ch, out)
					}
				}
			}
		}
	}
}

func TestWriteWithInstallChannel(t *testing.T) {
	key := testAPKKey(t)
	var buf bytes.Buffer
	if err := Write(&buf, androidruntime.Manifest, Manifest{
		Package:        "dev.example.directchannel",
		Label:          "Direct",
		VersionName:    "1.0.0",
		VersionCode:    10000,
		InstallChannel: "xiaomi",
	}, []File{{Name: "classes.dex", Data: []byte("dex")}}, key); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	if err := verifyV2Signature(data, key.Cert); err != nil {
		t.Fatalf("verifyV2Signature: %v", err)
	}
	ch, err := ReadChannel(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("ReadChannel: %v", err)
	}
	if ch != "xiaomi" {
		t.Fatalf("channel = %q, want xiaomi", ch)
	}
}

// TestJavaApkChannelBlockReadsGoAPKs compiles the Android runtime's pure-Java
// ApkChannelBlock reader and verifies it extracts the exact channel stamped by
// Go's apk.Write and apk.StampChannel.
func TestJavaApkChannelBlockReadsGoAPKs(t *testing.T) {
	javaBin, javacBin, env, ok := findWorkingJDK()
	if !ok {
		t.Skip("no working JDK (javac + java) available")
	}

	javaSrc := filepath.Join("..", "..", "..", "internal", "platform", "android", "java", "dev", "oneo", "nsgo", "ApkChannelBlock.java")
	if _, err := os.Stat(javaSrc); err != nil {
		t.Fatalf("locate ApkChannelBlock.java: %v", err)
	}

	tmp := t.TempDir()
	driverSrc := filepath.Join(tmp, "ReadChannelMain.java")
	const driverCode = `package dev.oneo.nsgo;
import java.io.File;
public final class ReadChannelMain {
    public static void main(String[] args) throws Exception {
        String ch = ApkChannelBlock.read(new File(args[0]));
        System.out.print(ch == null ? "" : ch);
    }
}
`
	if err := os.WriteFile(driverSrc, []byte(driverCode), 0o600); err != nil {
		t.Fatal(err)
	}
	classesDir := filepath.Join(tmp, "classes")
	if err := os.MkdirAll(classesDir, 0o755); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	compile := exec.CommandContext(ctx, javacBin, "--release", "17", "-d", classesDir, javaSrc, driverSrc)
	compile.Env = env
	if out, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("javac failed: %v\n%s", err, out)
	}

	key := testAPKKey(t)
	var base bytes.Buffer
	if err := Write(&base, androidruntime.Manifest, Manifest{
		Package:     "dev.example.javaread",
		Label:       "JavaRead",
		VersionName: "1.0.0",
		VersionCode: 10000,
	}, []File{{Name: "classes.dex", Data: []byte("dex")}}, key); err != nil {
		t.Fatal(err)
	}

	runReader := func(apkBytes []byte) string {
		p := filepath.Join(tmp, "sample.apk")
		if err := os.WriteFile(p, apkBytes, 0o600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(ctx, javaBin, "-cp", classesDir, "dev.oneo.nsgo.ReadChannelMain", p)
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("java failed: %v\n%s", err, out)
		}
		return string(out)
	}

	if got := runReader(base.Bytes()); got != "" {
		t.Fatalf("unstamped APK channel from Java = %q, want empty", got)
	}
	for _, want := range []string{"appgallery", "xiaomi", "taptap"} {
		stamped, err := StampChannel(base.Bytes(), want)
		if err != nil {
			t.Fatal(err)
		}
		if got := runReader(stamped); got != want {
			t.Fatalf("Java ApkChannelBlock.read(%s) = %q, want %q", want, got, want)
		}
	}
}

func findWorkingJDK() (javaBin, javacBin string, env []string, ok bool) {
	candidates := []string{}
	if jdk := jdkHome(); jdk != "" {
		candidates = append(candidates, jdk)
	}
	for _, brew := range []string{"/opt/homebrew/opt/openjdk@21", "/opt/homebrew/opt/openjdk@17", "/opt/homebrew/opt/openjdk", "/usr/local/opt/openjdk@21"} {
		if _, err := os.Stat(filepath.Join(brew, "bin", "javac")); err == nil {
			candidates = append(candidates, brew)
		}
	}
	for _, home := range candidates {
		j := filepath.Join(home, "bin", "java")
		jc := filepath.Join(home, "bin", "javac")
		if _, err := os.Stat(jc); err != nil {
			continue
		}
		e := append(os.Environ(), "JAVA_HOME="+home, "PATH="+filepath.Join(home, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
		if _, runs := javaRuns(j, e); runs {
			return j, jc, e, true
		}
	}
	if j, err := exec.LookPath("java"); err == nil {
		if jc, err := exec.LookPath("javac"); err == nil {
			e := os.Environ()
			if _, runs := javaRuns(j, e); runs {
				return j, jc, e, true
			}
		}
	}
	return "", "", nil, false
}
