package main

import (
	"log"

	"github.com/gofiber/fiber/v2"

	"order-api/internal/config"
	"order-api/internal/database"
	"order-api/internal/orders"
)

func main() {
	cfg := config.Load()

	db, err := database.OpenMySQL(cfg.DBDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			log.Println("Fiber Error:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	orders.RegisterRoutes(app, db)

	log.Fatal(app.Listen(cfg.Addr))

}
