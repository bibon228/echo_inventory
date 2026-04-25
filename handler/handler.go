package handler

import (
	"context"
	"inventory/domain"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type InventoryHandler struct {
	service domain.InventoryService
}

func NewInventoryHandler(service domain.InventoryService) *InventoryHandler {
	return &InventoryHandler{service: service}
}

func (h *InventoryHandler) CreateInventory(c echo.Context) error {
	var inv domain.Inventory
	if err := c.Bind(&inv); err != nil {
		return err
	}
	if err := h.service.CreateInventory(context.Background(), &inv); err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, inv)
}

func (h *InventoryHandler) GetAllInventory(c echo.Context) error {
	items, err := h.service.GetAllInventory(context.Background())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, items)
}

func (h *InventoryHandler) GetInventoryByID(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	item, err := h.service.GetInventoryByID(context.Background(), id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, item)
}

func (h *InventoryHandler) UpdateInventory(c echo.Context) error {
	var inv domain.Inventory
	if err := c.Bind(&inv); err != nil {
		return err
	}
	if err := h.service.UpdateInventory(context.Background(), &inv); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, inv)
}

func (h *InventoryHandler) DeleteInventory(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.service.DeleteInventory(context.Background(), id); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}
