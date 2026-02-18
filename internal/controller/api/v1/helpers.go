package v1

import (
	"encoding/csv"
	"fmt"
	"strconv"

	"github.com/Oleska1601/WBSalesTracker/internal/models"
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func writeToCSV(writer *csv.Writer, items []models.Item) error {
	record := []string{"ID", "Amount", "Description", "Date", "Type", "Category"}
	if err := writer.Write(record); err != nil {
		return fmt.Errorf("failed to write csv record: %w", err)
	}

	for _, item := range items {
		record = []string{
			strconv.Itoa(item.ID),
			strconv.FormatFloat(item.Amount, 'f', 2, 64),
			item.Description,
			item.Date.Format("2006-01-02 15:04:05"),
			string(item.Type),
			string(item.Category),
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write csv record: %w", err)
		}
	}

	return nil
}
