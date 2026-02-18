package service

import (
	"context"
	"fmt"

	"github.com/Oleska1601/WBSalesTracker/internal/models"
)

func (s *Service) GetAnalytics(ctx context.Context, filter models.AnalyticsFilter) ([]models.Analytics, error) {
	analytics, err := s.repo.GetAnalytics(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("get analytics: %w", err)
	}

	return analytics, nil
}
