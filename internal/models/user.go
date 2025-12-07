package models

import "gorm.io/gorm"

type User struct {
  gorm.Model
  Name         string `gorm:"size:120"`
  Email        string `gorm:"size:180;uniqueIndex"`
  PasswordHash string `gorm:"size:255"`
}

