package rsa

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"strings"
)

// KeyPair RSA 密钥对
type KeyPair struct {
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
	blockSize  int
}

// NewKeyPair 从 PEM 格式的密钥数据创建 KeyPair
func NewKeyPair(privateKeyPEM, publicKeyPEM []byte) (*KeyPair, error) {
	priv, err := parsePrivateKey(privateKeyPEM)
	if err != nil {
		return nil, err
	}
	pub, err := parsePublicKey(publicKeyPEM)
	if err != nil {
		return nil, err
	}
	return &KeyPair{
		privateKey: priv,
		publicKey:  pub,
		blockSize:  oaepBlockSize(priv.Size()),
	}, nil
}

// oaepBlockSize 计算 OAEP 填充的块大小
func oaepBlockSize(keyBytes int) int {
	return keyBytes - 2*sha256.Size - 2
}

// parsePrivateKey 从 PEM 格式解析私钥
func parsePrivateKey(pemBytes []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, errors.New("failed to decode private key PEM")
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		key, err = x509.ParsePKCS1PrivateKey(block.Bytes)
	}
	if err != nil {
		return nil, err
	}
	priv, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("not an RSA private key")
	}
	return priv, nil
}

// parsePublicKey 从 PEM 格式解析公钥
func parsePublicKey(pemBytes []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, errors.New("failed to decode public key PEM")
	}
	key, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	pub, ok := key.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("not an RSA public key")
	}
	return pub, nil
}

// Encrypt 使用公钥或私钥加密数据
func (kp *KeyPair) Encrypt(src []byte, usePublic bool) (string, error) {
	var key *rsa.PublicKey
	if usePublic {
		key = kp.publicKey
	} else {
		key = &kp.privateKey.PublicKey
	}

	var parts []string
	bs := kp.blockSize
	for i := 0; i < len(src); i += bs {
		end := min(i+bs, len(src))
		chunk := src[i:end]

		encrypted, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, key, chunk, nil)
		if err != nil {
			return "", err
		}
		parts = append(parts, base64.StdEncoding.EncodeToString(encrypted))
	}
	return strings.Join(parts, "\n"), nil
}

// Decrypt 使用公钥或私钥解密数据
func (kp *KeyPair) Decrypt(src string, usePrivate bool) ([]byte, error) {
	var key *rsa.PrivateKey
	if usePrivate {
		key = kp.privateKey
	}

	lines := strings.Split(src, "\n")
	var result []byte

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		decoded, err := base64.StdEncoding.DecodeString(line)
		if err != nil {
			return nil, err
		}

		var decrypted []byte
		if usePrivate {
			decrypted, err = rsa.DecryptOAEP(sha256.New(), rand.Reader, key, decoded, nil)
		} else {
			decrypted, err = rsa.DecryptOAEP(sha256.New(), rand.Reader, kp.privateKey, decoded, nil)
		}
		if err != nil {
			return nil, err
		}
		result = append(result, decrypted...)
	}

	return result, nil
}

// EncryptPublic 使用公钥加密数据
func (kp *KeyPair) EncryptPublic(src []byte) (string, error) {
	return kp.Encrypt(src, true)
}

// EncryptPrivate 使用私钥加密数据
func (kp *KeyPair) EncryptPrivate(src []byte) (string, error) {
	return kp.Encrypt(src, false)
}

// DecryptPrivate 使用私钥解密数据
func (kp *KeyPair) DecryptPrivate(src string) ([]byte, error) {
	return kp.Decrypt(src, true)
}

// DecryptPublic 使用公钥解密数据
func (kp *KeyPair) DecryptPublic(src string) ([]byte, error) {
	return kp.Decrypt(src, false)
}

// GenerateKeyPair 生成 RSA 密钥对
func GenerateKeyPair(bits int) (*KeyPair, []byte, []byte, error) {
	priv, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, nil, nil, err
	}

	privPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(priv),
	})

	pubBytes, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		return nil, nil, nil, err
	}
	pubPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubBytes,
	})

	return &KeyPair{
		privateKey: priv,
		publicKey:  &priv.PublicKey,
		blockSize:  oaepBlockSize(priv.Size()),
	}, privPEM, pubPEM, nil
}
