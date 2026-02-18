package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Oleska1601/WBSalesTracker/internal/errs"
	"github.com/Oleska1601/WBSalesTracker/internal/models"
)

const (
	selectItemByID = `SELECT id, amount, description, date, type, category
	FROM items
	WHERE id = $1`

	insertItem = `INSERT INTO items (amount, description, date, type, category)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id`

	updateItem = `UPDATE items SET 
	amount = $1, description = $2, date = $3, type = $4, category = $5
	WHERE id = $6`

	deleteItem = `DELETE FROM items WHERE id = $1`
)

func (r *PgRepo) ListItems(ctx context.Context, filter models.ListItemsFilter) (*models.ListItems, error) {
	query, args, err := newItemSelectBuilder().
		WhereAmountMin(filter.AmountMin).
		WhereAmountMax(filter.AmountMax).
		WhereDescription(filter.Description).
		WhereDateAfter(filter.DateAfter).
		WhereDateBefore(filter.DateBefore).
		WhereTypes(filter.Types).
		WhereCategories(filter.Categories).
		OrderBy(filter.SortBy, filter.SortOrder).
		Limit(filter.Limit).
		Offset(filter.Offset).
		Build()
	if err != nil {
		return nil, fmt.Errorf("build select query: %w", err)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query context: %w", err)
	}

	defer rows.Close()

	items := []models.Item{}
	var totalCount int
	for rows.Next() {
		var item models.Item
		err := rows.Scan(
			&item.ID,
			&item.Amount,
			&item.Description,
			&item.Date,
			&item.Type,
			&item.Category,
			&totalCount,
		)
		if err != nil {
			return nil, fmt.Errorf("rows scan: %w", err)
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return &models.ListItems{Total: totalCount, Items: items}, nil
}

func (r *PgRepo) GetItemByID(ctx context.Context, id int) (*models.Item, error) {
	row := r.db.QueryRowContext(ctx, selectItemByID, id)
	if err := row.Err(); err != nil {
		return nil, fmt.Errorf("query row context: %w", err)
	}

	var item models.Item
	err := row.Scan(
		&item.ID,
		&item.Amount,
		&item.Description,
		&item.Date,
		&item.Type,
		&item.Category,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.NewNotFoundError(fmt.Sprintf("get item by id %d", id))
		}

		return nil, fmt.Errorf("row scan: %w", err)
	}

	return &item, nil
}
func (r *PgRepo) CreateItem(ctx context.Context, item *models.Item) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx, insertItem,
		item.Amount,
		item.Description,
		item.Date,
		item.Type,
		item.Category).
		Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert item: %w", err)
	}

	return id, nil
}

func (r *PgRepo) UpdateItem(ctx context.Context, item *models.Item) error {
	res, err := r.db.ExecContext(ctx, updateItem,
		item.Amount,
		item.Description,
		item.Date,
		item.Type,
		item.Category,
		item.ID)
	if err != nil {
		return fmt.Errorf("exec context: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to retrieve rows affected: %w", err)
	}

	if rows == 0 {
		return errs.NewNotFoundError(fmt.Sprintf("update item with id %d", item.ID))
	}

	return nil
}

func (r *PgRepo) DeleteItem(ctx context.Context, id int) error {
	res, err := r.db.ExecContext(ctx, deleteItem, id)
	if err != nil {
		return fmt.Errorf("exec context: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to retrieve rows affected: %w", err)
	}

	if rows == 0 {
		return errs.NewNotFoundError(fmt.Sprintf("delete item with id %d", id))
	}

	return nil
}
