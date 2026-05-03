package domain

import (
	"strings"
)

const (
	MaxLimit     = 1000
	DefaultLimit = 10
	DefaultPage  = 1
)

type Pagination struct {
	Page       int
	Limit      int
	Keyword    string
	Sort       string
	Order      string
	SearchCols []string
}

type PaginationResult struct {
	Data interface{} `json:"data"`
	Meta *MetaData   `json:"meta"`
}

type MetaData struct {
	CurrentPage int64 `json:"current_page"`
	PerPage     int64 `json:"per_page"`
	TotalPages  int64 `json:"total_pages"`
	TotalCount  int64 `json:"total_count"`
}

// Constructor
func NewPagination(page, limit int, keyword, sort, order string, searchCols []string) *Pagination {
	return &Pagination{
		Page:       page,
		Limit:      limit,
		Keyword:    keyword,
		Sort:       sort,
		Order:      order,
		SearchCols: searchCols,
	}
}

// Business logic validation
func (p *Pagination) ValidateAndSetDefaults() {
	if p.Page <= 0 {
		p.Page = DefaultPage
	}
	if p.Limit <= 0 {
		p.Limit = DefaultLimit
	}
	if p.Limit > MaxLimit {
		p.Limit = MaxLimit
	}

	p.Order = strings.ToUpper(strings.TrimSpace(p.Order))
	if p.Order != "ASC" && p.Order != "DESC" {
		p.Order = "DESC"
	}

	p.Keyword = strings.TrimSpace(p.Keyword)

	if strings.TrimSpace(p.Sort) == "" {
		p.Sort = "id"
	}
}

func (p *Pagination) GetOffset() int {
	return (p.Page - 1) * p.Limit
}

func (p *Pagination) ValidateSort(allowedFields map[string]string) {
	p.Sort = strings.TrimSpace(p.Sort)
	if val, ok := allowedFields[p.Sort]; ok {
		p.Sort = val
	} else {
		p.Sort = "id"
	}
}
