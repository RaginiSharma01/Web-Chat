package main

import (
	"chatApp/config"
	"chatApp/db"
	"log"

	"github.com/gofiber/fiber/v3"
)

func main() {
	cfg := config.LoadConfig()

	database, err := db.ConnectDb(cfg)
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer database.Pool.Close()

	app := fiber.New()

	app.Get("/health", func(c fiber.Ctx) error {
		return c.SendString("server running")
	})

	log.Fatal(app.Listen(":" + cfg.ServerPort))
}
