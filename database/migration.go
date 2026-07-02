package database

import (
    "fmt"
    "time"

    "gorm.io/gorm"
)

// Model untuk tabel users
type User struct {
    ID        int       `gorm:"primaryKey;autoIncrement"`
    Username  string    `gorm:"type:varchar(255);not null;unique"`
    Password  string    `gorm:"type:varchar(255);not null"`
    CreatedAt time.Time `gorm:"autoCreateTime"`
}

// Model untuk tabel todos
type Todo struct {
    ID          int       `gorm:"primaryKey;autoIncrement"`
    Title       string    `gorm:"type:varchar(255);not null"`
    Description string    `gorm:"type:text;default:''"`
    IsDone      bool      `gorm:"default:false"`
    CreatedAt   time.Time `gorm:"autoCreateTime"`
}

func RunMigration(db *gorm.DB) {
    fmt.Println("Running migrations...")

    err := db.AutoMigrate(
        &User{},
        &Todo{},
    )
    if err != nil {
        fmt.Println("Gagal migrasi:", err)
        return
    }

    fmt.Println("Migrations completed")
}