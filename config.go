package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort   string
	DBDsn     string
	JWTSecret string

	MidtransServerKey string
	MidtransClientKey string
}

func LoadConfig() *Config {
	// _ = godotenv.Load() // ignore error kalau .env tidak ada
	// dir, _ := os.Getwd()
	// log.Println("➡ Working Directory:", dir)

	// content, err := os.ReadFile(".env")
	// if err != nil {
	// 	log.Println("❌ Tidak bisa baca .env:", err)
	// } else {
	// 	log.Println("📄 RAW .env:")
	// 	log.Println(string(content))
	// }
	_ = godotenv.Load()

	appPort := getEnv("APP_PORT", ":8181")
	dbDsn := getEnv("DB_DSN", "")
	jwtSecret := getEnv("JWT_SECRET", "")

	midServer := getEnv("MIDTRANS_SERVER_KEY", "")
	midClient := getEnv("MIDTRANS_CLIENT_KEY", "")

	if dbDsn == "" {
		log.Fatal("DB_DSN wajib diisi")
	}
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET wajib diisi")
	}

	return &Config{
		AppPort:   appPort,
		DBDsn:     dbDsn,
		JWTSecret: jwtSecret,

		MidtransServerKey: midServer,
		MidtransClientKey: midClient,
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
