package repository

import (
	"context"
	"database/sql"
	"inventory/domain"
)

type PostgresInventoryRepo struct {
	db *sql.DB
}

func NewPostgresInventoryRepo(db *sql.DB) domain.InventoryRepository {
	return &PostgresInventoryRepo{db: db}
}

func (r *PostgresInventoryRepo) UpdateUseTime(ctx context.Context, id int, newTime int) error {
	query := "UPDATE inventory SET use_time = $1 WHERE id = $2"
	_, err := r.db.Exec(query, newTime, id)
	return err
}

func (r *PostgresInventoryRepo) CreateInventory(ctx context.Context, inventory *domain.Inventory) error {
	query := `INSERT INTO inventory (id, name, amount, use_time) VALUES ($1, $2, $3, $4)`
	_, err := r.db.Exec(query, inventory.ID, inventory.Name, inventory.Amount, inventory.UseTime)
	return err
}

func (r *PostgresInventoryRepo) GetAllInventory(ctx context.Context) ([]domain.Inventory, error) {
	rows, err := r.db.Query("SELECT id, name, amount, use_time FROM inventory")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var inventory []domain.Inventory
	for rows.Next() {
		var invntory domain.Inventory
		err := rows.Scan(&invntory.ID, &invntory.Name, &invntory.Amount, &invntory.UseTime)
		if err != nil {
			return nil, err
		}
		inventory = append(inventory, invntory)
	}
	return inventory, nil
}

func (r *PostgresInventoryRepo) GetInventoryByID(ctx context.Context, id int) (*domain.Inventory, error) {
	query := "SELECT id, name, amount, use_time FROM inventory WHERE id = $1"
	row := r.db.QueryRow(query, id)
	var inventory domain.Inventory
	err := row.Scan(&inventory.ID, &inventory.Name, &inventory.Amount, &inventory.UseTime)
	return &inventory, err
}

func (r *PostgresInventoryRepo) UpdateInventory(ctx context.Context, inventory *domain.Inventory) error {
	query := "UPDATE inventory SET name = $1, amount = $2, use_time = $3 WHERE id = $4"
	_, err := r.db.Exec(query, inventory.Name, inventory.Amount, inventory.UseTime, inventory.ID)
	return err
}

func (r *PostgresInventoryRepo) DeleteInventory(ctx context.Context, id int) error {
	query := "DELETE FROM inventory WHERE id = $1"
	_, err := r.db.Exec(query, id)
	return err
}
