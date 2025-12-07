package db

import (
  "gorm.io/driver/mysql"
  "gorm.io/gorm"
  "_go/internal/config"
)

func NewMySQL(cfg config.Config) (*gorm.DB, error) {
  return gorm.Open(mysql.Open(cfg.MySQLDSN), &gorm.Config{})
}

