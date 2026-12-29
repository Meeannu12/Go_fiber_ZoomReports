package main

import (
	"context"
	"go_fiber_Zoom_Report/config"
	"go_fiber_Zoom_Report/routes"
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ Warning: .env file not loaded, using process environment:", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "9000"
	}

	app := fiber.New(fiber.Config{
		ReadTimeout:  0,
		WriteTimeout: 0,
		IdleTimeout:  0,
	})
	app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
	}))

	config.ConnectMongo()
	config.ConnectRedis()

	app.Get("/health", func(c *fiber.Ctx) error {
		if config.MongoClient == nil {
			return c.Status(503).JSON(fiber.Map{"ok": false, "error": "mongo not initialized"})
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := config.MongoClient.Ping(ctx, nil); err != nil {
			return c.Status(503).JSON(fiber.Map{"ok": false, "error": err.Error()})
		}
		return c.JSON(fiber.Map{"ok": true})
	})

	routes.ReportRoutes(app)

	app.Get("/api/v1", func(c *fiber.Ctx) error {
		return c.SendString("Hello Fiber")
	})

	// --- GET with Params ---
	app.Get("/user/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		return c.JSON(fiber.Map{"message": "User found", "userId": id})
	})

	// --- GET with Query Params ---
	app.Get("/search", func(c *fiber.Ctx) error {
		query := c.Query("q")
		page := c.Query("page", "1")
		return c.JSON(fiber.Map{"query": query, "page": page})
	})

	// --- POST Request (body data) ---
	app.Post("/user", func(c *fiber.Ctx) error {
		type User struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		}

		var user User
		if err := c.BodyParser(&user); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid JSON"})
		}

		return c.JSON(fiber.Map{
			"message": "User created successfully!",
			"user":    user,
		})
	})

	// --- PUT Request (update data) ---
	app.Put("/user/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")

		type UpdateData struct {
			Name string `json:"name"`
		}
		var data UpdateData
		if err := c.BodyParser(&data); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid JSON"})
		}

		return c.JSON(fiber.Map{
			"message": "User updated successfully",
			"id":      id,
			"newName": data.Name,
		})
	})
// check git 
	// --- DELETE Request ---
	app.Delete("/user/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		return c.JSON(fiber.Map{
			"message": "User deleted successfully",
			"userId":  id,
		})
	})

	log.Fatal(app.Listen(":" + port))
}
