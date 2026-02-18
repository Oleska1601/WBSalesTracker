package service

import (
	"context"
	"fmt"

	"github.com/Oleska1601/WBSalesTracker/internal/models"
)

func (s *Service) ListItems(ctx context.Context, filter models.ListItemsFilter) (*models.ListItems, error) {
	items, err := s.repo.ListItems(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list items: %w", err)
	}

	return items, nil
}

func (s *Service) GetItemByID(ctx context.Context, id int) (*models.Item, error) {
	item, err := s.repo.GetItemByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get item by id: %w", err)
	}

	return item, nil
}

func (s *Service) CreateItem(ctx context.Context, item *models.Item) (int, error) {
	id, err := s.repo.CreateItem(ctx, item)
	if err != nil {
		return 0, fmt.Errorf("create item: %w", err)
	}

	return id, nil

}

func (s *Service) UpdateItem(ctx context.Context, updateItem *models.UpdateItem) error {
	item, err := s.repo.GetItemByID(ctx, updateItem.ID)
	if err != nil {
		return fmt.Errorf("get item by id: %w", err)
	}

	if updateItem.Amount != nil {
		item.Amount = *updateItem.Amount
	}

	if updateItem.Description != nil {
		item.Description = *updateItem.Description
	}

	if updateItem.Date != nil {
		item.Date = *updateItem.Date
	}

	if updateItem.Type != nil {
		item.Type = *updateItem.Type
	}

	if updateItem.Category != nil {
		item.Category = *updateItem.Category
	}

	if err := s.repo.UpdateItem(ctx, item); err != nil {
		return fmt.Errorf("update item: %w", err)
	}

	return nil
}

func (s *Service) DeleteItem(ctx context.Context, id int) error {
	if err := s.repo.DeleteItem(ctx, id); err != nil {
		return fmt.Errorf("delete item: %w", err)
	}

	return nil
}
