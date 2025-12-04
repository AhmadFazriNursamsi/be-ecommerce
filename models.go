package main

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AdminUser struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Name         string    `gorm:"type:varchar(191)" json:"name"`
	Email        string    `gorm:"type:varchar(191);uniqueIndex" json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (a *AdminUser) SetPassword(plain string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	a.PasswordHash = string(hash)
	return nil
}

func (a *AdminUser) CheckPassword(plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(a.PasswordHash), []byte(plain)) == nil
}

type Product struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"type:varchar(191)" json:"name"`
	Slug        string    `gorm:"type:varchar(191);uniqueIndex" json:"slug"`
	Description string    `gorm:"type:longtext" json:"description"`
	Price       int64     `json:"price"`
	Stock       int       `json:"stock"`
	ImageURL    string    `gorm:"type:varchar(255)" json:"image_url"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type OrderStatus string

const (
	OrderStatusPending  OrderStatus = "PENDING"
	OrderStatusPaid     OrderStatus = "PAID"
	OrderStatusShipped  OrderStatus = "SHIPPED"
	OrderStatusComplete OrderStatus = "COMPLETE"
	OrderStatusCancel   OrderStatus = "CANCELLED"
)

type Order struct {
	ID            uint        `gorm:"primaryKey" json:"id"`
	OrderCode     string      `gorm:"type:varchar(191);uniqueIndex" json:"order_code"`
	CustomerName  string      `gorm:"type:varchar(191)" json:"customer_name"`
	CustomerEmail string      `gorm:"type:varchar(191)" json:"customer_email"`
	CustomerPhone string      `gorm:"type:varchar(50)" json:"customer_phone"`
	CustomerAddr  string      `gorm:"type:text" json:"customer_address"` // boleh TEXT
	Status        OrderStatus `gorm:"type:varchar(50)" json:"status"`

	TotalAmount int64  `json:"total_amount"`
	PaymentURL  string `gorm:"type:varchar(255)" json:"payment_url"`

	Items []OrderItem `json:"items"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
type PaymentLog struct {
	ID        uint   `gorm:"primaryKey"`
	OrderID   string `gorm:"index"`
	RawBody   string `gorm:"type:longtext"`
	Signature string
	Valid     bool
	Status    string
	CreatedAt int64
}

type OrderItem struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	OrderID   uint   `json:"order_id"`
	ProductID uint   `json:"product_id"`
	Name      string `json:"name"` // snapshot nama
	UnitPrice int64  `json:"unit_price"`
	Qty       int    `json:"qty"`
	Subtotal  int64  `json:"subtotal"`
}

func seedDefaultAdmin(db *gorm.DB) {
	var count int64
	db.Model(&AdminUser{}).Count(&count)
	if count > 0 {
		return
	}

	admin := AdminUser{
		Name:  "Super Admin",
		Email: "admin@local.test",
	}
	_ = admin.SetPassword("admin123") // segera ganti setelah production
	db.Create(&admin)
}
