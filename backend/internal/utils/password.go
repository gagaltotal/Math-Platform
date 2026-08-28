package utils

import "golang.org/x/crypto/bcrypt"

// bcryptCost 12 adalah keseimbangan yang aman antara kekuatan hash dan
// waktu komputasi untuk tahun 2026 (lebih tinggi dari default 10).
const bcryptCost = 12

func HashPassword(plain string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(plain), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

func CheckPassword(hash, plain string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain))
	return err == nil
}
