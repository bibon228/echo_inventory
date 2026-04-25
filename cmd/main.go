package main

import (
	"context"
	"database/sql"
	"inventory/handler"
	"inventory/repository"
	"inventory/service"

	"github.com/labstack/echo/v4"
	_ "github.com/lib/pq"
)

func main() {
	e := echo.New()

	db, err := sql.Open("postgres", "postgres://postgres:123456@localhost:5432/inventory?sslmode=disable")
	if err != nil {
		panic("Ошибка подключения к БД: " + err.Error())
	}
	defer db.Close()

	repo := repository.NewPostgresInventoryRepo(db)

	invService := service.NewInventoryService(repo)

	go invService.StartTicking(context.Background())

	h := handler.NewInventoryHandler(invService)

	e.POST("/inventory", h.CreateInventory)
	e.GET("/inventory", h.GetAllInventory)
	e.GET("/inventory/:id", h.GetInventoryByID)
	e.PUT("/inventory/:id", h.UpdateInventory)
	e.DELETE("/inventory/:id", h.DeleteInventory)

	e.Logger.Fatal(e.Start(":8080"))
}
