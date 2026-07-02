package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func LoadConfig() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Gagal memuat file .env", err)
	}
	log.Println("Konfigurasi berhasil dimuat")
}

func GetEnv(key string) string {
	return os.Getenv(key)
}