package request

import (
	"errors"
	"time"

	"github.com/Oleska1601/WBSalesTracker/internal/models"
)

type ListItemsRequest struct {
	AmountMin   *float64   `query:"amount_min" form:"amount_min" validate:"omitempty"`
	AmountMax   *float64   `query:"amount_max" form:"amount_max" validate:"omitempty"`
	Description *string    `query:"description" form:"description" validate:"omitempty"`
	DateAfter   *time.Time `query:"date_after" form:"date_after" validate:"omitempty"`
	DateBefore  *time.Time `query:"date_before" form:"date_before" validate:"omitempty"`
	Type        *string    `query:"type" form:"type" validate:"omitempty,oneof=income expense"`
	Category    *string    `query:"category" form:"category" validate:"omitempty,oneof=electronics clothes books home sports"`
	SortBy      *string    `query:"sort_by" form:"sort_by" validate:"omitempty,oneof=id amount date type category" default:"id"`
	SortOrder   *string    `query:"sort_order" form:"sort_order" validate:"omitempty,oneof=asc desc" default:"asc"`
	Limit       *int       `query:"limit" form:"limit" validate:"omitempty"`
	Offset      *int       `query:"offset" form:"offset" validate:"omitempty"`
}

func (r *ListItemsRequest) ToModel() models.ListItemsFilter {
	filter := models.ListItemsFilter{}

	if r.AmountMin != nil {
		filter.AmountMin = *r.AmountMin
	}

	if r.AmountMax != nil {
		filter.AmountMax = *r.AmountMax
	}

	if r.Description != nil {
		filter.Description = *r.Description
	}

	if r.DateAfter != nil {
		filter.DateAfter = *r.DateAfter
	}

	if r.DateBefore != nil {
		filter.DateBefore = *r.DateBefore
	}

	if r.Type != nil {
		filter.Types = []models.ItemType{models.ItemType(*r.Type)}
	}

	if r.Category != nil {
		filter.Categories = []models.ItemCategory{models.ItemCategory(*r.Category)}
	}

	if r.SortBy != nil {
		filter.SortBy = *r.SortBy
	} else {
		filter.SortBy = "id"
	}

	if r.SortOrder != nil {
		filter.SortOrder = *r.SortOrder
	} else {
		filter.SortOrder = "asc"
	}

	if r.Limit != nil {
		filter.Limit = *r.Limit
	}

	if r.Limit != nil && r.Offset != nil {
		filter.Offset = *r.Offset
	}

	return filter
}

type CreateItemRequest struct {
	Amount      float64             `json:"amount" validate:"required"`
	Description string              `json:"description" validate:"omitempty"`
	Date        time.Time           `json:"date" validate:"required"`
	Type        models.ItemType     `json:"type" validate:"required,oneof=income expense"`
	Category    models.ItemCategory `json:"category" validate:"required,oneof=electronics clothes books home sports"`
}

func (r *CreateItemRequest) ToModel() (*models.Item, error) {
	if r.Amount <= 0 {
		return nil, errors.New("amount must be > 0")
	}

	if r.Date.After(time.Now()) {
		return nil, errors.New("date cannot be in the future")
	}

	return &models.Item{
		Amount:      r.Amount,
		Description: r.Description,
		Date:        r.Date,
		Type:        r.Type,
		Category:    r.Category,
	}, nil
}

type UpdateItemRequest struct {
	Amount      *float64             `json:"amount" validate:"omitempty"`
	Description *string              `json:"description" validate:"omitempty"`
	Date        *time.Time           `json:"date" validate:"omitempty"`
	Type        *models.ItemType     `json:"type" validate:"omitempty"`
	Category    *models.ItemCategory `json:"category" validate:"omitempty"`
}

func (r *UpdateItemRequest) ToModel(id int) (*models.UpdateItem, error) {
	if r.Amount != nil && *r.Amount <= 0 {
		return nil, errors.New("amount must be > 0")
	}

	if r.Date != nil && r.Date.After(time.Now()) {
		return nil, errors.New("date cannot be in the future")
	}

	return &models.UpdateItem{
		ID:          id,
		Amount:      r.Amount,
		Description: r.Description,
		Date:        r.Date,
		Type:        r.Type,
		Category:    r.Category,
	}, nil
}

type ListItemsExportRequest struct {
	From time.Time `query:"from" form:"from" validate:"required"`
	To   time.Time `query:"to" form:"to" validate:"required"`
}

func (r *ListItemsExportRequest) ToModel() (models.ListItemsFilter, error) {
	if r.From.After(r.To) {
		return models.ListItemsFilter{}, errors.New("date from cannot be after date to")
	}

	return models.ListItemsFilter{
		DateAfter:  r.From,
		DateBefore: r.To,
		SortBy:     "id",
		SortOrder:  "asc",
	}, nil
}
