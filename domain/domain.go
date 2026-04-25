package domain

import "context"

type Inventory struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Amount  int    `json:"amount"`
	UseTime int    `json:"use_time"`
}

type InventoryRepository interface {
	CreateInventory(ctx context.Context, inventory *Inventory) error
	GetAllInventory(ctx context.Context) ([]Inventory, error)
	GetInventoryByID(ctx context.Context, id int) (*Inventory, error)
	UpdateInventory(ctx context.Context, inventory *Inventory) error
	DeleteInventory(ctx context.Context, id int) error
	UpdateUseTime(ctx context.Context, id int, newTime int) error
}

type InventoryService interface {
	CreateInventory(ctx context.Context, inventory *Inventory) error
	GetAllInventory(ctx context.Context) ([]Inventory, error)
	GetInventoryByID(ctx context.Context, id int) (*Inventory, error)
	UpdateInventory(ctx context.Context, inventory *Inventory) error
	DeleteInventory(ctx context.Context, id int) error
	StartTicking(ctx context.Context)
}
