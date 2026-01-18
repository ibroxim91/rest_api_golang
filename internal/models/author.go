package models

import "gorm.io/gorm"

type Author struct {
	gorm.Model
	Name  string
	Bio   string
	Books []Book
}
