package services

import (
	"errors"
	"time"

	"mathplatform-backend/internal/config"
	"mathplatform-backend/internal/models"
	"mathplatform-backend/internal/repository"
	"mathplatform-backend/internal/utils"

	"gorm.io/gorm"
)

var (
	ErrEmailTaken         = errors.New("email sudah terdaftar")
	ErrInvalidCredentials = errors.New("email atau kata sandi salah")
	ErrAccountInactive    = errors.New("akun tidak aktif, hubungi administrator")
	ErrInvalidRefresh     = errors.New("sesi tidak valid, silakan login kembali")
)

type AuthService struct {
	cfg      *config.Config
	userRepo *repository.UserRepository
}

func NewAuthService(cfg *config.Config, userRepo *repository.UserRepository) *AuthService {
	return &AuthService{cfg: cfg, userRepo: userRepo}
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
	User         *models.User
}

// Register membuat akun baru dengan role selalu "student" — role admin
// TIDAK PERNAH bisa diset lewat endpoint publik manapun, hanya lewat seed
// awal atau diubah oleh admin lain lewat endpoint admin yang ter-otorisasi.
func (s *AuthService) Register(name, email, password string) (*models.User, error) {
	exists, err := s.userRepo.EmailExists(email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrEmailTaken
	}

	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Name:         utils.SanitizePlainText(name),
		Email:        email,
		PasswordHash: hash,
		Role:         models.RoleStudent,
		IsActive:     true,
	}
	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

// Login memverifikasi kredensial lalu menerbitkan sepasang token. Pesan
// error SENGAJA dibuat sama ("email atau kata sandi salah") baik saat email
// tidak ditemukan maupun password salah — mencegah "user enumeration attack"
// di mana penyerang bisa menebak email mana saja yang terdaftar.
func (s *AuthService) Login(email, password string) (*TokenPair, error) {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// tetap jalankan bcrypt dummy agar waktu respons konsisten
			// (mitigasi timing attack untuk user enumeration)
			_, _ = utils.HashPassword("dummy-untuk-mencegah-timing-attack")
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if !utils.CheckPassword(user.PasswordHash, password) {
		return nil, ErrInvalidCredentials
	}
	if !user.IsActive {
		return nil, ErrAccountInactive
	}
	return s.issueTokenPair(user)
}

func (s *AuthService) issueTokenPair(user *models.User) (*TokenPair, error) {
	accessToken, err := utils.GenerateAccessToken(s.cfg.JWTAccessSecret, user.ID, user.Role, s.cfg.AccessTokenTTL)
	if err != nil {
		return nil, err
	}

	refreshToken, err := utils.GenerateOpaqueToken()
	if err != nil {
		return nil, err
	}
	rt := &models.RefreshToken{
		UserID:    user.ID,
		TokenHash: utils.HashToken(refreshToken),
		ExpiresAt: time.Now().Add(s.cfg.RefreshTokenTTL),
	}
	if err := s.userRepo.SaveRefreshToken(rt); err != nil {
		return nil, err
	}

	return &TokenPair{AccessToken: accessToken, RefreshToken: refreshToken, User: user}, nil
}

// RefreshSession mengimplementasikan REFRESH TOKEN ROTATION: setiap kali
// dipakai, refresh token lama langsung dicabut (revoked) dan diganti yang
// baru. Ini membatasi dampak jika refresh token pernah bocor — token curian
// hanya bisa dipakai sekali sebelum menjadi tidak valid.
func (s *AuthService) RefreshSession(refreshToken string) (*TokenPair, error) {
	if refreshToken == "" {
		return nil, ErrInvalidRefresh
	}
	hash := utils.HashToken(refreshToken)
	stored, err := s.userRepo.FindRefreshToken(hash)
	if err != nil {
		return nil, ErrInvalidRefresh
	}
	if stored.ExpiresAt.Before(time.Now()) {
		return nil, ErrInvalidRefresh
	}

	user, err := s.userRepo.FindByID(stored.UserID)
	if err != nil || !user.IsActive {
		return nil, ErrInvalidRefresh
	}

	_ = s.userRepo.RevokeRefreshToken(hash) // rotasi: token lama langsung mati

	return s.issueTokenPair(user)
}

func (s *AuthService) Logout(refreshToken string) error {
	if refreshToken == "" {
		return nil
	}
	return s.userRepo.RevokeRefreshToken(utils.HashToken(refreshToken))
}

func (s *AuthService) LogoutAllDevices(userID uint64) error {
	return s.userRepo.RevokeAllRefreshTokensForUser(userID)
}
