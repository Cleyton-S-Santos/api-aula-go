package config

import (
	"os"
)

type Config struct {
	Env         string
	Port        string
	MySQLDSN    string
	RedisAddr   string
	RedisDB     int
	RedisPass   string
	JWTSecret   string
	TokenTTLMin int
}

func Load() Config {
	env := get("APP_ENV", "dev")
	port := get("PORT", "8080")
	dsn := get("MYSQL_DSN", "")
	raddr := get("REDIS_ADDR", "")
	rpass := get("REDIS_PASSWORD", "")
	rdb := atoi(get("REDIS_DB", "0"))
	secret := get("JWT_SECRET", "")
	ttl := atoi(get("ACCESS_TOKEN_TTL_MIN", "60"))
	return Config{Env: env, Port: port, MySQLDSN: dsn, RedisAddr: raddr, RedisPass: rpass, RedisDB: rdb, JWTSecret: secret, TokenTTLMin: ttl}
}

func get(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}

func atoi(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return n
		}
		n = n*10 + int(c-'0')
	}
	return n
}
