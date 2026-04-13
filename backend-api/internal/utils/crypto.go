package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"

	"golang.org/x/crypto/bcrypt"
)

// HashPassword gera o hash bcrypt de uma senha
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// ComparePassword compara uma senha com seu hash
func ComparePassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

// Encrypt criptografa texto usando AES-GCM
func Encrypt(plaintext string, key []byte) (string, error) {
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

// Decrypt decripta texto usando AES-GCM
func Decrypt(encryptedText string, key []byte) (string, error) {
// Decodificar de base64
data, err := base64.StdEncoding.DecodeString(encryptedText)
if err != nil {
return "", err
}

// Criar cipher block
block, err := aes.NewCipher(key)
if err != nil {
return "", err
}

// Criar GCM
gcm, err := cipher.NewGCM(block)
if err != nil {
return "", err
}

// Verificar tamanho mínimo
nonceSize := gcm.NonceSize()
if len(data) < nonceSize {
return "", errors.New("ciphertext too short")
}

// Separar nonce e ciphertext
nonce := data[:nonceSize]
ciphertext := data[nonceSize:]

// Decriptar
plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
if err != nil {
return "", err
}

return string(plaintext), nil
}
