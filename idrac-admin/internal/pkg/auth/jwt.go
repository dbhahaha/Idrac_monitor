package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims 自定义 Claims
type Claims struct {
	UserID   uint64 `json:"uid"`
	Username string `json:"uname"`
	Role     string `json:"role"`
	TenantID uint64 `json:"tid"`
	jwt.RegisteredClaims
}

type JWTManager struct {
	secret        []byte
	accessExpire  time.Duration
	refreshExpire time.Duration
}

func NewJWTManager(secret string, accessExpire, refreshExpire int64) *JWTManager {
	return &JWTManager{
		secret:        []byte(secret),
		accessExpire:  time.Duration(accessExpire) * time.Second,
		refreshExpire: time.Duration(refreshExpire) * time.Second,
	}
}

// GenerateAccess 生成访问 Token
func (m *JWTManager) GenerateAccess(userID uint64, username, role string) (string, error) {
	return m.generate(userID, username, role, 0, m.accessExpire)
}

// GenerateRefresh 生成刷新 Token
func (m *JWTManager) GenerateRefresh(userID uint64, username, role string) (string, error) {
	return m.generate(userID, username, role, 0, m.refreshExpire)
}

// GenerateAccessWithTenant 生成带租户上下文的访问 Token
func (m *JWTManager) GenerateAccessWithTenant(userID uint64, username, role string, tenantID uint64) (string, error) {
	return m.generate(userID, username, role, tenantID, m.accessExpire)
}

// GenerateRefreshWithTenant 生成带租户上下文的刷新 Token
func (m *JWTManager) GenerateRefreshWithTenant(userID uint64, username, role string, tenantID uint64) (string, error) {
	return m.generate(userID, username, role, tenantID, m.refreshExpire)
}

func (m *JWTManager) generate(userID uint64, username, role string, tenantID uint64, d time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:   userID,
		Username: username,
		Role:     role,
		TenantID: tenantID,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(d)),
			Issuer:    "idrac-admin",
			Subject:   username,
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(m.secret)
}

// Parse 解析 Token
func (m *JWTManager) Parse(tokenStr string) (*Claims, error) {
	tok, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return m.secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := tok.Claims.(*Claims)
	if !ok || !tok.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}
