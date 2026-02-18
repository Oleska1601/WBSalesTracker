package postgres

import (
	"context"
	"fmt"

	"github.com/Oleska1601/WBSalesTracker/internal/models"
)

func (r *PgRepo) GetAnalytics(ctx context.Context, filter models.AnalyticsFilter) ([]models.Analytics, error) {
	query, args, err := newAnalyticsSelectBuilder(filter.GroupBy).
		WhereDateBetween(filter.From, filter.To).
		GroupBy(filter.GroupBy).
		Build()
	if err != nil {
		return nil, fmt.Errorf("build select query: %w", err)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query context: %w", err)
	}

	defer rows.Close()

	analytics := []models.Analytics{}
	for rows.Next() {
		var analyticsItem models.Analytics
		var err error
		if filter.GroupBy != "" {
			err = rows.Scan(
				&analyticsItem.Sum,
				&analyticsItem.Avg,
				&analyticsItem.Count,
				&analyticsItem.Median,
				&analyticsItem.Percentile90,
				&analyticsItem.GroupByColValue,
			)
		} else {
			err = rows.Scan(
				&analyticsItem.Sum,
				&analyticsItem.Avg,
				&analyticsItem.Count,
				&analyticsItem.Median,
				&analyticsItem.Percentile90,
			)
		}
		if err != nil {
			return nil, fmt.Errorf("rows scan: %w", err)
		}

		analytics = append(analytics, analyticsItem)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return analytics, nil
}
