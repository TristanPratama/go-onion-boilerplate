package jwt

import (
	"context"
	"errors"
	"fmt"
	"go-onion-boilerplate/config"
	"go-onion-boilerplate/pkg/utils/constant"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims represents JWT claims
type Claims struct {
	UserID uint64 `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

// JWTService defines JWT operations
type JWTService interface {
	GenerateToken(ctx context.Context, userID uint64, email string) (string, error)
	ValidateToken(ctx context.Context, tokenString string) (*Claims, error)
}

type jwtService struct {
	secretKey       string
	issuer          string
	tokenExpiration time.Duration
}

func NewJWTService(cfg config.JWT) JWTService {
	return &jwtService{
		secretKey:       cfg.SecretKey,
		issuer:          cfg.Issuer,
		tokenExpiration: time.Duration(cfg.TokenExpiration) * time.Hour,
	}
}

func (s *jwtService) GenerateToken(ctx context.Context, userID uint64, email string) (string, error) {
	now := time.Now()
	claims := &Claims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(s.tokenExpiration)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    s.issuer,
			Subject:   email,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.secretKey))
}

func (s *jwtService) ValidateToken(ctx context.Context, tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.secretKey), nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(s.issuer), jwt.WithExpirationRequired())

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, constant.ErrExpiredToken
		}
		return nil, constant.ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, constant.ErrInvalidToken
	}

	return claims, nil
}
