package utils

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func writePEM(t *testing.T, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestJWTGenerator(t *testing.T) {
	if _, err := NewJwtGeneratorUtils(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected file read error")
	}
	badPath := writePEM(t, "bad.pem", []byte("not a key"))
	if _, err := NewJwtGeneratorUtils(badPath); err == nil {
		t.Fatal("expected key parse error")
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keyPath := writePEM(t, "private.pem", pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}))
	generator, err := NewJwtGeneratorUtils(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := generator.GenerateJWT(jwt.MapClaims{"sub": "alice"})
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := jwt.Parse(raw, func(token *jwt.Token) (interface{}, error) { return &key.PublicKey, nil })
	if err != nil || !parsed.Valid {
		t.Fatalf("generated JWT invalid: %v", err)
	}
}

func TestNewJwtGeneratorUtilsDefault(t *testing.T) {
	t.Setenv("CONFIG_PRIVATE_KEY_PATH", filepath.Join(t.TempDir(), "missing.pem"))
	if _, err := NewJwtGeneratorUtilsDefault(); err == nil {
		t.Fatal("expected missing private key error")
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keyPath := writePEM(t, "private.pem", pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}))
	t.Setenv("CONFIG_PRIVATE_KEY_PATH", keyPath)
	generator, err := NewJwtGeneratorUtilsDefault()
	if err != nil {
		t.Fatalf("NewJwtGeneratorUtilsDefault() error = %v", err)
	}
	if generator == nil {
		t.Fatal("NewJwtGeneratorUtilsDefault() returned nil generator")
	}
}

func TestJWTValidator(t *testing.T) {
	if _, err := NewJwtValidatorUtils(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected file read error")
	}
	badPath := writePEM(t, "bad.pem", []byte("not a key"))
	if _, err := NewJwtValidatorUtils(badPath); err == nil {
		t.Fatal("expected key parse error")
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	pubPath := writePEM(t, "public.pem", pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: x509.MarshalPKCS1PublicKey(&key.PublicKey)}))
	// PKCS#1 public keys need their corresponding PEM type.
	if err := os.WriteFile(pubPath, pem.EncodeToMemory(&pem.Block{Type: "RSA PUBLIC KEY", Bytes: x509.MarshalPKCS1PublicKey(&key.PublicKey)}), 0600); err != nil {
		t.Fatal(err)
	}
	validator, err := NewJwtValidatorUtils(pubPath)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{"sub": "alice"}).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := validator.ValidateJWT(raw)
	if err != nil || claims["sub"] != "alice" {
		t.Fatalf("claims = %#v, err = %v", claims, err)
	}
	if _, err := validator.ValidateJWT("not-a-jwt"); err == nil {
		t.Fatal("expected malformed token error")
	}
}
