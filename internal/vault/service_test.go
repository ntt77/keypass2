package vault

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tobischo/gokeepasslib/v3"
)

func makeEntryWithFields(fields map[string]string) gokeepasslib.Entry {
	var e gokeepasslib.Entry
	for k, v := range fields {
		e.Values = append(e.Values, gokeepasslib.ValueData{
			Key:   k,
			Value: gokeepasslib.V{Content: v},
		})
	}
	return e
}

func TestExtractOTPRaw_KeePassTimeOTP(t *testing.T) {
	tests := []struct {
		name       string
		fields     map[string]string
		wantPrefix string
		wantDigits int
	}{
		{
			name: "TimeOtp-Secret-Base32 default",
			fields: map[string]string{
				"TimeOtp-Secret-Base32": "jbsw y3dp ehpk 3pxp",
			},
			wantPrefix: "otpauth://totp/KeePass?secret=JBSWY3DPEHPK3PXP",
			wantDigits: 6,
		},
		{
			name: "TimeOtp-Secret-Base32 custom period length algorithm",
			fields: map[string]string{
				"TimeOtp-Secret-Base32": "JBSWY3DPEHPK3PXP",
				"TimeOtp-Period":        "60",
				"TimeOtp-Length":        "8",
				"TimeOtp-Algorithm":     "HMAC-SHA-256",
			},
			wantPrefix: "otpauth://totp/KeePass?secret=JBSWY3DPEHPK3PXP",
			wantDigits: 8,
		},
		{
			name: "TimeOtp-Secret UTF-8",
			fields: map[string]string{
				"TimeOtp-Secret": "12345678901234567890",
			},
			wantPrefix: "otpauth://totp/KeePass?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ",
			wantDigits: 6,
		},
		{
			name: "TimeOtp-Secret-Hex",
			fields: map[string]string{
				"TimeOtp-Secret-Hex": "4865 6c6c 6f21 dead beef",
			},
			wantPrefix: "otpauth://totp/KeePass?secret=JBSWY3DPEHPK3PXP",
			wantDigits: 6,
		},
		{
			name: "TimeOtp-Secret-Base64",
			fields: map[string]string{
				"TimeOtp-Secret-Base64": "SGVsbG8h3q2+7w==",
			},
			wantPrefix: "otpauth://totp/KeePass?secret=JBSWY3DPEHPK3PXP",
			wantDigits: 6,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := makeEntryWithFields(tc.fields)
			raw := extractOTPRaw(&e)
			if raw == "" {
				t.Fatalf("expected non-empty raw OTP, got empty")
			}
			if len(raw) < len(tc.wantPrefix) || raw[:len(tc.wantPrefix)] != tc.wantPrefix {
				t.Fatalf("extractOTPRaw() = %q, want prefix %q", raw, tc.wantPrefix)
			}
			code := generateTOTPCode(raw)
			if len(code) != tc.wantDigits {
				t.Fatalf("generateTOTPCode(%q) = %q (len %d), want len %d", raw, code, len(code), tc.wantDigits)
			}
		})
	}
}

func TestPreferencesPathPriorityAndFallback(t *testing.T) {
	tmp := t.TempDir()
	localPath := filepath.Join(tmp, "exe", "settings.xml")
	userPath := filepath.Join(tmp, "user", "settings.xml")

	// 1. Fresh state: writePreferencesWithFallback creates settings.xml in local (exe) dir first.
	prefs := AppPreferences{ActivationShortcut: "Ctrl+Shift+Space"}
	if err := writePreferencesWithFallback(localPath, userPath, prefs); err != nil {
		t.Fatalf("writePreferencesWithFallback failed: %v", err)
	}
	if _, err := os.Stat(localPath); err != nil {
		t.Fatalf("expected local settings.xml to be created at %s: %v", localPath, err)
	}
	if _, err := os.Stat(userPath); !os.IsNotExist(err) {
		t.Fatalf("expected user settings.xml not to be created when local succeeds")
	}

	// 2. When local is unwritable (parent is a file), falls back to userPath.
	blockerFile := filepath.Join(tmp, "not-a-dir")
	if err := os.WriteFile(blockerFile, []byte("x"), 0o600); err != nil {
		t.Fatalf("failed to create blocker file: %v", err)
	}
	unwritableLocal := filepath.Join(blockerFile, "settings.xml")
	if err := writePreferencesWithFallback(unwritableLocal, userPath, prefs); err != nil {
		t.Fatalf("expected fallback write to userPath to succeed, got: %v", err)
	}
	if _, err := os.Stat(userPath); err != nil {
		t.Fatalf("expected user settings.xml to be created on fallback: %v", err)
	}

	// 3. resolveReadPreferencesPath prefers localPath when both exist, and falls back to userPath otherwise.
	if got := resolveReadPreferencesPath(localPath, userPath); got != localPath {
		t.Fatalf("resolveReadPreferencesPath(both exist) = %q, want %q", got, localPath)
	}
	if got := resolveReadPreferencesPath(unwritableLocal, userPath); got != userPath {
		t.Fatalf("resolveReadPreferencesPath(only user exists) = %q, want %q", got, userPath)
	}
}

func TestObfuscateSecret(t *testing.T) {
	if got := obfuscateSecret(""); got != "" {
		t.Fatalf("obfuscateSecret(\"\") = %q, want empty", got)
	}

	plain := "My$ecretMasterP@ss!"
	enc1 := obfuscateSecret(plain)
	enc2 := obfuscateSecret(plain)
	if enc1 == plain || enc1 == "" {
		t.Fatalf("expected obfuscated value, got %q", enc1)
	}
	if enc1 == enc2 {
		t.Fatalf("expected randomized nonce per call, got identical outputs")
	}

	dec, err := deobfuscateSecret(enc1)
	if err != nil || dec != plain {
		t.Fatalf("deobfuscateSecret() = (%q, %v), want (%q, nil)", dec, err, plain)
	}

	// Legacy plaintext remains readable
	legacy, err := deobfuscateSecret("legacy-plain-password")
	if err != nil || legacy != "legacy-plain-password" {
		t.Fatalf("deobfuscateSecret(legacy) = (%q, %v), want legacy plaintext", legacy, err)
	}

	// Corrupted enc: payload returns error
	if _, err := deobfuscateSecret("enc:not-valid-base64!!!"); err == nil {
		t.Fatalf("expected error for corrupted enc: payload")
	}
}

func TestPINBcryptAllVersions(t *testing.T) {
	hashed, err := hashPIN("1234")
	if err != nil {
		t.Fatalf("hashPIN failed: %v", err)
	}
	if !strings.HasPrefix(hashed, "$2a$") {
		t.Fatalf("expected $2a$ hash prefix, got %q", hashed)
	}

	variants := []struct {
		name string
		hash string
	}{
		{"$2a$", hashed},
		{"$2b$", "$2b$" + hashed[4:]},
		{"$2y$", "$2y$" + hashed[4:]},
	}
	for _, v := range variants {
		if !verifyPINHash("1234", v.hash) {
			t.Fatalf("verifyPINHash failed for %s variant", v.name)
		}
		if verifyPINHash("9999", v.hash) {
			t.Fatalf("verifyPINHash accepted wrong PIN for %s variant", v.name)
		}
	}

	if verifyPINHash("1234", "") {
		t.Fatalf("verifyPINHash should reject empty stored hash")
	}
}
