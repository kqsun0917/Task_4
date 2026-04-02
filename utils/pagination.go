package utils

import (
	"fmt"
	"math"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Pagination 分页参数
type Pagination struct {
	Page       int   `json:"page" form:"page"`           // 当前页码
	PageSize   int   `json:"page_size" form:"page_size"` // 每页数量
	Total      int64 `json:"total"`                      // 总记录数
	TotalPages int   `json:"total_pages"`                // 总页数
}

// GetPagination 从请求中获取分页参数
func GetPagination(c *gin.Context) *Pagination {
	page := 1
	pageSize := 10

	if p, ok := c.GetQuery("page"); ok {
		if val, err := parseInt(p); err == nil && val > 0 {
			page = val
		}
	}

	if ps, ok := c.GetQuery("page_size"); ok {
		if val, err := parseInt(ps); err == nil && val > 0 && val <= 100 {
			pageSize = val
		}
	}

	return &Pagination{
		Page:     page,
		PageSize: pageSize,
	}
}

// Paginate GORM 分页 scope
func (p *Pagination) Paginate() func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		offset := (p.Page - 1) * p.PageSize
		return db.Offset(offset).Limit(p.PageSize)
	}
}

// CalculateTotalPages 计算总页数
func (p *Pagination) CalculateTotalPages() {
	if p.PageSize <= 0 {
		p.TotalPages = 0
		return
	}
	p.TotalPages = int(math.Ceil(float64(p.Total) / float64(p.PageSize)))
}

// parseInt 字符串转整数
func parseInt(s string) (int, error) {
	var result int
	_, err := fmt.Sscanf(s, "%d", &result)
	return result, err
}
