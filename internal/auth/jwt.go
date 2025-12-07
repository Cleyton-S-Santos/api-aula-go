package auth

import (
  "crypto/rand"
  "encoding/hex"
  "time"
  "github.com/golang-jwt/jwt/v5"
  "_go/internal/config"
)

type Claims struct {
  UserID uint
  Email  string
  jwt.RegisteredClaims
}

func GenerateToken(cfg config.Config, userID uint, email string) (string, string, error) {
  jti := newJTI()
  c := Claims{UserID: userID, Email: email, RegisteredClaims: jwt.RegisteredClaims{ID: jti, IssuedAt: jwt.NewNumericDate(time.Now()), ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(cfg.TokenTTLMin) * time.Minute))}}
  token := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
  s, err := token.SignedString([]byte(cfg.JWTSecret))
  return s, jti, err
}

func ParseToken(cfg config.Config, tokenStr string) (*Claims, error) {
  t, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (any, error) { return []byte(cfg.JWTSecret), nil })
  if err != nil { return nil, err }
  if c, ok := t.Claims.(*Claims); ok && t.Valid { return c, nil }
  return nil, jwt.ErrTokenInvalidClaims
}

func newJTI() string { b := make([]byte, 16); _, _ = rand.Read(b); return hex.EncodeToString(b) }

