package database

import (
    "log"
    "os"
    "time"

    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDatabase() {
    dsn := "host=" + os.Getenv("DB_HOST") +
        " port=" + os.Getenv("DB_PORT") +
        " user=" + os.Getenv("DB_USER") +
        " password=" + os.Getenv("DB_PASSWORD") +
        " dbname=" + os.Getenv("DB_NAME") +
        " sslmode=disable"

    sqlLogger := logger.New(
        log.New(os.Stdout, "\r\n", log.LstdFlags),
        logger.Config{
            SlowThreshold:             time.Second,
            LogLevel:                  logger.Info,
            IgnoreRecordNotFoundError: true,
            ParameterizedQueries:      true,
            Colorful:                  true,
        },
    )

    log.Println("Connecting to database...")

    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
        Logger:                 sqlLogger,
        SkipDefaultTransaction: true,
        AllowGlobalUpdate:      false,
    })
    if err != nil {
        log.Fatal("Gagal koneksi ke database:", err)
    }

    sqlDB, err := db.DB()
    if err != nil {
        log.Fatal("Gagal konfigurasi koneksi:", err)
    }

    sqlDB.SetMaxIdleConns(10)
    sqlDB.SetConnMaxLifetime(time.Hour)

    DB = db
    log.Println("Koneksi database berhasil")
}