package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/gianged/cdms-takehome/models"
	"github.com/gianged/cdms-takehome/repositories"
	"github.com/jackc/pgx/v5"
)

var ErrItemNotFound = errors.New("Item not found")

type ItemService struct {
	repo *repositories.ItemRepository
}

type ImportRow struct {
	ItemId string
	Fields repositories.ItemFields
}

func NewItemService(repo *repositories.ItemRepository) *ItemService {
	return &ItemService{repo: repo}
}

func (s *ItemService) ListItems(ctx context.Context) ([]models.Item, error) {
	return s.repo.GetList(ctx)
}

func (s *ItemService) GetItem(ctx context.Context, itemId string) (models.Item, error) {
	item, err := s.repo.GetById(ctx, itemId)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Item{}, ErrItemNotFound
	}
	return item, err
}

func (s *ItemService) ImportItems(ctx context.Context, rows []ImportRow) (int64, error) {
	var rowAffected int64

	for _, row := range rows {
		affected, err := s.repo.Upsert(ctx, row.ItemId, row.Fields)
		if err != nil {
			return rowAffected, fmt.Errorf("Update records: %w", err)
		}
		rowAffected += affected
	}

	return rowAffected, nil
}
