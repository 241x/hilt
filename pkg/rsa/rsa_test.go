package rsa

import (
	"strings"
	"testing"
)

func TestGenerateKeyPair(t *testing.T) {
	kp, privPEM, pubPEM, err := GenerateKeyPair(1024)
	if err != nil {
		t.Fatal(err)
	}
	if kp == nil {
		t.Fatal("nil key pair")
	}
	if len(privPEM) == 0 {
		t.Error("empty private key PEM")
	}
	if len(pubPEM) == 0 {
		t.Error("empty public key PEM")
	}
	if !strings.Contains(string(privPEM), "RSA PRIVATE KEY") {
		t.Error("private key PEM missing header")
	}
	if !strings.Contains(string(pubPEM), "PUBLIC KEY") {
		t.Error("public key PEM missing header")
	}
}

func TestEncryptPublicDecryptPrivate(t *testing.T) {
	kp, _, _, err := GenerateKeyPair(1024)
	if err != nil {
		t.Fatal(err)
	}

	original := "Hello, World!"
	encrypted, err := kp.EncryptPublic([]byte(original))
	if err != nil {
		t.Fatal(err)
	}
	if encrypted == "" {
		t.Fatal("empty encrypted output")
	}

	decrypted, err := kp.DecryptPrivate(encrypted)
	if err != nil {
		t.Fatal(err)
	}
	if string(decrypted) != original {
		t.Errorf("decrypted = %q, want %q", string(decrypted), original)
	}
}

func TestEncryptPrivateDecryptPublic(t *testing.T) {
	kp, _, _, err := GenerateKeyPair(1024)
	if err != nil {
		t.Fatal(err)
	}

	original := "Hello, World!"
	encrypted, err := kp.EncryptPrivate([]byte(original))
	if err != nil {
		t.Fatal(err)
	}

	decrypted, err := kp.DecryptPublic(encrypted)
	if err != nil {
		t.Fatal(err)
	}
	if string(decrypted) != original {
		t.Errorf("decrypted = %q, want %q", string(decrypted), original)
	}
}

func TestMultiBlockEncryption(t *testing.T) {
	kp, _, _, err := GenerateKeyPair(1024)
	if err != nil {
		t.Fatal(err)
	}

	original := strings.Repeat("This is a test message for multi-block encryption. ", 10)
	if len(original) <= kp.blockSize {
		t.Fatalf("test data too small: %d bytes, need > %d", len(original), kp.blockSize)
	}

	encrypted, err := kp.EncryptPublic([]byte(original))
	if err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(encrypted, "\n")
	if len(lines) < 2 {
		t.Errorf("expected multiple encrypted blocks, got %d line(s)", len(lines))
	}

	decrypted, err := kp.DecryptPrivate(encrypted)
	if err != nil {
		t.Fatal(err)
	}
	if string(decrypted) != original {
		t.Errorf("multi-block round trip failed, lengths: got=%d want=%d", len(decrypted), len(original))
	}
}

func TestEmptyInput(t *testing.T) {
	kp, _, _, err := GenerateKeyPair(1024)
	if err != nil {
		t.Fatal(err)
	}

	encrypted, err := kp.EncryptPublic([]byte{})
	if err != nil {
		t.Fatal(err)
	}
	if encrypted != "" {
		t.Errorf("empty input should produce empty encrypted: got %q", encrypted)
	}

	decrypted, err := kp.DecryptPrivate("")
	if err != nil {
		t.Fatal(err)
	}
	if len(decrypted) != 0 {
		t.Errorf("empty encrypted should produce empty decrypted: got %q", decrypted)
	}
}

func TestDecryptWithEmptyLines(t *testing.T) {
	kp, _, _, err := GenerateKeyPair(1024)
	if err != nil {
		t.Fatal(err)
	}

	original := "Hello"
	encrypted, err := kp.EncryptPublic([]byte(original))
	if err != nil {
		t.Fatal(err)
	}

	encryptedWithBlanks := "\n\n" + encrypted + "\n\n"

	decrypted, err := kp.DecryptPrivate(encryptedWithBlanks)
	if err != nil {
		t.Fatal(err)
	}
	if string(decrypted) != original {
		t.Errorf("decrypted = %q, want %q", string(decrypted), original)
	}
}

func TestNewKeyPairFromPEM(t *testing.T) {
	_, privPEM, pubPEM, err := GenerateKeyPair(1024)
	if err != nil {
		t.Fatal(err)
	}

	kp, err := NewKeyPair(privPEM, pubPEM)
	if err != nil {
		t.Fatal(err)
	}

	original := "test"
	encrypted, err := kp.EncryptPublic([]byte(original))
	if err != nil {
		t.Fatal(err)
	}
	decrypted, err := kp.DecryptPrivate(encrypted)
	if err != nil {
		t.Fatal(err)
	}
	if string(decrypted) != original {
		t.Errorf("PEM round trip failed: %q != %q", decrypted, original)
	}
}

func TestNewKeyPairInvalidPEM(t *testing.T) {
	_, err := NewKeyPair([]byte("not a pem"), []byte("not a pem"))
	if err == nil {
		t.Error("expected error for invalid PEM")
	}
}

func TestNewKeyPairSwappedKeys(t *testing.T) {
	_, privPEM, pubPEM, err := GenerateKeyPair(1024)
	if err != nil {
		t.Fatal(err)
	}

	_, err = NewKeyPair(pubPEM, privPEM)
	if err == nil {
		t.Error("expected error when swapping public/private keys")
	}
}

func TestDecryptInvalidBase64(t *testing.T) {
	kp, _, _, err := GenerateKeyPair(1024)
	if err != nil {
		t.Fatal(err)
	}

	_, err = kp.DecryptPrivate("!!!not-base64!!!")
	if err == nil {
		t.Error("expected error for invalid base64")
	}
}

func TestDecryptInvalidCiphertext(t *testing.T) {
	kp, _, _, err := GenerateKeyPair(1024)
	if err != nil {
		t.Fatal(err)
	}

	fakeBlock := "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	_, err = kp.DecryptPrivate(fakeBlock)
	if err == nil {
		t.Error("expected error for invalid ciphertext")
	}
}

func TestConvenienceMethods(t *testing.T) {
	kp, _, _, err := GenerateKeyPair(1024)
	if err != nil {
		t.Fatal(err)
	}

	original := "convenience test"

	enc1, _ := kp.EncryptPublic([]byte(original))
	dec1, _ := kp.DecryptPrivate(enc1)
	if string(dec1) != original {
		t.Error("EncryptPublic/DecryptPrivate failed")
	}

	enc2, _ := kp.EncryptPrivate([]byte(original))
	dec2, _ := kp.DecryptPublic(enc2)
	if string(dec2) != original {
		t.Error("EncryptPrivate/DecryptPublic failed")
	}
}
