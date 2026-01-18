// internal/models/book.go
package models

import "gorm.io/gorm"

type Book struct {
    gorm.Model
    Title    string
    AuthorID uint
    Author   Author
    Comments []Comment
}
