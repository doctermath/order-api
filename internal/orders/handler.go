package orders

import (
	"database/sql"
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	repo *Repository
}

type updateStatusRequest struct {
	Status Status `json:"status"`
}

func RegisterRoutes(app *fiber.App, db *sql.DB) {
	h := &Handler{
		repo: NewRepository(db),
	}

	app.Get("/orders", h.list)
	app.Get("/orders/:id", h.getByID)
	app.Post("/orders", h.create)
	app.Delete("/orders/:id", h.delete)
	app.Patch("/orders/:id/status", h.updateStatus)
}

type createOrderRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

func parseIDParam(c *fiber.Ctx) (int64, error) {
	idParam := c.Params("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil || id <= 0 {
		return 0, fiber.NewError(fiber.StatusBadRequest, "invalid ID")
	}
	return id, nil
}

func (h *Handler) updateStatus(c *fiber.Ctx) error {
	id, err := parseIDParam(c)
	if err != nil {
		fe := err.(*fiber.Error)
		return c.Status(fe.Code).JSON(fiber.Map{"error": fe.Message})
	}

	var req updateStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if req.Status != StatusPending && req.Status != StatusPaid && req.Status != StatusCanceled {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid status value"})
	}

	order, err := h.repo.UpdateStatus(id, req.Status)
	if err != nil {
		if err == ErrNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "orders not found"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "failed to update status"})
	}
	return c.JSON(order)
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	id, err := parseIDParam(c)
	if err != nil {
		fe := err.(*fiber.Error)
		return c.Status(fe.Code).JSON(fiber.Map{"error": fe.Message})
	}

	order, err := h.repo.GetByID(id)
	if err != nil {
		if err == ErrNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "order not found"})
		}
		log.Println(err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "failed to get order"})
	}

	return c.JSON(order)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	id, err := parseIDParam(c)
	if err != nil {
		fe := err.(*fiber.Error)
		return c.Status(fe.Code).JSON(fiber.Map{"error": fe.Message})
	}

	err = h.repo.Delete(id)
	if err != nil {
		if err == ErrNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "order not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete order"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) list(c *fiber.Ctx) error {
	limitParam := c.Query("limit", "20")
	offsetParam := c.Query("offset", "0")

	limit, err := strconv.Atoi(limitParam)
	if err != nil || limit <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid limit",
		})
	}

	offset, err := strconv.Atoi(offsetParam)
	if err != nil || offset < 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid offset",
		})
	}

	orders, err := h.repo.List(limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to list orders",
		})
	}
	return c.JSON(orders)
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req createOrderRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	if req.Title == "" || req.Description == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "title and description are required",
		})
	}

	order, err := h.repo.Create(req.Title, req.Description)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to create order",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(order)
}
