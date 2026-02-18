package models

import "time"

type ItemType string

const (
	IncomeItemType  ItemType = "income"  // доход
	ExpenseItemType ItemType = "expense" // расход
)

type ItemCategory string

const (
	ElectronicsItemCategory ItemCategory = "electronics" // электроника
	ClothesItemCategory     ItemCategory = "clothes"     // одежда
	BooksItemCategory       ItemCategory = "books"       // книги
	HomeItemCategory        ItemCategory = "home"        // дом
	SportsItemCategory      ItemCategory = "sports"      // спорт
)

type Item struct {
	ID          int          `json:"id"`
	Amount      float64      `json:"amount"`
	Description string       `json:"description"`
	Date        time.Time    `json:"date"`
	Type        ItemType     `json:"type"`
	Category    ItemCategory `json:"category"`
}

type ListItemsFilter struct {
	AmountMin   float64
	AmountMax   float64
	Description string
	DateAfter   time.Time
	DateBefore  time.Time
	Types       []ItemType
	Categories  []ItemCategory
	SortBy      string
	SortOrder   string
	Limit       int
	Offset      int
}

type ListItems struct {
	Total int    `json:"total"`
	Items []Item `json:"items"`
}

type UpdateItem struct {
	ID          int
	Amount      *float64
	Description *string
	Date        *time.Time
	Type        *ItemType
	Category    *ItemCategory
}
