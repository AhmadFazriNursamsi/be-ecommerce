package main

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type AdminHandlers struct {
	db   *gorm.DB
	auth *AuthMiddleware
}

func NewAdminHandlers(db *gorm.DB, auth *AuthMiddleware) *AdminHandlers {
	return &AdminHandlers{db: db, auth: auth}
}

// ===== AUTH =====

type adminLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AdminHandlers) AdminLogin(c *fiber.Ctx) error {
	var req adminLoginRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request")
	}

	var admin AdminUser
	if err := h.db.Where("email = ?", req.Email).First(&admin).Error; err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "email/password salah")
	}

	if !admin.CheckPassword(req.Password) {
		return fiber.NewError(fiber.StatusUnauthorized, "email/password salah")
	}

	token, err := h.auth.GenerateAdminToken(&admin)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "gagal generate token")
	}

	return c.JSON(fiber.Map{
		"token": token,
		"admin": fiber.Map{
			"id":    admin.ID,
			"name":  admin.Name,
			"email": admin.Email,
		},
	})
}

// ===== PRODUCT CRUD =====

type productRequest struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	Stock       int    `json:"stock"`
	ImageURL    string `json:"image_url"`
	IsActive    *bool  `json:"is_active"`
}

func (h *AdminHandlers) GetProduct(c *fiber.Ctx) error {
	id := c.Params("id")

	var p Product
	if err := h.db.First(&p, "id = ?", id).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "produk tidak ditemukan")
	}

	return c.JSON(p)
}
func (h *AdminHandlers) ListAdminProducts(c *fiber.Ctx) error {
	var products []Product
	if err := h.db.Find(&products).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "gagal ambil produk")
	}
	return c.JSON(products)
}

// func (h *AdminHandlers) GetOrderDetail(c *fiber.Ctx) error {
// 	id := c.Params("id")

// 	var order Order
// 	if err := h.db.Preload("Items").First(&order, "id = ?", id).Error; err != nil {
// 		return fiber.NewError(fiber.StatusNotFound, "order tidak ditemukan")
// 	}

//		return c.JSON(order)
//	}
func (h *AdminHandlers) GetOrderDetail(c *fiber.Ctx) error {
	id := c.Params("id")

	var order Order
	if err := h.db.
		Preload("Items.Product").
		First(&order, "id = ?", id).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "order tidak ditemukan")
	}

	return c.JSON(order)
}

func (h *AdminHandlers) CreateProduct(c *fiber.Ctx) error {
	var req productRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request")
	}
	if req.Name == "" {
		return fiber.NewError(fiber.StatusBadRequest, "name wajib diisi")
	}
	if req.Slug == "" {
		req.Slug = strings.ToLower(strings.ReplaceAll(req.Name, " ", "-"))
	}

	p := Product{
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		ImageURL:    req.ImageURL,
		IsActive:    req.IsActive == nil || *req.IsActive,
	}

	if err := h.db.Create(&p).Error; err != nil {
		return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("gagal create produk: %v", err))
	}

	return c.Status(fiber.StatusCreated).JSON(p)
}

func (h *AdminHandlers) UpdateProduct(c *fiber.Ctx) error {
	id := c.Params("id")
	var p Product
	if err := h.db.First(&p, "id = ?", id).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "produk tidak ditemukan")
	}

	var req productRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request")
	}

	if req.Name != "" {
		p.Name = req.Name
	}
	if req.Slug != "" {
		p.Slug = req.Slug
	}
	if req.Description != "" {
		p.Description = req.Description
	}
	if req.Price != 0 {
		p.Price = req.Price
	}
	if req.Stock != 0 {
		p.Stock = req.Stock
	}
	if req.ImageURL != "" {
		p.ImageURL = req.ImageURL
	}
	if req.IsActive != nil {
		p.IsActive = *req.IsActive
	}

	if err := h.db.Save(&p).Error; err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "gagal update produk")
	}

	return c.JSON(p)
}

func (h *AdminHandlers) DeleteProduct(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.db.Delete(&Product{}, "id = ?", id).Error; err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "gagal delete produk")
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *AdminHandlers) ListOrders(c *fiber.Ctx) error {
	var orders []Order
	if err := h.db.Preload("Items").Order("created_at DESC").Find(&orders).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "gagal ambil orders")
	}
	return c.JSON(orders)
}
