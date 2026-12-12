package valueobjects

import domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"

// Pagination expresses a page of results. Page is one-based.
type Pagination struct {
	Page     int
	PageSize int
}

func NewPagination(page, pageSize int) (Pagination, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 50 {
		return Pagination{}, domainerrors.NewValidationError("page_size", "must be at most 50")
	}
	return Pagination{Page: page, PageSize: pageSize}, nil
}

func (p Pagination) Offset() int { return (p.Page - 1) * p.PageSize }

func (p Pagination) Limit() int { return p.PageSize + 1 }
