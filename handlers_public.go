package main

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type PublicHandlers struct {
	db     *gorm.DB
	config *Config
}

func NewPublicHandlers(db *gorm.DB, config *Config) *PublicHandlers {
	return &PublicHandlers{db: db, config: config}
}

// GET /api/products
func (h *PublicHandlers) ListProducts(c *fiber.Ctx) error {
	var products []Product
	if err := h.db.Where("is_active = ?", true).Order("created_at DESC").Find(&products).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "gagal ambil produk")
	}
	return c.JSON(products)
}

// GET /api/products/:slug
func (h *PublicHandlers) GetProduct(c *fiber.Ctx) error {
	slug := c.Params("slug")

	var p Product
	if err := h.db.Where("slug = ? AND is_active = ?", slug, true).First(&p).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "produk tidak ditemukan")
	}
	return c.JSON(p)
}

// ===== CHECKOUT (MVP tanpa payment gateway dulu) =====

type checkoutItem struct {
	ProductID uint `json:"product_id"`
	Qty       int  `json:"qty"`
}

type checkoutRequest struct {
	CustomerName  string         `json:"customer_name"`
	CustomerEmail string         `json:"customer_email"`
	CustomerPhone string         `json:"customer_phone"`
	CustomerAddr  string         `json:"customer_address"`
	Items         []checkoutItem `json:"items"`
}

func (h *PublicHandlers) Checkout(c *fiber.Ctx) error {
	var req checkoutRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request")
	}

	if len(req.Items) == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "items tidak boleh kosong")
	}

	// Hitung total + validasi stok
	var products []Product
	var ids []uint
	for _, it := range req.Items {
		ids = append(ids, it.ProductID)
	}
	if err := h.db.Where("id IN ?", ids).Find(&products).Error; err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "gagal ambil produk")
	}

	productMap := map[uint]Product{}
	for _, p := range products {
		productMap[p.ID] = p
	}

	var (
		total   int64
		itemsDB []OrderItem
	)

	for _, it := range req.Items {
		p, ok := productMap[it.ProductID]
		if !ok {
			return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("produk id %d tidak ditemukan", it.ProductID))
		}
		if it.Qty <= 0 {
			return fiber.NewError(fiber.StatusBadRequest, "qty minimal 1")
		}
		if p.Stock < it.Qty {
			return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("stok tidak cukup untuk produk %s", p.Name))
		}

		sub := int64(it.Qty) * p.Price
		total += sub

		itemsDB = append(itemsDB, OrderItem{
			ProductID: p.ID,
			Name:      p.Name,
			UnitPrice: p.Price,
			Qty:       it.Qty,
			Subtotal:  sub,
		})
	}

	orderCode := generateOrderCode()

	order := Order{
		OrderCode:     orderCode,
		CustomerName:  req.CustomerName,
		CustomerEmail: req.CustomerEmail,
		CustomerPhone: req.CustomerPhone,
		CustomerAddr:  req.CustomerAddr,
		Status:        OrderStatusPending,
		TotalAmount:   total,
		Items:         itemsDB,
		// PaymentURL: "TODO: isi setelah integrasi Midtrans Snap"
	}

	// Simpan order & kurangi stok
	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		// Kurangi stok
		for _, it := range req.Items {
			if err := tx.Model(&Product{}).
				Where("id = ? AND stock >= ?", it.ProductID, it.Qty).
				UpdateColumn("stock", gorm.Expr("stock - ?", it.Qty)).Error; err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "gagal membuat order")
	}
	// mid := NewMidtransService(config.MidtransServerKey)
	mid := NewMidtransService(h.config.MidtransServerKey)
	paymentURL, snapToken, err := mid.CreateSnapTransaction(order.OrderCode, total, req.CustomerName, req.CustomerEmail)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal membuat Snap URL")
	}

	// Save payment URL to DB
	h.db.Model(&order).Update("payment_url", paymentURL)

	// Return order + payment url + snap token
	order.PaymentURL = paymentURL

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"order":       order,
		"payment_url": paymentURL,
		"snap_token":  snapToken,
	})

	// return c.Status(fiber.StatusCreated).JSON(order)
}

func generateOrderCode() string {
	rand.Seed(time.Now().UnixNano())
	return fmt.Sprintf("ORD-%d-%04d", time.Now().Unix(), rand.Intn(10000))
}
