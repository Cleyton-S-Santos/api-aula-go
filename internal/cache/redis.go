package cache

import (
  "context"
  "time"
  "github.com/redis/go-redis/v9"
  "_go/internal/config"
)

type Redis struct { c *redis.Client }

func NewRedis(cfg config.Config) (*Redis, error) {
  c := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr, Password: cfg.RedisPass, DB: cfg.RedisDB})
  ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
  defer cancel()
  if err := c.Ping(ctx).Err(); err != nil { return nil, err }
  return &Redis{c: c}, nil
}

func (r *Redis) StoreToken(ctx context.Context, userID uint, jti string, token string, ttlMin int) error {
  if r == nil || r.c == nil { return nil }
  key := sessionKey(userID, jti)
  return r.c.Set(ctx, key, token, time.Duration(ttlMin)*time.Minute).Err()
}

func (r *Redis) IsTokenValid(ctx context.Context, userID uint, jti string) (bool, error) {
  if r == nil || r.c == nil { return false, nil }
  key := sessionKey(userID, jti)
  _, err := r.c.Get(ctx, key).Result()
  if err == redis.Nil { return false, nil }
  if err != nil { return false, err }
  return true, nil
}

func (r *Redis) DeleteToken(ctx context.Context, userID uint, jti string) error {
  if r == nil || r.c == nil { return nil }
  key := sessionKey(userID, jti)
  return r.c.Del(ctx, key).Err()
}

func sessionKey(userID uint, jti string) string { return "session:" + itoa(userID) + ":" + jti }

func itoa(n uint) string { if n == 0 { return "0" }; var b [20]byte; i := len(b); u := n; for u > 0 { i--; b[i] = byte('0' + u%10); u /= 10 }; return string(b[i:]) }

