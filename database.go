package main

import (
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewDB(dsn string) *gorm.DB {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		log.Fatal("gagal konek DB:", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("gagal ambil sql.DB:", err)
	}

	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	// Auto migrate tabel
	if err := db.AutoMigrate(
		&AdminUser{},
		&Product{},
		&Order{},
		&OrderItem{},
		&PaymentLog{},
	); err != nil {
		log.Fatal("gagal AutoMigrate:", err)
	}

	// seed admin default (optional)
	seedDefaultAdmin(db)

	return db
}
