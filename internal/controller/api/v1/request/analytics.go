package request

import (
	"errors"
	"time"

	"github.com/Oleska1601/WBSalesTracker/internal/models"
)

type GetAnalyticsRequest struct {
	From time.Time `query:"from" form:"from" validate:"required"`
	To   time.Time `query:"to" form:"to" validate:"required"`

	GroupBy *string `query:"group_by" form:"group_by" validate:"omitempty,oneof=day week month year category type"`
}

func (r *GetAnalyticsRequest) ToModel() (models.AnalyticsFilter, error) {
	if r.From.After(r.To) {
		return models.AnalyticsFilter{}, errors.New("date from cannot be after date to")
	}

	filter := models.AnalyticsFilter{
		From: r.From,
		To:   r.To,
	}

	if r.GroupBy != nil {
		filter.GroupBy = *r.GroupBy
	}

	return filter, nil
}
