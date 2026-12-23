package rep

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type PaginationInfo struct {
	Page     int         `json:"page"`
	PageSize int         `json:"pageSize"`
	Total    int         `json:"total"`
	List     interface{} `json:"list"`
}

func Response(c *gin.Context, code int, data interface{}) {
	// 使用统一包装封装返回结果
	object := map[string]any{
		"code": code,
		"data": data,
	}

	c.JSON(http.StatusOK, object)
}

// PaginationBody 统一分页封装结构
func PaginationBody(page int, pageSize int, total int, data interface{}) PaginationInfo {
	return PaginationInfo{
		Page:     page,
		PageSize: pageSize,
		Total:    total,
		List:     data,
	}
}
