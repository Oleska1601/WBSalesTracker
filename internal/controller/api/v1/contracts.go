package v1

import (
	"context"

	"github.com/Oleska1601/WBSalesTracker/internal/models"
)

type ServiceI interface {
	ItemI
	AnalyticsI
}

type ItemI interface {
	ListItems(context.Context, models.ListItemsFilter) (*models.ListItems, error)
	GetItemByID(context.Context, int) (*models.Item, error)
	CreateItem(context.Context, *models.Item) (int, error)
	UpdateItem(context.Context, *models.UpdateItem) error
	DeleteItem(context.Context, int) error
}

type AnalyticsI interface {
	GetAnalytics(context.Context, models.AnalyticsFilter) ([]models.Analytics, error)
}
