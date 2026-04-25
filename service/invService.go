package service

import (
	"context"
	"fmt"
	"inventory/domain"
	"time"
)

type inventoryService struct {
	repo domain.InventoryRepository
}

func NewInventoryService(repo domain.InventoryRepository) domain.InventoryService {
	return &inventoryService{repo: repo}
}

func (s *inventoryService) CreateInventory(ctx context.Context, inventory *domain.Inventory) error {
	return s.repo.CreateInventory(ctx, inventory)
}

func (s *inventoryService) GetAllInventory(ctx context.Context) ([]domain.Inventory, error) {
	return s.repo.GetAllInventory(ctx)
}

func (s *inventoryService) GetInventoryByID(ctx context.Context, id int) (*domain.Inventory, error) {
	return s.repo.GetInventoryByID(ctx, id)
}

func (s *inventoryService) UpdateInventory(ctx context.Context, inventory *domain.Inventory) error {
	return s.repo.UpdateInventory(ctx, inventory)
}

func (s *inventoryService) DeleteInventory(ctx context.Context, id int) error {
	return s.repo.DeleteInventory(ctx, id)
}

func (s *inventoryService) UpdateUseTime(ctx context.Context, id int, newTime int) error {
	return s.repo.UpdateUseTime(ctx, id, newTime)
}
func (s *inventoryService) StartTicking(ctx context.Context) {
	items, _ := s.repo.GetAllInventory(ctx)
	for _, item := range items {
		go func(it domain.Inventory) {
			for it.UseTime > 0 {
				time.Sleep(1 * time.Second)
				it.UseTime--
				s.repo.UpdateUseTime(ctx, it.ID, it.UseTime)
				fmt.Printf("Предмет %s: осталось %d сек\n", it.Name, it.UseTime)
			}
			fmt.Printf("Время предмета %s истекло!\n", it.Name)
		}(item)
	}
}
