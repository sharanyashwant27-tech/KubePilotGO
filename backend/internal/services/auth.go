package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/yashs/kubepilotgo/internal/models"
	"github.com/yashs/kubepilotgo/internal/repository"
	"github.com/yashs/kubepilotgo/internal/utils"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type AuthService struct {
	users            *repository.UserRepository
	db               *gorm.DB
	jwtSecret        string
	accessTTL        time.Duration
	refreshTTL       time.Duration
	oidcIssuerURL    string
	oidcClientID     string
	oidcClientSecret string
	oidcRedirectURL  string
	oidcMu           sync.Mutex
	oidcProvider     *oidc.Provider
	oidcConfig       *oauth2.Config
	oidcVerifier     *oidc.IDTokenVerifier
}

func NewAuthService(users *repository.UserRepository, db *gorm.DB, jwtSecret string, accessTTL, refreshTTL time.Duration, oidcIssuerURL, oidcClientID, oidcClientSecret, oidcRedirectURL string) *AuthService {
	return &AuthService{users: users, db: db, jwtSecret: jwtSecret, accessTTL: accessTTL, refreshTTL: refreshTTL, oidcIssuerURL: oidcIssuerURL, oidcClientID: oidcClientID, oidcClientSecret: oidcClientSecret, oidcRedirectURL: oidcRedirectURL}
}

func (s *AuthService) Login(username, password string) (string, string, *models.User, error) {
	user, err := s.users.FindByUsername(username)
	if err != nil || !models.CheckPassword(user.PasswordHash, password) {
		return "", "", nil, ErrInvalidCredentials
	}
	return s.issueSession(user)
}

func (s *AuthService) issueSession(user *models.User) (string, string, *models.User, error) {
	accessToken, err := utils.IssueToken(s.jwtSecret, *user, s.accessTTL)
	if err != nil {
		return "", "", nil, err
	}
	refreshToken, err := randomToken()
	if err != nil {
		return "", "", nil, err
	}
	refresh := models.RefreshToken{
		UserID: user.ID, TokenHash: hashSecret(refreshToken), ExpiresAt: time.Now().Add(s.refreshTTL),
	}
	if err := s.db.Create(&refresh).Error; err != nil {
		return "", "", nil, err
	}
	return accessToken, refreshToken, user, nil
}

func (s *AuthService) Refresh(rawToken string) (string, string, *models.User, error) {
	var token models.RefreshToken
	now := time.Now()
	if err := s.db.Where("token_hash = ? AND revoked_at IS NULL AND expires_at > ?", hashSecret(rawToken), now).First(&token).Error; err != nil {
		return "", "", nil, ErrInvalidCredentials
	}
	result := s.db.Model(&models.RefreshToken{}).Where("id = ? AND revoked_at IS NULL", token.ID).Update("revoked_at", now)
	if result.Error != nil {
		return "", "", nil, result.Error
	}
	if result.RowsAffected != 1 {
		return "", "", nil, ErrInvalidCredentials
	}
	user, err := s.users.FindByID(token.UserID)
	if err != nil {
		return "", "", nil, ErrInvalidCredentials
	}
	return s.issueSession(user)
}

func (s *AuthService) Logout(rawToken string) error {
	now := time.Now()
	return s.db.Model(&models.RefreshToken{}).Where("token_hash = ? AND revoked_at IS NULL", hashSecret(rawToken)).Update("revoked_at", now).Error
}

func (s *AuthService) CreateAPIKey(userID uint, name string) (*models.APIKey, string, error) {
	raw, err := randomToken()
	if err != nil {
		return nil, "", err
	}
	key := "kpi_" + raw
	apiKey := &models.APIKey{UserID: userID, Name: name, KeyPrefix: key[:12], KeyHash: hashSecret(key)}
	if err := s.db.Create(apiKey).Error; err != nil {
		return nil, "", err
	}
	return apiKey, key, nil
}

func (s *AuthService) ListAPIKeys(userID uint) ([]models.APIKey, error) {
	var keys []models.APIKey
	err := s.db.Where("user_id = ? AND revoked_at IS NULL", userID).Order("created_at desc").Find(&keys).Error
	return keys, err
}

func (s *AuthService) DeleteAPIKey(userID, keyID uint) error {
	now := time.Now()
	result := s.db.Model(&models.APIKey{}).Where("id = ? AND user_id = ? AND revoked_at IS NULL", keyID, userID).Update("revoked_at", now)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (s *AuthService) AuthenticateAPIKey(rawKey string) (*models.User, error) {
	var key models.APIKey
	now := time.Now()
	if err := s.db.Where("key_hash = ? AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > ?)", hashSecret(rawKey), now).First(&key).Error; err != nil {
		return nil, ErrInvalidCredentials
	}
	_ = s.db.Model(&key).Update("last_used_at", now).Error
	return s.users.FindByID(key.UserID)
}

func randomToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func hashSecret(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

var ErrOIDCNotConfigured = errors.New("OIDC is not configured")

func (s *AuthService) OIDCLoginURL(ctx context.Context, state string) (string, error) {
	if err := s.ensureOIDC(ctx); err != nil {
		return "", err
	}
	return s.oidcConfig.AuthCodeURL(state), nil
}

func (s *AuthService) OIDCConfigured() bool {
	return s.oidcIssuerURL != "" && s.oidcClientID != "" && s.oidcClientSecret != "" && s.oidcRedirectURL != ""
}

func (s *AuthService) OIDCCallback(ctx context.Context, code string) (string, string, *models.User, error) {
	if err := s.ensureOIDC(ctx); err != nil {
		return "", "", nil, err
	}
	token, err := s.oidcConfig.Exchange(ctx, code)
	if err != nil {
		return "", "", nil, fmt.Errorf("exchange OIDC authorization code: %w", err)
	}
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		return "", "", nil, errors.New("OIDC provider did not return an ID token")
	}
	idToken, err := s.oidcVerifier.Verify(ctx, rawIDToken)
	if err != nil {
		return "", "", nil, fmt.Errorf("verify OIDC ID token: %w", err)
	}
	var claims struct {
		Subject           string `json:"sub"`
		Email             string `json:"email"`
		PreferredUsername string `json:"preferred_username"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return "", "", nil, err
	}
	username := claims.PreferredUsername
	if username == "" {
		username = claims.Email
	}
	if username == "" {
		username = claims.Subject
	}
	user, err := s.users.FindByUsername(username)
	if err == gorm.ErrRecordNotFound {
		password, passwordErr := randomToken()
		if passwordErr != nil {
			return "", "", nil, passwordErr
		}
		hash, hashErr := models.HashPassword(password)
		if hashErr != nil {
			return "", "", nil, hashErr
		}
		user = &models.User{Username: username, PasswordHash: hash, Role: "viewer"}
		if err := s.users.Create(user); err != nil {
			return "", "", nil, err
		}
	} else if err != nil {
		return "", "", nil, err
	}
	return s.issueSession(user)
}

func (s *AuthService) ensureOIDC(ctx context.Context) error {
	if s.oidcIssuerURL == "" || s.oidcClientID == "" || s.oidcClientSecret == "" || s.oidcRedirectURL == "" {
		return ErrOIDCNotConfigured
	}
	s.oidcMu.Lock()
	defer s.oidcMu.Unlock()
	if s.oidcProvider != nil {
		return nil
	}
	provider, err := oidc.NewProvider(ctx, s.oidcIssuerURL)
	if err != nil {
		return err
	}
	s.oidcProvider = provider
	s.oidcConfig = &oauth2.Config{ClientID: s.oidcClientID, ClientSecret: s.oidcClientSecret, RedirectURL: s.oidcRedirectURL, Endpoint: provider.Endpoint(), Scopes: []string{oidc.ScopeOpenID, "profile", "email"}}
	s.oidcVerifier = provider.Verifier(&oidc.Config{ClientID: s.oidcClientID})
	return nil
}
