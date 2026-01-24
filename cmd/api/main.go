package main

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gofiber/fiber/v2"
)

type OrderStatus string

const (
	StatusPending  OrderStatus = "PENDING"
	StatusPaid     OrderStatus = "PAID"
	StatusCanceled OrderStatus = "CANCELED"
)

type Order struct {
	ID          int64       `json:"id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Status      OrderStatus `json:"status"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

type createOrderRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
}

var db *sql.DB

var orders = make([]Order, 0)
var nextID int64 = 1

func main() {
	var err error
	dsn := "yordan:AlternateVersion78&*@tcp(localhost:3306)/orders_db?parseTime=true&utf8mb4&loc=Local"

	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("Can't connect to DB:", err)
	}

	app := fiber.New()

	app.Get("/health", healthHandler)
	app.Get("/orders", listOrderHandler)
	app.Post("/orders", createOrderHandler)

	log.Fatal(app.Listen(":8080"))

}

func healthHandler(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "fiber on go"})
}

func listOrderHandler(c *fiber.Ctx) error {
	// get list order from database
	rows, err := db.Query(`
		SELECT id, title, description, status, created_at, updated_at
		FROM orders
		ORDER BY id
	`)

	if err != nil {
		log.Println("listOrders error:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to list orders",
		})
	}
	defer rows.Close()

	var out []Order

	for rows.Next() {
		var o Order
		var status string

		if err := rows.Scan(&o.ID, &o.Title, &o.Description, &status, &o.CreatedAt, &o.UpdatedAt); err != nil {
			log.Println("Scan error:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to read orders",
			})
		}

		o.Status = OrderStatus(status)
		out = append(out, o)
	}
	return c.JSON(out)
}

func createOrderHandler(c *fiber.Ctx) error {
	var req createOrderRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	res, err := db.Exec(`
		INSERT INTO orders (title, description, status)
		VALUES (?, ?, ?)
	`, req.Title, req.Description, StatusPending)

	if err != nil {
		log.Println("insert error:", err)
		c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to create new order",
		})
	}

	id, err := res.LastInsertId()
	if err != nil {
		log.Println("lastInsertID error:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to fetch last inserted ID",
		})
	}

	// select the data after insert
	var o Order
	var status string

	err = db.QueryRow(`
		SELECT id, title, description, status, created_at, updated_at
		FROM orders
		WHERE id = ?
	`, id).Scan(&o.ID, &o.Title, &o.Description, &status, &o.CreatedAt, &o.UpdatedAt)

	if err != nil {
		log.Println("select after insert error:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to fetch created order",
		})
	}

	o.Status = OrderStatus(status)
	return c.JSON(o)
}
