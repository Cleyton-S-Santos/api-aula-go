package auth

import (
  "strings"
  "context"
  "github.com/gin-gonic/gin"
  "_go/internal/cache"
  "_go/internal/config"
)

func Middleware(cfg config.Config, rds *cache.Redis) gin.HandlerFunc {
  return func(c *gin.Context) {
    ah := c.GetHeader("Authorization")
    if !strings.HasPrefix(ah, "Bearer ") { c.AbortWithStatusJSON(401, gin.H{"error": "missing_token"}); return }
    tok := strings.TrimSpace(strings.TrimPrefix(ah, "Bearer "))
    claims, err := ParseToken(cfg, tok)
    if err != nil { c.AbortWithStatusJSON(401, gin.H{"error": "invalid_token"}); return }
    ok, err := rds.IsTokenValid(context.Background(), claims.UserID, claims.ID)
    if err != nil || !ok { c.AbortWithStatusJSON(401, gin.H{"error": "unauthorized"}); return }
    c.Set("user_id", claims.UserID)
    c.Next()
  }
}

