package utils

import (
	"crypto/rand"
	"encoding/hex"
	"strconv"

	"github.com/gin-gonic/gin"
)

// ParseInt64Param 从 Gin 路由参数中解析 int64
func ParseInt64Param(c *gin.Context, key string) (int64, error) {
	val := c.Param(key)
	return strconv.ParseInt(val, 10, 64)
}

// GenTraceID 生成 16 字节的 traceId
func GenTraceID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// MaskPhone 手机号脱敏：保留前3后4
func MaskPhone(phone string) string {
	if len(phone) < 7 {
		return "***"
	}
	return phone[:3] + "****" + phone[len(phone)-4:]
}
