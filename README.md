## Go Orders API
Go + Fiber REST API for managing orders, backed by a MySQL database.

This project focuses on clean backend structure with handlers, repository layer, and configuration separated by package.

Tech stack
- Go
- Fiber
- MySQL

Project structure
- cmd/api/main.go – application entrypoint, wiring routes and dependencies
- internal/config – load application configuration (for example from environment variables)
- internal/database – MySQL database connection setup
- internal/orders – order model, repository, and HTTP handlers
- internal/sandbox – personal playground, not part of the main API

How to run
Make sure Go and MySQL are installed.

Configure your database connection (for example via environment variables).

Then run:
`go run ./cmd/api`

API endpoints
- GET /orders – list orders with pagination (default limit 20 offset 0)
- GET /orders/:id – get a single order by id
- POST /orders – create a new order
- PATCH /orders/:id – partially update an existing order
- DELETE /orders/:id – delete an order

Planned improvements
- Authentication
- API documentation (Swagger / OpenAPI)
- Docker support
- Automated tests

Personal project to practice Go backend development and prepare for backend roles.