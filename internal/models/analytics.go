package models

import "time"

type Analytics struct {
	Sum             float64 `json:"sum"`
	Avg             float64 `json:"avg"`
	Count           int     `json:"count"`
	Median          float64 `json:"median"`
	Percentile90    float64 `json:"percentile90"`
	GroupByColValue string  `json:"group_by_col_value,omitempty"`
}

type AnalyticsFilter struct {
	From    time.Time
	To      time.Time
	GroupBy string
}
