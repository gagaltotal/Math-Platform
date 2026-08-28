package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

// GenerateOpaqueToken membuat token acak kriptografis (untuk refresh token).
// Refresh token adalah string acak murni (bukan JWT) yang disimpan di cookie
// httpOnly, sementara hash SHA-256-nya disimpan di database — sehingga jika
// database bocor, token asli tetap tidak bisa direkonstruksi (mirip cara
// menyimpan password, walau SHA-256 cukup untuk token acak berentropi tinggi
// — beda dengan password yang berentropi rendah dan butuh bcrypt).
func GenerateOpaqueToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
