package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 是统一的 JSON 响应结构。
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// PageResult 是分页查询的统一包装。
type PageResult struct {
	Items      interface{} `json:"items"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
}

func NewPageResult(items interface{}, total int64, page, pageSize int) *PageResult {
	totalPages := 0
	if pageSize > 0 {
		totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}
	return &PageResult{
		Items:      items,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}
}

// OK 返回 200 成功响应。
func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{Code: 0, Message: "success", Data: data})
}

// Created 返回 201 创建成功响应。
func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, Response{Code: 0, Message: "created", Data: data})
}

// Fail 返回带状态码与消息的错误响应。
func Fail(c *gin.Context, status int, msg string) {
	c.JSON(status, Response{Code: status, Message: msg})
}

// ParsePaging 从查询参数解析分页，返回 (page, pageSize)。
func ParsePaging(c *gin.Context) (int, int) {
	page := parseIntWithDefault(c.Query("page"), 1, 1, 10000)
	pageSize := parseIntWithDefault(c.Query("page_size"), 10, 1, 100)
	return page, pageSize
}
