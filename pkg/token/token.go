package token

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token expired")
)

// Config holds JWT signing secrets and TTLs (in seconds).
type Config struct {
	AccessSecret  string
	RefreshSecret string
	AccessTTL     int
	RefreshTTL    int
}

type Provider struct {
	cfg Config
}

func NewProvider(cfg Config) *Provider {
	return &Provider{cfg: cfg}
}

type accessClaims struct {
	jwt.RegisteredClaims
	Email string `json:"email"`
}

type refreshClaims struct {
	jwt.RegisteredClaims
}

// TokenPair is the response for login and refresh.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"` // seconds until access token expires
}

// GenerateAccessToken creates a short-lived JWT for the user.
func (p *Provider) GenerateAccessToken(userID int64, email string) (string, int, error) {
	ttl := time.Duration(p.cfg.AccessTTL) * time.Second
	if ttl <= 0 {
		ttl = 15 * time.Minute
	}
	now := time.Now()
	exp := now.Add(ttl)
	claims := accessClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprintf("%d", userID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
		Email: email,
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString([]byte(p.cfg.AccessSecret))
	if err != nil {
		return "", 0, err
	}
	return signed, p.cfg.AccessTTL, nil
}

// GenerateRefreshToken creates a long-lived JWT for refreshing access tokens.
func (p *Provider) GenerateRefreshToken(userID int64) (string, error) {
	ttl := time.Duration(p.cfg.RefreshTTL) * time.Second
	if ttl <= 0 {
		ttl = 7 * 24 * time.Hour
	}
	now := time.Now()
	claims := refreshClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprintf("%d", userID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString([]byte(p.cfg.RefreshSecret))
}

// ValidateRefreshToken parses and validates the refresh token; returns user ID or error.
func (p *Provider) ValidateRefreshToken(tokenString string) (int64, error) {
	tok, err := jwt.ParseWithClaims(tokenString, &refreshClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(p.cfg.RefreshSecret), nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return 0, ErrExpiredToken
		}
		return 0, ErrInvalidToken
	}
	claims, ok := tok.Claims.(*refreshClaims)
	if !ok || !tok.Valid {
		return 0, ErrInvalidToken
	}
	var userID int64
	_, _ = fmt.Sscanf(claims.Subject, "%d", &userID)
	return userID, nil
}

// GeneratePair returns access and refresh tokens for the user.
func (p *Provider) GeneratePair(userID int64, email string) (TokenPair, error) {
	access, expiresIn, err := p.GenerateAccessToken(userID, email)
	if err != nil {
		return TokenPair{}, err
	}
	refresh, err := p.GenerateRefreshToken(userID)
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{
		AccessToken:  access,
		RefreshToken: refresh,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
	}, nil
}
