package utils

import (
	"errors"
	"time"

	"mathplatform-backend/internal/models"

	"github.com/golang-jwt/jwt/v5"
)

var ErrInvalidToken = errors.New("token tidak valid atau kedaluwarsa")

type AccessClaims struct {
	UserID uint64      `json:"uid"`
	Role   models.Role `json:"role"`
	jwt.RegisteredClaims
}

// GenerateAccessToken membuat JWT access token berumur pendek. Access token
// TIDAK disimpan di database — cukup diverifikasi lewat signature, sehingga
// stateless dan cepat. Yang bisa dicabut (revoke) adalah refresh token.
func GenerateAccessToken(secret string, userID uint64, role models.Role, ttl time.Duration) (string, error) {
	claims := AccessClaims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "mathplatform-api",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func ParseAccessToken(secret, tokenString string) (*AccessClaims, error) {
	claims := &AccessClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		// Validasi eksplisit signing method untuk mencegah "alg confusion attack"
		// (mis. penyerang mengganti alg jadi "none" atau RS256 lalu tanda tangani
		// dengan public key sebagai HMAC secret).
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return nil, ErrInvalidToken
	}
	return claims, nil
}
