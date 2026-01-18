// pkg/db.go
package pkg

import (
    "log"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "rest_api_golang/internal/models"
)

func InitDB(dsn string) *gorm.DB {
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatalf("db connect error: %v", err)
    }
    if err := db.AutoMigrate(&models.User{}, &models.Author{}, &models.Book{}, &models.Comment{}); err != nil {
        log.Fatalf("migration error: %v", err)
    }
    return db
}
