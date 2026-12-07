package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"smart-savdo/backend/internal/models"
)

type contextKey string

const userContextKey contextKey = "current_user"

type TokenPayload struct {
	UserID int64  `json:"uid"`
	Role   string `json:"role"`
	Exp    int64  `json:"exp"`
}

func secretKey() []byte {
	if s := os.Getenv("SMART_SAVDO_SECRET"); s != "" {
		return []byte(s)
	}
	return []byte("smart-savdo-local-dev-secret-2026")
}

// HashPassword produces a salted SHA-256 hash for local SQLite storage.
func HashPassword(password string) string {
	sum := sha256.Sum256([]byte("smart_savdo_salt:" + password))
	return hex.EncodeToString(sum[:])
}

func VerifyPassword(password, hash string) bool {
	return hmac.Equal([]byte(HashPassword(password)), []byte(hash))
}

func GenerateToken(user models.User) (string, error) {
	payload := TokenPayload{
		UserID: user.ID,
		Role:   user.Role,
		Exp:    time.Now().Add(7 * 24 * time.Hour).Unix(),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	sig := sign(encoded)
	return encoded + "." + sig, nil
}

func ParseToken(token string) (*TokenPayload, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return nil, errors.New("yaroqsiz token formati")
	}
	expectedSig := sign(parts[0])
	if !hmac.Equal([]byte(parts[1]), []byte(expectedSig)) {
		return nil, errors.New("token imzosi noto'g'ri")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, errors.New("token dekodlashda xato")
	}
	var payload TokenPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, errors.New("token ma'lumoti buzilgan")
	}
	if time.Now().Unix() > payload.Exp {
		return nil, errors.New("token muddati tugagan")
	}
	return &payload, nil
}

func sign(data string) string {
	mac := hmac.New(sha256.New, secretKey())
	mac.Write([]byte(data))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func WithUser(ctx context.Context, user models.User) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

func UserFromContext(ctx context.Context) (models.User, bool) {
	u, ok := ctx.Value(userContextKey).(models.User)
	return u, ok
}

func ExtractBearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	if strings.HasPrefix(header, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	}
	return ""
}
