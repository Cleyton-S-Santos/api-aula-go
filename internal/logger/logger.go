package logger

import (
  "fmt"
  "go.uber.org/zap"
  "go.uber.org/zap/zapcore"
)

type Logger struct { base *zap.Logger }

func New(env string) *Logger {
  cfg := zap.NewProductionConfig()
  if env != "prod" { cfg = zap.NewDevelopmentConfig() }
  l, _ := cfg.Build()
  return &Logger{base: l}
}

func (l *Logger) Info(msg string, fields map[string]any) { if l == nil || l.base == nil { return }; l.base.With(zapFields(fields)...).Info(msg) }
func (l *Logger) Error(msg string, err error) { if l == nil || l.base == nil { return }; l.base.With(zap.Field{Key: "error", Type: zapcore.StringType, String: fmt.Sprintf("%v", err)}).Error(msg) }
func (l *Logger) Sync() { if l != nil && l.base != nil { _ = l.base.Sync() } }

func zapFields(m map[string]any) []zap.Field { if m == nil { return nil }; fs := make([]zap.Field, 0, len(m)); for k, v := range m { fs = append(fs, zap.Any(k, v)) }; return fs }

