// internal/models/comment.go
package models

import "gorm.io/gorm"

type Comment struct {
	gorm.Model
	BookID  uint
	Book    Book
	UserID  uint
	User    User
	Content string
}
