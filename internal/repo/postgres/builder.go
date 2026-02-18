package postgres

import (
	"fmt"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/Oleska1601/WBSalesTracker/internal/models"
)

func newQueryBuilder() squirrel.StatementBuilderType {
	return squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
}

type itemSelectBuilder struct {
	b squirrel.SelectBuilder
}

func newItemSelectBuilder() *itemSelectBuilder {
	b := newQueryBuilder().
		Select("id", "amount", "description", "date", "type", "category", "count(*) OVER() AS total_count").
		From("items")
	return &itemSelectBuilder{b: b}
}

func (b *itemSelectBuilder) WhereAmountMin(amount float64) *itemSelectBuilder {
	if amount > 0 {
		b.b = b.b.Where(squirrel.GtOrEq{"amount": amount})
	}

	return b
}

func (b *itemSelectBuilder) WhereAmountMax(amount float64) *itemSelectBuilder {
	if amount > 0 {
		b.b = b.b.Where(squirrel.LtOrEq{"amount": amount})
	}

	return b
}

func (b *itemSelectBuilder) WhereDescription(description string) *itemSelectBuilder {
	if description != "" {
		b.b = b.b.Where(squirrel.ILike{"description": "%" + description + "%"})
	}

	return b
}

func (b *itemSelectBuilder) WhereDateAfter(date time.Time) *itemSelectBuilder {
	if !date.IsZero() {
		b.b = b.b.Where(squirrel.GtOrEq{"date": date})
	}

	return b
}

func (b *itemSelectBuilder) WhereDateBefore(date time.Time) *itemSelectBuilder {
	if !date.IsZero() {
		b.b = b.b.Where(squirrel.LtOrEq{"date": date})
	}

	return b
}

func (b *itemSelectBuilder) WhereTypes(types []models.ItemType) *itemSelectBuilder {
	if len(types) > 0 {
		b.b = b.b.Where(squirrel.Eq{"type": types})
	}

	return b
}

func (b *itemSelectBuilder) WhereCategories(categories []models.ItemCategory) *itemSelectBuilder {
	if len(categories) > 0 {
		b.b = b.b.Where(squirrel.Eq{"category": categories})
	}

	return b
}

func (b *itemSelectBuilder) OrderBy(field, direction string) *itemSelectBuilder {
	b.b = b.b.OrderBy(fmt.Sprintf("%s %s", field, direction))
	return b
}

func (b *itemSelectBuilder) Limit(limit int) *itemSelectBuilder {
	if limit > 0 {
		b.b = b.b.Limit(uint64(limit))
	}

	return b
}

func (b *itemSelectBuilder) Offset(offset int) *itemSelectBuilder {
	if offset > 0 {
		b.b = b.b.Offset(uint64(offset))
	}

	return b
}

func (b *itemSelectBuilder) Build() (string, []interface{}, error) {
	return b.b.ToSql()
}

type analyticsSelectBuilder struct {
	b squirrel.SelectBuilder
}

func newAnalyticsSelectBuilder(groupBy string) *analyticsSelectBuilder {
	selectCols := []string{
		"COALESCE(SUM(amount), 0) as sum",
		"COALESCE(AVG(amount), 0) as avg",
		"COUNT(*) as count",
		"COALESCE(PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY amount), 0) as median",
		"COALESCE(PERCENTILE_CONT(0.9) WITHIN GROUP (ORDER BY amount), 0) as percentile_90",
	}
	if groupBy != "" {
		if groupBy == "day" || groupBy == "week" || groupBy == "month" || groupBy == "year" {
			selectCols = append(selectCols, fmt.Sprintf("DATE_TRUNC('%s', date) AS group_by_col_value", groupBy))
		} else {
			selectCols = append(selectCols, fmt.Sprintf("%s AS group_by_col_value", groupBy))
		}
	}

	b := newQueryBuilder().Select(
		selectCols...,
	).From("items")

	return &analyticsSelectBuilder{b: b}
}

func (b *analyticsSelectBuilder) WhereDateBetween(from, to time.Time) *analyticsSelectBuilder {
	if !from.IsZero() && !to.IsZero() {
		b.b = b.b.Where(squirrel.GtOrEq{"date": from})
		b.b = b.b.Where(squirrel.LtOrEq{"date": to})
	}

	return b
}

func (b *analyticsSelectBuilder) GroupBy(col string) *analyticsSelectBuilder {
	if col != "" {
		b.b = b.b.GroupBy("group_by_col_value")
	}

	return b
}

func (b *analyticsSelectBuilder) Build() (string, []interface{}, error) {
	return b.b.ToSql()
}
