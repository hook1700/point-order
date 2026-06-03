package response

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"point-order/pkg/errcode"
	"point-order/pkg/utils"
)

// R 统一响应结构
type R struct {
	Code    int         `json:"code"`
	Msg     string      `json:"msg"`
	Data    interface{} `json:"data,omitempty"`
	TraceID string      `json:"traceId"`
}

// PageData 分页数据
type PageData struct {
	List     interface{} `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"pageSize"`
}

// Success 成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, R{
		Code:    errcode.Success,
		Msg:     "success",
		Data:    data,
		TraceID: getTraceID(c),
	})
}

// SuccessPage 分页成功响应
func SuccessPage(c *gin.Context, list interface{}, total int64, page, pageSize int) {
	c.JSON(http.StatusOK, R{
		Code: errcode.Success,
		Msg:  "success",
		Data: PageData{
			List:     list,
			Total:    total,
			Page:     page,
			PageSize: pageSize,
		},
		TraceID: getTraceID(c),
	})
}

// Fail 业务错误响应
func Fail(c *gin.Context, code int) {
	c.JSON(http.StatusOK, R{
		Code:    code,
		Msg:     errcode.Msg(code),
		TraceID: getTraceID(c),
	})
}

// FailMsg 自定义消息的错误响应
func FailMsg(c *gin.Context, code int, msg string) {
	c.JSON(http.StatusOK, R{
		Code:    code,
		Msg:     msg,
		TraceID: getTraceID(c),
	})
}

// ServerError 系统内部错误
func ServerError(c *gin.Context) {
	c.JSON(http.StatusInternalServerError, R{
		Code:    errcode.ErrInternal,
		Msg:     errcode.Msg(errcode.ErrInternal),
		TraceID: getTraceID(c),
	})
}

func getTraceID(c *gin.Context) string {
	if traceID, exists := c.Get("traceId"); exists {
		return traceID.(string)
	}
	return utils.GenTraceID()
}
