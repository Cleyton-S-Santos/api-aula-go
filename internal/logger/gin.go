package logger

import (
  "time"
  "github.com/gin-gonic/gin"
)

func Gin(log *Logger) gin.HandlerFunc {
  return func(c *gin.Context) {
    start := time.Now()
    c.Next()
    log.Info("http_request", map[string]any{"method": c.Request.Method, "path": c.Request.URL.Path, "status": c.Writer.Status(), "latency_ms": time.Since(start).Milliseconds()})
  }
}

