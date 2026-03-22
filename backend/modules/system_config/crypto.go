package system_config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"os"
)

// SensitiveKeys 需要加密存储或掩码返回的 key
var SensitiveKeys = map[string]bool{
	"smtp_password": true,
}

// GetEncryptionKey 从环境变量获取 AES 密钥，长度需 16/24/32 字节
func GetEncryptionKey() string {
	return os.Getenv("CONFIG_ENCRYPTION_KEY")
}

// EncryptValue AES-256-GCM 加密，返回 base64
func EncryptValue(plaintext, keyHex string) (string, error) {
	if keyHex == "" {
		return plaintext, nil
	}
	key := []byte(keyHex)
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		// 补齐到 32 字节
		padded := make([]byte, 32)
		copy(padded, key)
		key = padded
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptValue 解密 base64 密文
func DecryptValue(cipherB64, keyHex string) (string, error) {
	if keyHex == "" {
		return cipherB64, nil
	}
	key := []byte(keyHex)
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		padded := make([]byte, 32)
		copy(padded, key)
		key = padded
	}
	data, err := base64.StdEncoding.DecodeString(cipherB64)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("密文过短")
	}
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
