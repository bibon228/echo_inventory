package service

import (
	"context"
	"inventory/domain"
	"testing"
	"time"
)

type Mock struct{}

func (m *Mock) GetInventoryByID(ctx context.Context, id int) (*domain.Inventory, error) {
	return &domain.Inventory{ID: 1, Name: "mock", Amount: 10, UseTime: 0}, nil
}
func (m *Mock) CreateInventory(ctx context.Context, inventory *domain.Inventory) error {
	return nil
}
func (m *Mock) GetAllInventory(ctx context.Context) ([]domain.Inventory, error) {
	return nil, nil
}
func (m *Mock) UpdateInventory(ctx context.Context, inventory *domain.Inventory) error {
	return nil
}
func (m *Mock) DeleteInventory(ctx context.Context, id int) error {
	return nil
}
func (m *Mock) UpdateUseTime(ctx context.Context, id int, newTime int) error {
	return nil
}
func (m *Mock) StartTicking(ctx context.Context) {
}

func TestGetInventoryByIDService(t *testing.T) {
	mock := &Mock{}
	svc := NewInventoryService(mock)
	res, err := svc.GetInventoryByID(context.Background(), 1)
	if err != nil {
		t.Errorf("Ошибка не ожидалась, но получили: %v", err)
	}
	if res.ID != 1 {
		t.Errorf("Ожидали ID 1, получили %d", res.ID)
	}
	if res.Name != "mock" {
		t.Errorf("Ожидали Name 'mock', получили %s", res.Name)
	}
	if res.Amount != 10 {
		t.Errorf("Ожидали Amount 10, получили %d", res.Amount)
	}

}

func TestCreateInventory(t *testing.T) {
	mock := &Mock{}
	svc := NewInventoryService(mock)
	req := &domain.Inventory{
		Name:   "test",
		Amount: 10,
	}
	err := svc.CreateInventory(context.Background(), req)
	if err != nil {
		t.Errorf("Ошибка не ожидалась, но получили: %v", err)
	}

}
func TestGetAllInventory(t *testing.T) {
	mock := &Mock{}
	svc := NewInventoryService(mock)
	_, err := svc.GetAllInventory(context.Background())
	if err != nil {
		t.Errorf("Ошибка не ожидалась, но получили: %v", err)
	}

}

func TestUpdateInventory(t *testing.T) {
	mock := &Mock{}
	svc := NewInventoryService(mock)
	req := &domain.Inventory{
		ID:     1,
		Name:   "test",
		Amount: 10,
	}
	err := svc.UpdateInventory(context.Background(), req)
	if err != nil {
		t.Errorf("Ошибка не ожидалась, но получили: %v", err)
	}
}

func TestDeleteInventory(t *testing.T) {
	mock := &Mock{}
	svc := NewInventoryService(mock)
	err := svc.DeleteInventory(context.Background(), 1)
	if err != nil {
		t.Errorf("Ошибка не ожидалась, но получили: %v", err)
	}
}

func TestStartTicking(t *testing.T) {
	mock := &Mock{}
	svc := NewInventoryService(mock)
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	svc.StartTicking(ctx)
}
