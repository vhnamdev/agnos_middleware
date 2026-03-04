package token

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/vuhoangnam/agnos-middleware/pkg/apperr"
)

// TokenMaster acts as the central factory for generating and verifying JWTs.
// It encapsulates the secret keys and expiration durations for both Access and Refresh tokens
type TokenMaster struct {
	accessSecret    string
	refreshSecret   string
	accessDuration  time.Duration
	refreshDuration time.Duration
}

// NewToken initializes a TokenMaster with the necessary cryptographic secrets and lifespans
func NewToken(accessSecret, refreshSecret string, accessDuration, refreshDuration time.Duration) *TokenMaster {
	return &TokenMaster{
		accessSecret:    accessSecret,
		refreshSecret:   refreshSecret,
		accessDuration:  accessDuration,
		refreshDuration: refreshDuration,
	}
}

// AccessClaims represents the payload of an Access Token.
// Embedding the Hospital field here is crucial for stateless authorization,
// ensuring the middleware can enforce the "same hospital" search policy without querying the DB again.
type AccessClaims struct {
	StaffID  string `json:"staff_id"`
	Hospital string `json:"hospital"`
	jwt.RegisteredClaims
}

// RefreshClaims represents the payload of a Refresh Token
// It carries minimal data and is used strictly to issue new Access Tokens securely
type RefreshClaims struct {
	StaffID string `json:"staff_id"`
	jwt.RegisteredClaims
}

// Generate access token 
func (t *TokenMaster) GenerateAccessToken(staffID, hospital string) (string, error) {
	claims := AccessClaims{
		StaffID:  staffID,
		Hospital: hospital,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(t.accessDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &claims)

	return token.SignedString([]byte(t.accessSecret))
}

// Generate refresh token
func (t *TokenMaster) GenerateRefreshToken(staffID string) (string, error) {
	claims := RefreshClaims{
		StaffID: staffID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(t.refreshDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &claims)

	return token.SignedString([]byte(t.refreshSecret))
}

// Verify access token decodes and validates
func (t *TokenMaster) VerifyAccessToken(tokenString string) (*AccessClaims, error) {
	return t.parseAccessToken(tokenString, t.accessSecret)
}

// Verify refresh token decodes and validates
func (t *TokenMaster) VerifyRefreshToken(tokenString string) (*RefreshClaims, error) {
	return t.parseRefreshToken(tokenString, t.refreshSecret)
}
func (t *TokenMaster) parseAccessToken(tokenString string, secretKey string) (*AccessClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &AccessClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, apperr.New(401, "Unexpected signing method")
		}
		return []byte(secretKey), nil

	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*AccessClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, apperr.New(401, "Invalid token")
}

func (t *TokenMaster) parseRefreshToken(tokenString string, secretKey string) (*RefreshClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &RefreshClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, apperr.New(401, "Unexpected signing method")
		}
		return []byte(secretKey), nil

	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*RefreshClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, apperr.New(401, "Invalid token")
}
