package utils

import "strconv"

// Pagination struct
type Pagination struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
}

// GetPaginationParams extracts pagination parameters from query string
func GetPaginationParams(pageStr, limitStr string) Pagination {
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 10
	}

	return Pagination{
		Page:  page,
		Limit: limit,
	}
}

// GetOffset calculates offset for database query
func (p Pagination) GetOffset() int {
	return (p.Page - 1) * p.Limit
}
