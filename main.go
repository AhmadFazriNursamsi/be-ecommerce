package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	config := LoadConfig()
	db := NewDB(config.DBDsn)
	auth := NewAuthMiddleware(db, config.JWTSecret)

	publicHandlers := NewPublicHandlers(db, config)
	adminHandlers := NewAdminHandlers(db, auth)

	app := fiber.New(fiber.Config{
		AppName: "Personal Store",
	})
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
	}))

	app.Use(logger.New())

	// Healthcheck
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// === PUBLIC ROUTES ===
	public := app.Group("/api")
	public.Get("/products", publicHandlers.ListProducts)
	public.Get("/products/:slug", publicHandlers.GetProduct)
	public.Post("/checkout", publicHandlers.Checkout)
	public.Post("/payment/midtrans-callback", PaymentCallbackHandler(db, config))

	// === ADMIN AUTH ===
	app.Post("/api/admin/login", adminHandlers.AdminLogin)

	// === ADMIN PROTECTED ROUTES ===
	admin := app.Group("/api/admin", auth.RequireAdmin)
	admin.Get("/products/:id", adminHandlers.GetProduct) // ➕ BARU
	admin.Post("/products", adminHandlers.CreateProduct)
	admin.Put("/products/:id", adminHandlers.UpdateProduct)
	admin.Delete("/products/:id", adminHandlers.DeleteProduct)
	admin.Get("/orders", adminHandlers.ListOrders)
	admin.Get("/orders/:id", adminHandlers.GetOrderDetail) // ➕ opsional
	admin.Get("/products", adminHandlers.ListAdminProducts)

	log.Println("Server running on", config.AppPort)
	if err := app.Listen(config.AppPort); err != nil {
		log.Fatal(err)
	}
}
