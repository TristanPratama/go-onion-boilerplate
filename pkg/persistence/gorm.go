package persistence

import (
	"go-onion-boilerplate/internal/domain"
	"math"
	"strings"

	"gorm.io/gorm"
)

// ApplySearch applies search conditions to the query
func ApplySearch(query *gorm.DB, keyword string, searchCols []string) *gorm.DB {
	if keyword == "" || len(searchCols) == 0 {
		return query
	}

	keyword = strings.ToLower(keyword)
	var conditions []string
	var args []interface{}

	for _, col := range searchCols {
		// Sanitize column name to prevent SQL injection
		col = strings.TrimSpace(col)
		if col != "" {
			conditions = append(conditions, "LOWER("+col+") LIKE ?")
			args = append(args, "%"+keyword+"%")
		}
	}

	if len(conditions) > 0 {
		whereClause := strings.Join(conditions, " OR ")
		return query.Where(whereClause, args...)
	}

	return query
}

// Paginate adalah GORM-specific wrapper untuk pagination
func Paginate(query *gorm.DB, pg *domain.Pagination, result interface{}) (*domain.PaginationResult, error) {
	pg.ValidateAndSetDefaults() // Business logic (dari domain)

	// Apply search
	if pg.Keyword != "" && len(pg.SearchCols) > 0 {
		query = ApplySearch(query, pg.Keyword, pg.SearchCols)
	}

	// Count total
	var total int64
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, err
	}

	// Pagination query
	err := query.
		Order(pg.Sort + " " + pg.Order).
		Offset(pg.GetOffset()). // Business logic (dari domain)
		Limit(pg.Limit).
		Find(result).Error

	if err != nil {
		return nil, err
	}

	totalPages := int64(math.Ceil(float64(total) / float64(pg.Limit)))

	return &domain.PaginationResult{
		Data: result,
		Meta: &domain.MetaData{
			CurrentPage: int64(pg.Page),
			PerPage:     int64(pg.Limit),
			TotalPages:  totalPages,
			TotalCount:  total,
		},
	}, nil
}

// PaginateWithCustomSearch untuk advanced search
func PaginateWithCustomSearch(
	query *gorm.DB,
	pg *domain.Pagination,
	result interface{},
	searchFunc func(*gorm.DB, string) *gorm.DB,
) (*domain.PaginationResult, error) {
	pg.ValidateAndSetDefaults()

	if pg.Keyword != "" && searchFunc != nil {
		query = searchFunc(query, pg.Keyword)
	}

	var total int64
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, err
	}

	err := query.
		Order(pg.Sort + " " + pg.Order).
		Offset(pg.GetOffset()).
		Limit(pg.Limit).
		Find(result).Error

	if err != nil {
		return nil, err
	}

	totalPages := int64(math.Ceil(float64(total) / float64(pg.Limit)))

	return &domain.PaginationResult{
		Data: result,
		Meta: &domain.MetaData{
			CurrentPage: int64(pg.Page),
			PerPage:     int64(pg.Limit),
			TotalPages:  totalPages,
			TotalCount:  total,
		},
	}, nil
}
